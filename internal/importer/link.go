package importer

import (
	"encoding/base64"
	"encoding/json"
	"net"
	"net/url"
	"strconv"
	"strings"

	"masir/internal/model"
)

// Link is one server found in a pasted text.
type Link struct {
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
	Server   string `json:"server"`
	Network  string `json:"network"`
	Link     string `json:"link"`
}

var errLink = model.Errorf("link_invalid", "this is not a supported link")

type object = map[string]any

// Links reads one or more share links, a base64 subscription body or an Xray
// JSON config.
func Links(text string) ([]Link, error) {
	text = strings.TrimSpace(text)
	if strings.HasPrefix(text, "{") {
		outbound, err := XrayOutbound(text)
		if err != nil {
			return nil, err
		}
		return []Link{describe(outbound, "", text)}, nil
	}
	if !strings.Contains(text, "://") {
		if decoded, err := decodeBase64(strings.Join(strings.Fields(text), "")); err == nil {
			text = string(decoded)
		}
	}
	var result []Link
	var firstErr error
	for _, line := range strings.Fields(text) {
		if !strings.Contains(line, "://") {
			continue
		}
		outbound, err := XrayOutbound(line)
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		result = append(result, describe(outbound, linkName(line), line))
	}
	if len(result) == 0 {
		if firstErr != nil {
			return nil, firstErr
		}
		return nil, errLink
	}
	return result, nil
}

func describe(outbound object, name, link string) Link {
	settings, _ := outbound["settings"].(object)
	server, port := settings["address"], settings["port"]
	for _, key := range []string{"vnext", "servers"} {
		if items, ok := settings[key].([]any); ok && len(items) > 0 {
			if item, ok := items[0].(object); ok {
				server, port = item["address"], item["port"]
			}
		}
	}
	host, _ := server.(string)
	result := Link{Name: name, Protocol: outbound["protocol"].(string), Server: host, Network: "raw", Link: link}
	if stream, ok := outbound["streamSettings"].(object); ok {
		if network, ok := stream["network"].(string); ok && network != "" {
			result.Network = network
		}
	}
	if result.Name == "" {
		if n, ok := port.(float64); ok {
			result.Name = net.JoinHostPort(host, strconv.Itoa(int(n)))
		} else {
			result.Name = host
		}
	}
	return result
}

func linkName(link string) string {
	if strings.HasPrefix(link, "vmess://") {
		if data, err := vmessData(link); err == nil {
			return str(data["ps"])
		}
	}
	if u, err := url.Parse(link); err == nil {
		return u.Fragment
	}
	return ""
}

func decodeBase64(text string) ([]byte, error) {
	text = strings.TrimRight(strings.NewReplacer("-", "+", "_", "/").Replace(text), "=")
	return base64.RawStdEncoding.DecodeString(text)
}

