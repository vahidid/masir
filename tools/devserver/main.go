// Command devserver shows the interface in a normal browser, for design work
// and tests. It is not part of the app.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"masir/internal/app"
	"masir/internal/macos"
)

func main() {
	socket := flag.String("socket", macos.ServiceSocket, "service socket")
	ovpn := flag.String("ovpn", "", "file that the file picker returns")
	flag.Parse()
	backend := app.Handler(*socket, app.Host{
		PickFile: func(string) (string, error) { return *ovpn, nil },
		PickApp:  func(string) (string, error) { return "/usr/bin/curl", nil },
		Show:     func() {}, Quit: func() {},
		Copy: func(string) bool { return true },
	})
	files := http.FileServerFS(os.DirFS("frontend/dist"))
	server := &http.Server{Addr: "127.0.0.1:29880", ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Only this page may use the service, not other sites in the browser.
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" || r.Host != "127.0.0.1:29880" {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/app/") {
			backend.ServeHTTP(w, r)
			return
		}
		files.ServeHTTP(w, r)
	})}
	log.Fatal(server.ListenAndServe())
}
