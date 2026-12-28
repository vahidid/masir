package engine

import (
	"net/netip"
	"testing"

	"masir/internal/model"
)

func TestRules(t *testing.T) {
	chrome := model.App{Path: "/Applications/Test Browser.app"}
	m := compileRules(model.State{DefaultExit: "direct", Rules: []model.Rule{
		{ID: "off", On: false, Sites: []string{"example.com"}, Exit: "a"},
		{ID: "both", On: true, Apps: []model.App{chrome}, Sites: []string{"example.com"}, Both: true, Exit: "b"},
		{ID: "site", On: true, Sites: []string{"example.com", "10.1.0.0/16"}, Exit: "c"},
		{ID: "either", On: true, Apps: []model.App{{Path: "/Applications/Video.app"}}, Sites: []string{"video.example"}, Exit: "e"},
		{ID: "ending", On: true, Sites: []string{"ir"}, Exit: "direct"},
		{ID: "app", On: true, Apps: []model.App{chrome}, Exit: "d"},
		{ID: "named", On: true, Sites: []string{"git.work.ir"}, Exit: "work"},
	}})
	internal := func(domain string, addr netip.Addr) string {
		if domain == "git.corp.local" || domain == "git.corp.ir" || addr.IsValid() && netip.MustParsePrefix("10.0.0.0/8").Contains(addr) {
			return "vpn"
		}
		return ""
	}
	browser := owner{path: "/Applications/Test Browser.app/Contents/Frameworks/Helper.app/Contents/MacOS/Helper"}
	child := owner{path: "/usr/bin/curl", responsible: "/Applications/Test Browser.app/Contents/MacOS/Test"}
	lookalike := owner{path: "/Applications/Test Browser.app.evil/x"}
	for _, c := range []struct {
		name, domain, addr string
		who                owner
		rule, exit         string
	}{
		{"app and site", "www.example.com", "", browser, "both", "b"},
		{"site only", "Example.com.", "", owner{}, "site", "c"},
		{"app or site: the site in another app", "www.video.example", "", browser, "either", "e"},
		{"app or site: the app on another site", "other.com", "", owner{path: "/Applications/Video.app/Contents/MacOS/Video"}, "either", "e"},
		{"not a subdomain", "badexample.com", "", owner{}, "", "direct"},
		{"app only", "other.com", "", browser, "app", "d"},
		{"helper of the app", "other.com", "", child, "app", "d"},
		{"similar path", "other.com", "", lookalike, "", "direct"},
		{"VPN network wins over an app rule", "", "10.2.0.1", browser, ruleInternal, "vpn"},
		{"VPN name wins over the default", "git.corp.local", "", owner{}, ruleInternal, "vpn"},
		{"a complete ending", "shop.ir", "", browser, "ending", "direct"},
		{"a later rule that names the site wins over a complete ending", "git.work.ir", "", owner{}, "named", "work"},
		{"also in an app with its own rule below the ending", "git.work.ir", "", browser, "named", "work"},
		{"VPN name wins over a complete ending", "git.corp.ir", "", browser, ruleInternal, "vpn"},
		{"a rule that names the network wins", "", "10.1.0.1", browser, "site", "c"},
	} {
		var addr netip.Addr
		if c.addr != "" {
			addr = netip.MustParseAddr(c.addr)
		}
		if rule, exit := m.match(c.domain, addr, c.who, internal); rule != c.rule || exit != c.exit {
			t.Errorf("%s: %q %q, want %q %q", c.name, rule, exit, c.rule, c.exit)
		}
	}
	if m.namesSite("shop.ir") || !m.namesSite("www.example.com") {
		t.Error("only names for another exit need a temporary address")
	}
}

func TestUsageHistory(t *testing.T) {
	file := t.TempDir() + "/usage.json"
	s := newStats(file)
	f := s.open(&flow{info: model.Conn{Exit: "a", Rule: "r"}})
	f.count(10, 100)
	s.tick()
	if err := s.save(); err != nil {
		t.Fatal(err)
	}
	s = newStats(file) // restart on the same day
	s.open(&flow{info: model.Conn{Exit: "a", Rule: "r"}}).count(1, 2)
	s.tick()
	live := model.Live{Exits: map[string]model.ExitLive{}}
	s.fill(&live)
	if got := live.Exits["a"].Traffic; got.TodayUp != 11 || got.TodayDown != 102 || got.Down != 2 {
		t.Errorf("%+v", got)
	}
	s.day = "2000-01-01" // midnight
	s.tick()
	s.fill(&live)
	if got := live.Rules["r"]; got.TodayDown != 0 {
		t.Errorf("a new day must start at zero: %+v", got)
	}
}
