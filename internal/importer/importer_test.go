package importer

import (
	"encoding/base64"
	"errors"
	"reflect"
	"strings"
	"testing"
)

const sample = `client
dev tun
proto tcp-client
remote vpn.example.com 1194
remote 192.0.2.7 443 udp # second
auth-user-pass
static-challenge "Enter code" 1
cipher AES-256-CBC
data-ciphers AES-256-GCM:AES-128-GCM
verify-x509-name "my server" name
remote-cert-tls server
keepalive 10 120
route 10.8.0.0 255.255.0.0
tls-auth ta.key 1
<ca>
-----BEGIN CERTIFICATE-----
AAAA
-----END CERTIFICATE-----
</ca>
`

func TestOVPN(t *testing.T) {
	inlined, err := InlineOVPN(sample, func(path string) ([]byte, error) {
		if path != "ta.key" {
			t.Fatalf("read %q", path)
		}
		return []byte("STATIC"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	options, err := OVPNOptions(inlined, "me", "secret")
	if err != nil {
		t.Fatal(err)
	}
	servers := options["servers"].([]any)
	if len(servers) != 2 || servers[0].(map[string]any)["network"] != "tcp" || servers[1].(map[string]any)["network"] != "udp" {
		t.Fatalf("servers: %v", servers)
	}
	tls := options["tls"].(map[string]any)
	if tls["server_name"] != "my server" || tls["server_name_type"] != "name" {
		t.Fatalf("tls: %v", tls)
	}
	want := map[string]any{"type": "tls_auth", "key": []string{"STATIC"}, "direction": "client"}
	if !reflect.DeepEqual(tls["control_wrap"], want) {
		t.Fatalf("wrap: %v", tls["control_wrap"])
	}
	if options["static_challenge"] != "Enter code" || options["ping_restart"] != "120s" || options["routes"].([]any)[0] != "10.8.0.0/16" {
		t.Fatalf("options: %v", options)
	}
	info, err := InspectOVPN(inlined)
	if err != nil || !info.NeedPassword || info.Server != "vpn.example.com" {
		t.Fatalf("info: %+v %v", info, err)
	}
}

func TestOVPNRejects(t *testing.T) {
	for name, text := range map[string]string{
		"file reference": "remote a 1\nca /etc/passwd\n",
		"tap":            "remote a 1\ndev tap0\n",
		"no server":      "client\n",
		"open block":     "remote a 1\n<ca>\nAAAA\n",
		"bad port":       "remote a 99999\n",
	} {
		if _, err := OVPNOptions(text, "", ""); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, err := InlineOVPN("remote a 1\nca missing.crt\n", func(string) ([]byte, error) { return nil, errors.New("x") }); err == nil {
		t.Error("missing file: no error")
	}
}

func get(t *testing.T, value any, path string) any {
	t.Helper()
	for _, key := range strings.Split(path, ".") {
		m, ok := value.(map[string]any)
		if !ok {
			t.Fatalf("%s: not an object at %s", path, key)
		}
		value = m[key]
	}
	return value
}

func TestLinks(t *testing.T) {
	vm := "vmess://" + base64.StdEncoding.EncodeToString([]byte(`{"v":"2","ps":"خانه","add":"v.example.com","port":"443","id":"u","net":"ws","host":"h.example.com","path":"/x","tls":"tls"}`))
	cases := []struct {
		link string
		want map[string]any
	}{
		{"vless://id@s.example.com:443?type=xhttp&security=reality&pbk=KEY&sid=ab&sni=a.example.com&path=%2Fp&mode=stream-one&extra=%7B%22xmux%22%3A%7B%7D%7D#My%20VPN",
			map[string]any{"streamSettings.network": "xhttp", "streamSettings.realitySettings.publicKey": "KEY", "streamSettings.xhttpSettings.mode": "stream-one", "settings.id": "id"}},
		{"trojan://p%40ss@[2001:db8::1]:8443?type=grpc&serviceName=g", map[string]any{"settings.password": "p@ss", "settings.address": "2001:db8::1", "streamSettings.security": "tls", "streamSettings.grpcSettings.serviceName": "g"}},
		{vm, map[string]any{"streamSettings.wsSettings.host": "h.example.com", "settings.port": 443}},
		{"ss://" + base64.RawURLEncoding.EncodeToString([]byte("aes-256-gcm:pw")) + "@s.example.com:8388#n", map[string]any{"settings.method": "aes-256-gcm", "settings.password": "pw"}},
		{"ss://" + base64.StdEncoding.EncodeToString([]byte("aes-128-gcm:p@w@s.example.com:1")), map[string]any{"settings.password": "p@w", "settings.port": 1}},
	}
	for _, c := range cases {
		out, err := XrayOutbound(c.link)
		if err != nil {
			t.Fatalf("%s: %v", c.link, err)
		}
		for path, want := range c.want {
			if got := get(t, out, path); got != want {
				t.Errorf("%s: %s = %v, want %v", c.link, path, got, want)
			}
		}
	}
	list, err := Links(base64.StdEncoding.EncodeToString([]byte(cases[0].link + "\nhysteria9://x\n" + vm)))
	if err != nil || len(list) != 2 || list[0].Name != "My VPN" || list[1].Name != "خانه" {
		t.Fatalf("subscription: %+v %v", list, err)
	}
	for _, bad := range []string{"", "hello", "vless://x@host", "vless://id@h:1?security=reality",
		`{"protocol":"vless","settings":{},"streamSettings":{"tlsSettings":{"masterKeyLog":"/etc/x"}}}`} {
		if _, err := Links(bad); err == nil {
			t.Errorf("%q: no error", bad)
		}
	}
}
