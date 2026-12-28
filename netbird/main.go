// Command netbird runs one NetBird exit for the background service of Masir.
//
// It is a program of its own, with its own go.mod: the NetBird library needs
// other versions of the packages that sing-box and Xray use, and it keeps its
// settings in variables of the whole process. It needs no administrator
// rights, so the service starts it as the user "nobody".
//
// The service writes JSON lines to the standard input (first the settings,
// then commands) and reads one JSON line per change from the standard output.
// Connections come in through a private socket. The program ends when the
// service closes the input.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/netip"
	"os"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/netbirdio/netbird/client/embed"
	nbnet "github.com/netbirdio/netbird/client/net"
	"golang.org/x/sys/unix"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// settings is the first line of the input.
type settings struct {
	Socket     string `json:"socket"`
	File       string `json:"file"` // keeps the identity of this Mac in the network
	Management string `json:"management"`
	SetupKey   string `json:"setupKey"`
	Name       string `json:"name"`
	Interface  string `json:"interface"`
}

type command struct {
	// Interface is the network card that has the internet now.
	Interface string `json:"interface"`
	Cancel    bool   `json:"cancel"` // the sign-in
}

// report is what the service shows. Its form is the same in internal/engine/netbird.go.
type report struct {
	Status   string   `json:"status"` // connecting, auth, connected, error
	Error    string   `json:"error,omitempty"`
	SignIn   string   `json:"signIn,omitempty"` // address of the sign-in page
	Address  string   `json:"address,omitempty"`
	Networks []string `json:"networks,omitempty"`
	Domains  []string `json:"domains,omitempty"`
	AllNames bool     `json:"allNames,omitempty"` // its DNS answers every name
}

type program struct {
	settings settings
	client   *current
	moved    chan struct{} // the Mac has another network card
	cancel   chan struct{}
	last     report
}

// current is the running client, if any.
type current struct {
	mu     sync.RWMutex
	client *embed.Client
	dns    []nameServers
}

// nameServers are DNS servers inside the network, for some domains or, without
// domains, for every name.
type nameServers struct {
	domains []string
	servers []netip.AddrPort
}

// serversFor returns the servers of the most exact domain that covers the name.
func (c *current) serversFor(name string) (servers []netip.AddrPort) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	name = strings.ToLower(strings.TrimSuffix(name, "."))
	best := -1
	for _, group := range c.dns {
		length := -1
		if len(group.domains) == 0 {
			length = 0
		}
		for _, domain := range group.domains {
			if name == domain || strings.HasSuffix(name, "."+domain) {
				length = max(length, len(domain))
			}
		}
		if length > best {
			best, servers = length, nil
		}
		if length >= 0 && length == best {
			servers = append(servers, group.servers...)
		}
	}
	return servers
}

func (c *current) setDNS(dns []nameServers) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.dns = dns
}

func (c *current) get() *embed.Client {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.client
}

func (c *current) set(client *embed.Client) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.client = client
}

func main() {
	input := bufio.NewScanner(os.Stdin)
	input.Buffer(nil, 1<<20)
	p := &program{client: &current{}, moved: make(chan struct{}, 1), cancel: make(chan struct{}, 1)}
	if !input.Scan() || json.Unmarshal(input.Bytes(), &p.settings) != nil {
		log.Fatal("netbird: this program belongs to Masir and does not run alone")
	}
	// NetBird and this program print to the log of the service. The reports must stay alone on the output.
	reports := os.Stdout
	os.Stdout = os.Stderr

	bind(p.settings.Interface)
	net.DefaultResolver = &net.Resolver{PreferGo: true, Dial: dialDNS}

	listener, err := net.Listen("unix", p.settings.Socket)
	if err != nil {
		log.Fatal("netbird: ", err)
	}
	go serve(listener, p.client)

	ctx, stop := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.run(ctx, json.NewEncoder(reports))
	}()
	for input.Scan() {
		var c command
		if json.Unmarshal(input.Bytes(), &c) != nil {
			continue
		}
		if c.Interface != "" {
			bind(c.Interface)
			signal(p.moved)
		}
		if c.Cancel {
			signal(p.cancel)
		}
	}
	stop()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
	listener.Close()
}