func str(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

func parsePort(text string) (int, bool) {
	port, err := strconv.ParseUint(text, 10, 16)
	return int(port), err == nil && port > 0
}

// XrayOutbound converts a share link or an Xray JSON config to one outbound.
func XrayOutbound(link string) (object, error) {
	link = strings.TrimSpace(link)
	if strings.HasPrefix(link, "{") {
		return xrayJSON(link)
	}
	scheme, _, _ := strings.Cut(link, "://")
	switch strings.ToLower(scheme) {
	case "vless":
		return uuidOrPassword(link, "vless")
	case "trojan":
		return uuidOrPassword(link, "trojan")
	case "vmess":
		return vmess(link)
	case "ss":
		return shadowsocks(link)
	}
	return nil, errLink
}

// unsafeKeys would let a pasted config read or write files, or chain to
// something that this app does not control, with the rights of the service.
var unsafeKeys = map[string]bool{
	"certificatefile": true, "keyfile": true, "masterkeylog": true, "dialerproxy": true,
	"proxysettings": true, "sendthrough": true, "interface": true,
}

func hasUnsafeKey(value any) string {
	switch v := value.(type) {
	case object:
		for key, inner := range v {
			if unsafeKeys[strings.ToLower(key)] && str(inner) != "" {
				return key
			}
			if found := hasUnsafeKey(inner); found != "" {
				return found
			}
		}
	case []any:
		for _, inner := range v {
			if found := hasUnsafeKey(inner); found != "" {
				return found
			}
		}
	}
	return ""
}

func xrayJSON(text string) (object, error) {
	var config object
	if err := json.Unmarshal([]byte(text), &config); err != nil {
		return nil, model.Errorf("link_invalid", "the JSON is not valid: %v", err)
	}
	candidates := []any{config}
	if outbounds, ok := config["outbounds"].([]any); ok {
		candidates = outbounds
	}
	for _, candidate := range candidates {
		outbound, ok := candidate.(object)
		if !ok {
			continue
		}
		switch outbound["protocol"] {
		case "vless", "vmess", "trojan", "shadowsocks", "hysteria", "socks", "http":
			clean := object{"protocol": outbound["protocol"], "settings": outbound["settings"]}
			for _, key := range []string{"streamSettings", "mux"} {
				if outbound[key] != nil {
					clean[key] = outbound[key]
				}
			}
			if key := hasUnsafeKey(clean); key != "" {
				return nil, model.Errorf("link_unsafe", "option %q is not allowed", key)
			}
			return clean, nil
		}
	}
	return nil, errLink
}

func uuidOrPassword(link, protocol string) (object, error) {
	u, err := url.Parse(link)
	if err != nil || u.User == nil || u.User.Username() == "" || u.Hostname() == "" {
		return nil, errLink
	}
	port, ok := parsePort(u.Port())
	if !ok {
		return nil, errLink
	}
	secret := u.User.Username()
	if password, ok := u.User.Password(); ok {
		secret += ":" + password
	}
	q := u.Query()
	settings := object{"address": u.Hostname(), "port": port}
	if protocol == "vless" {
		settings["id"] = secret
		settings["encryption"] = first(q.Get("encryption"), "none")
		if flow := q.Get("flow"); flow != "" {
			settings["flow"] = flow
		}
	} else {
		settings["password"] = secret
	}
	security := q.Get("security")
	if security == "" && protocol == "trojan" {
		security = "tls"
	}
	stream, err := streamSettings(q, security, u.Hostname())
	if err != nil {
		return nil, err
	}
	return object{"protocol": protocol, "settings": settings, "streamSettings": stream}, nil
}

func first(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func streamSettings(q url.Values, security, server string) (object, error) {
	network := first(q.Get("type"), "tcp")
	host, path := q.Get("host"), q.Get("path")
	stream := object{}
	switch network {
	case "tcp", "raw":
		stream["network"] = "raw"
		if q.Get("headerType") == "http" {
			request := object{"path": strings.Split(first(path, "/"), ",")}
			if host != "" {
				request["headers"] = object{"Host": strings.Split(host, ",")}
			}
			stream["rawSettings"] = object{"header": object{"type": "http", "request": request}}
		}
	case "ws":
		stream["network"] = "ws"
		stream["wsSettings"] = object{"path": first(path, "/"), "host": host}
	case "httpupgrade":
		stream["network"] = "httpupgrade"
		stream["httpupgradeSettings"] = object{"path": first(path, "/"), "host": host}
	case "grpc":
		stream["network"] = "grpc"
		stream["grpcSettings"] = object{"serviceName": q.Get("serviceName"), "authority": q.Get("authority"), "multiMode": q.Get("mode") == "multi"}
	case "xhttp", "splithttp":
		settings := object{"path": first(path, "/"), "host": host, "mode": first(q.Get("mode"), "auto")}
		if extra := q.Get("extra"); extra != "" {
			var parsed object
			if err := json.Unmarshal([]byte(extra), &parsed); err != nil {
				return nil, model.Errorf("link_invalid", "xhttp extra is not valid")
			}
			if key := hasUnsafeKey(parsed); key != "" {
				return nil, model.Errorf("link_unsafe", "option %q is not allowed", key)
			}
			settings["extra"] = parsed
		}
		stream["network"] = "xhttp"
		stream["xhttpSettings"] = settings
	case "kcp", "mkcp":
		stream["network"] = "kcp"
	default:
		return nil, model.Errorf("link_network", "transport %q is not supported", network)
	}
	sni := first(q.Get("sni"), q.Get("peer"), host, server)
	switch security {
	case "", "none":
	case "tls":
		tls := object{"serverName": sni, "fingerprint": first(q.Get("fp"), "chrome")}
		if alpn := q.Get("alpn"); alpn != "" {
			tls["alpn"] = strings.Split(alpn, ",")
		}
		if ech := q.Get("ech"); ech != "" {
			tls["echConfigList"] = ech
		}
		if pin := q.Get("pcs"); pin != "" {
			tls["pinnedPeerCertSha256"] = pin
		}
		if name := q.Get("vcn"); name != "" {
			tls["verifyPeerCertByName"] = name
		}
		if insecure := first(q.Get("allowInsecure"), q.Get("insecure")); insecure == "1" || insecure == "true" {
			tls["allowInsecure"] = true
		}
		stream["tlsSettings"] = tls
		stream["security"] = "tls"
	case "reality":
		if q.Get("pbk") == "" {
			return nil, model.Errorf("link_invalid", "the REALITY public key is missing")
		}
		stream["security"] = "reality"
		stream["realitySettings"] = object{
			"serverName": sni, "fingerprint": first(q.Get("fp"), "chrome"), "publicKey": q.Get("pbk"),
			"shortId": q.Get("sid"), "spiderX": q.Get("spx"), "mldsa65Verify": q.Get("pqv"),
		}
	default:
		return nil, model.Errorf("link_invalid", "security %q is not supported", security)
	}
	return stream, nil
}

func vmessData(link string) (object, error) {
	body, _, _ := strings.Cut(strings.TrimPrefix(link, "vmess://"), "#")
	raw, err := decodeBase64(body)
	if err != nil {
		return nil, errLink
	}
	var data object
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, errLink
	}
	return data, nil
}

func vmess(link string) (object, error) {
	data, err := vmessData(link)
	if err != nil {
		return nil, err
	}
	port, ok := parsePort(str(data["port"]))
	server, id := str(data["add"]), str(data["id"])
	if !ok || server == "" || id == "" {
		return nil, errLink
	}
	q := url.Values{}
	for from, to := range map[string]string{"net": "type", "host": "host", "path": "path", "sni": "sni", "alpn": "alpn", "fp": "fp", "type": "headerType", "allowInsecure": "allowInsecure"} {
		q.Set(to, str(data[from]))
	}
	if q.Get("type") == "grpc" {
		q.Set("serviceName", q.Get("path"))
		q.Set("mode", q.Get("headerType"))
	}
	security := str(data["tls"])
	stream, err := streamSettings(q, security, server)
	if err != nil {
		return nil, err
	}
	return object{
		"protocol":       "vmess",
		"settings":       object{"address": server, "port": port, "id": id, "security": first(str(data["scy"]), "auto")},
		"streamSettings": stream,
	}, nil
}

func shadowsocks(link string) (object, error) {
	body, _, _ := strings.Cut(strings.TrimPrefix(link, "ss://"), "#")
	body, query, _ := strings.Cut(body, "?")
	if strings.Contains(query, "plugin=") {
		return nil, model.Errorf("link_network", "Shadowsocks plugins are not supported")
	}
	body = strings.TrimSuffix(body, "/")
	at := strings.LastIndex(body, "@")
	if at < 0 { // the whole link is base64
		decoded, err := decodeBase64(body)
		if err != nil {
			return nil, errLink
		}
		body = string(decoded)
		at = strings.LastIndex(body, "@")
		if at < 0 {
			return nil, errLink
		}
	}
	user, address := body[:at], body[at+1:]
	if plain, err := url.PathUnescape(user); err == nil && strings.Contains(plain, ":") {
		user = plain
	} else if decoded, err := decodeBase64(user); err == nil {
		user = string(decoded)
	}
	method, password, ok := strings.Cut(user, ":")
	host, portText, err := net.SplitHostPort(address)
	port, portOK := parsePort(portText)
	if !ok || err != nil || !portOK || host == "" {
		return nil, errLink
	}
	return object{
		"protocol": "shadowsocks",
		"settings": object{"address": host, "port": port, "method": method, "password": password},
	}, nil
}
