package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"masir/internal/importer"
	"masir/internal/model"
)

const (
	subEvery = 24 * time.Hour
	subRetry = time.Hour
)

var errSubMissing = model.Errorf("sub_missing", "this subscription does not exist")

// download reads a small file through the first way that gives a good answer:
// the plain internet, then each connected VPN. The source can be blocked.
func (s *Server) download(ctx context.Context, addresses []string, header http.Header, limit int64, use func(http.Header, []byte) error) error {
	var failed error
	for _, client := range append([]*http.Client{http.DefaultClient}, s.engine.Clients()...) {
		for _, address := range addresses {
			err := fetch(ctx, client, address, header, limit, use)
			if err == nil {
				return nil
			}
			var withAddress *url.Error
			if errors.As(err, &withAddress) { // the address can hold a key
				err = withAddress.Err
			}
			failed = errors.Join(failed, err)
			if ctx.Err() != nil {
				return failed
			}
		}
	}
	return failed
}

func fetch(ctx context.Context, client *http.Client, address string, header http.Header, limit int64, use func(http.Header, []byte) error) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	if header != nil {
		request.Header = header
	}
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.Header.Get("X-Hwid-Max-Devices-Reached") == "true" { // some panels answer 200 with false servers
		return model.Errorf("sub_devices", "the subscription has its maximum number of devices")
	}
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusGone:
		return model.Errorf("refused", "%s", response.Status)
	default:
		return errors.New(response.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, limit))
	if err != nil {
		return err
	}
	return use(response.Header, raw)
}

// machine returns the id of this Mac, or nothing.
var machine = sync.OnceValue(func() string {
	out, err := exec.Command("/usr/sbin/ioreg", "-rd1", "-c", "IOPlatformExpertDevice").Output()
	if err != nil {
		return ""
	}
	_, rest, _ := strings.Cut(string(out), `"IOPlatformUUID" = "`)
	id, _, _ := strings.Cut(rest, `"`)
	return id
})

// deviceID tells a provider that counts devices which one this is. It stays the
// same after a new installation, so that this Mac counts once. It is a hash
// with the host: it does not show the real id, and providers cannot compare it.
func deviceID(machine, host string) string {
	sum := sha256.Sum256([]byte("masir\n" + machine + "\n" + host))
	return hex.EncodeToString(sum[:16])
}

// subHeader follows https://docs.rw/docs/features/hwid-device-limit/
func subHeader(host string) http.Header {
	header := http.Header{}
	header.Set("User-Agent", "v2rayN/7") // panels send a web page to a browser
	if id := machine(); id != "" {
		header.Set("X-Hwid", deviceID(id, host))
		header.Set("X-Device-Os", "macOS")
		header.Set("X-Device-Model", "Mac (Masir)")
	}
	return header
}

func (s *Server) readSub(ctx context.Context, address string) (*importer.Subscription, error) {
	u, err := model.CheckSubscriptionURL(address)
	if err != nil {
		return nil, err
	}
	var found *importer.Subscription
	err = s.download(ctx, []string{u.String()}, subHeader(u.Hostname()), 4<<20, func(header http.Header, body []byte) (err error) {
		found, err = importer.ReadSubscription(header, string(body))
		return err
	})
	var typed *model.Error
	if errors.As(err, &typed) {
		switch typed.Code {
		case "sub_devices":
		case "refused":
			typed = &model.Error{Code: "sub_refused", Message: typed.Message}
		default: // an answer came, without servers in it
			typed = &model.Error{Code: "sub_empty", Message: typed.Message}
		}
		return nil, typed
	}
	if err != nil {
		return nil, model.Errorf("download", "%v", err)
	}
	return found, nil
}

// subscriptionText turns an address into links for the preview. Other text
// passes unchanged.
func (s *Server) subscriptionText(ctx context.Context, text string) (string, error) {
	text = strings.TrimSpace(text)
	if strings.ContainsAny(text, " \n") || !strings.HasPrefix(text, "https://") && !strings.HasPrefix(text, "http://") {
		return text, nil
	}
	found, err := s.readSub(ctx, text)
	if err != nil {
		return "", err
	}
	var links []string
	for _, link := range found.Links {
		links = append(links, link.Link)
	}
	return strings.Join(links, "\n"), nil
}