func signal(c chan struct{}) {
	select {
	case c <- struct{}{}:
	default:
	}
}

// bind sends the traffic of NetBird itself through the network card. Without
// it, it would enter the tunnel that it carries.
func bind(name string) {
	card, err := net.InterfaceByName(name)
	if err != nil {
		return
	}
	nbnet.SetBoundInterface(unix.AF_INET, card)
	nbnet.SetBoundInterface(unix.AF_INET6, card)
}

// dialDNS asks the DNS server of the network directly, so that a rule for the
// company's domain cannot send the lookup of its NetBird server into NetBird.
func dialDNS(ctx context.Context, network, address string) (net.Conn, error) {
	if server, err := netip.ParseAddrPort(address); err == nil && server.Addr().IsLoopback() {
		return (&net.Dialer{}).DialContext(ctx, network, address)
	}
	return nbnet.NewDialer().DialContext(ctx, network, address)
}

func (p *program) run(ctx context.Context, output *json.Encoder) {
	send := func(r report) {
		if !reflect.DeepEqual(r, p.last) {
			p.last = r
			_ = output.Encode(r)
		}
	}
	token := ""
	for failures := 0; ctx.Err() == nil; {
		send(report{Status: "connecting"})
		client, err := p.start(ctx, token)
		if err == nil {
			failures, token = 0, ""
			p.client.set(client)
			err = p.watch(ctx, client, send)
			p.client.set(nil)
			stop(client)
			if err == nil {
				continue // the network card changed
			}
		}
		if ctx.Err() != nil {
			return
		}
		if needsSignIn(err) && p.settings.SetupKey == "" && token == "" {
			token, err = p.signIn(ctx, func(address string) { send(report{Status: "auth", SignIn: address}) })
			if err == nil {
				continue
			}
			if ctx.Err() != nil {
				return
			}
		}
		send(report{Status: "error", Error: message(err)})
		if needsSignIn(err) || token != "" || errors.Is(err, errSignIn) {
			<-ctx.Done() // only the user can solve it, and starts this again
			return
		}
		failures++
		select {
		case <-ctx.Done():
		case <-p.moved:
		case <-time.After(min(time.Duration(failures)*5*time.Second, time.Minute)):
		}
	}
}

func stop(client *embed.Client) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = client.Stop(ctx)
}

// newClient reads the identity file, or makes it.
func (p *program) newClient(token string) (*embed.Client, error) {
	port := 0
	options := embed.Options{
		DeviceName: p.settings.Name, ManagementURL: p.settings.Management, ConfigPath: p.settings.File,
		WireguardPort: &port, BlockInbound: true, LogLevel: "error", LogOutput: os.Stderr,
	}
	switch {
	case token != "":
		options.JWTToken = token
	case p.settings.SetupKey != "":
		options.SetupKey = p.settings.SetupKey
	default:
		key, err := identity(p.settings.File)
		if err != nil {
			return nil, err
		}
		if key == "" { // the library wants one of the three; it writes the file and does not send this
			options.JWTToken = "new"
			if _, err := embed.New(options); err != nil {
				return nil, err
			}
			options.JWTToken = ""
			if key, err = identity(p.settings.File); err != nil {
				return nil, err
			}
		}
		options.PrivateKey = key
	}
	return embed.New(options)
}

func identity(file string) (string, error) {
	raw, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var config struct{ PrivateKey string }
	err = json.Unmarshal(raw, &config)
	return config.PrivateKey, err
}

func (p *program) start(ctx context.Context, token string) (*embed.Client, error) {
	client, err := p.newClient(token)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	result := make(chan error, 1)
	go func() { result <- client.Start(ctx) }()
	select {
	case err := <-result:
		return client, err
	case <-ctx.Done(): // the sign-in inside Start does not listen to the context
		return nil, errors.New("the NetBird server did not answer: timeout")
	}
}

