// Package lists holds the ready lists of sites for rules. The program carries
// a copy of sites.json, and the service reads newer ones from the repository.
package lists

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"

	"masir/internal/model"
)

// Sources of the newest file, in the order to try.
var Sources = []string{
	"https://raw.githubusercontent.com/vahidid/masir/main/lists/sites.json",
	"https://cdn.jsdelivr.net/gh/vahidid/masir@main/lists/sites.json",
}

// MaxSize of the file in bytes.
const MaxSize = 4 << 20

const maxSites = 50_000

//go:embed sites.json
var builtIn []byte

type List struct {
	ID    string            `json:"id"`
	Group string            `json:"group"` // sanctioned, filtered or other
	Name  map[string]string `json:"name"`  // by language: fa, en
	About []string          `json:"about"` // some well-known names in the list
	// Exit is the only exit that makes sense for this list: direct or block.
	Exit  string   `json:"exit,omitempty"`
	Sites []string `json:"sites"`
}

type File struct {
	Format  int    `json:"format"`
	Version string `json:"version"` // the date, with .1 to .9 for more on one day
	Lists   []List `json:"lists"`
}

var (
	versionForm = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}(\.[1-9])?$`)
	idForm      = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
)

// Parse reads a file and refuses it as a whole when a part is wrong, so that a
// bad download never changes a rule.
func Parse(raw []byte) (*File, error) {
	var file File
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, err
	}
	if file.Format != 1 || !versionForm.MatchString(file.Version) || len(file.Lists) == 0 {
		return nil, fmt.Errorf("unknown format %d, version %q", file.Format, file.Version)
	}
	known, total := map[string]bool{}, 0
	for i := range file.Lists {
		list := &file.Lists[i]
		if !idForm.MatchString(list.ID) || known[list.ID] {
			return nil, fmt.Errorf("list id %q is wrong or not unique", list.ID)
		}
		known[list.ID] = true
		if list.Name["fa"] == "" || list.Name["en"] == "" {
			return nil, fmt.Errorf("%s: a name is missing", list.ID)
		}
		if !slices.Contains([]string{"", model.ExitDirect, model.ExitBlock}, list.Exit) {
			return nil, fmt.Errorf("%s: exit %q", list.ID, list.Exit)
		}
		if total += len(list.Sites); len(list.Sites) == 0 || total > maxSites {
			return nil, fmt.Errorf("%s: no sites, or too many", list.ID)
		}
		for j, site := range list.Sites {
			clean, err := model.CleanSite(site)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", list.ID, err)
			}
			list.Sites[j] = clean
		}
		if list.About == nil {
			list.About = []string{}
		}
	}
	return &file, nil
}

// BuiltIn returns the file that came with the program.
func BuiltIn() *File {
	file, err := Parse(builtIn)
	if err != nil {
		panic(err) // a test reads the same file
	}
	return file
}

func (f *File) Find(id string) *List {
	for i := range f.Lists {
		if f.Lists[i].ID == id {
			return &f.Lists[i]
		}
	}
	return nil
}
