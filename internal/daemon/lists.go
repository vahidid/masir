package daemon

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"time"

	"masir/internal/engine"
	"masir/internal/model"
	"masir/lists"
)

const (
	listsEvery = 24 * time.Hour
	listsRetry = time.Hour
)

// loadLists returns the newer of the downloaded file and the built-in one.
func loadLists(path string) *lists.File {
	file := lists.BuiltIn()
	raw, err := os.ReadFile(path)
	if err != nil {
		return file
	}
	saved, err := lists.Parse(raw)
	if err != nil {
		log.Print("saved lists: ", err)
		return file
	}
	if saved.Version > file.Version {
		return saved
	}
	return file
}

// expand gives the engine the sites behind the lists of each rule.
func expand(state model.State, file *lists.File) model.State {
	state = state.Clone()
	for i, rule := range state.Rules {
		for _, id := range rule.Lists {
			if list := file.Find(id); list != nil {
				rule.Sites = slices.Concat(rule.Sites, list.Sites)
			}
		}
		state.Rules[i].Sites = rule.Sites
	}
	return state
}

// linkLists connects the rules of version 0.1.2 to their lists. That version
// copied the sites of a list into the rule.
func linkLists(state *model.State, file *lists.File) (changed bool) {
	for i := range state.Rules {
		rule := &state.Rules[i]
		if len(rule.Lists) > 0 || len(rule.Apps) > 0 {
			continue
		}
		for _, list := range file.Lists {
			if slices.Equal(rule.Sites, list.Sites) {
				rule.Lists, rule.Sites, changed = []string{list.ID}, []string{}, true
				break
			}
		}
	}
	return changed
}

type listsAnswer struct {
	Version string       `json:"version"`
	Checked *time.Time   `json:"checked,omitempty"`
	Lists   []lists.List `json:"lists"`
}

func (s *Server) listsNow() listsAnswer {
	s.mu.Lock()
	defer s.mu.Unlock()
	return listsAnswer{Version: s.lists.Version, Checked: s.listsChecked, Lists: s.lists.Lists}
}

// updateLists downloads the newest file and uses it when it is newer.
func (s *Server) updateLists(ctx context.Context) error {
	file, err := s.downloadLists(ctx)
	if err != nil {
		return model.Errorf("lists_download", "%v", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.listsChecked = &now
	if file.Version <= s.lists.Version {
		return nil
	}
	for _, rule := range s.state.Rules { // a rule keeps its list when the new file has it no more
		for _, id := range rule.Lists {
			if old := s.lists.Find(id); old != nil && file.Find(id) == nil {
				file.Lists = append(file.Lists, *old)
			}
		}
	}
	raw, err := json.Marshal(file)
	if err == nil {
		err = engine.WriteFile(s.listsPath, raw)
	}
	if err != nil {
		return err
	}
	s.lists = file
	s.revision++
	return s.engine.Apply(expand(s.state, s.lists))
}

// downloadLists tries the plain internet first, then each connected VPN: the
// source can be blocked.
func (s *Server) downloadLists(ctx context.Context) (*lists.File, error) {
	var failed error
	for _, client := range append([]*http.Client{http.DefaultClient}, s.engine.Clients()...) {
		for _, source := range s.listsFrom {
			file, err := fetchLists(ctx, client, source)
			if err == nil {
				return file, nil
			}
			failed = errors.Join(failed, err)
			if ctx.Err() != nil {
				return nil, failed
			}
		}
	}
	return nil, failed
}

func fetchLists(ctx context.Context, client *http.Client, source string) (*lists.File, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", source, response.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, lists.MaxSize))
	if err != nil {
		return nil, err
	}
	return lists.Parse(raw)
}

// keepLists looks for a new file once a day. It compares clock times, because
// a timer stands still while the Mac sleeps.
func (s *Server) keepLists(ctx context.Context) {
	var tried time.Time
	timer := time.NewTicker(time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		s.mu.Lock()
		checked := s.listsChecked
		s.mu.Unlock()
		if time.Since(tried) < listsRetry || checked != nil && time.Since(checked.Round(0)) < listsEvery {
			continue
		}
		tried = time.Now().Round(0)
		if err := s.updateLists(ctx); err != nil && ctx.Err() == nil {
			log.Print("lists: ", err)
		}
	}
}
