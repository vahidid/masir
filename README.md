# Masir (مسیر)

A macOS app that decides which app or site leaves through which exit: direct
internet, a custom DNS, a network card, or a VPN (V2Ray/Xray, OpenVPN,
FortiGate, OpenConnect, WireGuard, NetBird). Each rule covers both the traffic and its DNS.

## Install

Needs macOS 13 or newer.

1. Download the zip from the [latest release](https://github.com/vahidid/masir/releases/latest): `darwin-arm64` for
   Apple silicon (M1 and newer), `darwin-amd64` for Intel.
2. Open it and move Masir to the Applications folder.
3. Open Masir. The app has no Apple Developer signature, so macOS stops it the first time. Go to System Settings,
   Privacy & Security, and choose Open Anyway.

After that Masir looks for new releases by itself, twice a day, and updates from Settings.

## Build

    make app    # builds dist/Masir.app
    make run    # builds and opens it
    make test   # vet, tests, type check
    make dev    # interface in a browser, no system changes

Needs Go 1.27, Node 22 and the Xcode command line tools.

## Parts

- `main.go`, `internal/app`: the window and the menu bar item (Wails), runs as the user
- `cmd/masird`, `internal/daemon`: the background service, runs as root, settings and secrets in
  `/Library/Application Support/Masir` (readable by root only)
- `internal/engine`: exits, rules, traffic counters
- `internal/importer`: links, subscriptions, .ovpn and WireGuard .conf files
- `netbird`: the NetBird client, a program and Go module of its own that the service starts for each NetBird
  exit. It runs without administrator rights
- `internal/macos`: app list, network cards, installing the service
- `frontend`: the interface (React)

To stop everything and remove the service: Settings, Remove service.

## Publish a version

1. Change `Version` in `internal/model/model.go` and push it to `main`.
2. `git tag v$(make -s version) && git push origin v$(make -s version)`

The workflow `.github/workflows/release.yml` tests the code, builds the app for both processors and publishes it with
a `SHA256SUMS` file. The app refuses a download that does not match that file. `make release` builds the same files here.

## License

GPL-3.0-or-later. Uses sing-box, Xray-core and the NetBird client (BSD-3-Clause) as libraries.

## Ready lists

`lists/sites.json` is the reference file for the lists of sanctioned, filtered and Iranian sites. Installed copies
read it from the `main` branch once a day. To publish a change:

1. Edit the file and set `version` to today's date (`2027-01-31`, then `2027-01-31.1` for a second change that day).
2. Run `go test ./lists`. It checks the form of the file and looks for duplicates.
3. Push to `main`.

An id never changes, because rules point to it. `tools/sites/probe.py` checks names from a connection in Iran.
The lists use data from [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community)
and [doctor-dns](https://github.com/mehdi047/doctor-dns), both under the MIT licence.
