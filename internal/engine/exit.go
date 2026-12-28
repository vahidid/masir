package engine

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"

	"masir/internal/importer"
	"masir/internal/model"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	C "github.com/sagernet/sing-box/constant"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"github.com/sagernet/sing/service"
)

// runningExit is one exit that is switched on. Each exit runs on its own, so
// a change to one never drops the others.
type runningExit interface {
	DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error)
	// ListenPacket also returns the address that a domain resolved to, if any.
	ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, netip.Addr, error)
	Status() model.ExitLive
	Answer(answer model.ChallengeAnswer) error
	// Internal reports whether a VPN announced this destination as its own.
	Internal(domain string, addr netip.Addr) bool
	Close() error
}

type blockExit struct{}

func (blockExit) DialContext(context.Context, string, M.Socksaddr) (net.Conn, error) {
	return nil, syscall.ECONNREFUSED
}
func (blockExit) ListenPacket(context.Context, M.Socksaddr) (net.PacketConn, netip.Addr, error) {
	return nil, netip.Addr{}, syscall.ECONNREFUSED
}
func (blockExit) Status() model.ExitLive             { return model.ExitLive{Status: model.StatusConnected} }
func (blockExit) Answer(model.ChallengeAnswer) error { return nil }
func (blockExit) Internal(string, netip.Addr) bool   { return false }
func (blockExit) Close() error                       { return nil }

// startExit gets the folder of the service for the exits that keep a file.
func startExit(exit model.Exit, folder string) (runningExit, error) {
	if exit.Kind == model.KindV2Ray {
		return startXray(exit)
	}
	return startSing(exit, folder)
}

const exitTag = "exit"

// singExit runs every exit except V2Ray.
type singExit struct {
	box      *box.Box
	outbound adapter.Outbound
	watched  watched // WireGuard and NetBird only
	dns      adapter.DNSRouter
	system   adapter.DNSTransport
	custom   adapter.DNSTransport
	vpn      adapter.DNSTransport
}

// watched is a VPN whose state sing-box does not know.
type watched interface {
	live() model.ExitLive
	info() tunnelInfo
}

func dnsServer(tag, address string, viaExit bool) map[string]any {
	server := map[string]any{"tag": tag, "type": "udp", "server": address}
	if u, err := url.Parse(address); err == nil && u.Scheme == "https" {
		server["type"], server["server"] = "https", u.Hostname()
		if u.Path != "" {
			server["path"] = u.Path
		}
		if _, err := netip.ParseAddr(u.Hostname()); err != nil {
			server["domain_resolver"] = "system"
		}
	}
	if viaExit {
		server["detour"] = exitTag
	}
	return server
}

