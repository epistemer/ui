// Package saved is the side menu as a setting keeps it, once an admin has
// arranged it (nav-interface.md §5). It imports nothing of ui, so an app's
// settings package stays light.
package saved

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Menu is the side menu as an admin arranged it. The zero value is the one that
// the app starts with. Its text is JSON, so a cfgx setting can hold it.
type Menu struct {
	Lines []Line `json:"lines,omitempty"`
	// Out are the pages of the app's own menu that were taken out, so they
	// aren't taken for new ones.
	Out []string `json:"out,omitempty"`
}

// Line is a page, or a section and what it holds.
type Line struct {
	Page string `json:"page,omitempty"` // its route's key
	// Section is the key of a section's label that the app declares, or an id
	// of an admin's own section, which has Names.
	Section string            `json:"section,omitempty"`
	Names   map[string]string `json:"names,omitempty"` // by language code
	Icon    string            `json:"icon,omitempty"`  // as icons.Named knows it; "" is the app's own
	Lines   []Line            `json:"lines,omitempty"`
}

// ID is the page's key or the section's.
func (l Line) ID() string {
	if l.Page != "" {
		return l.Page
	}
	return l.Section
}

// IsZero reports whether the menu is the one that the app starts with.
func (m Menu) IsZero() bool { return len(m.Lines) == 0 && len(m.Out) == 0 }

// What a menu holds at most. Every page draws it, and a section is drawn as often
// as there are others around it, so one without an end would stop the app.
const (
	mostText  = 64_000 // bytes, which a cfgx setting has room for; the editor stops at 60,000
	mostLines = 500
	deepest   = 16 // sections inside each other
)

// text is a Menu without its methods, for encoding/json.
type text Menu

// MarshalText writes the menu as JSON, and nothing for the zero value.
func (m Menu) MarshalText() ([]byte, error) {
	if m.IsZero() {
		return nil, nil
	}
	return json.Marshal(text(m))
}

// UnmarshalText reads what MarshalText wrote, and refuses a text that isn't a
// menu: a line that is neither a page nor a section, a page that holds lines, one
// that is there twice, a name of nothing but spaces, or more than a menu holds: 500
// lines, 16 sections inside each other and 64,000 bytes. A page or an icon that the app doesn't have is no
// error, since a release may take one away: the menu is drawn without it.
func (m *Menu) UnmarshalText(b []byte) error {
	var got text
	if len(b) > mostText {
		return fmt.Errorf("saved: a menu of %d bytes, and %d are the most", len(b), mostText)
	}
	if len(b) > 0 {
		if err := json.Unmarshal(b, &got); err != nil {
			return fmt.Errorf("saved: not a menu: %w", err)
		}
	}
	seen := map[string]bool{}
	var check func([]Line, int) error
	check = func(lines []Line, depth int) error {
		for _, l := range lines {
			switch id := l.ID(); {
			case strings.TrimSpace(id) == "", l.Page != "" && (l.Section != "" || len(l.Lines) > 0 || len(l.Names) > 0):
				return errors.New("saved: a line is either a page or a section")
			case seen[id]:
				return fmt.Errorf("saved: %s is twice in the menu", id)
			case l.Page == "" && depth == deepest:
				return fmt.Errorf("saved: more than %d sections inside each other", deepest)
			case len(seen) == mostLines:
				return fmt.Errorf("saved: more than %d lines", mostLines)
			default:
				seen[id] = true
			}
			for code, name := range l.Names {
				if strings.TrimSpace(name) == "" {
					return fmt.Errorf("saved: %s has an empty name in %q", l.Section, code)
				}
			}
			if err := check(l.Lines, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if err := check(got.Lines, 0); err != nil {
		return err
	}
	*m = Menu(got)
	return nil
}
