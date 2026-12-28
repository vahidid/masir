package engine

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"strings"
	"syscall"
	"testing"
	"time"

	"masir/internal/model"

	M "github.com/sagernet/sing/common/metadata"
	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/infra/conf/serial"
)

func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port
}

func waitStatus(t *testing.T, exit runningExit, want string) model.ExitLive {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		status := exit.Status()
		if status.Status == want {
			return status
		}
		if time.Now().After(deadline) || status.Status == model.StatusError {
			t.Fatalf("status is %+v, want %s", status, want)
		}
		time.Sleep(30 * time.Millisecond)
	}
}

func fetch(t *testing.T, exit runningExit, address string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
		return exit.DialContext(ctx, network, M.ParseSocksaddr(address))
	}}}
	request, _ := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, _ := io.ReadAll(response.Body)
	return string(body)
}

func hello(t *testing.T) *httptest.Server {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "hello") }))
	t.Cleanup(server.Close)
	return server
}

type authority struct {
	certificate *x509.Certificate
	key         *ecdsa.PrivateKey
	pem         string
}

func (a *authority) issue(t *testing.T, name string, usage x509.ExtKeyUsage) (certificate, key string) {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()), Subject: pkix.Name{CommonName: name},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{usage}, DNSNames: []string{name},
	}
	parent, signer := a.certificate, a.key
	if parent == nil {
		template.IsCA, template.BasicConstraintsValid, template.KeyUsage, template.ExtKeyUsage = true, true, x509.KeyUsageCertSign, nil
		parent, signer = template, private
	}
	raw, err := x509.CreateCertificate(rand.Reader, template, parent, &private.PublicKey, signer)
	if err != nil {
		t.Fatal(err)
	}
	if a.certificate == nil {
		a.certificate, _ = x509.ParseCertificate(raw)
		a.key = private
	}
	rawKey, _ := x509.MarshalPKCS8PrivateKey(private)
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: raw})), string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: rawKey}))
}

