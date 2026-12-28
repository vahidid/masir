package daemon

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"masir/internal/engine"
	"masir/internal/importer"
	"masir/internal/model"
	"masir/lists"
)

type Server struct {
	mu     sync.Mutex
	state  model.State
	path   string
	engine *engine.Engine

	revision int64

	lists        *lists.File
	listsPath    string
	listsFrom    []string
	listsChecked *time.Time
	stop         context.CancelFunc
}

// New starts the service. listsFrom are the addresses of the newest site lists.
func New(folder string, options engine.Options, listsFrom []string) (*Server, error) {
	path := filepath.Join(folder, "state.json")
	state, err := loadState(path)
	if err != nil {
		return nil, err
	}
	options.UsageFile = filepath.Join(folder, "usage.json")
	if linkLists(&state, lists.BuiltIn()) {
		if err := saveState(path, state); err != nil {
			return nil, err
		}
	}
	ctx, stop := context.WithCancel(context.Background())
	listsPath := filepath.Join(folder, "lists.json")
	s := &Server{
		state: state, path: path, engine: engine.New(options), revision: time.Now().Unix(),
		lists: loadLists(listsPath), listsPath: listsPath, listsFrom: listsFrom, stop: stop,
	}
	if err := s.engine.Apply(expand(state, s.lists)); err != nil {
		log.Print("start: ", err)
	}
	go s.keepLists(ctx)
	return s, nil
}

func (s *Server) Close() error {
	s.stop()
	return s.engine.Close()
}

// update changes a copy, saves it and then applies it.
func (s *Server) update(change func(*model.State) error) (model.State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.state.Clone()
	if err := change(&next); err != nil {
		return model.State{}, err
	}
	if err := saveState(s.path, next); err != nil {
		return model.State{}, err
	}
	s.state = next
	s.revision++
	if err := s.engine.Apply(expand(next, s.lists)); err != nil {
		return model.State{}, model.Errorf("engine", "%v", err)
	}
	return next.Redacted(), nil
}

func (s *Server) snapshot() (model.State, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.state.Clone(), s.revision
}

func respond(w http.ResponseWriter, value any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		value = model.AsError(err)
	}
	_ = json.NewEncoder(w).Encode(value)
}

