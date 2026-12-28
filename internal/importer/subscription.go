package importer

import (
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"masir/internal/model"
)

const maxServers = 500

// Subscription is the answer of a subscription address.
type Subscription struct {
	Title   string
	Hours   int
	Used    int64
	Total   int64
	Expires *time.Time
	Links   []Link
}

// ReadSubscription reads the servers from the body and the account from the
// headers. Some panels write the headers as #lines in the body.
func ReadSubscription(header http.Header, body string) (*Subscription, error) {
	links, err := Links(body)
	if err != nil {
		return nil, err
	}
	// Panels add servers that do not exist, to show a text such as "3 days left".
	links = slices.DeleteFunc(links, func(link Link) bool {
		addr, err := netip.ParseAddr(link.Server)
		return err == nil && (addr.IsLoopback() || addr.IsUnspecified())
	})
	if len(links) == 0 {
		return nil, errLink
	}
	result := &Subscription{Links: links[:min(len(links), maxServers)]}

	text := body
	if !strings.Contains(text, "://") {
		if decoded, err := decodeBase64(strings.Join(strings.Fields(text), "")); err == nil {
			text = string(decoded)
		}
	}
	value := func(name string) string {
		if v := header.Get(name); v != "" {
			return v
		}
		for line := range strings.Lines(text) {
			key, v, ok := strings.Cut(strings.TrimPrefix(line, "#"), ":")
			if ok && line[0] == '#' && strings.EqualFold(strings.TrimSpace(key), name) {
				return strings.TrimSpace(v)
			}
		}
		return ""
	}
	result.Title = cleanTitle(value("Profile-Title"))
	if hours, err := strconv.Atoi(value("Profile-Update-Interval")); err == nil && hours > 0 {
		result.Hours = min(hours, 7*24)
	}
	for part := range strings.SplitSeq(value("Subscription-Userinfo"), ";") {
		key, number, _ := strings.Cut(strings.TrimSpace(part), "=")
		n, err := strconv.ParseFloat(number, 64)
		if err != nil || n <= 0 || n > 1e18 {
			continue
		}
		switch key {
		case "upload", "download":
			result.Used += int64(n)
		case "total":
			result.Total = int64(n)
		case "expire":
			if n < 1e11 { // seconds; a larger number is not a date
				expires := time.Unix(int64(n), 0).UTC()
				result.Expires = &expires
			}
		}
	}
	return result, nil
}

func cleanTitle(title string) string {
	if encoded, ok := strings.CutPrefix(title, "base64:"); ok {
		decoded, err := decodeBase64(encoded)
		if err != nil {
			return ""
		}
		title = string(decoded)
	}
	title = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == unicode.ReplacementChar {
			return -1
		}
		return r
	}, title))
	if runes := []rune(title); len(runes) > 60 {
		title = string(runes[:60])
	}
	return title
}

// MergeServers changes the exits of a subscription to the servers that it has
// now. A server keeps its exit, and with it the rules, while its link or its
// name stays. A server that is gone stays only while something needs it.
func MergeServers(state *model.State, id string, links []Link) {
	type server struct {
		exit *model.Exit
		host string
	}
	var known []server
	for i := range state.Exits {
		exit := &state.Exits[i]
		if exit.Sub != id && (exit.Sub != "" || exit.Kind != model.KindV2Ray) {
			continue
		}
		host := ""
		if found, err := Links(exit.Link); err == nil {
			host = found[0].Server
		}
		known = append(known, server{exit, host})
	}
	matched := map[*model.Exit]bool{}
	result := make([]*model.Exit, len(links))
	// The best sign first. A server that the user added by hand joins the
	// subscription only when it is surely the same one.
	for _, same := range []func(server, Link) bool{
		func(s server, l Link) bool { return s.exit.Link == l.Link },
		func(s server, l Link) bool { return s.host == l.Server && nameInSub(s.exit) == l.Name },
		func(s server, l Link) bool { return s.exit.Sub == id && nameInSub(s.exit) == l.Name },
	} {
		for i, link := range links {
			if result[i] != nil {
				continue
			}
			for _, s := range known {
				if !matched[s.exit] && same(s, link) {
					result[i], matched[s.exit] = s.exit, true
					break
				}
			}
		}
	}
	var added []model.Exit
	color := len(state.Exits)
	for i, link := range links {
		exit := result[i]
		if exit == nil {
			color++
			added = append(added, model.Exit{
				ID: model.NewID(), Kind: model.KindV2Ray, Color: color%8 + 1, AutoInternal: true,
				Name: link.Name, Link: link.Link, Sub: id, SubName: link.Name,
			})
			continue
		}
		if exit.Name == nameInSub(exit) { // the user did not choose another name
			exit.Name = link.Name
		}
		exit.Link, exit.Sub, exit.SubName = link.Link, id, link.Name
	}
	for _, s := range known {
		s.exit.Gone = s.exit.Sub == id && !matched[s.exit]
	}
	state.Exits = slices.DeleteFunc(state.Exits, func(exit model.Exit) bool {
		return exit.Sub == id && exit.Gone && !exit.On && !state.Uses(exit.ID)
	})
	state.Exits = append(state.Exits, added...)
}

func nameInSub(exit *model.Exit) string {
	if exit.SubName != "" {
		return exit.SubName
	}
	return exit.Name
}