// watch reports until the client stops. It returns nil when the client must
// start again on another network card.
func (p *program) watch(ctx context.Context, client *embed.Client, send func(report)) error {
	for reads := 0; ; reads++ {
		if err := client.RunErr(); err != nil {
			return err
		}
		full, err := client.Status()
		if err != nil {
			return err
		}
		r := report{Status: "connected", Address: address(full.LocalPeerState.IP)}
		if !full.ManagementState.Connected || !full.SignalState.Connected {
			r.Status = "connecting"
		}
		routes := []string{full.LocalPeerState.IP}
		if _, zone, ok := strings.Cut(full.LocalPeerState.FQDN, "."); ok {
			r.Domains = append(r.Domains, zone)
		}
		for i := range full.Peers {
			for route := range full.Peers[i].GetRoutes() {
				routes = append(routes, route)
			}
		}
		networks, names := sortRoutes(routes)
		var dns []nameServers
		for _, group := range full.NSGroupStates {
			r.Domains = append(r.Domains, group.Domains...)
			group.Domains = clean(slices.Clone(group.Domains))
			inside := insideServers(group.Servers, networks)
			// NetBird switches a group off when its servers do not answer. It asks
			// them outside the tunnel, so for a server inside that says nothing.
			if len(inside) > 0 {
				dns = append(dns, nameServers{group.Domains, inside})
			}
			r.AllNames = r.AllNames || len(group.Domains) == 0 && (group.Enabled || len(inside) > 0)
		}
		p.client.setDNS(dns)
		r.Networks, r.Domains = networks, clean(append(r.Domains, names...))
		send(r)

		wait := 15 * time.Second
		if reads < 10 { // the routes come a moment after the connection
			wait = time.Second
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-p.moved:
			return nil
		case <-time.After(wait):
		}
	}
}

func address(value string) string {
	address, _, _ := strings.Cut(value, "/")
	return address
}

// insideServers returns the servers that only the tunnel reaches.
func insideServers(servers []netip.AddrPort, networks []string) (inside []netip.AddrPort) {
	for _, server := range servers {
		for _, network := range networks {
			if prefix, err := netip.ParsePrefix(network); err == nil && prefix.Bits() > 1 && prefix.Contains(server.Addr()) {
				inside = append(inside, server)
				break
			}
		}
	}
	return inside
}

// sortRoutes separates networks from names. NetBird writes the names of one
// route as "a.example.com, b.example.com".
func sortRoutes(routes []string) (networks, names []string) {
	for _, route := range routes {
		if prefix, err := netip.ParsePrefix(route); err == nil {
			networks = append(networks, prefix.Masked().String())
			continue
		}
		names = append(names, strings.FieldsFunc(route, func(r rune) bool { return r == ',' || r == ' ' })...)
	}
	slices.Sort(networks)
	return slices.Compact(networks), names
}

func clean(names []string) []string {
	for i, name := range names {
		names[i] = strings.ToLower(strings.Trim(strings.TrimPrefix(name, "*."), "."))
	}
	slices.Sort(names)
	return slices.DeleteFunc(slices.Compact(names), func(name string) bool { return !strings.Contains(name, ".") })
}

func needsSignIn(err error) bool {
	code := status.Code(rootStatus(err))
	return code == codes.PermissionDenied || code == codes.InvalidArgument || code == codes.Unauthenticated
}

// rootStatus finds the answer of the server inside a wrapped error.
func rootStatus(err error) error {
	var answer interface{ GRPCStatus() *status.Status }
	if errors.As(err, &answer) {
		return answer.GRPCStatus().Err()
	}
	return err
}

func message(err error) string {
	if needsSignIn(err) {
		return "login: " + status.Convert(rootStatus(err)).Message()
	}
	return err.Error()
}
