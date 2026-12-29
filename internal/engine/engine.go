// Package engine moves traffic. A router reads every connection of the Mac and
// asks the rules for an exit. Each exit runs separately, so a new rule never
// signs the user out of a VPN.
package engine

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"masir/internal/model"

	box "github.com/sagernet/sing-box"
	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/adapter/outbound"
	"github.com/sagernet/sing-box/log"
	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	"github.com/sagernet/sing/service"
)

type Options struct {
	Folder    string // of the settings
	UsageFile string
	// ProxyPort replaces the system tunnel with a proxy on 127.0.0.1. It lets
	// tests run without administrator rights and without touching the network.
	ProxyPort uint16
}

type slot struct {
	config  model.Exit
	running runningExit
	err     error
}

type Engine struct {
	outbound.Adapter
	options Options
	stats   *stats
	owners  *ownerFinder
	rules   atomic.Pointer[matcher]
	self    string
	helper  string

	applyMu sync.Mutex
	router  *box.Box
	names   adapter.DNSRouter // of the router

	mu      sync.RWMutex
	exits   map[string]*slot
	on      bool
	lastErr string
	stop    context.CancelFunc
}

// tunnelAddresses are the addresses of the Mac inside the tunnel.
var tunnelAddresses = []string{"172.31.250.1/30", "fd6d:6173:6972::1/126"}

var noAddress netip.Addr

var errExitOff = errors.New("this exit is off")

func New(options Options) *Engine {
	ctx, cancel := context.WithCancel(context.Background())
	e := &Engine{
		Adapter: outbound.NewAdapter(routerType, routerType, []string{N.NetworkTCP, N.NetworkUDP}, nil),
		options: options, stats: newStats(options.UsageFile), owners: newOwnerFinder(),
		exits: map[string]*slot{}, stop: cancel,
	}
	if path, err := os.Executable(); err == nil {
		e.self, e.helper = rulePath(path), filepath.Join(filepath.Dir(path), NetBirdProgram)
	}
	e.rules.Store(&matcher{defaultExit: model.ExitDirect})
	go e.run(ctx)
	return e
}

func (e *Engine) run(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	save := time.NewTicker(time.Minute)
	defer save.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			e.stats.tick()
		case <-save.C:
			if err := e.stats.save(); err != nil {
				log.Error("save usage: ", err)
			}
		}
	}
}

// SameExit compares only the settings that need a restart of the exit. A new
// name or colour does not.
func SameExit(a, b model.Exit) bool {
	return a.ID == b.ID && a.Kind == b.Kind && a.On == b.On && a.DNS == b.DNS && a.Interface == b.Interface &&
		a.Server == b.Server && a.Protocol == b.Protocol && a.Username == b.Username && a.Group == b.Group &&
		a.TrustedPin == b.TrustedPin && a.Password == b.Password && a.TOTP == b.TOTP && a.Link == b.Link && a.Config == b.Config
}

// Apply makes the engine match the state. It restarts only what changed.
func (e *Engine) Apply(state model.State) error {
	e.applyMu.Lock()
	defer e.applyMu.Unlock()

	wanted := map[string]model.Exit{}
	if state.On {
		wanted[model.ExitDirect] = model.Exit{ID: model.ExitDirect, Kind: model.KindDirect, On: true}
		for _, exit := range state.Exits {
			if exit.On {
				wanted[exit.ID] = exit
			}
		}
	}

	e.mu.Lock()
	var stale []runningExit
	for id, current := range e.exits {
		next, keep := wanted[id]
		if keep && SameExit(current.config, next) {
			current.config = next
			delete(wanted, id)
			continue
		}
		delete(e.exits, id)
		if current.running != nil {
			stale = append(stale, current.running)
		}
	}
	e.mu.Unlock()

	if !state.On && e.router != nil {
		e.router.Close()
		e.router = nil
		flushDNS(e.options)
	}
	for _, running := range stale {
		running.Close()
	}
	if direct, ok := wanted[model.ExitDirect]; ok { // first: Xray depends on it
		e.start(direct)
		delete(wanted, model.ExitDirect)
		if base, ok := e.running(model.ExitDirect).(*singExit); ok {
			setXrayBase(base)
		}
	}
	for _, exit := range wanted {
		e.start(exit)
	}

	e.rules.Store(compileRules(state))
	e.stats.closeChanged(func(f *flow) string {
		_, exit := e.decide(f.domain, f.addr, f.who)
		return exit
	})
	if state.On && e.router != nil { // a rule can change the address of a name
		e.names.ClearCache()
		flushDNS(e.options)
	}

	var err error
	if state.On && e.router == nil {
		err = e.startRouter()
		if err == nil {
			flushDNS(e.options)
		}
	}
	e.mu.Lock()
	e.on = e.router != nil
	e.lastErr = ""
	if err != nil {
		e.lastErr = err.Error()
	}
	e.mu.Unlock()
	return err
}