func startSing(exit model.Exit, folder string) (*singExit, error) {
	servers := []any{map[string]any{"tag": "system", "type": "local"}}
	config := map[string]any{}
	custom := exit.DNS
	var tunnel *importer.WireGuard
	switch exit.Kind {
	case model.KindDirect, model.KindInterface:
		outbound := map[string]any{"type": "direct", "tag": exitTag}
		if exit.Kind == model.KindInterface {
			outbound["bind_interface"] = exit.Interface
			if custom == "" {
				custom = interfaceDNS(exit.Interface)
			}
		}
		config["outbounds"] = []any{outbound}
		if custom != "" {
			server := dnsServer("custom", custom, false)
			if exit.Kind == model.KindInterface {
				server["bind_interface"] = exit.Interface
			}
			servers = append(servers, server)
		}
	case model.KindOpenVPN:
		options, err := importer.OVPNOptions(exit.Config, exit.Username, exit.Password)
		if err != nil {
			return nil, err
		}
		options["type"], options["tag"], options["domain_resolver"] = "openvpn-client", exitTag, "system"
		config["endpoints"] = []any{options}
		servers = append(servers, map[string]any{"tag": "vpn", "type": "openvpn", "endpoint": exitTag, "accept_default_resolvers": true, "accept_search_domain": true})
		if custom != "" {
			servers = append(servers, dnsServer("custom", custom, true))
		}
	case model.KindFortinet, model.KindOpenConnect:
		config["endpoints"] = []any{openConnectOptions(exit)}
		servers = append(servers, map[string]any{"tag": "vpn", "type": "openconnect", "endpoint": exitTag, "accept_default_resolvers": true, "accept_search_domain": true})
		if custom != "" {
			servers = append(servers, dnsServer("custom", custom, true))
		}
	case model.KindWireGuard:
		var err error
		if tunnel, err = importer.ReadWireGuard(exit.Config); err != nil {
			return nil, err
		}
		tunnel.Options["type"], tunnel.Options["tag"], tunnel.Options["domain_resolver"] = "wireguard", exitTag, "system"
		config["endpoints"] = []any{tunnel.Options}
		if tunnel.DNS.IsValid() {
			inside := slices.ContainsFunc(tunnel.Allowed, func(network netip.Prefix) bool { return network.Contains(tunnel.DNS) })
			servers = append(servers, dnsServer("vpn", tunnel.DNS.String(), inside))
		}
		if custom != "" {
			servers = append(servers, dnsServer("custom", custom, true))
		}
	case model.KindNetBird:
		config["outbounds"] = []any{map[string]any{
			"type": netbirdType, "tag": exitTag, "folder": folder, "id": exit.ID, "management": exit.Server, "setup_key": exit.Password,
		}}
		if custom != "" {
			servers = append(servers, dnsServer("custom", custom, true))
		}
	}
	config["dns"] = map[string]any{"servers": servers, "final": "system"}
	config["route"] = map[string]any{"auto_detect_interface": true, "default_domain_resolver": "system"}

	ctx := engineContext(context.Background(), nil)
	ctx = service.ContextWithDefaultRegistry(ctx)
	instance, err := newBox(ctx, config)
	if err != nil {
		return nil, err
	}
	if err := instance.Start(); err != nil {
		instance.Close()
		return nil, err
	}
	outbound, found := instance.Outbound().Outbound(exitTag)
	if !found {
		instance.Close()
		return nil, errors.New("exit did not start")
	}
	result := &singExit{box: instance, outbound: outbound, dns: service.FromContext[adapter.DNSRouter](ctx)}
	if tunnel != nil {
		result.watched = &wireGuard{config: tunnel, device: deviceOf(outbound), start: time.Now()}
	} else if vpn, ok := outbound.(*netbird); ok {
		result.watched = vpn
	}
	resolvers := service.FromContext[adapter.DNSTransportManager](ctx)
	result.system, _ = resolvers.Transport("system")
	result.custom, _ = resolvers.Transport("custom")
	result.vpn, _ = resolvers.Transport("vpn")
	return result, nil
}

func openConnectOptions(exit model.Exit) map[string]any {
	options := map[string]any{
		"type": "openconnect", "tag": exitTag, "server": exit.Server, "domain_resolver": "system",
		"username": exit.Username, "password": exit.Password, "auth_group": exit.Group,
	}
	if exit.Kind == model.KindFortinet {
		options["flavor"] = "fortinet"
		if exit.Group != "" { // FortiGate calls it a realm and reads it from the address
			options["server"] = strings.TrimSuffix(exit.Server, "/") + "/" + url.PathEscape(exit.Group)
			delete(options, "auth_group")
		}
	} else {
		options["flavor"] = exit.Protocol
	}
	if exit.TOTP != "" {
		options["token"] = map[string]any{"mode": "totp", "secret": exit.TOTP}
	}
	if exit.TrustedPin != "" {
		options["tls"] = map[string]any{"peer_fingerprint": []string{exit.TrustedPin}}
	}
	return options
}

// interfaceDNS returns the first DNS server that macOS uses for one network
// card.
func interfaceDNS(name string) string {
	output, err := exec.Command("/usr/sbin/scutil", "--dns").Output()
	if err != nil {
		return ""
	}
	_, scoped, _ := strings.Cut(string(output), "DNS configuration (for scoped queries)")
	for block := range strings.SplitSeq(scoped, "resolver #") {
		if !strings.Contains(block, "("+name+")") {
			continue
		}
		for line := range strings.Lines(block) {
			if key, value, ok := strings.Cut(line, " : "); ok && strings.HasPrefix(strings.TrimSpace(key), "nameserver") {
				value, _, _ = strings.Cut(strings.TrimSpace(value), "%")
				if _, err := netip.ParseAddr(value); err == nil {
					return value
				}
			}
		}
	}
	return ""
}

