// Package macos holds everything that depends on macOS. A Windows version
// needs its own package with the same functions.
package macos

/*
#cgo CFLAGS: -x objective-c -fno-objc-arc -Wno-deprecated-declarations
#cgo LDFLAGS: -framework Cocoa -framework WebKit -framework ServiceManagement
#include <stdlib.h>
#include "native.h"
*/
import "C"

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/cgo"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"masir/internal/model"
)

var (
	iconsMu sync.Mutex
	icons   = map[string][]byte{}
)

// Icon returns the PNG icon of an app or program.
func Icon(path string) []byte {
	iconsMu.Lock()
	defer iconsMu.Unlock()
	if icon, ok := icons[path]; ok {
		return icon
	}
	text := C.CString(path)
	defer C.free(unsafe.Pointer(text))
	var length C.int
	data := C.masir_icon_png(text, 64, &length)
	if data == nil {
		return nil
	}
	defer C.free(data)
	icons[path] = C.GoBytes(data, length)
	return icons[path]
}

func displayName(path string) string {
	text := C.CString(path)
	defer C.free(unsafe.Pointer(text))
	name := C.masir_display_name(text)
	defer C.free(unsafe.Pointer(name))
	return strings.TrimSuffix(C.GoString(name), ".app")
}

// Apps lists the installed applications.
func Apps() []model.App {
	home, _ := os.UserHomeDir()
	var apps []model.App
	for _, root := range []string{"/Applications", "/System/Applications", filepath.Join(home, "Applications")} {
		for _, pattern := range []string{"*.app", "*/*.app"} {
			paths, _ := filepath.Glob(filepath.Join(root, pattern))
			for _, path := range paths {
				if strings.Contains(strings.TrimPrefix(path, root), ".app/") {
					continue // a helper inside another app
				}
				if isBrowserShortcut(path) {
					continue // its traffic belongs to the browser, so a rule for it would never match
				}
				apps = append(apps, model.App{Name: displayName(path), Path: path})
			}
		}
	}
	slices.SortFunc(apps, func(a, b model.App) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return apps
}

// isBrowserShortcut finds sites that Chrome or Edge installed as an app.
func isBrowserShortcut(path string) bool {
	info, err := os.ReadFile(filepath.Join(path, "Contents", "Info.plist"))
	return err == nil && bytes.Contains(info, []byte("CrAppModeShortcutID"))
}

// Card is one network card that can carry traffic now.
type Card struct {
	Name   string `json:"name"`
	Device string `json:"device"`
}

func Cards() []Card {
	cards := []Card{}
	output, err := exec.Command("/usr/sbin/networksetup", "-listallhardwareports").Output()
	if err != nil {
		return cards
	}
	name := ""
	for line := range strings.Lines(string(output)) {
		if value, ok := strings.CutPrefix(line, "Hardware Port: "); ok {
			name = strings.TrimSpace(value)
		}
		device, ok := strings.CutPrefix(line, "Device: ")
		if !ok {
			continue
		}
		device = strings.TrimSpace(device)
		if hasAddress(device) {
			cards = append(cards, Card{Name: name, Device: device})
		}
	}
	return cards
}

func hasAddress(device string) bool {
	card, err := net.InterfaceByName(device)
	if err != nil || card.Flags&net.FlagUp == 0 {
		return false
	}
	addresses, _ := card.Addrs()
	return slices.ContainsFunc(addresses, func(address net.Addr) bool {
		network, ok := address.(*net.IPNet)
		return ok && network.IP.IsGlobalUnicast()
	})
}

// NetBirdServer asks the installed NetBird app for the address of its server.
func NetBirdServer(ctx context.Context) string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	for _, path := range []string{"/usr/local/bin/netbird", "/opt/homebrew/bin/netbird", "/Applications/NetBird.app/Contents/MacOS/netbird"} {
		output, err := exec.CommandContext(ctx, path, "status", "--json").Output()
		if err != nil {
			continue
		}
		var status struct{ Management struct{ URL string } }
		if json.Unmarshal(output, &status) == nil {
			return status.Management.URL
		}
	}
	return ""
}

