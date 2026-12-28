// Package model holds the types that the app, the background service and the
// engine share.
package model

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"time"
)

// Version must match between the app and the installed service.
const Version = "0.2.2"

type Kind string

const (
	KindDirect      Kind = "direct"
	KindInterface   Kind = "interface"
	KindV2Ray       Kind = "v2ray"
	KindOpenVPN     Kind = "openvpn"
	KindFortinet    Kind = "fortinet"
	KindOpenConnect Kind = "openconnect"
	KindWireGuard   Kind = "wireguard"
	KindNetBird     Kind = "netbird"
)

// Built-in exits. They always exist and cannot be edited or removed.
const (
	ExitDirect = "direct"
	ExitBlock  = "block"
)

// Exit is one way out of the Mac: the plain internet, a custom DNS, a network
// card or a VPN.
type Exit struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color int    `json:"color"`
	Kind  Kind   `json:"kind"`
	On    bool   `json:"on"`

	// DNS is empty for automatic, or an IP address or an https:// DNS address.
	DNS       string `json:"dns,omitempty"`
	Interface string `json:"interface,omitempty"`

	// AutoInternal sends the internal networks that a VPN announces through
	// that VPN, without a rule.
	AutoInternal bool `json:"autoInternal"`

	Server     string `json:"server,omitempty"`
	Protocol   string `json:"protocol,omitempty"` // OpenConnect: anyconnect, gp, pulse, f5, nc
	Username   string `json:"username,omitempty"`
	Group      string `json:"group,omitempty"`
	TrustedPin string `json:"trustedPin,omitempty"`

	// AsksCode is true for a VPN that wanted a typed code or password the last
	// time. It never connects by itself. The service sets it.
	AsksCode bool `json:"asksCode,omitempty"`

	Password string `json:"password,omitempty"` // NetBird: the setup key
	TOTP     string `json:"totp,omitempty"`
	Link     string `json:"link,omitempty"`
	Config   string `json:"config,omitempty"` // .ovpn text with all keys inline, or a WireGuard .conf

	// Sub is the subscription that this server comes from. The service keeps
	// the link and these three fields.
	Sub     string `json:"sub,omitempty"`
	SubName string `json:"subName,omitempty"` // the name in the subscription; the user can change Name
	Gone    bool   `json:"gone,omitempty"`    // the subscription has this server no more

	// Has tells the interface which secrets are stored. The service never
	// sends the secrets themselves.
	Has map[string]bool `json:"has,omitempty"`
}

func (e *Exit) secrets() map[string]*string {
	return map[string]*string{"password": &e.Password, "totp": &e.TOTP, "link": &e.Link, "config": &e.Config}
}

// Redacted returns a copy without secrets.
func (e Exit) Redacted() Exit {
	e.Has = map[string]bool{}
	for name, value := range e.secrets() {
		if *value != "" {
			e.Has[name] = true
			*value = ""
		}
	}
	return e
}

// KeepSecrets fills secrets that the interface left empty from the stored exit.
func (e *Exit) KeepSecrets(old Exit) {
	stored := old.secrets()
	for name, value := range e.secrets() {
		if *value == "" {
			*value = *stored[name]
		}
	}
	e.Has = nil
}

// Subscription is an address that gives a changing list of V2Ray servers.
type Subscription struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// URL is a secret: it holds the key of the user. The interface gets Host.
	URL     string     `json:"url,omitempty"`
	Host    string     `json:"host,omitempty"`
	Updated time.Time  `json:"updated"`
	Tried   time.Time  `json:"tried"`
	Error   string     `json:"error,omitempty"` // code of the last failure
	Hours   int        `json:"hours,omitempty"` // time between updates that the provider asks for
	Used    int64      `json:"used,omitempty"`  // bytes
	Total   int64      `json:"total,omitempty"` // bytes, 0 without a limit
	Expires *time.Time `json:"expires,omitempty"`
}

// CheckSubscriptionURL accepts only https: another form shows the key of the
// user and the servers to everybody on the way.
func CheckSubscriptionURL(value string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(value))
	if err != nil || u.Scheme != "https" || u.Hostname() == "" {
		return nil, Errorf("sub_url", "the address must start with https://")
	}
	return u, nil
}

// SignsIn reports whether the server of this exit can ask the user something.
func (e *Exit) SignsIn() bool {
	return slices.Contains([]Kind{KindOpenVPN, KindFortinet, KindOpenConnect, KindNetBird}, e.Kind)
}

