package importer

import (
	"encoding/base64"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"masir/internal/model"
)

// WireGuard is a .conf file in the form that the engine needs.
type WireGuard struct {
	Options  map[string]any
	Address  []netip.Prefix // of this Mac in the tunnel
	Allowed  []netip.Prefix // what the tunnel carries
	DNS      netip.Addr
	Domains  []string // search domains: names that only the DNS of the tunnel knows
	Endpoint string
}

// amnezia are the options of AmneziaWG, a changed protocol that a WireGuard
// engine cannot speak.
var amnezia = []string{"jc", "jmin", "jmax", "s1", "s2", "s3", "s4", "h1", "h2", "h3", "h4", "i1", "i2", "i3", "i4", "i5"}

func isWireGuard(text string) bool { return strings.Contains(strings.ToLower(text), "[interface]") }

// ReadWireGuard reads the file of wg-quick. It ignores what belongs to the
// Mac and not to the tunnel: scripts, tables and marks.
func ReadWireGuard(text string) (*WireGuard, error) {
	invalid := func(format string, args ...any) error { return model.Errorf("wg_invalid", format, args...) }
	result := &WireGuard{Options: map[string]any{}}
	var peers []map[string]any
	section := ""
	number := 0
	for line := range strings.Lines(strings.TrimPrefix(text, "\ufeff")) {
		number++
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		if line == "" || line[0] == ';' {
			continue
		}
		if line[0] == '[' {
			section = strings.ToLower(line)
			switch section {
			case "[interface]":
			case "[peer]":
				// Keeps the way through the router open, and shows whether the server answers.
				peers = append(peers, map[string]any{"persistent_keepalive_interval": 25})
			default:
				return nil, invalid("line %d: unknown part %s", number, line)
			}
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		if !ok || section == "" {
			return nil, invalid("line %d is not an option", number)
		}
		if slices.Contains(amnezia, key) {
			return nil, model.Errorf("wg_amnezia", "AmneziaWG is not supported")
		}
		var err error
		if section == "[interface]" {
			err = result.setInterface(key, value)
		} else {
			err = result.setPeer(peers[len(peers)-1], key, value)
		}
		if err != nil {
			return nil, invalid("line %d: %v", number, err)
		}
	}
	if result.Options["private_key"] == nil || len(result.Address) == 0 || len(peers) == 0 {
		return nil, invalid("the private key, the address or the server is missing")
	}
	for _, peer := range peers {
		if allowed, _ := peer["allowed_ips"].([]netip.Prefix); peer["public_key"] == nil || len(allowed) == 0 {
			return nil, invalid("the public key or AllowedIPs of the server is missing")
		}
	}
	if result.Endpoint == "" {
		return nil, invalid("the address of the server is missing")
	}
	result.Options["address"], result.Options["peers"] = result.Address, peers
	return result, nil
}

func (w *WireGuard) setInterface(key, value string) (err error) {
	switch key {
	case "privatekey":
		w.Options["private_key"], err = wireGuardKey(value)
	case "address":
		var address []netip.Prefix
		address, err = prefixes(value)
		w.Address = append(w.Address, address...)
	case "mtu":
		w.Options["mtu"], err = strconv.ParseUint(value, 10, 16)
	case "dns":
		for _, part := range items(value) {
			if address, err := netip.ParseAddr(part); err != nil {
				w.Domains = append(w.Domains, strings.ToLower(strings.Trim(part, ".~")))
			} else if !w.DNS.IsValid() {
				w.DNS = address
			}
		}
	}
	return err
}

func (w *WireGuard) setPeer(peer map[string]any, key, value string) (err error) {
	switch key {
	case "publickey":
		peer["public_key"], err = wireGuardKey(value)
	case "presharedkey":
		peer["pre_shared_key"], err = wireGuardKey(value)
	case "allowedips":
		var allowed []netip.Prefix
		allowed, err = prefixes(value)
		w.Allowed = append(w.Allowed, allowed...)
		before, _ := peer["allowed_ips"].([]netip.Prefix)
		peer["allowed_ips"] = append(before, allowed...)
	case "persistentkeepalive":
		if value == "off" || value == "0" {
			break
		}
		peer["persistent_keepalive_interval"], err = strconv.ParseUint(value, 10, 16)
	case "endpoint":
		host, port, splitErr := net.SplitHostPort(value)
		if splitErr != nil {
			return splitErr
		}
		peer["address"] = host
		peer["port"], err = strconv.ParseUint(port, 10, 16)
		if w.Endpoint == "" {
			w.Endpoint = value
		}
	case "reserved": // Cloudflare WARP
		var reserved []uint64
		for _, part := range items(value) {
			number, err := strconv.ParseUint(part, 10, 8)
			if err != nil {
				return err
			}
			reserved = append(reserved, number)
		}
		peer["reserved"] = reserved
	}
	return err
}

func items(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' })
}

func wireGuardKey(value string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(value)
	if err == nil && len(raw) != 32 {
		err = base64.CorruptInputError(len(raw))
	}
	return value, err
}

func prefixes(value string) ([]netip.Prefix, error) {
	var result []netip.Prefix
	for _, part := range items(value) {
		prefix, err := netip.ParsePrefix(part)
		if err != nil {
			address, addressErr := netip.ParseAddr(part)
			if addressErr != nil {
				return nil, err
			}
			prefix = netip.PrefixFrom(address, address.BitLen())
		}
		result = append(result, prefix)
	}
	return result, nil
}
