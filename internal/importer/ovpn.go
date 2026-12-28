// Package importer turns what people have (a link or an .ovpn file) into
// options for the engine.
package importer

import (
	"net/netip"
	"path/filepath"
	"strconv"
	"strings"

	"masir/internal/model"
)

// inlineBlocks are the .ovpn options whose value can be a file.
var inlineBlocks = map[string]bool{
	"ca": true, "cert": true, "key": true, "tls-auth": true, "tls-crypt": true,
	"tls-crypt-v2": true, "secret": true, "auth-user-pass": true, "extra-certs": true,
	"crl-verify": true, "pkcs12": true,
}

type directive struct {
	name  string
	args  []string
	block string
}

func parseOVPN(text string) ([]directive, error) {
	var result []directive
	lines := strings.Split(strings.ReplaceAll(strings.TrimPrefix(text, "\ufeff"), "\r\n", "\n"), "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		if line[0] == '<' && line[len(line)-1] == '>' && len(line) > 2 && line[1] != '/' {
			name := strings.ToLower(line[1 : len(line)-1])
			end := "</" + name + ">"
			start := i + 1
			for i++; i < len(lines) && !strings.EqualFold(strings.TrimSpace(lines[i]), end); i++ {
			}
			if i == len(lines) {
				return nil, model.Errorf("ovpn_invalid", "block <%s> has no end", name)
			}
			body := lines[start:i]
			if name == "connection" {
				inner, err := parseOVPN(strings.Join(body, "\n"))
				if err != nil {
					return nil, err
				}
				result = append(result, inner...)
				continue
			}
			result = append(result, directive{name: name, block: strings.TrimSpace(strings.Join(body, "\n"))})
			continue
		}
		words := splitWords(line)
		if len(words) == 0 {
			continue
		}
		result = append(result, directive{name: strings.ToLower(strings.TrimPrefix(words[0], "--")), args: words[1:]})
	}
	return result, nil
}

// splitWords follows OpenVPN quoting: single quotes, double quotes, backslash
// and comments after white space.
func splitWords(line string) []string {
	var words []string
	var current strings.Builder
	inWord := false
	var quote rune
	escaped := false
	for _, r := range line {
		switch {
		case escaped:
			current.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			escaped, inWord = true, true
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				current.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote, inWord = r, true
		case r == ' ' || r == '\t':
			if inWord {
				words = append(words, current.String())
				current.Reset()
				inWord = false
			}
		case (r == '#' || r == ';') && !inWord:
			return words
		default:
			current.WriteRune(r)
			inWord = true
		}
	}
	if inWord {
		words = append(words, current.String())
	}
	return words
}