// AppPath is the folder of the running app, or its program when it is not in an app.
func AppPath() string {
	path, _ := os.Executable()
	if app, _, ok := strings.Cut(path, ".app/Contents/"); ok {
		return app + ".app"
	}
	return path
}

func LoginItem() bool { return C.masir_login_item(-1) == 1 }

func SetLoginItem(on bool) error {
	change := C.int(0)
	if on {
		change = 1
	}
	if C.masir_login_item(change) < 0 {
		return model.Errorf("login_item", "macOS did not accept the change")
	}
	return nil
}

// Open shows a web page in the default browser.
func Open(address string) error {
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return model.Errorf("url_invalid", "this address cannot be opened")
	}
	return exec.Command("/usr/bin/open", u.String()).Run()
}

// SignIn runs a company sign-in page and returns what the VPN needs from it.
func SignIn(ctx context.Context, request model.BrowserSignIn, title string) (model.ChallengeAnswer, error) {
	if u, err := url.Parse(request.URL); err != nil || u.Scheme != "https" {
		return model.ChallengeAnswer{}, model.Errorf("url_invalid", "the sign-in page is not secure")
	}
	if request.Callback {
		return signInCallback(ctx, request)
	}
	if request.FinalURL == "" { // the page itself completes the sign-in
		return model.ChallengeAnswer{}, Open(request.URL)
	}
	raw, err := json.Marshal(request)
	if err != nil {
		return model.ChallengeAnswer{}, err
	}
	result := make(chan string, 1)
	handle := cgo.NewHandle(result)
	body, name := C.CString(string(raw)), C.CString(title)
	defer C.free(unsafe.Pointer(body))
	defer C.free(unsafe.Pointer(name))
	C.masir_sign_in(body, name, C.uintptr_t(handle))
	// The window owns the handle until it closes.
	select {
	case <-ctx.Done():
		return model.ChallengeAnswer{}, ctx.Err()
	case text := <-result:
		var answer model.ChallengeAnswer
		if err := json.Unmarshal([]byte(text), &answer); err != nil {
			return answer, err
		}
		if len(answer.Cookies) == 0 {
			return answer, model.Errorf("signin_closed", "the sign-in window was closed")
		}
		return answer, nil
	}
}

//export masirSignInDone
func masirSignInDone(handle C.uintptr_t, text *C.char) {
	h := cgo.Handle(handle)
	h.Value().(chan string) <- C.GoString(text)
	h.Delete()
}

// fortinetCallback is the fixed local address that FortiGate returns to after
// a SAML sign-in.
const fortinetCallback = "127.0.0.1:8020"