func (e *singExit) lookup(ctx context.Context, domain string) ([]netip.Addr, error) {
	query := func(transport adapter.DNSTransport, strategy C.DomainStrategy) ([]netip.Addr, error) {
		return e.dns.Lookup(ctx, domain, adapter.DNSQueryOptions{Transport: transport, Strategy: strategy, LookupStrategy: strategy})
	}
	strategy := C.DomainStrategyPreferIPv4
	info, isVPN := e.tunnel()
	if isVPN && !info.ipv6 {
		strategy = C.DomainStrategyIPv4Only
	}
	if vpn, ok := e.outbound.(*netbird); ok {
		// A DNS that the user chose cannot know the names of the network.
		if own, any := vpn.knows(domain); own || any && e.custom == nil {
			if addresses, err := vpn.lookup(ctx, domain); err == nil {
				return addresses, nil
			}
		}
	}
	if e.custom != nil {
		return query(e.custom, strategy)
	}
	if isVPN && info.dns {
		addresses, err := query(e.vpn, strategy)
		if err == nil && len(addresses) > 0 {
			return addresses, nil
		}
		// The VPN answers only its own names (split DNS). Ask the system for
		// the others.
	}
	return query(e.system, strategy)
}

type tunnelInfo struct {
	dns, ipv6 bool
	address   string
	since     time.Time
	networks  []netip.Prefix // the tunnel's own network
	domains   []string       // names that the VPN calls its own
}

func (e *singExit) tunnel() (tunnelInfo, bool) {
	if e.watched != nil {
		return e.watched.info(), true
	}
	convert := func(v4, v6 []netip.Prefix, dns []netip.Addr, since time.Time) tunnelInfo {
		info := tunnelInfo{dns: len(dns) > 0, ipv6: len(v6) > 0, since: since, networks: append(slices.Clone(v4), v6...)}
		if len(v4) > 0 {
			info.address = v4[0].Addr().String()
		} else if len(v6) > 0 {
			info.address = v6[0].Addr().String()
		}
		return info
	}
	switch vpn := e.outbound.(type) {
	case adapter.OpenVPNEndpoint:
		if t := vpn.OpenVPNStatus().TunnelInfo; t != nil {
			return convert(t.IPv4, t.IPv6, t.DNS, t.ConnectedSince), true
		}
		return tunnelInfo{}, true
	case adapter.OpenConnectEndpoint:
		if t := vpn.OpenConnectStatus().TunnelInfo; t != nil {
			return convert(t.IPv4, t.IPv6, t.DNS, t.ConnectedSince), true
		}
		return tunnelInfo{}, true
	}
	return tunnelInfo{}, false
}

func (e *singExit) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	if !destination.IsDomain() {
		return e.outbound.DialContext(ctx, network, destination)
	}
	addresses, err := e.lookup(ctx, destination.Fqdn)
	if err != nil {
		return nil, err
	}
	return N.DialSerial(ctx, e.outbound, network, destination, addresses)
}

func (e *singExit) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, netip.Addr, error) {
	if !destination.IsDomain() {
		conn, err := e.outbound.ListenPacket(ctx, destination)
		return conn, netip.Addr{}, err
	}
	addresses, err := e.lookup(ctx, destination.Fqdn)
	if err != nil {
		return nil, netip.Addr{}, err
	}
	return N.ListenSerial(ctx, e.outbound, destination, addresses)
}

// ownName reports whether the name is one of the domains or below one.
func ownName(domain string, domains []string) bool {
	return slices.ContainsFunc(domains, func(parent string) bool {
		return domain == parent || strings.HasSuffix(domain, "."+parent)
	})
}

func (e *singExit) Internal(domain string, addr netip.Addr) bool {
	info, _ := e.tunnel()
	if domain != "" && ownName(domain, info.domains) {
		return true
	}
	if domain == "" && slices.ContainsFunc(info.networks, func(network netip.Prefix) bool { return network.Contains(addr) }) {
		return true
	}
	vpn, ok := e.outbound.(adapter.OutboundWithPreferredRoutes)
	if !ok {
		return false
	}
	metadata := &adapter.InboundContext{}
	if domain != "" {
		// A VPN that wants all names would match this one too.
		return !vpn.PreferredDomain(metadata, "example.invalid") && vpn.PreferredDomain(metadata, domain)
	}
	if !addr.IsValid() || !vpn.PreferredAddress(metadata, addr) {
		return false
	}
	return addr.IsPrivate() || !vpn.PreferredAddress(metadata, netip.AddrFrom4([4]byte{1, 1, 1, 1}))
}

