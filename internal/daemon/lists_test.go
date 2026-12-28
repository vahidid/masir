package daemon

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"masir/internal/engine"
	"masir/internal/model"
	"masir/lists"
)

func TestLists(t *testing.T) {
	folder := t.TempDir()
	builtIn := lists.BuiltIn()
	ai := builtIn.Find("ai")
	// The state of version 0.1.2: one rule with the sites of a list, one that the user changed.
	old := model.State{DefaultExit: "direct", Exits: []model.Exit{}, Rules: []model.Rule{
		{ID: "1", On: true, Apps: []model.App{}, Sites: ai.Sites, Exit: "block"},
		{ID: "2", On: true, Apps: []model.App{}, Sites: append(slices.Clone(builtIn.Find("news").Sites), "extra.com"), Exit: "block"},
	}}
	if err := saveState(folder+"/state.json", old); err != nil {
		t.Fatal(err)
	}
	answer := "<html>blocked</html>"
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(answer)) }))
	defer web.Close()
	start := func() *Server {
		s, err := New(folder, engine.Options{}, []string{web.URL})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := start()
	if rule := s.state.Rules[0]; !slices.Equal(rule.Lists, []string{"ai"}) || len(rule.Sites) != 0 {
		t.Errorf("not connected to its list: %+v", rule)
	}
	if rule := s.state.Rules[1]; len(rule.Lists) != 0 || !slices.Contains(rule.Sites, "extra.com") {
		t.Errorf("a changed rule must stay: %+v", rule)
	}
	if got := expand(s.state, s.lists).Rules[0].Sites; !slices.Equal(got, ai.Sites) || len(s.state.Rules[0].Sites) != 0 {
		t.Error("the engine needs the sites, the stored rule does not")
	}

	if err := s.updateLists(context.Background()); model.AsError(err).Code != "lists_download" || s.lists.Version != builtIn.Version {
		t.Errorf("a web page is not a list: %v", err)
	}
	file := lists.File{Format: 1, Version: "2000-01-01", Lists: []lists.List{{ID: "new", Name: map[string]string{"fa": "x", "en": "x"}, Sites: []string{"new.com"}}}}
	send := func() {
		raw, _ := json.Marshal(file)
		answer = string(raw)
		if err := s.updateLists(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if send(); s.lists.Version != builtIn.Version {
		t.Error("an old file must not replace a newer one")
	}
	file.Version = "2999-01-01"
	before := s.revision
	if send(); s.lists.Find("new") == nil || s.lists.Find("ai") == nil || s.lists.Find("games") != nil || s.revision == before {
		t.Error("the new file must be in use, with the old lists that a rule needs")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = start()
	defer s.Close()
	if s.lists.Version != "2999-01-01" {
		t.Error("the download must survive a restart")
	}

	post := func(body string) int {
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/rules", strings.NewReader(body)))
		return w.Code
	}
	if post(`{"on":true,"lists":["new"],"exit":"block"}`) != 200 || post(`{"on":true,"lists":["nothing"],"exit":"block"}`) == 200 || post(`{"on":true,"exit":"block"}`) == 200 {
		t.Error("a rule needs a list that exists")
	}
}
