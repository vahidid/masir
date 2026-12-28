// Package daemon is the background service. It owns the settings, the secrets
// and the engine. The app talks to it through a private socket.
package daemon

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"

	"masir/internal/engine"
	"masir/internal/model"
)

func loadState(path string) (model.State, error) {
	state := model.State{DefaultExit: model.ExitDirect, Exits: []model.Exit{}, Subs: []model.Subscription{}, Rules: []model.Rule{}}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	if err := json.Unmarshal(raw, &state); err != nil {
		return state, err
	}
	if !state.HasExit(state.DefaultExit) {
		state.DefaultExit = model.ExitDirect
	}
	return state, nil
}

func saveState(path string, state model.State) error {
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return engine.WriteFile(path, raw)
}
