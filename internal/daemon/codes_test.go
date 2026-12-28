package daemon

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"masir/internal/engine"
	"masir/internal/model"
)

// A FortiGate that wants a code connects only when the user asks for it.
func TestCodeVPN(t *testing.T) {
	var signIns atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/remote/login", http.StatusFound) })
	mux.HandleFunc("GET /remote/login", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "<html></html>") })
	mux.HandleFunc("POST /remote/logincheck", func(w http.ResponseWriter, _ *http.Request) {
		signIns.Add(1) // here a real server sends a message to the phone
		fmt.Fprint(w, "ret=2,reqid=1,polid=1-1-1,grp=g,portal=p,magic=m,tokeninfo=,chal_msg=Enter code")
	})
	gate := httptest.NewTLSServer(mux)
	defer gate.Close()
	key := sha256.Sum256(gate.Certificate().RawSubjectPublicKeyInfo)

	folder := t.TempDir()
	if err := saveState(folder+"/state.json", model.State{On: true, DefaultExit: "direct", Exits: []model.Exit{{
		ID: "f", Name: "Office", Kind: model.KindFortinet, On: true, Server: gate.URL, Username: "me", Password: "secret",
		TrustedPin: "pin-sha256:" + base64.StdEncoding.EncodeToString(key[:]),
	}}}); err != nil {
		t.Fatal(err)
	}
	var s *Server
	call := func(method, path, body string) (answer struct {
		Exits json.RawMessage
	}) {
		t.Helper()
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != http.StatusOK {
			t.Fatalf("%s %s: %s", method, path, w.Body)
		}
		_ = json.Unmarshal(w.Body.Bytes(), &answer)
		return answer
	}
	asks := func() bool {
		var exits map[string]model.ExitLive
		_ = json.Unmarshal(call("GET", "/api/live", "").Exits, &exits)
		return exits["f"].Challenge != nil
	}
	exit := func() model.Exit { state, _ := s.snapshot(); return state.Exits[0] }
	wait := func(what string, done func() bool) {
		t.Helper()
		for end := time.Now().Add(10 * time.Second); !done(); time.Sleep(20 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("%s: %+v", what, s.engine.Status("f"))
			}
		}
	}
	start := func() {
		t.Helper()
		var err error
		if s, err = New(folder, engine.Options{ProxyPort: 29899}, []string{"http://127.0.0.1:1/"}); err != nil {
			t.Fatal(err)
		}
	}

	start()
	wait("a code after a start must turn the VPN off", func() bool {
		if asks() {
			t.Fatal("the interface shows a question that nobody asked for")
		}
		return exit().AsksCode && !exit().On
	})

	call("PATCH", "/api/exits/f", `{"on":true}`)
	wait("the user asked for the VPN", asks)
	time.Sleep(1200 * time.Millisecond) // the watcher looks too
	if !asks() || !exit().On {
		t.Error("the question must stay when the user asked for the VPN")
	}
	call("PUT", "/api/exits/f", fmt.Sprintf(`{"name":"New name","on":true,"server":%q,"username":"me","trustedPin":%q}`, gate.URL, exit().TrustedPin))
	if !asks() || !exit().AsksCode {
		t.Error("a new name must not change the sign-in")
	}
	call("POST", "/api/exits/f/answer", `{"id":"x","cancel":true}`)
	if exit().On || asks() {
		t.Error("cancel must turn the VPN off")
	}
	call("POST", "/api/rules", `{"on":true,"sites":["git.example.com"],"exit":"f"}`)
	if exit().On {
		t.Error("a rule must not start a sign-in with a code")
	}

	call("PATCH", "/api/exits/f", `{"on":true}`)
	wait("on again", asks)
	call("PATCH", "/api/state", `{"on":false}`)
	before := signIns.Load()
	call("PATCH", "/api/state", `{"on":true}`)
	s.Close()
	start()
	defer s.Close()
	time.Sleep(time.Second)
	if exit().On || signIns.Load() != before {
		t.Errorf("a new start must not sign in: %d, before %d", signIns.Load(), before)
	}
}
