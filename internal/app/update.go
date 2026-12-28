package app

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"masir/internal/model"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

const (
	repository  = "vahidid/masir"
	updateEvery = 12 * time.Hour
	updateRetry = time.Hour
)

// A download that receives nothing for this time has failed. There is no limit
// on the whole download, because a slow connection can need many minutes.
var updateStall = time.Minute

// Updates finds a newer release on GitHub and replaces this app with it.
type Updates struct {
	updater *updater.Updater
	mu      sync.Mutex
	status  UpdateStatus
}

type UpdateStatus struct {
	Version string       `json:"version,omitempty"` // of the newer release
	Step    string       `json:"step,omitempty"`    // checking, downloading or restarting
	Part    float64      `json:"part"`              // of the download, from 0 to 1
	Checked *time.Time   `json:"checked,omitempty"`
	Error   *model.Error `json:"error,omitempty"`
}

// releases adds two things to the GitHub source of Wails: a release without a
// checksum is refused, and a download that stands still ends.
type releases struct {
	*github.Provider
	progress func(part float64)
}

func (r releases) Check(ctx context.Context, request updater.CheckRequest) (*updater.Release, error) {
	release, err := r.Provider.Check(ctx, request)
	if err == nil && release != nil && release.Verification == nil {
		return nil, errors.New("the release has no checksum for " + release.Artifact.Filename)
	}
	return release, err
}

func (r releases) Download(ctx context.Context, release *updater.Release, file io.Writer, progress func(written, total int64)) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	stall := time.AfterFunc(updateStall, func() { cancel(errors.New("the download stopped")) })
	defer stall.Stop()
	return r.Provider.Download(ctx, release, file, func(written, total int64) {
		stall.Reset(updateStall)
		progress(written, total)
		if total > 0 {
			r.progress(float64(written) / float64(total))
		}
	})
}

// NewUpdates uses the updater of the window system. api is the address of the
// GitHub API, empty for the real one.
func NewUpdates(u *updater.Updater, api string) (*Updates, error) {
	updates := &Updates{updater: u}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = 30 * time.Second
	source, err := github.New(github.Config{
		Repository: repository, ChecksumAsset: "SHA256SUMS", BaseURL: api,
		HTTPClient: &http.Client{Transport: transport},
	})
	if err != nil {
		return nil, err
	}
	return updates, u.Init(updater.Config{
		CurrentVersion: model.Version,
		Window:         updater.WindowNone, // the interface shows the progress itself
		Providers: []updater.Provider{releases{source, func(part float64) {
			updates.set(func(s *UpdateStatus) { s.Part = part })
		}}},
	})
}

func (u *Updates) Status() UpdateStatus {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.status
}

func (u *Updates) set(change func(*UpdateStatus)) {
	u.mu.Lock()
	defer u.mu.Unlock()
	change(&u.status)
}

// begin starts a step, unless another one runs.
func (u *Updates) begin(step string) bool {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.status.Step != "" {
		return false
	}
	u.status.Step, u.status.Part, u.status.Error = step, 0, nil
	return true
}

func (u *Updates) Check(ctx context.Context) error {
	if !u.begin("checking") {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	release, err := u.updater.Check(ctx)
	u.set(func(s *UpdateStatus) {
		s.Step = ""
		if err != nil {
			return
		}
		now := time.Now()
		s.Checked, s.Version = &now, ""
		if release != nil {
			s.Version = release.Version
		}
	})
	if err != nil {
		return model.Errorf("update_check", "%v", err)
	}
	return nil
}

// Install downloads the release that Check found and restarts the app with it.
// The status tells how far it is.
func (u *Updates) Install(app string) {
	if !u.begin("downloading") {
		return
	}
	err := replaceable(app)
	if err == nil {
		if err = u.updater.DownloadAndInstall(context.Background()); err != nil {
			err = model.Errorf("update_download", "%v", err)
		}
	}
	if err == nil {
		u.set(func(s *UpdateStatus) { s.Step = "restarting" })
		if err = u.updater.Restart(context.Background()); err == nil {
			return
		}
		err = model.Errorf("update_install", "%v", err)
	}
	log.Print("update: ", err)
	u.set(func(s *UpdateStatus) { s.Step, s.Error = "", model.AsError(err) })
}

// KeepChecking looks for a new release now and then. It compares clock times,
// because a timer stands still while the Mac sleeps.
func (u *Updates) KeepChecking() {
	var tried time.Time
	for ; ; time.Sleep(time.Minute) {
		checked := u.Status().Checked
		if time.Since(tried) < updateRetry || checked != nil && time.Since(checked.Round(0)) < updateEvery {
			continue
		}
		tried = time.Now().Round(0)
		if err := u.Check(context.Background()); err != nil {
			log.Print(err)
		}
	}
}

// replaceable finds out before the download whether the app can be replaced.
// macOS runs an app that was never moved out of Downloads from a read-only place.
func replaceable(app string) error {
	if !strings.HasSuffix(app, ".app") {
		return model.Errorf("update_place", "%s is not an app", app)
	}
	probe, err := os.MkdirTemp(filepath.Dir(app), ".masir-")
	if err != nil {
		return model.Errorf("update_place", "%v", err)
	}
	return os.Remove(probe)
}
