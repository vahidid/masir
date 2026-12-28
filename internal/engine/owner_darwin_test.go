package engine

import (
	"net"
	"net/netip"
	"os"
	"testing"
	"time"
)

func TestOwner(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	conn, err := net.Dial("tcp4", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	packet, err := net.ListenPacket("udp4", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	defer packet.Close()

	self, _ := os.Executable()
	finder := newOwnerFinder()
	udp := netip.AddrPortFrom(netip.MustParseAddr("172.31.250.1"), packet.LocalAddr().(*net.UDPAddr).AddrPort().Port())
	for _, c := range []struct {
		udp    bool
		source netip.AddrPort
	}{{false, conn.LocalAddr().(*net.TCPAddr).AddrPort()}, {true, udp}} {
		found, ok := finder.find(c.udp, c.source)
		if !ok || found.path != rulePath(self) {
			t.Errorf("udp=%v: owner %+v %v, want %s (sockets: %d)", c.udp, found, ok, rulePath(self), len(finder.pids))
		}
	}
}

func TestSocketOwnerScan(t *testing.T) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	start := time.Now()
	pid := scanOwner(false, listener.Addr().(*net.TCPAddr).AddrPort().Port())
	t.Logf("scan took %v", time.Since(start))
	if pid != uint32(os.Getpid()) {
		t.Errorf("pid %d, want %d", pid, os.Getpid())
	}
}

func TestDisplay(t *testing.T) {
	for _, c := range []struct {
		who        owner
		name, path string
	}{
		{owner{path: "/usr/bin/curl", responsible: "/System/Applications/Utilities/Terminal.app/Contents/MacOS/Terminal"}, "Terminal", "/System/Applications/Utilities/Terminal.app"},
		{owner{path: "/Applications/A B.app/Contents/Frameworks/H.app/Contents/MacOS/H"}, "A B", "/Applications/A B.app"},
		{owner{path: "/usr/bin/curl"}, "curl", "/usr/bin/curl"},
		{owner{}, "", ""},
	} {
		if name, path := c.who.display(); name != c.name || path != c.path {
			t.Errorf("%+v: %q %q", c.who, name, path)
		}
	}
	if got := cleanAppPath("/System/Volumes/Preboot/Cryptexes/App/System/Applications/Safari.app/Contents/MacOS/Safari"); got != "/System/Applications/Safari.app/Contents/MacOS/Safari" {
		t.Error(got)
	}
}
