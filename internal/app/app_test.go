package app

import "testing"

func TestWholeSite(t *testing.T) {
	for host, want := range map[string]string{
		"rr3---sn-x.googlevideo.com": "googlevideo.com",
		"www.bbc.co.uk":              "bbc.co.uk",
		"panel.company.co.ir":        "company.co.ir",
		"me.github.io":               "me.github.io",
		"10.1.2.3":                   "10.1.2.3",
		"2001:db8::1":                "2001:db8::1",
		"printer":                    "printer",
	} {
		if got := wholeSite(host); got != want {
			t.Errorf("%s: %s, want %s", host, got, want)
		}
	}
}
