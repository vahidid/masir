// Package app serves the interface: it passes /api to the background service
// and answers /app itself, for everything that needs the user's session.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"masir/internal/importer"
	"masir/internal/macos"
	"masir/internal/model"

	"golang.org/x/net/publicsuffix"
)

// Host holds the functions of the window system.
type Host struct {
	PickFile func(title string) (string, error)
	PickApp  func(title string) (string, error)
	Show     func()
	Quit     func()
	Copy     func(text string) bool
	Updates  func() *Updates
}

func respond(w http.ResponseWriter, value any, err error) {
	w.Header().Set("Content-Type", "application/json")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		value = model.AsError(err)
	}
	_ = json.NewEncoder(w).Encode(value)
}

func Handler(socket string, host Host) http.Handler {
	transport := &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{Timeout: 2 * time.Second}).DialContext(ctx, "unix", socket)
	}}
	proxy := &httputil.ReverseProxy{
		Rewrite:   func(r *httputil.ProxyRequest) { r.SetURL(&url.URL{Scheme: "http", Host: "masir"}) },
		Transport: transport,
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			respond(w, nil, model.Errorf("service", "%v", err))
		},
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", proxy)

	mux.HandleFunc("GET /app/info", func(w http.ResponseWriter, r *http.Request) {
		respond(w, map[string]string{"version": model.Version, "service": serviceStatus(r.Context(), transport)}, nil)
	})
	mux.HandleFunc("POST /app/service/{action}", func(w http.ResponseWriter, r *http.Request) {
		var err error
		if r.PathValue("action") == "install" {
			if err = macos.InstallService("مسیر می‌خواهد سرویس پس‌زمینهٔ خود را نصب کند."); err == nil {
				err = waitForService(r.Context(), transport)
			}
		} else {
			err = macos.UninstallService("مسیر می‌خواهد سرویس پس‌زمینهٔ خود را حذف کند.")
		}
		respond(w, true, err)
	})
	mux.HandleFunc("GET /app/apps", func(w http.ResponseWriter, _ *http.Request) { respond(w, macos.Apps(), nil) })
	mux.HandleFunc("GET /app/cards", func(w http.ResponseWriter, _ *http.Request) { respond(w, macos.Cards(), nil) })
	mux.HandleFunc("GET /app/icon", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "max-age=86400")
		_, _ = w.Write(macos.Icon(r.URL.Query().Get("path")))
	})
	mux.HandleFunc("POST /app/pick-app", func(w http.ResponseWriter, _ *http.Request) {
		path, err := host.PickApp("")
		if err != nil || path == "" {
			respond(w, nil, err)
			return
		}
		respond(w, model.App{Name: strings.TrimSuffix(filepath.Base(path), ".app"), Path: path}, nil)
	})
	// The part of a host name that one owner has: rr3.googlevideo.com -> googlevideo.com.
	mux.HandleFunc("GET /app/site", func(w http.ResponseWriter, r *http.Request) {
		respond(w, wholeSite(r.URL.Query().Get("host")), nil)
	})
	mux.HandleFunc("POST /app/copy", func(w http.ResponseWriter, r *http.Request) {
		text, err := readText(r)
		if err == nil && !host.Copy(text) {
			err = errors.New("the clipboard did not accept the text")
		}
		respond(w, true, err)
	})
	mux.HandleFunc("POST /app/reveal", func(w http.ResponseWriter, r *http.Request) {
		path, err := readText(r)
		if err == nil && !filepath.IsAbs(path) {
			err = errors.New("the path must be absolute")
		}
		if err == nil {
			err = exec.CommandContext(r.Context(), "/usr/bin/open", "-R", path).Run()
		}
		respond(w, true, err)
	})
	mux.HandleFunc("POST /app/config", func(w http.ResponseWriter, _ *http.Request) {
		path, err := host.PickFile("")
		if err != nil || path == "" {
			respond(w, nil, err)
			return
		}
		result, err := ReadConfig(path)
		respond(w, result, err)
	})
	// The server of the NetBird app, if this Mac has it.
	mux.HandleFunc("GET /app/netbird", func(w http.ResponseWriter, r *http.Request) {
		respond(w, macos.NetBirdServer(r.Context()), nil)
	})
	mux.HandleFunc("POST /app/signin", func(w http.ResponseWriter, r *http.Request) {
		var request model.BrowserSignIn
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&request); err != nil {
			respond(w, nil, err)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
		defer cancel()
		answer, err := macos.SignIn(ctx, request, "Masir")
		respond(w, answer, err)
	})
	mux.HandleFunc("GET /app/update", func(w http.ResponseWriter, _ *http.Request) { respond(w, host.Updates().Status(), nil) })
	mux.HandleFunc("POST /app/update/check", func(w http.ResponseWriter, r *http.Request) {
		err := host.Updates().Check(r.Context())
		respond(w, host.Updates().Status(), err)
	})
	mux.HandleFunc("POST /app/update/install", func(w http.ResponseWriter, _ *http.Request) {
		go host.Updates().Install(macos.AppPath())
		respond(w, true, nil)
	})
	mux.HandleFunc("GET /app/login-item", func(w http.ResponseWriter, _ *http.Request) { respond(w, macos.LoginItem(), nil) })
	mux.HandleFunc("PUT /app/login-item", func(w http.ResponseWriter, r *http.Request) {
		var on bool
		err := json.NewDecoder(io.LimitReader(r.Body, 16)).Decode(&on)
		if err == nil {
			err = macos.SetLoginItem(on)
		}
		respond(w, macos.LoginItem(), err)
	})
	mux.HandleFunc("POST /app/show", func(w http.ResponseWriter, _ *http.Request) { host.Show(); respond(w, true, nil) })
	mux.HandleFunc("POST /app/quit", func(w http.ResponseWriter, _ *http.Request) { respond(w, true, nil); host.Quit() })
	return mux
}

