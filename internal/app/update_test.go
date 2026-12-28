package app

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"masir/internal/model"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

type noHost struct{}

func (noHost) Emit(string, ...any) bool                              { return true }
func (noHost) OnEvent(string, func(any)) func()                      { return func() {} }
func (noHost) OpenWindow(updater.WindowOptions) updater.WindowHandle { return nil }
func (noHost) Quit()                                                 {}

// gitHub answers like the releases API, with one release.
func gitHub(t *testing.T, tag string, sums func(name string, file []byte) string, download http.HandlerFunc) *Updates {
	var file bytes.Buffer
	archive := zip.NewWriter(&file)
	part, _ := archive.Create("Masir.app/Contents/MacOS/Masir")
	_, _ = part.Write([]byte("new"))
	_ = archive.Close()
	name := "Masir-" + tag + "-" + runtime.GOOS + "-" + runtime.GOARCH + ".zip"
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	mux.HandleFunc("/repos/"+repository+"/releases/latest", func(w http.ResponseWriter, _ *http.Request) {
		assets := []map[string]any{
			{"id": 1, "name": "Masir-" + tag + "-" + runtime.GOOS + "-other.zip", "url": server.URL + "/other"},
			{"id": 2, "name": name, "size": file.Len(), "url": server.URL + "/file"},
		}
		if sums != nil {
			assets = append(assets, map[string]any{"id": 3, "name": "SHA256SUMS", "url": server.URL + "/sums"})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "assets": assets})
	})
	mux.HandleFunc("/sums", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, sums(name, file.Bytes())) })
	mux.HandleFunc("/file", func(w http.ResponseWriter, r *http.Request) {
		if download != nil {
			download(w, r)
			return
		}
		_, _ = w.Write(file.Bytes())
	})
	updates, err := NewUpdates(updater.New(noHost{}), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	return updates
}

func rightSum(name string, file []byte) string {
	return fmt.Sprintf("%x  %s\n", sha256.Sum256(file), name)
}

func TestUpdate(t *testing.T) {
	updates := gitHub(t, "v99.0.0", rightSum, nil)
	if err := updates.Check(t.Context()); err != nil || updates.Status().Version != "99.0.0" {
		t.Fatalf("%v, %+v", err, updates.Status())
	}
	if err := updates.updater.DownloadAndInstall(t.Context()); err != nil {
		t.Fatal(err)
	}
	app := updates.updater.DownloadedPath()
	defer os.RemoveAll(filepath.Dir(app))
	program, err := os.ReadFile(filepath.Join(app, "Contents/MacOS/Masir"))
	if err != nil || string(program) != "new" || filepath.Base(app) != "Masir.app" || updates.Status().Part != 1 {
		t.Fatalf("%s: %q, %v, %+v", app, program, err, updates.Status())
	}
}

func TestSameVersion(t *testing.T) {
	updates := gitHub(t, "v"+model.Version, rightSum, nil)
	if err := updates.Check(t.Context()); err != nil || updates.Status().Version != "" || updates.Status().Checked == nil {
		t.Fatalf("%v, %+v", err, updates.Status())
	}
}

func TestReleaseWithoutChecksum(t *testing.T) {
	for name, sums := range map[string]func(string, []byte) string{
		"no file": nil,
		"no line": func(string, []byte) string { return "00  other.zip\n" },
	} {
		updates := gitHub(t, "v99.0.0", sums, nil)
		if err := updates.Check(context.Background()); err == nil || updates.Status().Version != "" {
			t.Errorf("%s: accepted, %+v", name, updates.Status())
		}
	}
}

func TestFailedUpdate(t *testing.T) {
	updateStall = 50 * time.Millisecond
	defer func() { updateStall = time.Minute }()
	app := filepath.Join(t.TempDir(), "Masir.app")
	wrong := func(name string, _ []byte) string { return strings.Repeat("0", 64) + "  " + name + "\n" }
	stuck := func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("PK"))
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}
	for name, test := range map[string]struct {
		app, code string
		sums      func(string, []byte) string
		download  http.HandlerFunc
	}{
		"wrong checksum": {app, "update_download", wrong, nil},
		"stuck":          {app, "update_download", rightSum, stuck},
		"not an app":     {"/usr/bin/true", "update_place", rightSum, nil},
		"read-only":      {"/System/Masir.app", "update_place", rightSum, nil},
	} {
		updates := gitHub(t, "v99.0.0", test.sums, test.download)
		if err := updates.Check(t.Context()); err != nil {
			t.Fatal(name, err)
		}
		updates.Install(test.app)
		if status := updates.Status(); status.Error == nil || status.Error.Code != test.code || status.Step != "" || status.Version == "" {
			t.Errorf("%s: %+v", name, status)
		}
	}
}
