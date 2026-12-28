package engine

import (
	"bufio"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"masir/internal/importer"
	"masir/internal/model"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/wireguard-go/device"
)

// wireGuard knows whether the server of a WireGuard exit answers. The
// protocol has no sign-in and no connection: the only sign of life is the time
// of the last handshake, which repeats every two minutes.
type wireGuard struct {
	config *importer.WireGuard
	device *device.Device
	start  time.Time

	mu    sync.Mutex
	since time.Time
}

const (
	handshakeLife = 3 * time.Minute // a session ends after this time without a new one
	firstAnswer   = 15 * time.Second
)

// deviceOf reads the field "device" inside the WireGuard endpoint of sing-box,
// which has no function for it. TestWireGuard fails if a new version moves it.
func deviceOf(outbound adapter.Outbound) *device.Device {
	value := reflect.ValueOf(outbound)
	for _, name := range []string{"endpoint", "device"} {
		if value.Kind() != reflect.Pointer || value.IsNil() {
			return nil
		}
		if value = value.Elem().FieldByName(name); !value.IsValid() {
			return nil
		}
	}
	if value.Type() != reflect.TypeFor[*device.Device]() {
		return nil
	}
	return *(**device.Device)(unsafe.Pointer(value.UnsafeAddr())) // #nosec G103
}

func (w *wireGuard) lastHandshake() (last time.Time) {
	if w.device == nil {
		return last
	}
	text, err := w.device.IpcGet()
	if err != nil {
		return last
	}
	for lines := bufio.NewScanner(strings.NewReader(text)); lines.Scan(); {
		value, ok := strings.CutPrefix(lines.Text(), "last_handshake_time_sec=")
		if !ok {
			continue
		}
		if seconds, err := strconv.ParseInt(value, 10, 64); err == nil && seconds > 0 {
			if at := time.Unix(seconds, 0); at.After(last) {
				last = at
			}
		}
	}
	return last
}

func (w *wireGuard) live() model.ExitLive {
	w.mu.Lock()
	defer w.mu.Unlock()
	if last := w.lastHandshake(); time.Since(last) < handshakeLife {
		if w.since.IsZero() {
			w.since = last
		}
		return model.ExitLive{Status: model.StatusConnected}
	}
	w.since = time.Time{}
	if time.Since(w.start) < firstAnswer {
		return model.ExitLive{Status: model.StatusConnecting}
	}
	return model.ExitLive{Status: model.StatusError, Error: "timeout: the WireGuard server does not answer"}
}

func (w *wireGuard) info() tunnelInfo {
	w.mu.Lock()
	defer w.mu.Unlock()
	info := tunnelInfo{
		dns: w.config.DNS.IsValid(), networks: w.config.Address, domains: w.config.Domains,
		address: w.config.Address[0].Addr().String(), since: w.since,
	}
	for _, network := range w.config.Address {
		info.ipv6 = info.ipv6 || network.Addr().Is6()
	}
	return info
}
