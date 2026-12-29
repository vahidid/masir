package engine

import (
	"context"
	"io"
	"net"
	"net/netip"
	"net/url"
	"strconv"
	"testing"
	"time"

	"masir/internal/model"

	mDNS "github.com/miekg/dns"
	"github.com/sagernet/sing-box/adapter"
	M "github.com/sagernet/sing/common/metadata"
	"golang.org/x/net/proxy"
)

// recorder is an exit that notes where it was asked to go.
type recorder struct {
	blockExit
	asked chan M.Socksaddr
}

func (r *recorder) DialContext(_ context.Context, _ string, destination M.Socksaddr) (net.Conn, error) {
	r.asked <- destination
	near, far := net.Pipe()
	go io.Copy(io.Discard, far)
	return near, nil
}

func (r *recorder) ListenPacket(_ context.Context, destination M.Socksaddr) (net.PacketConn, netip.Addr, error) {
	r.asked <- destination
	near, far := net.Pipe()
	go far.Write([]byte("answer"))
	return &singlePacketConn{Conn: near, target: destination}, netip.Addr{}, nil
}

func TestNames(t *testing.T) {
	port := freePort(t)
	e := New(Options{ProxyPort: uint16(port), UsageFile: t.TempDir() + "/usage.json"})
	e.self = "" // here the app that connects is this process too
	defer e.Close()
	state := model.State{On: true, DefaultExit: model.ExitDirect, Rules: []model.Rule{
		{ID: "r", On: true, Apps: []model.App{{Path: "/Applications/Video.app"}}, Sites: []string{"video.example", "172.31.250.1", "fd6d:6173:6972::1"}, Exit: "x"},
	}}
	if err := e.Apply(state); err != nil {
		t.Fatal(err)
	}
	exit := &recorder{asked: make(chan M.Socksaddr, 1)}
	e.mu.Lock()
	e.exits["x"] = &slot{config: model.Exit{ID: "x"}, running: exit}
	e.mu.Unlock()
	expect := func(want string) {
		t.Helper()
		select {
		case got := <-exit.asked:
			if got.String() != want {
				t.Errorf("the exit got %s, want %s", got, want)
			}
		case <-time.After(3 * time.Second):
			t.Error("the connection did not reach the exit of the rule")
		}
	}

	t.Run("a filtered address", func(t *testing.T) {
		socks, _ := proxy.FromURL(&url.URL{Scheme: "socks5", Host: "127.0.0.1:" + strconv.Itoa(port)}, proxy.Direct)
		conn, err := socks.Dial("tcp", "10.10.34.35:80")
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		io.WriteString(conn, "GET / HTTP/1.1\r\nHost: www.video.example\r\n\r\n")
		expect("www.video.example:80")
	})
	t.Run("a filtered address over UDP", func(t *testing.T) {
		address := M.ParseSocksaddr("10.10.34.35:443")
		conn, _, err := e.ListenPacketWithDestination(adapter.WithContext(context.Background(), &adapter.InboundContext{Domain: "www.video.example"}), address)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		expect("www.video.example:443")
		if _, from, err := conn.ReadFrom(make([]byte, 20)); err != nil || from.String() != address.String() {
			t.Errorf("the answer came from %v (%v), want %s", from, err, address)
		}
	})
	t.Run("the address of the tunnel", func(t *testing.T) {
		socks, _ := proxy.FromURL(&url.URL{Scheme: "socks5", Host: "127.0.0.1:" + strconv.Itoa(port)}, proxy.Direct)
		for _, address := range []string{"172.31.250.1:5000", "[fd6d:6173:6972::1]:5000"} {
			if conn, err := socks.Dial("tcp", address); err == nil {
				conn.Close()
			}
			select {
			case got := <-exit.asked:
				t.Errorf("%s went to an exit: it comes back and goes around for ever", got)
			case <-time.After(500 * time.Millisecond):
			}
		}
	})
	t.Run("lookups", func(t *testing.T) {
		temporary := netip.MustParsePrefix("198.18.0.0/15")
		lookup := func(name string) (found netip.Addr) {
			t.Helper()
			response, err := e.names.Exchange(context.Background(), new(mDNS.Msg).SetQuestion(name+".", mDNS.TypeA), adapter.DNSQueryOptions{})
			if err != nil {
				t.Logf("%s: %v", name, err)
				return
			}
			for _, record := range response.Answer {
				if a, ok := record.(*mDNS.A); ok {
					found, _ = netip.AddrFromSlice(a.A.To4())
				}
			}
			return
		}
		if got := lookup("www.video.example"); !temporary.Contains(got) {
			t.Errorf("a site of a rule must get a temporary address, got %v", got)
		}
		if got := lookup("example.com"); temporary.Contains(got) {
			t.Errorf("another site must keep its address, got %v", got)
		}
		state.Rules = append(state.Rules, model.Rule{ID: "new", On: true, Sites: []string{"example.com"}, Exit: model.ExitBlock})
		if err := e.Apply(state); err != nil {
			t.Fatal(err)
		}
		if got := lookup("example.com"); !temporary.Contains(got) {
			t.Errorf("a new rule must work at once, got %v", got)
		}
	})
}

// An app that kept a temporary address over a restart must still reach the same name.
func TestTemporaryAddressAfterRestart(t *testing.T) {
	folder := t.TempDir()
	state := model.State{On: true, DefaultExit: model.ExitDirect, Rules: []model.Rule{
		{ID: "r", On: true, Sites: []string{"first.example", "second.example"}, Exit: "x"},
	}}
	run := func(use func(e *Engine, port int)) {
		port := freePort(t)
		e := New(Options{ProxyPort: uint16(port), Folder: folder, UsageFile: folder + "/usage.json"})
		e.self = ""
		defer e.Close()
		if err := e.Apply(state); err != nil {
			t.Fatal(err)
		}
		use(e, port)
	}
	lookup := func(e *Engine, name string) string {
		response, err := e.names.Exchange(context.Background(), new(mDNS.Msg).SetQuestion(name+".", mDNS.TypeA), adapter.DNSQueryOptions{})
		if err != nil || len(response.Answer) == 0 {
			t.Fatalf("%s: %v %v", name, response, err)
		}
		return response.Answer[0].(*mDNS.A).A.String()
	}
	var before string
	run(func(e *Engine, _ int) { before = lookup(e, "first.example") })
	run(func(e *Engine, port int) {
		if other := lookup(e, "second.example"); other == before {
			t.Errorf("%s now belongs to another site", before)
		}
		exit := &recorder{asked: make(chan M.Socksaddr, 1)}
		e.mu.Lock()
		e.exits["x"] = &slot{config: model.Exit{ID: "x"}, running: exit}
		e.mu.Unlock()
		socks, _ := proxy.FromURL(&url.URL{Scheme: "socks5", Host: "127.0.0.1:" + strconv.Itoa(port)}, proxy.Direct)
		conn, err := socks.Dial("tcp", before+":22")
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		select {
		case got := <-exit.asked:
			if got.String() != "first.example:22" {
				t.Errorf("the exit got %s", got)
			}
		case <-time.After(3 * time.Second):
			t.Error("the old address does not work")
		}
	})
}