func (e *singExit) Status() model.ExitLive {
	live := model.ExitLive{Status: model.StatusConnected}
	switch vpn := e.outbound.(type) {
	case adapter.OpenVPNEndpoint:
		status := vpn.OpenVPNStatus()
		live.Status, live.Error = status.State, status.Error
		if c := status.Challenge; c != nil {
			live.Challenge = openVPNChallenge(c)
		}
	case adapter.OpenConnectEndpoint:
		status := vpn.OpenConnectStatus()
		live.Status, live.Error = status.State, status.Error
		if c := status.AuthChallenge; c != nil {
			live.Challenge = openConnectChallenge(c)
		}
	default:
		if e.watched == nil {
			return live
		}
		live = e.watched.live()
	}
	if live.Status == adapter.OpenConnectStateAuthPending {
		live.Status = model.StatusAuth
	}
	live.CertError = isCertificateError(live.Error)
	if info, _ := e.tunnel(); live.Status == model.StatusConnected {
		live.Address = info.address
		if !info.since.IsZero() {
			live.Since = &info.since
		}
	}
	return live
}

func isCertificateError(message string) bool {
	return strings.Contains(message, "x509:") || strings.Contains(message, "certificate does not match")
}

func openVPNChallenge(c *adapter.OpenVPNChallenge) *model.Challenge {
	result := &model.Challenge{ID: c.ID, Message: c.Message, Error: c.PreviousError}
	secret := model.ChallengeField{Key: "secret", Label: c.SecretMessage, Kind: "code"}
	switch c.Kind {
	case "credentials":
		result.Fields = []model.ChallengeField{
			{Key: "username", Kind: "text", Value: c.Username},
			{Key: "password", Kind: "password"},
		}
		if c.SecretMessage != "" {
			result.Fields = append(result.Fields, secret)
		}
	case "secret":
		result.Fields = []model.ChallengeField{secret}
	}
	if c.URL != "" {
		result.Browser = &model.BrowserSignIn{URL: c.URL}
	}
	return result
}

func openConnectChallenge(c *adapter.OpenConnectAuthChallenge) *model.Challenge {
	result := &model.Challenge{ID: c.ID, Message: strings.TrimSpace(c.Message), Error: c.Error}
	if result.Message == "" {
		result.Message = strings.TrimSpace(c.Banner)
	}
	if c.Form != nil {
		for _, f := range c.Form.Fields {
			field := model.ChallengeField{Key: f.SubmissionKey, Label: strings.TrimSpace(f.Label), Kind: f.Kind, Value: f.Value}
			if field.Label == "" {
				field.Label = f.Name
			}
			name := strings.ToLower(f.Name + " " + f.Label)
			for _, hint := range []string{"code", "token", "otp", "answer", "passcode", "secondary"} {
				if f.Kind != "select" && strings.Contains(name, hint) {
					field.Kind = "code"
				}
			}
			for _, option := range f.Options {
				field.Options = append(field.Options, model.ChallengeOption{Value: option.Value, Label: option.Label})
			}
			result.Fields = append(result.Fields, field)
		}
	}
	if b := c.Browser; b != nil {
		result.Browser = &model.BrowserSignIn{
			URL: b.URL, Callback: len(b.CallbackURLPrefixes) > 0, FinalURL: b.FinalURL,
			Cookies: b.CookieNames, EarlyCookie: b.EarlyCookieNames,
		}
	}
	return result
}

