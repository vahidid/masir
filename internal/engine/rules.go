package engine

import (
	"net/netip"
	"strings"

	"masir/internal/model"
)

// ruleInternal marks traffic to a network that a VPN announced itself.
const ruleInternal = "internal"

type compiledRule struct {
	id, exit string
	both     bool // the app and the site must match, not one of them
	apps     []string
	domains  []string
	prefixes []netip.Prefix
}

type matcher struct {
	rules       []compiledRule
	defaultExit string
	appExit     bool // some traffic goes by app to an exit with its own DNS
}

func compileRules(state model.State) *matcher {
	m := &matcher{defaultExit: state.DefaultExit, appExit: ownNames(state.DefaultExit)}
	for _, rule := range state.Rules {
		if !rule.On {
			continue
		}
		compiled := compiledRule{id: rule.ID, exit: rule.Exit, both: rule.Both}
		for _, app := range rule.Apps {
			compiled.apps = append(compiled.apps, rulePath(app.Path))
		}
		for _, site := range rule.Sites {
			if prefix, err := netip.ParsePrefix(site); err == nil {
				compiled.prefixes = append(compiled.prefixes, prefix)
			} else if addr, err := netip.ParseAddr(site); err == nil {
				compiled.prefixes = append(compiled.prefixes, netip.PrefixFrom(addr, addr.BitLen()))
			} else {
				compiled.domains = append(compiled.domains, site)
			}
		}
		m.appExit = m.appExit || len(rule.Apps) > 0 && ownNames(rule.Exit)
		m.rules = append(m.rules, compiled)
	}
	return m
}

func (r *compiledRule) matchApp(who owner) bool {
	for _, app := range r.apps {
		if within(who.path, app) || within(who.responsible, app) {
			return true
		}
	}
	return false
}

func within(path, parent string) bool {
	return path == parent || strings.HasPrefix(path, parent+"/")
}

func (r *compiledRule) hasSites() bool { return len(r.domains)+len(r.prefixes) > 0 }

func (r *compiledRule) matchDomain(domain string) bool { return r.site(domain) != "" }

// site returns the site of the rule that covers the domain.
func (r *compiledRule) site(domain string) string {
	for _, site := range r.domains {
		if domain == site || strings.HasSuffix(domain, "."+site) {
			return site
		}
	}
	return ""
}

// whole reports whether the rule covers the domain only with a complete ending
// such as .ir. The network of a VPN is more exact than that.
func (r *compiledRule) whole(domain string) bool {
	site := r.site(domain)
	return site != "" && !strings.Contains(site, ".")
}

func (r *compiledRule) matchSite(domain string, addr netip.Addr) bool {
	if r.matchDomain(domain) {
		return true
	}
	for _, prefix := range r.prefixes {
		if addr.IsValid() && prefix.Contains(addr) {
			return true
		}
	}
	return false
}

func normalName(domain string) string { return strings.ToLower(strings.TrimSuffix(domain, ".")) }

// namesSite reports whether a rule sends the name to an exit other than the
// plain internet, which needs no temporary address.
func (m *matcher) namesSite(domain string) bool {
	domain = normalName(domain)
	for i := range m.rules {
		if m.rules[i].exit != model.ExitDirect && m.rules[i].matchDomain(domain) {
			return true
		}
	}
	return false
}

// match returns the rule and the exit for one connection. The first matching
// rule wins, with one exception: a complete ending such as .ir gives way to a
// later rule that names the site. A network that a VPN announced goes through
// that VPN unless the matching rule names the site itself.
func (m *matcher) match(domain string, addr netip.Addr, who owner, internal func(string, netip.Addr) string) (rule, exit string) {
	domain = normalName(domain)
	addr = addr.Unmap()
	rule, exit = "", m.defaultExit
	ending := false
	for i := range m.rules {
		r := &m.rules[i]
		app, site := r.matchApp(who), r.matchSite(domain, addr)
		if r.both && len(r.apps) > 0 && r.hasSites() {
			app, site = app && site, app && site
		}
		switch {
		case site && !r.whole(domain):
			return r.id, r.exit
		case ending: // only a rule that names the site counts now
		case site:
			rule, exit, ending = r.id, r.exit, true
		case app:
			if vpn := internal(domain, addr); vpn != "" {
				return ruleInternal, vpn
			}
			return r.id, r.exit
		}
	}
	if vpn := internal(domain, addr); vpn != "" {
		return ruleInternal, vpn
	}
	return rule, exit
}
