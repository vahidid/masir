package lists

import (
	"encoding/json"
	"strings"
	"testing"
)

// The file in the repository goes to every installed copy, so it must be right.
func TestFile(t *testing.T) {
	var source File
	if err := json.Unmarshal(builtIn, &source); err != nil {
		t.Fatal(err)
	}
	file, err := Parse(builtIn)
	if err != nil {
		t.Fatal(err)
	}
	owner := map[string]string{}
	for i, list := range file.Lists {
		inList := map[string]bool{}
		for j, site := range list.Sites {
			if written := source.Lists[i].Sites[j]; written != site {
				t.Errorf("%s: write %s as %s", list.ID, written, site)
			}
			if other, ok := owner[site]; ok {
				t.Errorf("%s is in %s and in %s", site, other, list.ID)
			}
			owner[site], inList[site] = list.ID, true
		}
		for _, site := range list.Sites {
			for rest := site; !strings.Contains(site, "/"); {
				_, parent, ok := strings.Cut(rest, ".")
				if !ok {
					break
				}
				if inList[parent] {
					t.Errorf("%s: %s already covers %s", list.ID, parent, site)
				}
				rest = parent
			}
		}
	}
}

func TestParseRefuses(t *testing.T) {
	const list = `{"id":"a","name":{"fa":"x","en":"x"},"sites":["a.com"]}`
	good := func(lists string) string { return `{"format":1,"version":"2027-01-01","lists":[` + lists + `]}` }
	if _, err := Parse([]byte(good(list))); err != nil {
		t.Fatal(err)
	}
	for name, raw := range map[string]string{
		"a web page":     "<html>",
		"no lists":       good(""),
		"same id":        good(list + "," + list),
		"new format":     strings.Replace(good(list), `"format":1`, `"format":2`, 1),
		"no version":     strings.Replace(good(list), "2027-01-01", "latest", 1),
		"wrong site":     good(strings.Replace(list, "a.com", "a b", 1)),
		"empty list":     good(strings.Replace(list, `"a.com"`, "", 1)),
		"foreign exit":   good(strings.Replace(list, `"id"`, `"exit":"my-vpn","id"`, 1)),
		"path in the id": good(strings.Replace(list, `"id":"a"`, `"id":"../a"`, 1)),
	} {
		if _, err := Parse([]byte(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
