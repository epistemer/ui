package nav

import (
	"fmt"
	"net/http"

	"github.com/epistemer/handlers"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui/icons"
	"github.com/epistemer/ui/nav/saved"
)

// Entry is a page or a section of the starting menu. Every method returns a
// changed copy.
type Entry struct {
	page    handlers.Link
	label   i18n.TKer // a section's name, or a page's in the menu
	icon    *icons.IconSpec
	section bool
	entries []Entry
}

// To is a page of the menu, named by its route's own label: a GET page with
// //h:search and no parameter.
func To(page handlers.Link) Entry { return Entry{page: page, label: page.Route().Label} }

// Section is a named group of pages and sections, to any depth. One where the
// viewer may open nothing isn't drawn.
func Section(label i18n.TKer, entries ...Entry) Entry {
	return Entry{label: label, section: true, entries: entries}
}

// Icon draws i before the entry's name.
func (e Entry) Icon(i icons.IconSpec) Entry { e.icon = &i; return e }

// Label names the page in the menu, where its route's own label is too long.
func (e Entry) Label(l i18n.TKer) Entry { e.label = l; return e }

// id is a page's route key, or the key of a section's label.
func (e Entry) id() string {
	if e.section {
		return e.label.K()
	}
	return e.page.Route().Key
}

// isPage reports whether a route answers with a page of its own, which can be
// bookmarked and visited.
func isPage(rt handlers.Route) bool {
	return rt.Method == http.MethodGet && rt.Surface == handlers.HTML
}

// inMenu reports whether a menu can hold the route.
func inMenu(rt handlers.Route) bool {
	return isPage(rt) && rt.Searchable && len(rt.Params) == 0
}

// editable reports whether the editor can hold the starting menu: it reads it back
// with each press.
func editable(entries []Entry) bool { return size(saved.Menu{Lines: starting(entries)}) <= mostText }

// declared is every entry of the starting menu, by its id. It panics on a
// mistake in the declaration, naming the entry, so an app with one doesn't
// start.
func declared(t *handlers.Table, entries []Entry) map[string]Entry {
	all := map[string]Entry{}
	var walk func([]Entry)
	walk = func(entries []Entry) {
		for _, e := range entries {
			if e.label == nil {
				panic(fmt.Sprintf("nav: %q has no label in the starting menu", e.page.Route().Key))
			}
			id := e.id()
			if _, twice := all[id]; twice {
				panic(fmt.Sprintf("nav: %s is twice in the starting menu", id))
			}
			all[id] = e
			if _, page := t.ByKey(id); e.section && page {
				panic(fmt.Sprintf("nav: %s is the key of a section in the starting menu, and of a page", id))
			}
			if e.section {
				walk(e.entries)
			} else if rt, ok := t.ByKey(id); !ok || !inMenu(rt) {
				panic(fmt.Sprintf("nav: %s can't be in a menu, which holds the table's GET pages with //h:search and no parameter", id))
			}
		}
	}
	walk(entries)
	return all
}