func read[T any](r *http.Request) (T, error) {
	var value T
	err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&value)
	if err != nil {
		err = model.Errorf("request_invalid", "%v", err)
	}
	return value, err
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, _ *http.Request) {
		state, _ := s.snapshot()
		respond(w, map[string]any{"version": model.Version, "state": state.Redacted()}, nil)
	})
	mux.HandleFunc("GET /api/live", func(w http.ResponseWriter, _ *http.Request) {
		state, revision := s.snapshot()
		live := s.engine.Live(state)
		live.Revision = revision
		respond(w, live, nil)
	})
	change := func(pattern string, apply func(r *http.Request, state *model.State) error) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			state, err := s.update(func(state *model.State) error { return apply(r, state) })
			respond(w, state, err)
		})
	}

	type settings struct {
		On          *bool   `json:"on"`
		DefaultExit *string `json:"defaultExit"`
	}
	change("PATCH /api/state", func(r *http.Request, state *model.State) error {
		body, err := read[settings](r)
		if err != nil {
			return err
		}
		if body.DefaultExit != nil {
			if !state.HasExit(*body.DefaultExit) {
				return model.Errorf("exit_missing", "this exit does not exist")
			}
			state.DefaultExit = *body.DefaultExit
			if exit := state.Exit(state.DefaultExit); exit != nil {
				exit.On = true
			}
		}
		if body.On != nil {
			state.On = *body.On
		}
		return nil
	})

	change("POST /api/exits", func(r *http.Request, state *model.State) error {
		exits, err := read[[]model.Exit](r)
		if err != nil {
			return err
		}
		for _, exit := range exits {
			exit.ID = model.NewID()
			if err := checkExit(&exit); err != nil {
				return err
			}
			state.Exits = append(state.Exits, exit)
		}
		return nil
	})
	change("PUT /api/exits/{id}", func(r *http.Request, state *model.State) error {
		current := state.Exit(r.PathValue("id"))
		if current == nil {
			return model.Errorf("exit_missing", "this exit does not exist")
		}
		exit, err := read[model.Exit](r)
		if err != nil {
			return err
		}
		exit.ID, exit.Kind = current.ID, current.Kind
		exit.KeepSecrets(*current)
		if err := checkExit(&exit); err != nil {
			return err
		}
		*current = exit
		return nil
	})
	change("PATCH /api/exits/{id}", func(r *http.Request, state *model.State) error {
		body, err := read[settings](r)
		if err != nil {
			return err
		}
		exit := state.Exit(r.PathValue("id"))
		if exit == nil || body.On == nil {
			return model.Errorf("exit_missing", "this exit does not exist")
		}
		exit.On = *body.On
		return nil
	})
	change("DELETE /api/exits/{id}", func(r *http.Request, state *model.State) error {
		id := r.PathValue("id")
		for _, rule := range state.Rules {
			if rule.Exit == id {
				return model.Errorf("exit_used", "a rule uses this exit")
			}
		}
		if state.DefaultExit == id {
			return model.Errorf("exit_default", "this is the default exit")
		}
		state.Exits = slices.DeleteFunc(state.Exits, func(exit model.Exit) bool { return exit.ID == id })
		return nil
	})

	saveRule := func(r *http.Request, state *model.State, id string) (model.Rule, error) {
		rule, err := read[model.Rule](r)
		if err != nil {
			return rule, err
		}
		rule.ID = id
		if err := rule.Validate(); err != nil {
			return rule, err
		}
		for _, id := range rule.Lists {
			if s.lists.Find(id) == nil { // the caller holds the lock
				return rule, model.Errorf("list_missing", "the list %q does not exist", id)
			}
		}
		if !state.HasExit(rule.Exit) {
			return rule, model.Errorf("exit_missing", "choose an exit")
		}
		if exit := state.Exit(rule.Exit); exit != nil && rule.On {
			exit.On = true
		}
		return rule, nil
	}
	change("POST /api/rules", func(r *http.Request, state *model.State) error {
		rule, err := saveRule(r, state, model.NewID())
		if err == nil {
			state.Rules = append(state.Rules, rule)
		}
		return err
	})
	change("PUT /api/rules/{id}", func(r *http.Request, state *model.State) error {
		i := slices.IndexFunc(state.Rules, func(rule model.Rule) bool { return rule.ID == r.PathValue("id") })
		if i < 0 {
			return model.Errorf("rule_missing", "this rule does not exist")
		}
		rule, err := saveRule(r, state, state.Rules[i].ID)
		if err == nil {
			state.Rules[i] = rule
		}
		return err
	})
	change("DELETE /api/rules/{id}", func(r *http.Request, state *model.State) error {
		state.Rules = slices.DeleteFunc(state.Rules, func(rule model.Rule) bool { return rule.ID == r.PathValue("id") })
		return nil
	})
	change("PUT /api/rules", func(r *http.Request, state *model.State) error {
		order, err := read[[]string](r)
		if err != nil {
			return err
		}
		sorted := make([]model.Rule, 0, len(state.Rules))
		for _, id := range order {
			if i := slices.IndexFunc(state.Rules, func(rule model.Rule) bool { return rule.ID == id }); i >= 0 {
				sorted = append(sorted, state.Rules[i])
				state.Rules = slices.Delete(state.Rules, i, i+1)
			}
		}
		state.Rules = append(sorted, state.Rules...)
		return nil
	})

	mux.HandleFunc("GET /api/lists", func(w http.ResponseWriter, _ *http.Request) { respond(w, s.listsNow(), nil) })
	mux.HandleFunc("POST /api/lists/update", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Minute)
		defer cancel()
		err := s.updateLists(ctx)
		respond(w, s.listsNow(), err)
	})
	mux.HandleFunc("POST /api/exits/{id}/restart", func(w http.ResponseWriter, r *http.Request) {
		s.engine.Restart(r.PathValue("id"))
		respond(w, true, nil)
	})
	mux.HandleFunc("POST /api/exits/{id}/answer", func(w http.ResponseWriter, r *http.Request) {
		answer, err := read[model.ChallengeAnswer](r)
		if err == nil {
			err = s.engine.Answer(r.PathValue("id"), answer)
		}
		respond(w, true, err)
	})
	mux.HandleFunc("POST /api/exits/{id}/test", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		latency, err := s.engine.Test(ctx, r.PathValue("id"))
		respond(w, map[string]int64{"latency": latency.Milliseconds()}, err)
	})
	mux.HandleFunc("POST /api/certificate", func(w http.ResponseWriter, r *http.Request) {
		server, err := read[string](r)
		var certificate *engine.Certificate
		if err == nil {
			ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
			defer cancel()
			certificate, err = s.engine.Certificate(ctx, server)
		}
		respond(w, certificate, err)
	})
	mux.HandleFunc("POST /api/import/links", func(w http.ResponseWriter, r *http.Request) {
		text, err := read[string](r)
		var links []importer.Link
		if err == nil {
			text, err = subscription(r.Context(), text)
		}
		if err == nil {
			links, err = importer.Links(text)
		}
		respond(w, links, err)
	})
	mux.HandleFunc("POST /api/import/ovpn", func(w http.ResponseWriter, r *http.Request) {
		text, err := read[string](r)
		var info importer.OVPNInfo
		if err == nil {
			info, err = importer.InspectOVPN(text)
		}
		respond(w, info, err)
	})
	return mux
}

func checkExit(exit *model.Exit) error {
	exit.Has = nil
	if err := exit.Validate(); err != nil {
		return err
	}
	switch exit.Kind {
	case model.KindV2Ray:
		_, err := importer.XrayOutbound(exit.Link)
		return err
	case model.KindOpenVPN:
		_, err := importer.OVPNOptions(exit.Config, exit.Username, exit.Password)
		return err
	}
	return nil
}

// subscription downloads a list of links. Other text passes unchanged.
func subscription(ctx context.Context, text string) (string, error) {
	text = strings.TrimSpace(text)
	u, err := url.Parse(text)
	if err != nil || u.Scheme != "https" || u.Host == "" || strings.ContainsAny(text, " \n") {
		return text, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}
	request.Header.Set("User-Agent", "v2rayN/7")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", model.Errorf("download", "the list could not be downloaded")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", model.Errorf("download", "the list could not be downloaded (%d)", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	return string(body), err
}