func (e *Exit) Validate() error {
	e.Name = strings.TrimSpace(e.Name)
	e.Server = strings.TrimSpace(e.Server)
	e.DNS = strings.TrimSpace(e.DNS)
	if e.Name == "" {
		return Errorf("name_required", "name is required")
	}
	if e.DNS != "" {
		if err := ValidateDNS(e.DNS); err != nil {
			return err
		}
	}
	switch e.Kind {
	case KindDirect:
	case KindInterface:
		if e.Interface == "" {
			return Errorf("interface_required", "choose a network card")
		}
	case KindV2Ray:
		if e.Link == "" {
			return Errorf("link_required", "link is required")
		}
	case KindOpenVPN:
		if e.Config == "" {
			return Errorf("file_required", "choose an .ovpn file")
		}
	case KindFortinet, KindOpenConnect:
		if e.Server == "" {
			return Errorf("server_required", "server is required")
		}
		if e.Kind == KindOpenConnect && !slices.Contains([]string{"", "anyconnect", "gp", "pulse", "f5", "nc"}, e.Protocol) {
			return Errorf("protocol_invalid", "unknown protocol")
		}
	case KindWireGuard:
		if e.Config == "" {
			return Errorf("wg_required", "choose a .conf file")
		}
	case KindNetBird:
		if e.Server == "" {
			break // the cloud of NetBird
		}
		if !strings.Contains(e.Server, "://") {
			e.Server = "https://" + e.Server
		}
		if u, err := url.Parse(e.Server); err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
			return Errorf("server_invalid", "server address is not valid")
		}
	default:
		return Errorf("kind_invalid", "unknown exit type")
	}
	return nil
}

func ValidateDNS(value string) error {
	if _, err := netip.ParseAddr(value); err == nil {
		return nil
	}
	if u, err := url.Parse(value); err == nil && u.Scheme == "https" && u.Hostname() != "" {
		return nil
	}
	return Errorf("dns_invalid", "DNS must be an IP address or an https:// address")
}

// App is one application or command-line program that a rule covers.
type App struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Rule sends matching traffic to one exit. With apps and sites both set,
// traffic must match both.
type Rule struct {
	ID    string   `json:"id"`
	Name  string   `json:"name,omitempty"`
	On    bool     `json:"on"`
	Apps  []App    `json:"apps"`
	Sites []string `json:"sites"` // domain (with its subdomains), IP address or CIDR
	// Lists are ready lists of sites, by id. They count as sites of the rule.
	Lists []string `json:"lists,omitempty"`
	// Both asks for the app and the site together. Otherwise one of them is enough.
	Both bool   `json:"both,omitempty"`
	Exit string `json:"exit"`
}

func (r *Rule) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	sites := make([]string, 0, len(r.Sites))
	for _, site := range r.Sites {
		clean, err := CleanSite(site)
		if err != nil {
			return err
		}
		if !slices.Contains(sites, clean) {
			sites = append(sites, clean)
		}
	}
	r.Sites = sites
	if r.Apps == nil {
		r.Apps = []App{}
	}
	for _, app := range r.Apps {
		if !strings.HasPrefix(app.Path, "/") {
			return Errorf("app_invalid", "app path must be absolute")
		}
	}
	slices.Sort(r.Lists)
	r.Lists = slices.Compact(r.Lists)
	if len(r.Apps) == 0 && len(r.Sites) == 0 && len(r.Lists) == 0 {
		return Errorf("rule_empty", "choose at least one app or site")
	}
	return nil
}

// CleanSite accepts what people paste: a URL, *.example.com, example.com:443,
// an IP address or a CIDR range.
func CleanSite(value string) (string, error) {
	value = strings.ToLower(strings.TrimSpace(value))
	invalid := Errorf("site_invalid", "%q is not a site or an address", value)
	if prefix, err := netip.ParsePrefix(value); err == nil {
		return prefix.Masked().String(), nil
	}
	if addr, err := netip.ParseAddr(value); err == nil {
		return addr.String(), nil
	}
	if !strings.Contains(value, "://") {
		if address, _, isRange := strings.Cut(value, "/"); isRange {
			if _, err := netip.ParseAddr(address); err == nil {
				return "", invalid // a range such as 10.0.0.0/99
			}
		}
		value = "https://" + value
	}
	u, err := url.Parse(value)
	if err != nil {
		return "", invalid
	}
	host := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(u.Hostname(), "*"), "."), ".")
	if addr, err := netip.ParseAddr(host); err == nil {
		return addr.String(), nil
	}
	// People paste www.example.com and mean the whole site.
	if rest, ok := strings.CutPrefix(host, "www."); ok && strings.Contains(rest, ".") {
		host = rest
	}
	if host == "" || len(host) > 253 || strings.ContainsAny(host, " /\\*@") {
		return "", invalid
	}
	return host, nil
}

// State is everything the user configured. Only the service stores it.
type State struct {
	On          bool           `json:"on"`
	Exits       []Exit         `json:"exits"`
	Subs        []Subscription `json:"subs"`
	Rules       []Rule         `json:"rules"`
	DefaultExit string         `json:"defaultExit"`
}

func (s *State) Exit(id string) *Exit {
	for i := range s.Exits {
		if s.Exits[i].ID == id {
			return &s.Exits[i]
		}
	}
	return nil
}

func (s *State) Sub(id string) *Subscription {
	for i := range s.Subs {
		if s.Subs[i].ID == id {
			return &s.Subs[i]
		}
	}
	return nil
}

