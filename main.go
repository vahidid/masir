// Masir chooses the way out of the Mac for each app and site.
package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"

	"masir/internal/app"
	"masir/internal/macos"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/menubar.png
var menuBarIcon []byte

func main() {
	files, err := fs.Sub(assets, "frontend/dist")
	if err != nil {
		log.Fatal(err)
	}
	socket := macos.ServiceSocket
	if custom := os.Getenv("MASIR_SOCKET"); custom != "" { // for tests with a service that runs by hand
		socket = custom
	}

	var masir *application.App
	var updates *app.Updates
	var window *application.WebviewWindow
	show := func() {
		window.Show()
		window.Focus()
	}
	pick := func(app bool) func(string) (string, error) {
		return func(string) (string, error) {
			dialog := masir.Dialog.OpenFile().CanChooseFiles(true).AttachToWindow(window)
			if app {
				dialog.SetDirectory("/Applications").ShowHiddenFiles(true)
			} else {
				dialog.AddFilter("OpenVPN, WireGuard", "*.ovpn;*.conf")
			}
			return dialog.PromptForSingleSelection()
		}
	}
	backend := app.Handler(socket, app.Host{
		PickFile: pick(false), PickApp: pick(true),
		Show:    show,
		Quit:    func() { masir.Quit() },
		Copy:    func(text string) bool { return masir.Clipboard.SetText(text) },
		Updates: func() *app.Updates { return updates },
	})

	masir = application.New(application.Options{
		Name:        "Masir",
		Description: "Choose the way out for each app",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(files),
			Middleware: func(next http.Handler) http.Handler {
				return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if strings.HasPrefix(r.URL.Path, "/api/") || strings.HasPrefix(r.URL.Path, "/app/") {
						backend.ServeHTTP(w, r)
						return
					}
					next.ServeHTTP(w, r)
				})
			},
		},
		Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: false},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               "app.masir.desktop",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { show() },
		},
	})
	if updates, err = app.NewUpdates(masir.Updater, ""); err != nil {
		log.Fatal(err)
	}
	go updates.KeepChecking()
	masir.Menu.SetApplicationMenu(application.DefaultApplicationMenu())

	window = masir.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "main", Title: "Masir", URL: "/",
		Width: 1000, Height: 680, MinWidth: 860, MinHeight: 600,
		BackgroundColour: application.NewRGB(13, 17, 25),
		Mac:              application.MacWindow{TitleBar: application.MacTitleBarHiddenInset, InvisibleTitleBarHeight: 46},
	})
	// Closing the window keeps the app in the menu bar.
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		window.Hide()
		event.Cancel()
	})
	masir.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(*application.ApplicationEvent) { show() })

	popover := masir.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "tray", URL: "/?tray", Width: 320, Height: 420, Frameless: true, AlwaysOnTop: true, Hidden: true, DisableResize: true,
		HideOnFocusLost: true, HideOnEscape: true,
		BackgroundColour: application.NewRGB(13, 17, 25),
	})
	masir.SystemTray.New().SetTemplateIcon(menuBarIcon).AttachWindow(popover).WindowOffset(6)

	if err := masir.Run(); err != nil {
		log.Fatal(err)
	}
}
