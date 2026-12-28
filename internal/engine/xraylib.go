package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"masir/internal/importer"
	"masir/internal/model"

	M "github.com/sagernet/sing/common/metadata"
	N "github.com/sagernet/sing/common/network"
	xnet "github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/infra/conf/serial"
	_ "github.com/xtls/xray-core/main/distro/all"
	"github.com/xtls/xray-core/transport/internet"

	"bytes"
)

// xrayExit runs V2Ray and Xray links on the original Xray engine, because it
// supports every transport that such links use.
type xrayExit struct {
	instance *core.Instance
	cancel   context.CancelFunc
	mu       sync.Mutex
	status   model.ExitLive
}

// xrayDialer opens Xray's own connections through the plain internet exit.
// Without it they would enter the tunnel that they carry.
type xrayDialer struct{}

var (
	xrayBase     atomic.Pointer[singExit]
	xrayBaseOnce sync.Once
)

func setXrayBase(base *singExit) {
	xrayBase.Store(base)
	xrayBaseOnce.Do(func() { internet.UseAlternativeSystemDialer(xrayDialer{}) })
}

func (xrayDialer) Dial(ctx context.Context, _ xnet.Address, destination xnet.Destination, _ *internet.SocketConfig) (net.Conn, error) {
	base := xrayBase.Load()
	if base == nil {
		return nil, errors.New("the internet exit is not running")
	}
	target := M.ParseSocksaddrHostPort(destination.Address.String(), uint16(destination.Port))
	if destination.Address.Family().IsIP() {
		target = M.SocksaddrFrom(M.AddrFromIP(destination.Address.IP()), uint16(destination.Port))
	}
	if destination.Network != xnet.Network_UDP {
		return base.DialContext(ctx, N.NetworkTCP, target)
	}
	conn, resolved, err := base.ListenPacket(ctx, target)
	if err != nil {
		return nil, err
	}
	if !resolved.IsValid() {
		resolved = target.Addr
	}
	return &xnet.PacketConnWrapper{PacketConn: conn, Dest: net.UDPAddrFromAddrPort(netip.AddrPortFrom(resolved, target.Port))}, nil
}

func (xrayDialer) DestIpAddress() net.IP { return nil }

func startXray(exit model.Exit) (*xrayExit, error) {
	outbound, err := importer.XrayOutbound(exit.Link)
	if err != nil {
		return nil, err
	}
	outbound["tag"] = exitTag
	raw, err := json.Marshal(map[string]any{
		"log":       map[string]any{"loglevel": "error", "access": "none"},
		"outbounds": []any{outbound},
	})
	if err != nil {
		return nil, err
	}
	parsed, err := serial.DecodeJSONConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	config, err := parsed.Build()
	if err != nil {
		return nil, err
	}
	instance, err := core.New(config)
	if err != nil {
		return nil, err
	}
	if err := instance.Start(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	e := &xrayExit{instance: instance, cancel: cancel, status: model.ExitLive{Status: model.StatusConnecting}}
	go e.watch(ctx)
	return e, nil
}

// watch checks the server, because these protocols have no connected state.
func (e *xrayExit) watch(ctx context.Context) {
	wait := time.Duration(0)
	for failures := 0; ; {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		attempt, cancel := context.WithTimeout(ctx, 10*time.Second)
		latency, err := ping(attempt, e)
		cancel()
		if ctx.Err() != nil {
			return
		}
		e.mu.Lock()
		if err == nil {
			failures, wait = 0, time.Minute
			if e.status.Status != model.StatusConnected {
				now := time.Now()
				e.status.Since = &now
			}
			e.status.Status, e.status.Error, e.status.Latency = model.StatusConnected, "", latency.Milliseconds()
		} else {
			failures++
			wait = min(time.Duration(failures)*3*time.Second, 30*time.Second)
			if failures >= 2 {
				e.status = model.ExitLive{Status: model.StatusError, Error: err.Error()}
			}
		}
		e.mu.Unlock()
	}
}

func (e *xrayExit) destination(network xnet.Network, target M.Socksaddr) xnet.Destination {
	address := xnet.DomainAddress(target.Fqdn)
	if !target.IsDomain() {
		address = xnet.IPAddress(target.Addr.AsSlice())
	}
	return xnet.Destination{Network: network, Address: address, Port: xnet.Port(target.Port)}
}

// errHTTP3 makes a browser use HTTP/2 at once. Many of these servers drop
// HTTP/3 (XTLS Vision does) without an answer, and the browser waits for it.
var errHTTP3 = fmt.Errorf("HTTP/3 does not pass a V2Ray server: %w", syscall.ECONNREFUSED)

func (e *xrayExit) DialContext(ctx context.Context, network string, target M.Socksaddr) (net.Conn, error) {
	kind := xnet.Network_TCP
	if N.NetworkName(network) == N.NetworkUDP {
		if target.Port == 443 {
			return nil, errHTTP3
		}
		kind = xnet.Network_UDP
	}
	// Xray ties the connection to this context, so it must outlive the dial.
	return core.Dial(context.WithoutCancel(ctx), e.instance, e.destination(kind, target))
}

func (e *xrayExit) ListenPacket(ctx context.Context, target M.Socksaddr) (net.PacketConn, netip.Addr, error) {
	if target.Port == 443 {
		return nil, netip.Addr{}, errHTTP3
	}
	if !target.IsDomain() {
		conn, err := core.DialUDP(context.WithoutCancel(ctx), e.instance)
		return conn, netip.Addr{}, err
	}
	conn, err := e.DialContext(ctx, N.NetworkUDP, target)
	if err != nil {
		return nil, netip.Addr{}, err
	}
	return &singlePacketConn{Conn: conn, target: target}, netip.Addr{}, nil
}

// singlePacketConn talks to one named server. The server resolves the name.
type singlePacketConn struct {
	net.Conn
	target M.Socksaddr
}

func (c *singlePacketConn) ReadFrom(p []byte) (int, net.Addr, error) {
	n, err := c.Read(p)
	return n, c.target, err
}

func (c *singlePacketConn) WriteTo(p []byte, _ net.Addr) (int, error) { return c.Write(p) }

func (e *xrayExit) Status() model.ExitLive {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.status
}

func (e *xrayExit) Answer(model.ChallengeAnswer) error { return nil }
func (e *xrayExit) Internal(string, netip.Addr) bool   { return false }

func (e *xrayExit) Close() error {
	e.cancel()
	return e.instance.Close()
}