// TestOpenVPN connects a real .ovpn file to a real OpenVPN server.
func TestOpenVPN(t *testing.T) {
	web := hello(t)
	ca := &authority{}
	ca.pem, _ = ca.issue(t, "Test CA", x509.ExtKeyUsageAny)
	serverCert, serverKey := ca.issue(t, "server", x509.ExtKeyUsageServerAuth)
	clientCert, clientKey := ca.issue(t, "client", x509.ExtKeyUsageClientAuth)
	port := freePort(t)
	server, err := newBox(engineContext(context.Background(), nil), map[string]any{
		"endpoints": []any{map[string]any{
			"type": "openvpn-server", "tag": "server", "listen": "127.0.0.1", "listen_port": port, "network": "tcp",
			"address": []string{"10.99.0.1/24"},
			"users":   []any{map[string]any{"username": "me", "password": "secret"}},
			"tls":     map[string]any{"certificate": strings.Split(serverCert, "\n"), "key": strings.Split(serverKey, "\n"), "client_certificate": strings.Split(ca.pem, "\n")},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	config := fmt.Sprintf("client\ndev tun\nproto tcp\nremote 127.0.0.1 %d\nauth-user-pass\nremote-cert-tls server\n<ca>\n%s</ca>\n<cert>\n%s</cert>\n<key>\n%s</key>\n", port, ca.pem, clientCert, clientKey)
	exit, err := startExit(model.Exit{ID: "vpn", Kind: model.KindOpenVPN, Config: config, Username: "me", Password: "secret"}, "")
	if err != nil {
		t.Fatal(err)
	}
	defer exit.Close()
	status := waitStatus(t, exit, model.StatusConnected)
	if !strings.HasPrefix(status.Address, "10.99.0.") {
		t.Errorf("address %q", status.Address)
	}
	target, _ := url.Parse(web.URL)
	if got := fetch(t, exit, "http://10.99.0.1:"+target.Port()); got != "hello" {
		t.Errorf("got %q", got)
	}
	if !exit.Internal("", netip.MustParseAddr("10.99.0.7")) || exit.Internal("", netip.MustParseAddr("192.168.1.1")) {
		t.Error("the internal network of the VPN is not detected")
	}

	wrong, err := startExit(model.Exit{ID: "vpn", Kind: model.KindOpenVPN, Config: config, Username: "me", Password: "wrong"}, "")
	if err != nil {
		t.Fatal(err)
	}
	defer wrong.Close()
	if challenge := waitStatus(t, wrong, model.StatusAuth).Challenge; challenge == nil || len(challenge.Fields) < 2 {
		t.Fatalf("challenge %+v", challenge)
	} else if err := wrong.Answer(model.ChallengeAnswer{ID: challenge.ID, Values: map[string]string{"username": "me", "password": "secret"}}); err != nil {
		t.Fatal(err)
	}
	waitStatus(t, wrong, model.StatusConnected)
}

// TestXray sends traffic through a real Xray server, also over XHTTP.
func TestXray(t *testing.T) {
	web := hello(t)
	base, err := startSing(model.Exit{ID: model.ExitDirect, Kind: model.KindDirect}, "")
	if err != nil {
		t.Fatal(err)
	}
	defer base.Close()
	setXrayBase(base)
	const id = "bf000d23-0752-40b4-affe-68f7707a9661"
	for network, query := range map[string]string{"xhttp": "type=xhttp&path=%2Fx", "ws": "type=ws&path=%2Fx", "raw": "type=tcp"} {
		t.Run(network, func(t *testing.T) {
			port := freePort(t)
			raw, _ := json.Marshal(map[string]any{
				"log": map[string]any{"loglevel": "error"},
				"inbounds": []any{map[string]any{
					"listen": "127.0.0.1", "port": port, "protocol": "vless",
					"settings":       map[string]any{"clients": []any{map[string]any{"id": id}}, "decryption": "none"},
					"streamSettings": map[string]any{"network": network, network + "Settings": map[string]any{"path": "/x"}},
				}},
				"outbounds": []any{map[string]any{"protocol": "freedom", "settings": map[string]any{"finalRules": []any{map[string]any{"action": "allow"}}}}},
			})
			config, err := serial.LoadJSONConfig(strings.NewReader(string(raw)))
			if err != nil {
				t.Fatal(err)
			}
			server, err := core.New(config)
			if err != nil {
				t.Fatal(err)
			}
			if err := server.Start(); err != nil {
				t.Fatal(err)
			}
			defer server.Close()
			exit, err := startXray(model.Exit{Link: fmt.Sprintf("vless://%s@127.0.0.1:%d?%s", id, port, query)})
			if err != nil {
				t.Fatal(err)
			}
			defer exit.Close()
			if got := fetch(t, exit, web.URL); got != "hello" {
				t.Errorf("got %q", got)
			}
			// The browser must hear at once that HTTP/3 does not work here.
			if _, _, err := exit.ListenPacket(t.Context(), M.ParseSocksaddr("video.example:443")); !errors.Is(err, syscall.ECONNREFUSED) {
				t.Errorf("HTTP/3: %v", err)
			}
			if conn, _, err := exit.ListenPacket(t.Context(), M.ParseSocksaddr("127.0.0.1:53")); err != nil {
				t.Errorf("other UDP: %v", err)
			} else {
				conn.Close()
			}
		})
	}
}

// TestFortinetCode plays the FortiGate side of a sign-in with a one-time code.
func TestFortinetCode(t *testing.T) {
	signedIn := make(chan string, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/remote/login", http.StatusFound) })
	mux.HandleFunc("GET /remote/login", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "<html></html>") })
	mux.HandleFunc("POST /remote/logincheck", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		switch {
		case r.Form.Get("code") == "123456":
			http.SetCookie(w, &http.Cookie{Name: "SVPNCOOKIE", Value: "ok", Path: "/", Secure: true})
			fmt.Fprint(w, "ret=1,redir=/remote/hostcheck_install")
			signedIn <- r.Form.Get("username")
		case r.Form.Get("credential") == "secret":
			fmt.Fprint(w, "ret=2,reqid=1,polid=1-1-1,grp=g,portal=p,magic=m,tokeninfo=ftm_push,chal_msg=Enter code")
		default:
			fmt.Fprint(w, "ret=0")
		}
	})
	server := httptest.NewTLSServer(mux)
	defer server.Close()

	config := model.Exit{ID: "f", Kind: model.KindFortinet, Server: server.URL, Username: "me", Password: "secret"}
	untrusted, err := startExit(config, "")
	if err != nil {
		t.Fatal(err)
	}
	if status := waitStatus(t, untrusted, model.StatusError); !status.CertError {
		t.Errorf("a self-signed certificate must be reported: %+v", status)
	}
	certificate, err := probeCertificate(t.Context(), untrusted.(*singExit).direct(t), server.URL)
	untrusted.Close()
	if err != nil || certificate.Valid {
		t.Fatalf("%+v %v", certificate, err)
	}

	config.TrustedPin = certificate.Pin
	exit, err := startExit(config, "")
	if err != nil {
		t.Fatal(err)
	}
	defer exit.Close()
	challenge := waitStatus(t, exit, model.StatusAuth).Challenge
	if challenge == nil || len(challenge.Fields) != 1 || challenge.Fields[0].Kind != "code" {
		t.Fatalf("challenge %+v", challenge)
	}
	if err := exit.Answer(model.ChallengeAnswer{ID: challenge.ID, Values: map[string]string{challenge.Fields[0].Key: "123456"}}); err != nil {
		t.Fatal(err)
	}
	select {
	case name := <-signedIn:
		if name != "me" {
			t.Errorf("signed in as %q", name)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the code did not reach the server")
	}
}

func (e *singExit) direct(t *testing.T) runningExit {
	exit, err := startSing(model.Exit{ID: model.ExitDirect, Kind: model.KindDirect}, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { exit.Close() })
	return exit
}