func (e *Engine) start(exit model.Exit) {
	running, err := startExit(exit, e.options.Folder)
	entry := &slot{config: exit, err: err}
	if err == nil {
		entry.running = running
	}
	e.mu.Lock()
	e.exits[exit.ID] = entry
	e.mu.Unlock()
}

// Restart signs in again after an error.
func (e *Engine) Restart(id string) {
	e.applyMu.Lock()
	defer e.applyMu.Unlock()
	e.mu.Lock()
	entry := e.exits[id]
	delete(e.exits, id)
	e.mu.Unlock()
	if entry == nil {
		return
	}
	if entry.running != nil {
		entry.running.Close()
	}
	e.start(entry.config)
}

// flushDNS removes the temporary addresses that apps cached.
func flushDNS(options Options) {
	if options.ProxyPort != 0 {
		return
	}
	_ = exec.Command("/usr/bin/dscacheutil", "-flushcache").Run()
	_ = exec.Command("/usr/bin/killall", "-HUP", "mDNSResponder").Run()
}

func (e *Engine) startRouter() error {
	system := []any{
		// Names without a dot and local names belong to the local network.
		map[string]any{"domain_regex": []string{`^[^.]+\.?$`}, "action": "route", "server": "system"},
		map[string]any{"domain_suffix": []string{"local", "localhost", "in-addr.arpa", "ip6.arpa"}, "action": "route", "server": "system"},
	}
	config := map[string]any{
		"dns": map[string]any{
			"servers": []any{
				map[string]any{"tag": "fake", "type": "fakeip", "inet4_range": "198.18.0.0/15"},
				map[string]any{"tag": "system", "type": "local"},
				map[string]any{"tag": "names", "type": routerType},
			},
			// Lets the rules see the name behind a real address.
			"reverse_mapping": true,
			"rules": append(system,
				map[string]any{"query_type": []string{"A"}, "action": "route", "server": "names"},
				map[string]any{"query_type": []string{"AAAA", "HTTPS", "SVCB"}, "action": "predefined", "rcode": "NOERROR"},
			),
			"final": "system",
		},
		"outbounds": []any{map[string]any{"type": routerType, "tag": routerType}},
		"route": map[string]any{
			"rules": []any{
				// The lookups of this service leave through the network card and do not come back here.
				map[string]any{"port": 53, "action": "hijack-dns"},
				// Local discovery answers a browser at the address of the tunnel. No exit
				// leads there: the packet comes back as a new one and goes around for ever.
				map[string]any{"ip_cidr": tunnelAddresses, "action": "reject", "method": "drop"},
				map[string]any{"port": []int{80, 443}, "action": "sniff", "timeout": "200ms"},
			},
			"final":                   routerType,
			"auto_detect_interface":   true,
			"default_domain_resolver": "system",
		},
	}
	if e.options.ProxyPort != 0 {
		config["inbounds"] = []any{map[string]any{"type": "mixed", "tag": "in", "listen": "127.0.0.1", "listen_port": e.options.ProxyPort}}
	} else {
		config["inbounds"] = []any{map[string]any{
			"type": "tun", "tag": "in", "auto_route": true,
			"address": tunnelAddresses,
		}}
	}
	if e.options.Folder != "" {
		// Apps keep a temporary address longer than they may. After a restart it
		// must still mean the same name, not the name of another site.
		config["experimental"] = map[string]any{"cache_file": map[string]any{
			"enabled": true, "path": filepath.Join(e.options.Folder, "addresses.db"), "store_fakeip": true,
		}}
	}
	ctx := service.ContextWithDefaultRegistry(engineContext(context.Background(), e))
	router, err := newBox(ctx, config)
	if err != nil {
		return err
	}
	if err := router.Start(); err != nil {
		router.Close()
		return err
	}
	e.router, e.names = router, service.FromContext[adapter.DNSRouter](ctx)
	return nil
}