func signInCallback(ctx context.Context, request model.BrowserSignIn) (model.ChallengeAnswer, error) {
	listener, err := net.Listen("tcp4", fortinetCallback)
	if err != nil {
		return model.ChallengeAnswer{}, model.Errorf("signin_port", "another VPN app uses port 8020; close it and try again")
	}
	found := make(chan string, 1)
	server := &http.Server{ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		if r.URL.Path != "/" || id == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><meta charset="utf-8"><title>Masir</title><body style="font:16px system-ui;display:grid;place-items:center;height:90vh"><p dir="auto">ورود انجام شد. این صفحه را ببند. / Signed in. You can close this page.</p>`)
		select {
		case found <- "http://" + fortinetCallback + "/?id=" + url.QueryEscape(id):
		default:
		}
	})}
	go func() { _ = server.Serve(listener) }()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		_ = server.Shutdown(ctx)
	}()
	if err := Open(request.URL); err != nil {
		return model.ChallengeAnswer{}, err
	}
	select {
	case <-ctx.Done():
		return model.ChallengeAnswer{}, model.Errorf("signin_closed", "the sign-in did not finish")
	case address := <-found:
		return model.ChallengeAnswer{FinalURL: address}, nil
	}
}

// Service installation. Everything runs in one administrator prompt.
const (
	serviceLabel = "app.masir.service"
	// The name must not end in ".service": macOS takes such a file for a Services
	// bundle and kills it, whoever signed it.
	serviceBinary = "/Library/PrivilegedHelperTools/app.masir.helper"
	netbirdBinary = "/Library/PrivilegedHelperTools/app.masir.netbird"
	oldBinary     = "/Library/PrivilegedHelperTools/app.masir.service"
	servicePlist  = "/Library/LaunchDaemons/app.masir.service.plist"
	ServiceSocket = "/var/run/masir.sock"

	exitBlocked = 77
)

func quote(text string) string { return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'" }

func plist(uid int) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>` + serviceLabel + `</string>
<key>ProgramArguments</key><array><string>` + serviceBinary + `</string><string>-uid</string><string>` + strconv.Itoa(uid) + `</string></array>
<key>RunAtLoad</key><true/>
<key>KeepAlive</key><true/>
<key>StandardErrorPath</key><string>/Library/Logs/Masir.log</string>
</dict></plist>
`
}

func installScript(source string, uid int) string {
	return strings.Join([]string{
		"set -e",
		"mkdir -p /Library/PrivilegedHelperTools",
		"launchctl bootout system/" + serviceLabel + " 2>/dev/null || true",
		"rm -f " + oldBinary,
		"install -o root -g wheel -m 755 " + quote(source) + " " + serviceBinary + ".new",
		"mv -f " + serviceBinary + ".new " + serviceBinary,
		"install -o root -g wheel -m 755 " + quote(filepath.Join(filepath.Dir(source), filepath.Base(netbirdBinary))) + " " + netbirdBinary + ".new",
		"mv -f " + netbirdBinary + ".new " + netbirdBinary,
		// A copy of a file from the internet is quarantined like the file itself, and macOS never starts such a
		// service. The user has already allowed the app and gives the administrator password for this.
		"xattr -d com.apple.quarantine " + serviceBinary + " " + netbirdBinary + " 2>/dev/null || true",
		// Gatekeeper kills a program it rejects. Without this check launchd would start it again every 10 seconds.
		serviceBinary + " -version >/dev/null 2>&1 || { rm -f " + servicePlist + "; exit " + strconv.Itoa(exitBlocked) + "; }",
		"printf %s " + quote(plist(uid)) + " > " + servicePlist,
		"chown root:wheel " + servicePlist,
		"chmod 644 " + servicePlist,
		// bootout returns before the old process ends
		"for i in 1 2 3 4 5; do launchctl bootstrap system " + servicePlist + " && exit 0; sleep 1; done; exit 1",
	}, "\n")
}

func uninstallScript() string {
	return strings.Join([]string{
		"launchctl bootout system/" + serviceLabel + " 2>/dev/null || true",
		"rm -f " + servicePlist + " " + serviceBinary + " " + netbirdBinary + " " + oldBinary + " " + ServiceSocket,
	}, "\n")
}

func asAdministrator(script, prompt string) error {
	// AppleScript strings need \ and " escaped.
	escape := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	source := `do shell script "` + escape.Replace(script) + `" with administrator privileges with prompt "` + escape.Replace(prompt) + `"`
	output, err := exec.Command("/usr/bin/osascript", "-e", source).CombinedOutput()
	if err == nil {
		return nil
	}
	if strings.Contains(string(output), "-128") {
		return model.Errorf("cancelled", "cancelled")
	}
	// osascript ends its message with the exit status of the script in parentheses
	if strings.HasSuffix(strings.TrimSpace(string(output)), "("+strconv.Itoa(exitBlocked)+")") {
		return model.Errorf("service_blocked", "Gatekeeper rejected %s", serviceBinary)
	}
	return model.Errorf("install_failed", "%s", strings.TrimSpace(string(output)))
}

// InstallService copies the service next to this app into the system.
func InstallService(prompt string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	source := filepath.Join(filepath.Dir(executable), "masird")
	if _, err := os.Stat(source); err != nil {
		return errors.New("the service is missing from the app")
	}
	return asAdministrator(installScript(source, os.Getuid()), prompt)
}

func UninstallService(prompt string) error { return asAdministrator(uninstallScript(), prompt) }

func ServiceInstalled() bool {
	_, err := os.Stat(servicePlist)
	return err == nil
}
