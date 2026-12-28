package daemon

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"masir/internal/engine"
	"masir/internal/model"
)

const user = "11111111-1111-4111-8111-111111111111"

func server(host, name string) string {
	return "vless://" + user + "@" + host + ":443?security=tls&type=tcp&sni=" + host + "#" + name
}

func TestSubscriptions(t *testing.T) {
	body, status, full := "", http.StatusOK, false
	devices, seen := map[string]bool{}, ""
	web := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if seen = r.Header.Get("X-Hwid"); !regexp.MustCompile(`^[a-zA-Z0-9=-]{10,64}$`).MatchString(seen) {
			w.WriteHeader(http.StatusNotFound) // a panel that counts devices
			return
		}
		devices[seen] = true
		if full {
			w.Header().Set("X-Hwid-Max-Devices-Reached", "true")
		}
		w.Header().Set("Profile-Title", "base64:"+base64.StdEncoding.EncodeToString([]byte("My panel")))
		w.Header().Set("Subscription-Userinfo", "upload=10; download=90; total=1000; expire=1900000000")
		w.Header().Set("Profile-Update-Interval", "12")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	defer web.Close()
	old := http.DefaultClient.Transport
	http.DefaultClient.Transport = web.Client().Transport
	defer func() { http.DefaultClient.Transport = old }()

	folder := t.TempDir()
	// Two servers from the time before subscriptions. A rule uses the first.
	if err := saveState(folder+"/state.json", model.State{DefaultExit: "direct", Exits: []model.Exit{
		{ID: "a", Name: "A", Kind: model.KindV2Ray, Link: server("a.example", "A")},
		{ID: "mine", Name: "Mine", Kind: model.KindV2Ray, Link: server("mine.example", "Mine")},
	}, Rules: []model.Rule{{ID: "r", On: true, Sites: []string{"x.com"}, Exit: "a"}}}); err != nil {
		t.Fatal(err)
	}
	s, err := New(folder, engine.Options{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	do := func(method, path, send string) (state model.State, code string) {
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(send)))
		if strings.Contains(w.Body.String(), "SECRET") {
			t.Errorf("%s %s shows the key: %s", method, path, w.Body)
		}
		if w.Code != http.StatusOK {
			var failed model.Error
			_ = json.Unmarshal(w.Body.Bytes(), &failed)
			return state, failed.Code
		}
		if err := json.Unmarshal(w.Body.Bytes(), &state); err != nil {
			t.Fatal(err)
		}
		return state, ""
	}
	names := func(state model.State) string {
		var all []string
		for _, exit := range state.Exits {
			name := exit.ID[:1] + ":" + exit.Name
			if len(exit.ID) > 5 {
				name = exit.Name
			}
			if exit.Sub == "" {
				name += "(own)"
			}
			if exit.Gone {
				name += "(gone)"
			}
			all = append(all, name)
		}
		return strings.Join(all, " ")
	}
	expect := func(step string, state model.State, code, want string) {
		t.Helper()
		if got := names(state); code != "" || got != want {
			t.Errorf("%s: %q %s, want %s", step, code, got, want)
		}
	}

	body = base64.StdEncoding.EncodeToString([]byte(server("a.example", "A") + "\n" + server("b.example", "B") + "\n" + server("127.0.0.1", "3-days-left") + "\n"))
	address := `{"url":"` + web.URL + `/SECRET"}`
	state, code := do("POST", "/api/subs", address)
	expect("add", state, code, "a:A m:Mine(own) B")
	if len(state.Subs) != 1 {
		t.Fatalf("%+v", state)
	}
	sub := state.Subs[0]
	if sub.Name != "My panel" || sub.Used != 100 || sub.Total != 1000 || sub.Expires.Unix() != 1900000000 || sub.Hours != 12 || sub.Host != "127.0.0.1" {
		t.Errorf("%+v", sub)
	}
	if _, code = do("POST", "/api/subs", address); code != "sub_exists" {
		t.Error("the same address twice: ", code)
	}
	path := "/api/subs/" + sub.ID

	// The user gives B another name. Then the panel moves B, drops A and adds C.
	b := *s.state.Exit(state.Exits[2].ID)
	b.Name = "Fast"
	raw, _ := json.Marshal(b)
	if _, code = do("PUT", "/api/exits/"+b.ID, string(raw)); code != "" {
		t.Error(code)
	}
	body = server("b2.example", "B") + "\n" + server("c.example", "C")
	state, code = do("POST", path+"/update", "")
	expect("update", state, code, "a:A(gone) m:Mine(own) Fast C")
	if got := s.state.Exit(b.ID); got == nil || !strings.Contains(got.Link, "b2.example") {
		t.Error("the server must keep its exit and get the new address")
	}

	for want, answer := range map[string]func(){
		"sub_empty":   func() { body = "<html>blocked</html>" },
		"sub_refused": func() { status = http.StatusForbidden },
		"download":    func() { status = http.StatusBadGateway },
		"sub_devices": func() { full, body = true, server("limit.example", "Limit") },
	} {
		body, status, full = "", http.StatusOK, false
		answer()
		if _, code = do("POST", path+"/update", ""); code != want || len(s.state.Exits) != 4 || s.state.Subs[0].Error != want {
			t.Errorf("%s: %s %+v", want, code, s.state.Subs[0])
		}
	}
	if len(devices) != 1 || seen != deviceID(machine(), "127.0.0.1") || strings.Contains(seen, machine()) || seen == deviceID(machine(), "other.example") {
		t.Errorf("this Mac must be one device, with another id for each provider: %v", devices)
	}
	if _, code = do("PUT", path, `{"name":"X","url":"http://plain.example/SECRET"}`); code != "sub_url" {
		t.Error("plain http: ", code)
	}
	if state, code = do("PUT", path, `{"name":"Home"}`); code != "" || state.Subs[0].Name != "Home" {
		t.Error("rename: ", code)
	}
	if _, code = do("DELETE", path, ""); code != "sub_used" {
		t.Error("a rule uses a server: ", code)
	}
	do("DELETE", "/api/rules/r", "")
	state, code = do("DELETE", path, "")
	expect("delete", state, code, "m:Mine(own)")
	if saved, _ := os.ReadFile(folder + "/state.json"); strings.Contains(string(saved), "SECRET") {
		t.Error("the key must go with the subscription")
	}
}