// InlineOVPN replaces file references with their content, so the service never
// reads a path that a config file chose. read gets a bare file name or path.
func InlineOVPN(text string, read func(path string) ([]byte, error)) (string, error) {
	if isWireGuard(text) { // it has everything inside
		return text, nil
	}
	directives, err := parseOVPN(text)
	if err != nil {
		return "", err
	}
	drop := map[string]string{}
	var extra strings.Builder
	for _, d := range directives {
		if d.block != "" || !inlineBlocks[d.name] || len(d.args) == 0 || d.args[0] == "[inline]" || d.name == "auth-user-pass" {
			continue
		}
		if d.name == "pkcs12" {
			return "", model.Errorf("ovpn_pkcs12", "PKCS#12 files are not supported; use separate certificate and key")
		}
		content, err := read(d.args[0])
		if err != nil {
			return "", model.Errorf("ovpn_file_missing", "%s", filepath.Base(d.args[0]))
		}
		drop[d.name] = d.args[0]
		extra.WriteString("\n<" + d.name + ">\n" + strings.TrimSpace(string(content)) + "\n</" + d.name + ">\n")
		if d.name == "tls-auth" && len(d.args) > 1 {
			extra.WriteString("key-direction " + d.args[1] + "\n")
		}
		if d.name == "secret" && len(d.args) > 1 {
			extra.WriteString("key-direction " + d.args[1] + "\n")
		}
	}
	if len(drop) == 0 {
		return text, nil
	}
	var kept []string
	for line := range strings.Lines(text) {
		words := splitWords(strings.TrimSpace(line))
		if len(words) > 1 && drop[strings.ToLower(words[0])] == words[1] {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "") + extra.String(), nil
}

// OVPNInfo is what the interface needs to know before it saves a file.
// FileInfo is what the interface shows of a VPN file.
type FileInfo struct {
	Kind         model.Kind `json:"kind"`
	Server       string     `json:"server"`
	NeedPassword bool       `json:"needPassword"`
	Username     string     `json:"username,omitempty"`
}

// Inspect reads an .ovpn file or a WireGuard .conf.
func Inspect(text string) (FileInfo, error) {
	if isWireGuard(text) {
		tunnel, err := ReadWireGuard(text)
		if err != nil {
			return FileInfo{}, err
		}
		return FileInfo{Kind: model.KindWireGuard, Server: tunnel.Endpoint}, nil
	}
	options, err := OVPNOptions(text, "", "")
	if err != nil {
		return FileInfo{}, err
	}
	info := FileInfo{Kind: model.KindOpenVPN}
	servers := options["servers"].([]any)
	info.Server = servers[0].(map[string]any)["server"].(string)
	directives, _ := parseOVPN(text)
	for _, d := range directives {
		if d.name == "auth-user-pass" {
			info.NeedPassword = d.block == ""
			if d.block != "" {
				info.Username, _, _ = strings.Cut(d.block, "\n")
			}
		}
	}
	return info, nil
}

func direction(value string) string {
	switch value {
	case "0":
		return "server"
	case "1":
		return "client"
	}
	return ""
}

func list(value string) []string { return strings.Split(value, "\n") }

// OVPNOptions converts an .ovpn text to engine options.
func OVPNOptions(text, username, password string) (map[string]any, error) {
	directives, err := parseOVPN(text)
	if err != nil {
		return nil, err
	}
	options := map[string]any{}
	tls := map[string]any{}
	var remotes [][]string
	var routes []any
	var pullFilters []any
	port, proto, keyDirection := "1194", "udp", ""
	var redirectFlags []string
	wrapName, wrapKey := "", ""
	userPass := false
	seconds := func(value string) string { return value + "s" }

	for _, d := range directives {
		arg := func(i int) string {
			if i < len(d.args) {
				return d.args[i]
			}
			return ""
		}
		if inlineBlocks[d.name] && d.block == "" && d.name != "auth-user-pass" && len(d.args) > 0 && d.args[0] != "[inline]" {
			return nil, model.Errorf("ovpn_file_missing", "%s", filepath.Base(d.args[0]))
		}
		number := func(i int) (int, bool) {
			n, err := strconv.Atoi(arg(i))
			return n, err == nil && n >= 0
		}
		switch d.name {
		case "remote":
			if arg(0) != "" {
				remotes = append(remotes, d.args)
			}
		case "port", "rport":
			port = arg(0)
		case "proto":
			proto = arg(0)
		case "dev", "dev-type":
			if strings.HasPrefix(arg(0), "tap") {
				return nil, model.Errorf("ovpn_tap", "TAP mode is not supported")
			}
		case "remote-random":
			options["remote_random"] = true
		case "ca":
			tls["certificate"] = list(d.block)
		case "cert":
			tls["client_certificate"] = list(d.block)
		case "key":
			tls["client_key"] = list(d.block)
		case "extra-certs":
			if cert, ok := tls["client_certificate"].([]string); ok {
				tls["client_certificate"] = append(cert, list(d.block)...)
			}
		case "tls-auth", "tls-crypt", "tls-crypt-v2":
			if d.block != "" {
				wrapName, wrapKey = strings.ReplaceAll(d.name, "-", "_"), d.block
			}
		case "secret":
			options["mode"] = "static_key"
			options["static_key"] = list(d.block)
		case "key-direction":
			keyDirection = direction(arg(0))
		case "auth-user-pass":
			userPass = true
			if d.block != "" && username == "" {
				var stored string
				username, stored, _ = strings.Cut(d.block, "\n")
				if password == "" {
					password = strings.TrimSpace(stored)
				}
			}
		case "auth-retry":
			options["auth_retry"] = arg(0)
		case "static-challenge":
			options["static_challenge"] = arg(0)
			options["static_challenge_echo"] = arg(1) == "1"
		case "cipher":
			options["cipher"] = arg(0)
		case "data-ciphers", "ncp-ciphers":
			options["data_ciphers"] = strings.Split(arg(0), ":")
		case "data-ciphers-fallback":
			options["data_ciphers_fallback"] = arg(0)
		case "auth":
			options["auth"] = arg(0)
		case "comp-lzo":
			options["compression_lzo"] = "yes"
			if arg(0) != "" {
				options["compression_lzo"] = arg(0)
			}
		case "compress":
			options["compression"] = "stub"
			if arg(0) == "lzo" {
				options["compression_lzo"] = "yes"
				delete(options, "compression")
			} else if arg(0) != "" {
				options["compression"] = arg(0)
			}
		case "allow-compression":
			options["allow_compression"] = arg(0)
		case "verify-x509-name":
			tls["server_name"] = arg(0)
			tls["server_name_type"] = "subject"
			if arg(1) != "" {
				tls["server_name_type"] = arg(1)
			}
		case "remote-cert-tls":
			tls["remote_certificate_tls"] = arg(0)
		case "remote-cert-eku":
			tls["remote_certificate_eku"] = arg(0)
		case "ns-cert-type":
			tls["ns_certificate_type"] = arg(0)
		case "peer-fingerprint":
			if d.block != "" {
				tls["peer_fingerprint"] = list(d.block)
			} else {
				tls["peer_fingerprint"] = []string{arg(0)}
			}
		case "tls-version-min":
			tls["version_min"] = arg(0)
		case "tls-version-max":
			tls["version_max"] = arg(0)
		case "tls-cipher":
			tls["cipher"] = arg(0)
		case "tls-cert-profile":
			tls["certificate_profile"] = arg(0)
		case "tun-mtu":
			if n, ok := number(0); ok {
				options["mtu"] = n
			}
		case "mssfix":
			if n, ok := number(0); ok && n > 0 {
				options["mss_fix"] = n
			} else if ok {
				options["mss_fix_disabled"] = true
			}
		case "fragment":
			if n, ok := number(0); ok {
				options["fragment"] = n
			}
		case "topology":
			options["topology"] = arg(0)
		case "route-nopull":
			options["route_no_pull"] = true
		case "pull-filter":
			pullFilters = append(pullFilters, map[string]any{"action": arg(0), "text": arg(1)})
		case "redirect-gateway":
			options["redirect_gateway"] = true
			redirectFlags = append(redirectFlags, d.args...)
		case "route":
			if prefix, ok := routePrefix(arg(0), arg(1)); ok {
				routes = append(routes, prefix)
			}
		case "route-ipv6":
			if prefix, err := netip.ParsePrefix(arg(0)); err == nil {
				routes = append(routes, prefix.Masked().String())
			}
		case "ifconfig":
			local, err := netip.ParseAddr(arg(0))
			peer, peerErr := netip.ParseAddr(arg(1))
			if err == nil && peerErr == nil {
				options["address"] = []string{netip.PrefixFrom(local, 32).String()}
				options["peer_address"] = peer.String()
			}
		case "keepalive":
			if n, ok := number(0); ok {
				options["ping_interval"] = seconds(strconv.Itoa(n))
			}
			if n, ok := number(1); ok {
				options["ping_restart"] = seconds(strconv.Itoa(n))
			}
		case "ping":
			if _, ok := number(0); ok {
				options["ping_interval"] = seconds(arg(0))
			}
		case "ping-restart":
			if n, ok := number(0); ok && n > 0 {
				options["ping_restart"] = seconds(arg(0))
			}
		case "reneg-sec":
			if n, ok := number(0); ok && n > 0 {
				options["renegotiate_interval"] = seconds(arg(0))
			} else if ok {
				options["renegotiate_disabled"] = true
			}
		case "explicit-exit-notify":
			options["explicit_exit_notify"] = 1
			if n, ok := number(0); ok {
				options["explicit_exit_notify"] = n
			}
		case "pkcs12":
			return nil, model.Errorf("ovpn_pkcs12", "PKCS#12 files are not supported; use separate certificate and key")
		}
	}
	if len(remotes) == 0 {
		return nil, model.Errorf("ovpn_no_server", "the file has no server address")
	}
	var servers []any
	for _, remote := range remotes {
		serverPort, serverProto := port, proto
		if len(remote) > 1 {
			serverPort = remote[1]
		}
		if len(remote) > 2 {
			serverProto = remote[2]
		}
		n, err := strconv.ParseUint(serverPort, 10, 16)
		if err != nil || n == 0 {
			return nil, model.Errorf("ovpn_invalid", "port %q is not valid", serverPort)
		}
		serverProto = strings.TrimSuffix(serverProto, "-client")
		switch serverProto {
		case "udp", "udp4", "udp6", "tcp", "tcp4", "tcp6":
		default:
			return nil, model.Errorf("ovpn_invalid", "protocol %q is not valid", serverProto)
		}
		servers = append(servers, map[string]any{"server": remote[0], "server_port": n, "network": serverProto})
	}
	options["servers"] = servers
	if wrapName != "" {
		wrap := map[string]any{"type": wrapName, "key": list(wrapKey)}
		if wrapName == "tls_auth" && keyDirection != "" {
			wrap["direction"] = keyDirection
		}
		tls["control_wrap"] = wrap
	}
	if options["mode"] == "static_key" {
		if keyDirection != "" {
			options["key_direction"] = keyDirection
		}
	} else {
		options["tls"] = tls
	}
	if userPass || username != "" {
		if username != "" {
			options["username"] = strings.TrimSpace(username)
		}
		if password != "" {
			options["password"] = password
		}
		if options["auth_retry"] == nil {
			options["auth_retry"] = "interact"
		}
	}
	if len(routes) > 0 {
		options["routes"] = routes
	}
	if len(redirectFlags) > 0 {
		options["redirect_gateway_flags"] = redirectFlags
	}
	if len(pullFilters) > 0 {
		options["pull_filters"] = pullFilters
	}
	return options, nil
}

func routePrefix(address, mask string) (string, bool) {
	addr, err := netip.ParseAddr(address)
	if err != nil || !addr.Is4() {
		return "", false
	}
	bits := 32
	if mask != "" && mask != "default" {
		m, err := netip.ParseAddr(mask)
		if err != nil || !m.Is4() {
			return "", false
		}
		bits = 0
		for _, b := range m.As4() {
			for ; b&0x80 != 0; b <<= 1 {
				bits++
			}
		}
	}
	return netip.PrefixFrom(addr, bits).Masked().String(), true
}
