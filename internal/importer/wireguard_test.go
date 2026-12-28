package importer

import (
	"errors"
	"strings"
	"testing"

	"masir/internal/model"
)

const wireGuardFile = `[Interface]
# phone
PrivateKey = AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=
Address = 10.0.0.2/24, fd00::2
DNS = 10.0.0.1, 1.1.1.1, corp.example
MTU = 1380
PostUp = rm -rf /

[Peer]
PublicKey = AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=
AllowedIPs = 0.0.0.0/0
AllowedIPs = ::/0
Endpoint = [2001:db8::1]:51820
PersistentKeepalive = 15
`

func TestReadWireGuard(t *testing.T) {
	tunnel, err := ReadWireGuard(strings.ReplaceAll(wireGuardFile, "\n", "\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	peer := tunnel.Options["peers"].([]map[string]any)[0]
	if len(tunnel.Address) != 2 || tunnel.Address[1].Bits() != 128 || len(tunnel.Allowed) != 2 || tunnel.DNS.String() != "10.0.0.1" ||
		len(tunnel.Domains) != 1 || tunnel.Domains[0] != "corp.example" || peer["address"] != "2001:db8::1" ||
		peer["port"] != uint64(51820) || peer["persistent_keepalive_interval"] != uint64(15) {
		t.Errorf("%+v", tunnel)
	}
	if info, err := Inspect(wireGuardFile); err != nil || info.Kind != model.KindWireGuard {
		t.Errorf("%+v %v", info, err)
	}

	for name, test := range map[string]struct{ old, new, code string }{
		"short key":   {"PrivateKey = AAAA", "PrivateKey = ", "wg_invalid"},
		"no server":   {"Endpoint", "#", "wg_invalid"},
		"no networks": {"AllowedIPs", "#", "wg_invalid"},
		"bad address": {"10.0.0.2/24", "10.0.0/24", "wg_invalid"},
		"amnezia":     {"MTU = 1380", "Jc = 4", "wg_amnezia"},
		"no peer":     {"[Peer]", "[Other]", "wg_invalid"},
	} {
		_, err := ReadWireGuard(strings.ReplaceAll(wireGuardFile, test.old, test.new))
		var typed *model.Error
		if !errors.As(err, &typed) || typed.Code != test.code {
			t.Errorf("%s: %v", name, err)
		}
	}
}