func applySub(state *model.State, sub *model.Subscription, found *importer.Subscription) {
	sub.Updated, sub.Tried, sub.Error = time.Now(), time.Now(), ""
	sub.Hours, sub.Used, sub.Total, sub.Expires = found.Hours, found.Used, found.Total, found.Expires
	importer.MergeServers(state, sub.ID, found.Links)
}

// updateSub reads one subscription again. A failure changes no server.
func (s *Server) updateSub(ctx context.Context, id string) (model.State, error) {
	state, _ := s.snapshot()
	sub := state.Sub(id)
	if sub == nil {
		return state, errSubMissing
	}
	address := sub.URL
	found, failed := s.readSub(ctx, address)
	next, err := s.update(func(state *model.State) error {
		sub := state.Sub(id)
		if sub == nil || sub.URL != address { // the user changed it in the meantime
			return errSubMissing
		}
		if failed != nil {
			sub.Tried, sub.Error = time.Now(), model.AsError(failed).Code
			return nil
		}
		applySub(state, sub, found)
		return nil
	})
	return next, errors.Join(failed, err)
}

func (s *Server) updateDueSubs(ctx context.Context) {
	state, _ := s.snapshot()
	for _, sub := range state.Subs {
		every := subEvery
		if sub.Hours > 0 {
			every = time.Duration(sub.Hours) * time.Hour
		}
		if time.Since(sub.Updated) < every || time.Since(sub.Tried) < subRetry {
			continue
		}
		if _, err := s.updateSub(ctx, sub.ID); err != nil && ctx.Err() == nil {
			log.Print("subscription: ", err)
		}
	}
}

func (s *Server) handleSubs(mux *http.ServeMux, change func(string, func(*http.Request, *model.State) error)) {
	type request struct{ Name, URL string }
	mux.HandleFunc("POST /api/subs", func(w http.ResponseWriter, r *http.Request) {
		body, err := read[request](r)
		if err != nil {
			respond(w, nil, err)
			return
		}
		found, err := s.readSub(r.Context(), body.URL)
		if err != nil {
			respond(w, nil, err)
			return
		}
		u, _ := model.CheckSubscriptionURL(body.URL)
		sub := model.Subscription{ID: model.NewID(), URL: u.String()}
		for _, name := range []string{strings.TrimSpace(body.Name), found.Title, u.Hostname()} {
			if sub.Name == "" {
				sub.Name = name
			}
		}
		state, err := s.update(func(state *model.State) error {
			if slices.ContainsFunc(state.Subs, func(old model.Subscription) bool { return old.URL == sub.URL }) {
				return model.Errorf("sub_exists", "this subscription is in the list")
			}
			applySub(state, &sub, found)
			state.Subs = append(state.Subs, sub)
			return nil
		})
		respond(w, state, err)
	})
	mux.HandleFunc("PUT /api/subs/{id}", func(w http.ResponseWriter, r *http.Request) {
		body, err := read[request](r)
		body.Name = strings.TrimSpace(body.Name)
		if err == nil && body.Name == "" {
			err = model.Errorf("name_required", "name is required")
		}
		var found *importer.Subscription
		if err == nil && body.URL != "" { // a new address must work before it replaces the old one
			found, err = s.readSub(r.Context(), body.URL)
		}
		if err != nil {
			respond(w, nil, err)
			return
		}
		state, err := s.update(func(state *model.State) error {
			sub := state.Sub(r.PathValue("id"))
			if sub == nil {
				return errSubMissing
			}
			sub.Name = body.Name
			if found != nil {
				u, _ := model.CheckSubscriptionURL(body.URL)
				sub.URL = u.String()
				applySub(state, sub, found)
			}
			return nil
		})
		respond(w, state, err)
	})
	mux.HandleFunc("POST /api/subs/{id}/update", func(w http.ResponseWriter, r *http.Request) {
		state, err := s.updateSub(r.Context(), r.PathValue("id"))
		respond(w, state, err)
	})
	change("DELETE /api/subs/{id}", func(r *http.Request, state *model.State) error {
		id := r.PathValue("id")
		mine := func(exit model.Exit) bool { return exit.Sub == id }
		if slices.ContainsFunc(state.Exits, func(exit model.Exit) bool { return mine(exit) && state.Uses(exit.ID) }) {
			return model.Errorf("sub_used", "a rule uses a server of this subscription")
		}
		state.Exits = slices.DeleteFunc(state.Exits, mine)
		state.Subs = slices.DeleteFunc(state.Subs, func(sub model.Subscription) bool { return sub.ID == id })
		return nil
	})
}