func (e *singExit) Answer(answer model.ChallengeAnswer) error {
	switch vpn := e.outbound.(type) {
	case adapter.OpenVPNEndpoint:
		if answer.Cancel {
			return vpn.CancelChallenge(answer.ID)
		}
		return vpn.CompleteChallenge(answer.ID, adapter.OpenVPNChallengeResponse{
			Username: answer.Values["username"], Password: answer.Values["password"], Secret: answer.Values["secret"],
		})
	case *netbird: // the page itself completes the sign-in
		if answer.Cancel {
			return vpn.command(map[string]any{"cancel": true})
		}
	case adapter.OpenConnectEndpoint:
		if answer.Cancel {
			return vpn.CancelAuthChallenge(answer.ID)
		}
		response := adapter.OpenConnectAuthResponse{}
		if answer.FinalURL != "" || len(answer.Cookies) > 0 {
			result := &adapter.OpenConnectBrowserResult{FinalURL: answer.FinalURL}
			for name, value := range answer.Cookies {
				result.Cookies = append(result.Cookies, adapter.OpenConnectBrowserCookie{Name: name, Value: value})
			}
			response.Browser = result
		} else {
			response.Form = &adapter.OpenConnectAuthFormResponse{Values: answer.Values}
		}
		return vpn.CompleteAuthChallenge(answer.ID, response)
	}
	return nil
}

func (e *singExit) Close() error { return e.box.Close() }

// Certificate describes what a VPN server shows, so that the user can decide
// to trust a self-signed one.
type Certificate struct {
	Subject string    `json:"subject"`
	Issuer  string    `json:"issuer"`
	Expires time.Time `json:"expires"`
	SHA256  string    `json:"sha256"`
	Pin     string    `json:"pin"`
	Valid   bool      `json:"valid"`
}

func serverAddress(server string) (host, address string, err error) {
	if !strings.Contains(server, "://") {
		server = "https://" + server
	}
	u, err := url.Parse(server)
	if err != nil || u.Hostname() == "" {
		return "", "", model.Errorf("server_invalid", "server address is not valid")
	}
	port := u.Port()
	if port == "" {
		port = "443"
	}
	return u.Hostname(), net.JoinHostPort(u.Hostname(), port), nil
}

// probeCertificate reads the certificate only. It sends no credentials, so an
// unverified connection is safe here.
func probeCertificate(ctx context.Context, exit runningExit, server string) (*Certificate, error) {
	host, address, err := serverAddress(server)
	if err != nil {
		return nil, err
	}
	conn, err := exit.DialContext(ctx, N.NetworkTCP, M.ParseSocksaddr(address))
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	client := tls.Client(conn, &tls.Config{ServerName: host, InsecureSkipVerify: true, MinVersion: tls.VersionTLS10}) // #nosec G402
	if err := client.HandshakeContext(ctx); err != nil {
		return nil, err
	}
	chain := client.ConnectionState().PeerCertificates
	leaf := chain[0]
	pool := x509.NewCertPool()
	for _, certificate := range chain[1:] {
		pool.AddCert(certificate)
	}
	_, verifyErr := leaf.Verify(x509.VerifyOptions{DNSName: host, Intermediates: pool})
	key := sha256.Sum256(leaf.RawSubjectPublicKeyInfo)
	full := sha256.Sum256(leaf.Raw)
	return &Certificate{
		Subject: leaf.Subject.String(), Issuer: leaf.Issuer.String(), Expires: leaf.NotAfter,
		SHA256: strings.ToUpper(hexPairs(full[:])), Pin: "pin-sha256:" + base64.StdEncoding.EncodeToString(key[:]),
		Valid: verifyErr == nil,
	}, nil
}

func hexPairs(raw []byte) string {
	const digits = "0123456789abcdef"
	var b strings.Builder
	for i, v := range raw {
		if i > 0 {
			b.WriteByte(':')
		}
		b.WriteByte(digits[v>>4])
		b.WriteByte(digits[v&15])
	}
	return b.String()
}

const probeURL = "http://cp.cloudflare.com/generate_204"

// clientOf returns a web client whose requests leave through the exit.
func clientOf(exit runningExit) *http.Client {
	return &http.Client{Transport: &http.Transport{
		DisableKeepAlives: true,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			return exit.DialContext(ctx, N.NetworkTCP, M.ParseSocksaddr(address))
		},
	}}
}

// ping measures one small web request through an exit.
func ping(ctx context.Context, exit runningExit) (time.Duration, error) {
	client := clientOf(exit)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, probeURL, nil)
	if err != nil {
		return 0, err
	}
	start := time.Now()
	response, err := client.Do(request)
	if err != nil {
		return 0, err
	}
	response.Body.Close()
	return time.Since(start), nil
}