func (e *Engine) running(id string) runningExit {
	if id == model.ExitBlock {
		return blockExit{}
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	if entry := e.exits[id]; entry != nil {
		return entry.running
	}
	return nil
}

func (e *Engine) internal(domain string, addr netip.Addr) string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	for id, entry := range e.exits {
		if entry.running != nil && entry.config.AutoInternal && entry.running.Internal(domain, addr) {
			return id
		}
	}
	return ""
}

func (e *Engine) decide(domain string, addr netip.Addr, who owner) (rule, exit string) {
	if who.path != "" && (who.path == e.self || who.path == e.helper) {
		return "", model.ExitDirect
	}
	return e.rules.Load().match(domain, addr, who, e.internal)
}

// route finds the exit for a connection and starts to count it.
func (e *Engine) route(ctx context.Context, udp bool, destination M.Socksaddr) (runningExit, *flow, error) {
	f := &flow{domain: destination.Fqdn, addr: destination.Addr}
	if metadata := adapter.ContextFrom(ctx); metadata != nil {
		if f.domain == "" {
			f.domain = metadata.Domain
		}
		if metadata.Source.IsValid() {
			f.who, _ = e.owners.find(udp, netip.AddrPortFrom(metadata.Source.Addr, metadata.Source.Port))
		}
	}
	f.info.App, f.info.AppPath = f.who.display()
	f.info.Host, f.info.Port, f.info.UDP = f.domain, destination.Port, udp
	if f.info.Host == "" {
		f.info.Host = destination.Addr.String()
	}
	f.info.Rule, f.info.Exit = e.decide(f.domain, f.addr, f.who)
	e.stats.open(f)
	running := e.running(f.info.Exit)
	if running == nil {
		// Never fall back to another exit: that would leak traffic that the
		// user sent to a VPN.
		e.stats.close(f, errExitOff)
		return nil, nil, errExitOff
	}
	return running, f, nil
}

// target gives an exit with its own DNS the name instead of the address: the
// Mac got the address from another DNS, and a filtered one can be false.
func (f *flow) target(destination M.Socksaddr) M.Socksaddr {
	if destination.IsDomain() || !ownNames(f.info.Exit) || !M.IsDomainName(f.domain) {
		return destination
	}
	return M.Socksaddr{Fqdn: f.domain, Port: destination.Port}
}

// answersFrom shows the app the address that it sent to.
type answersFrom struct {
	net.PacketConn
	address net.Addr
}

func (c *answersFrom) ReadFrom(p []byte) (int, net.Addr, error) {
	n, _, err := c.PacketConn.ReadFrom(p)
	return n, c.address, err
}

func (e *Engine) DialContext(ctx context.Context, network string, destination M.Socksaddr) (net.Conn, error) {
	exit, f, err := e.route(ctx, N.NetworkName(network) == N.NetworkUDP, destination)
	if err != nil {
		return nil, err
	}
	conn, err := exit.DialContext(ctx, network, f.target(destination))
	if err != nil {
		e.stats.close(f, err)
		return nil, err
	}
	return e.stats.wrapConn(conn, f), nil
}

