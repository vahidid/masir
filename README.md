# Masir (مسیر)

A macOS app that decides which app or site leaves through which exit: direct
internet, a custom DNS, a network card, or a VPN (V2Ray/Xray, OpenVPN,
FortiGate, OpenConnect). Each rule covers both the traffic and its DNS.

## Run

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
- `internal/importer`: links, subscriptions and .ovpn files
- `internal/macos`: app list, network cards, installing the service
- `frontend`: the interface (React)

To stop everything and remove the service: Settings, Remove service.

## License

GPL-3.0-or-later. Uses sing-box and Xray-core as libraries.

## Ready lists

`lists/sites.json` is the reference file for the lists of sanctioned, filtered and Iranian sites. Installed copies
read it from the `main` branch once a day. To publish a change:

1. Edit the file and set `version` to today's date (`2027-01-31`, then `2027-01-31.1` for a second change that day).
2. Run `go test ./lists`. It checks the form of the file and looks for duplicates.
3. Push to `main`.

An id never changes, because rules point to it. `tools/sites/probe.py` checks names from a connection in Iran.
The lists use data from [v2fly/domain-list-community](https://github.com/v2fly/domain-list-community)
and [doctor-dns](https://github.com/mehdi047/doctor-dns), both under the MIT licence.