func readText(r *http.Request) (text string, err error) {
	err = json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&text)
	return text, err
}

func wholeSite(host string) string {
	if _, err := netip.ParseAddr(host); err == nil {
		return host
	}
	if site, err := publicsuffix.EffectiveTLDPlusOne(host); err == nil {
		return site
	}
	return host
}

func serviceVersion(ctx context.Context, transport http.RoundTripper) string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://masir/api/state", nil)
	if err != nil {
		return ""
	}
	response, err := transport.RoundTrip(request)
	if err != nil {
		return ""
	}
	defer response.Body.Close()
	var body struct{ Version string }
	_ = json.NewDecoder(response.Body).Decode(&body)
	return body.Version
}

func serviceStatus(ctx context.Context, transport http.RoundTripper) string {
	switch version := serviceVersion(ctx, transport); {
	case version == model.Version:
		return "ok"
	case version != "":
		return "old"
	case macos.ServiceInstalled():
		return "stopped"
	}
	return "missing"
}

func waitForService(ctx context.Context, transport http.RoundTripper) error {
	for range 40 {
		if serviceVersion(ctx, transport) == model.Version {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return model.Errorf("install_failed", "the service did not start; see /Library/Logs/Masir.log")
}

// VPNFile is an .ovpn or .conf file with everything it needs inside.
type VPNFile struct {
	Name   string `json:"name"`
	Config string `json:"config"`
	importer.FileInfo
}

// ReadConfig reads the file and the keys next to it with the rights of the user,
// not with the rights of the service.
func ReadConfig(path string) (*VPNFile, error) {
	raw, err := readSmall(path)
	if err != nil {
		return nil, err
	}
	config, err := importer.InlineOVPN(string(raw), func(name string) ([]byte, error) {
		if !filepath.IsAbs(name) {
			name = filepath.Join(filepath.Dir(path), name)
		}
		return readSmall(name)
	})
	if err != nil {
		return nil, err
	}
	info, err := importer.Inspect(config)
	if err != nil {
		return nil, err
	}
	return &VPNFile{Name: filepath.Base(path), Config: config, FileInfo: info}, nil
}

func readSmall(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 1<<20+1))
	if err == nil && len(raw) > 1<<20 {
		err = model.Errorf("ovpn_invalid", "the file is too large")
	}
	return raw, err
}
