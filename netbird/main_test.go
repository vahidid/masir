package main

import (
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSortRoutes(t *testing.T) {
	networks, names := sortRoutes([]string{"100.90.0.5/16", "10.1.2.0/24", "10.1.2.0/24", "*.Corp.example, git.example.com"})
	if !slices.Equal(networks, []string{"10.1.2.0/24", "100.90.0.0/16"}) {
		t.Error(networks)
	}
	if got := clean(append(names, "git.example.com.", "local", "")); !slices.Equal(got, []string{"corp.example", "git.example.com"}) {
		t.Error(got)
	}
}

func TestNeedsSignIn(t *testing.T) {
	expired := fmt.Errorf("login: %w", status.Error(codes.PermissionDenied, "peer login has expired"))
	if !needsSignIn(expired) || message(expired) != "login: peer login has expired" {
		t.Error(message(expired))
	}
	for _, err := range []error{errors.New("timeout"), status.Error(codes.Unavailable, "down"), nil} {
		if needsSignIn(err) {
			t.Error(err)
		}
	}
}

func TestServersFor(t *testing.T) {
	one, two, all := netip.MustParseAddrPort("100.90.0.1:5353"), netip.MustParseAddrPort("10.1.1.1:53"), netip.MustParseAddrPort("8.8.8.8:53")
	networks := []string{"0.0.0.0/0", "10.1.0.0/16", "100.90.0.0/16"}
	if got := insideServers([]netip.AddrPort{one, two, all}, networks); !slices.Equal(got, []netip.AddrPort{one, two}) {
		t.Error(got)
	}
	c := &current{}
	c.setDNS([]nameServers{{[]string{"corp.example"}, []netip.AddrPort{one}}, {[]string{"git.corp.example"}, []netip.AddrPort{two}}})
	for name, want := range map[string][]netip.AddrPort{"Meta.corp.example.": {one}, "git.corp.example": {two}, "notcorp.example": nil} {
		if got := c.serversFor(name); !slices.Equal(got, want) {
			t.Errorf("%s: %v", name, got)
		}
	}
	c.setDNS([]nameServers{{nil, []netip.AddrPort{two}}, {[]string{"corp.example"}, []netip.AddrPort{one}}})
	if got := c.serversFor("other.example"); !slices.Equal(got, []netip.AddrPort{two}) {
		t.Error(got)
	}
	if got := c.serversFor("corp.example"); !slices.Equal(got, []netip.AddrPort{one}) {
		t.Error(got)
	}
}