// Uses reports whether a rule or the default needs the exit.
func (s *State) Uses(id string) bool {
	return s.DefaultExit == id || slices.ContainsFunc(s.Rules, func(rule Rule) bool { return rule.Exit == id })
}

func (s *State) HasExit(id string) bool {
	return id == ExitDirect || id == ExitBlock || s.Exit(id) != nil
}

func (s State) Redacted() State {
	exits := make([]Exit, len(s.Exits))
	for i, exit := range s.Exits {
		exits[i] = exit.Redacted()
	}
	s.Exits = exits
	subs := make([]Subscription, len(s.Subs))
	for i, sub := range s.Subs {
		if u, err := url.Parse(sub.URL); err == nil {
			sub.Host = u.Hostname()
		}
		sub.URL = ""
		subs[i] = sub
	}
	s.Subs = subs
	return s
}

func (s State) Clone() State {
	s.Exits = slices.Clone(s.Exits)
	s.Rules = slices.Clone(s.Rules)
	s.Subs = slices.Clone(s.Subs)
	return s
}

// Status of an exit.
const (
	StatusOff        = "off"
	StatusConnecting = "connecting"
	StatusAuth       = "auth"
	StatusConnected  = "connected"
	StatusError      = "error"
)

type Traffic struct {
	Up        int64 `json:"up"`   // bytes in the last second
	Down      int64 `json:"down"` // bytes in the last second
	TodayUp   int64 `json:"todayUp"`
	TodayDown int64 `json:"todayDown"`
}

type ExitLive struct {
	Traffic
	Status    string     `json:"status"`
	Error     string     `json:"error,omitempty"`
	CertError bool       `json:"certError,omitempty"`
	Since     *time.Time `json:"since,omitempty"`
	Address   string     `json:"address,omitempty"`
	Latency   int64      `json:"latency,omitempty"` // milliseconds
	Challenge *Challenge `json:"challenge,omitempty"`
}

// Challenge is a question that a VPN server asks during sign-in.
type Challenge struct {
	ID      string           `json:"id"`
	Message string           `json:"message,omitempty"`
	Error   string           `json:"error,omitempty"`
	Fields  []ChallengeField `json:"fields,omitempty"`
	Browser *BrowserSignIn   `json:"browser,omitempty"`
}

type ChallengeField struct {
	Key     string            `json:"key"`
	Label   string            `json:"label"`
	Kind    string            `json:"kind"` // text, password, code, select
	Value   string            `json:"value,omitempty"`
	Options []ChallengeOption `json:"options,omitempty"`
}

type ChallengeOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// BrowserSignIn describes a company sign-in page. With Callback set the page
// returns to a local address, otherwise the app window collects the cookies.
type BrowserSignIn struct {
	URL         string   `json:"url"`
	Callback    bool     `json:"callback"`
	FinalURL    string   `json:"finalUrl,omitempty"`
	Cookies     []string `json:"cookies,omitempty"`
	EarlyCookie []string `json:"earlyCookies,omitempty"`
}

type ChallengeAnswer struct {
	ID       string            `json:"id"`
	Cancel   bool              `json:"cancel,omitempty"`
	Values   map[string]string `json:"values,omitempty"`
	FinalURL string            `json:"finalUrl,omitempty"`
	Cookies  map[string]string `json:"cookies,omitempty"`
}

type Conn struct {
	ID        uint64    `json:"id"`
	App       string    `json:"app"`
	AppPath   string    `json:"appPath"`
	Host      string    `json:"host"`
	Port      uint16    `json:"port"`
	UDP       bool      `json:"udp,omitempty"`
	Rule      string    `json:"rule"` // empty: default exit; "internal": network announced by a VPN
	Exit      string    `json:"exit"`
	Up        int64     `json:"up"`
	Down      int64     `json:"down"`
	TotalUp   int64     `json:"totalUp"`
	TotalDown int64     `json:"totalDown"`
	Start     time.Time `json:"start"`
	Error     string    `json:"error,omitempty"`
}

// Live is the snapshot that the interface reads every second.
type Live struct {
	// Revision changes with every change of the settings, so that all windows
	// know when to read them again.
	Revision int64               `json:"revision"`
	Running  bool                `json:"running"`
	Error    string              `json:"error,omitempty"`
	Total    Traffic             `json:"total"`
	Exits    map[string]ExitLive `json:"exits"`
	Rules    map[string]Traffic  `json:"rules"`
	Apps     map[string]Traffic  `json:"apps"`
	Conns    []Conn              `json:"conns"`
}

// Error carries a stable code so that the interface can show its own words.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Message }

func Errorf(code, format string, args ...any) error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

func AsError(err error) *Error {
	var typed *Error
	if errors.As(err, &typed) {
		return typed
	}
	return &Error{Code: "unknown", Message: err.Error()}
}

func NewID() string {
	var raw [8]byte
	_, _ = rand.Read(raw[:])
	return hex.EncodeToString(raw[:])
}
