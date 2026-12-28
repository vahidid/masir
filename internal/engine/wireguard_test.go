package engine

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/netip"
	"net/url"
	"strings"
	"testing"

	"masir/internal/model"
)

func wireGuardKeys(t *testing.T) (private, public string) {
	t.Helper()
	key, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(key.Bytes()), base64.StdEncoding.EncodeToString(key.PublicKey().Bytes())
}

// TestWireGuard connects a real .conf file to a real WireGuard server.
func TestWireGuard(t *testing.T) {
	web := hello(t)
	serverPrivate, serverPublic := wireGuardKeys(t)
	private, public := wireGuardKeys(t)
	port := freePort(t)
	server, err := newBox(engineContext(context.Background(), nil), map[string]any{
		"endpoints": []any{map[string]any{
			"type": "wireguard", "tag": "server", "listen_port": port, "private_key": serverPrivate, "address": []string{"10.88.0.1/24"},
			"peers": []any{map[string]any{"public_key": public, "allowed_ips": []string{"10.88.0.2/32"}}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	config := func(serverKey string) string {
		return fmt.Sprintf("[Interface]\nPrivateKey = %s\nAddress = 10.88.0.2/32\nDNS = corp.example\n\n[Peer]\nPublicKey = %s\nAllowedIPs = 10.88.0.0/24, 10.50.0.0/16\nEndpoint = localhost:%d\n", private, serverKey, port)
	}
	exit, err := startExit(model.Exit{ID: "wg", Kind: model.KindWireGuard, Config: config(serverPublic)}, "")
	if err != nil {
		t.Fatal(err)
	}
	defer exit.Close()
	status := waitStatus(t, exit, model.StatusConnected)
	if status.Address != "10.88.0.2" || status.Since == nil {
		t.Errorf("status %+v", status)
	}
	target, _ := url.Parse(web.URL)
	if got := fetch(t, exit, "http://10.88.0.1:"+target.Port()); got != "hello" {
		t.Errorf("got %q", got)
	}
	for address, want := range map[string]bool{"10.88.0.7": true, "10.50.3.4": true, "192.168.1.1": false, "1.1.1.1": false} {
		if exit.Internal("", netip.MustParseAddr(address)) != want {
			t.Errorf("%s: internal is not %v", address, want)
		}
	}
	if !exit.Internal("git.corp.example", noAddress) || exit.Internal("notcorp.example", noAddress) {
		t.Error("the search domain belongs to the tunnel")
	}

	// A wrong key gets no answer.
	_, other := wireGuardKeys(t)
	silent, err := startExit(model.Exit{ID: "wg2", Kind: model.KindWireGuard, Config: config(other)}, "")
	if err != nil {
		t.Fatal(err)
	}
	defer silent.Close()
	if status := silent.Status(); status.Status != model.StatusConnecting {
		t.Errorf("status %+v", status)
	}
	watched := silent.(*singExit).watched.(*wireGuard)
	if watched.device == nil {
		t.Fatal("sing-box moved its device field")
	}
	watched.start = watched.start.Add(-firstAnswer)
	if status := silent.Status(); status.Status != model.StatusError || !strings.Contains(status.Error, "timeout") {
		t.Errorf("status %+v", status)
	}
}
