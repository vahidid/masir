package model

import "testing"

func TestCleanSite(t *testing.T) {
	for in, want := range map[string]string{
		"https://www.GitHub.com/x?y": "github.com", "*.example.com": "example.com", ".example.com.": "example.com",
		"example.com:8443": "example.com", "www.com": "www.com", "10.1.2.3": "10.1.2.3", "10.1.2.3/16": "10.1.0.0/16",
		"http://10.1.2.3:80/": "10.1.2.3", "2001:db8::1": "2001:db8::1", "سایت.ایران": "سایت.ایران",
	} {
		if got, err := CleanSite(in); err != nil || got != want {
			t.Errorf("%q: %q %v, want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", " ", "*", "a b", "10.0.0.0/99", "10.0.0.0/8/1"} {
		if got, err := CleanSite(in); err == nil {
			t.Errorf("%q: %q, want an error", in, got)
		}
	}
}

func TestSecrets(t *testing.T) {
	stored := Exit{Name: "x", Kind: KindFortinet, Server: "s", Password: "p", TOTP: "k"}
	shown := stored.Redacted()
	if shown.Password != "" || shown.TOTP != "" || !shown.Has["password"] || shown.Has["link"] {
		t.Errorf("redacted: %+v", shown)
	}
	shown.Password = "new"
	shown.KeepSecrets(stored)
	if shown.Password != "new" || shown.TOTP != "k" {
		t.Errorf("kept: %+v", shown)
	}
}