func (e *Engine) ListenPacketWithDestination(ctx context.Context, destination M.Socksaddr) (net.PacketConn, netip.Addr, error) {
	exit, f, err := e.route(ctx, true, destination)
	if err != nil {
		return nil, netip.Addr{}, err
	}
	target := f.target(destination)
	conn, resolved, err := exit.ListenPacket(ctx, target)
	if err != nil {
		e.stats.close(f, err)
		return nil, netip.Addr{}, err
	}
	if target != destination && !resolved.IsValid() {
		conn = &answersFrom{conn, destination}
	}
	return e.stats.wrapPacketConn(conn, f), resolved, nil
}

func (e *Engine) ListenPacket(ctx context.Context, destination M.Socksaddr) (net.PacketConn, error) {
	conn, _, err := e.ListenPacketWithDestination(ctx, destination)
	return conn, err
}

// Status returns the state of one exit.
func (e *Engine) Status(id string) model.ExitLive {
	if running := e.running(id); running != nil {
		return running.Status()
	}
	return model.ExitLive{Status: model.StatusOff}
}

// Live returns what the interface shows.
func (e *Engine) Live(state model.State) model.Live {
	live := model.Live{Exits: map[string]model.ExitLive{}}
	e.mu.RLock()
	live.Running, live.Error = e.on, e.lastErr
	entries := make(map[string]*slot, len(e.exits))
	for id, entry := range e.exits {
		entries[id] = entry
	}
	e.mu.RUnlock()
	live.Exits[model.ExitBlock] = model.ExitLive{Status: model.StatusConnected}
	live.Exits[model.ExitDirect] = model.ExitLive{Status: model.StatusOff}
	for _, exit := range state.Exits {
		live.Exits[exit.ID] = model.ExitLive{Status: model.StatusOff}
	}
	for id, entry := range entries {
		if entry.running != nil {
			live.Exits[id] = entry.running.Status()
		} else if entry.err != nil {
			live.Exits[id] = model.ExitLive{Status: model.StatusError, Error: entry.err.Error()}
		}
	}
	e.stats.fill(&live)
	for id := range live.Exits { // usage of deleted exits stays in the history only
		if !state.HasExit(id) {
			delete(live.Exits, id)
		}
	}
	return live
}

func (e *Engine) Answer(id string, answer model.ChallengeAnswer) error {
	running := e.running(id)
	if running == nil {
		return model.Errorf("exit_off", "this exit is off")
	}
	return running.Answer(answer)
}

// Test measures an exit. A V2Ray server that is off runs only for the test;
// a VPN would sign the user in, so it must be on.
func (e *Engine) Test(ctx context.Context, exit model.Exit) (time.Duration, error) {
	running := e.running(exit.ID)
	if running == nil {
		if exit.Kind != model.KindV2Ray || e.running(model.ExitDirect) == nil {
			return 0, model.Errorf("exit_off", "this exit is off")
		}
		temporary, err := startExit(exit, e.options.Folder)
		if err != nil {
			return 0, err
		}
		defer temporary.Close()
		running = temporary
	}
	return ping(ctx, running)
}

// Clients returns a web client for each connected exit, without the plain
// internet: this service has that one itself.
func (e *Engine) Clients() []*http.Client {
	e.mu.RLock()
	defer e.mu.RUnlock()
	var clients []*http.Client
	for id, entry := range e.exits {
		if id != model.ExitDirect && entry.running != nil && entry.running.Status().Status == model.StatusConnected {
			clients = append(clients, clientOf(entry.running))
		}
	}
	return clients
}

// Certificate reads the certificate of a VPN server through the plain
// internet, also while everything is off.
func (e *Engine) Certificate(ctx context.Context, server string) (*Certificate, error) {
	direct := e.running(model.ExitDirect)
	if direct == nil {
		temporary, err := startSing(model.Exit{ID: model.ExitDirect, Kind: model.KindDirect}, "")
		if err != nil {
			return nil, err
		}
		defer temporary.Close()
		direct = temporary
	}
	return probeCertificate(ctx, direct, server)
}

func (e *Engine) Close() error {
	err := e.Apply(model.State{})
	e.stop()
	return errors.Join(err, e.stats.save())
}
