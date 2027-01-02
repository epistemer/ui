package nav

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/handlers"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/listing"
	bolt "go.etcd.io/bbolt"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/icons"
	"github.com/epistemer/ui/layout"
)

// The menu's own text.
var (
	bookmarksLabel = i18n.Key("ui.nav.bookmarks", "Bookmarks")
	recentLabel    = i18n.Key("ui.nav.recent", "Recently visited")
	keepLabel      = i18n.Key("ui.nav.bookmark", "Bookmark this page")
	dropLabel      = i18n.Key("ui.nav.unbookmark", "Remove the bookmark")
	recordLabel    = i18n.Key("ui.nav.record", "%s: %s") // a page's name, and its record's
)

// ErrFull refuses one bookmark more than a person may keep.
var ErrFull = errors.Key1[int]("errors.ui.nav.full", "you can have %d bookmarks at most: remove one first", errors.Conflict)

// Config is the menu's settings, read each time it is drawn.
// navschema.Group declares them for a cfgx app.
type Config interface {
	NavBookmarks() int // the most bookmarks that one person keeps
	NavRecent() int    // how many recent pages show; 0 shows none
}

// Endpoints are the app's POST routes that call Bookmark and Visit.
type Endpoints struct {
	Bookmark handlers.Link
	Visit    handlers.Link
}

// Option configures New.
type Option func(*Nav)

// Labels names the records of a source, which a route's parameter says it comes
// from (//h:param id from toys.list): a page kept with such a parameter is
// "Toy: Bear" in the menu, and not "Toy: 7". One whose record is gone isn't
// drawn. Who may not open the source reads the number: a name is the source's
// to tell, and so is which records there are.
func Labels(source handlers.Link, l listing.Labeler) Option {
	if source.Route().Key == "" || l == nil {
		panic("nav: Labels needs a source and what names its records")
	}
	return func(n *Nav) { n.labels[source.Route().Key] = labels{source, l} }
}

// labels is what names a source's records, for who may open the source.
type labels struct {
	source handlers.Link
	by     listing.Labeler
}

// Nav draws the side menu and answers its endpoints.
type Nav struct {
	table    *handlers.Table
	entries  []Entry
	declared map[string]Entry
	cfg      Config
	who      func(context.Context) string
	to       Endpoints
	people   people
	labels   map[string]labels
	names    names
}

// New is the menu over t's routes. It keeps in db, the app's bolt file, what
// each person bookmarked and opened, under the name that who gives the
// request's viewer: an id that stays theirs, or "" for a viewer who keeps
// nothing. It panics when something is missing, and when starting has an entry
// twice or a page that a menu can't hold, with its key.
func New(db *bolt.DB, t *handlers.Table, starting []Entry, cfg Config, who func(context.Context) string, to Endpoints, opts ...Option) *Nav {
	if db == nil || t == nil || cfg == nil || who == nil {
		panic("nav: New needs a database, a table, settings and who is looking")
	}
	if to.Bookmark.Method() != http.MethodPost || to.Visit.Method() != http.MethodPost {
		panic("nav: New needs the Bookmark and Visit endpoints, each a POST route")
	}
	n := &Nav{table: t, entries: starting, declared: declared(t, starting), cfg: cfg, who: who, to: to,
		people: people{db}, labels: map[string]labels{}}
	for _, o := range opts {
		o(n)
	}
	return n
}

// line is an entry of the menu as it is drawn.
type line struct {
	to      ui.Link // nil for a section
	label   i18n.Ter
	icon    *icons.IconSpec
	current bool
	lines   []line
}

// Menu is the content of layout.AppNav on the page of r: the viewer's
// bookmarks, the pages they opened last, and the app's own entries. The page
// shown is marked as current, or the page of the menu whose address it goes on
// from, so a toy's own page marks the list of toys.
//
// It writes nothing: a page that is opened is told by ui's script to Visit, so
// with the script off no page is a recent one.
func (n *Nav) Menu(r *http.Request) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		mine, err := n.people.load(n.who(ctx))
		if err != nil {
			return err
		}
		here, recent := n.here(ctx, r), n.cfg.NavRecent()
		bookmarks, err := n.kept(ctx, mine.Bookmarks, here, len(mine.Bookmarks))
		if err != nil {
			return err
		}
		others := slices.DeleteFunc(slices.Clone(mine.Recent), func(p place) bool { return p == here || slices.Contains(mine.Bookmarks, p) })
		opened, err := n.kept(ctx, others, here, recent)
		if err != nil {
			return err
		}
		visited := here
		if recent <= 0 || n.who(ctx) == "" || !actions.Allowed(ctx, n.to.Visit) {
			visited = ""
		}
		return menu(n.to.Visit, visited, bookmarks, opened, n.lines(n.entries, n.current(ctx, r))).Render(ctx, w)
	})
}

// lines are entries as they are drawn. What the viewer may not open, layout
// leaves out.
func (n *Nav) lines(entries []Entry, current string) []line {
	out := make([]line, 0, len(entries))
	for _, e := range entries {
		l := line{label: e.label, icon: e.icon}
		if e.section {
			l.lines = n.lines(e.entries, current)
		} else {
			l.to, l.current = e.page, e.id() == current
		}
		out = append(out, l)
	}
	return out
}

// kept are the places that lead somewhere for this viewer, most at most.
func (n *Nav) kept(ctx context.Context, places []place, here place, most int) ([]line, error) {
	var out []line
	for _, p := range places {
		if len(out) >= most {
			break
		}
		l, state, err := n.look(ctx, p)
		if err != nil {
			return nil, err
		}
		if state == there {
			l.current = p == here
			out = append(out, l)
		}
	}
	return out, nil
}

// state is what became of a kept place.
type state int

const (
	there   state = iota
	refused       // the viewer may not open it now; they may again
	gone          // the page or its record is no more
)

// look finds where a place leads today, and its name today.
func (n *Nav) look(ctx context.Context, p place) (line, state, error) {
	link, v, ok := p.link(n.table)
	if !ok {
		return line{}, gone, nil
	}
	if !actions.Allowed(ctx, link) {
		return line{}, refused, nil
	}
	rt := link.Route()
	var label i18n.Ter = rt.Label
	if e, ok := n.declared[rt.Key]; ok {
		label = e.label
	}
	if len(rt.Params) == 0 {
		return line{to: link, label: label}, there, nil
	}
	records := make([]string, 0, len(rt.Params))
	for _, param := range rt.Params {
		text := v.Get(param.Name)
		if l, ok := n.labels[param.From]; ok && actions.Allowed(ctx, l.source) {
			got, err := n.names.of(ctx, n.who(ctx), param.From, text, l.by)
			if err != nil {
				return line{}, gone, err
			}
			if !got.ok {
				return line{}, gone, nil
			}
			text = got.text
		}
		records = append(records, text)
	}
	return line{to: link, label: i18n.With(recordLabel, label, strings.Join(records, ", "))}, there, nil
}

// here is the page that r shows, or "" when its route doesn't answer with one,
// or refuses it: an error is drawn in the app's frame too. The gate is that of
// what is drawn, as layout asks it: an app that writes an error may have set none
// on r.
func (n *Nav) here(ctx context.Context, r *http.Request) place {
	rt, ok := handlers.From(r.Context())
	if !ok {
		return ""
	}
	v := url.Values{}
	for _, p := range rt.Params {
		v.Set(p.Name, r.PathValue(p.Name))
	}
	at, page, ok := find(n.table, rt.Key, v)
	if !ok || !actions.Allowed(ctx, page) {
		return ""
	}
	return at
}

// current is the route key of the menu's page that r's is, or else of the one
// with the longest address that r's goes on from.
func (n *Nav) current(ctx context.Context, r *http.Request) (key string) {
	if rt, ok := handlers.From(r.Context()); ok {
		if e, ok := n.declared[rt.Key]; ok && !e.section {
			return rt.Key
		}
	}
	longest := 0
	for id, e := range n.declared {
		if e.section || !actions.Allowed(ctx, e.page) {
			continue
		}
		// Not of an address that ends in a slash, such as the home's: each
		// page goes on from that one.
		at := e.page.URL()
		if !strings.HasSuffix(at, "/") && strings.HasPrefix(r.URL.Path, at+"/") && len(at) > longest {
			key, longest = id, len(at)
		}
	}
	return key
}

// Star is the button that bookmarks the page of r, or takes its bookmark away,
// for the children of layout.PageHeader. It works with the script off. It is
// nothing where there is no page to keep, or nobody to keep it.
func (n *Nav) Star(r *http.Request) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		here, who := n.here(ctx, r), n.who(ctx)
		if here == "" || who == "" || !actions.Allowed(ctx, n.to.Bookmark) {
			return nil
		}
		mine, err := n.people.load(who)
		if err != nil {
			return err
		}
		v, label, kept := url.Values{"at": {string(here)}}, keepLabel, slices.Contains(mine.Bookmarks, here)
		switch {
		case kept:
			label = dropLabel
			v.Set("drop", "1")
		case n.cfg.NavBookmarks() <= 0:
			return nil
		}
		return star(n.to.Bookmark.With(v), label, kept).Render(ctx, w)
	})
}

// asked is the place that r names, as placeOf writes it, and its page. One that
// its sender may not open is ErrNotFound, as a page that isn't there.
func (n *Nav) asked(r *http.Request) (at place, page handlers.Link, who string, err error) {
	page, _, ok := place(r.FormValue("at")).link(n.table)
	if who = n.who(r.Context()); !ok || who == "" || !actions.Allowed(r.Context(), page) {
		return "", handlers.Link{}, "", handlers.ErrNotFound
	}
	return placeOf(page), page, who, nil
}

// toKeep is asked for a place that is to be kept: one whose record is gone is
// ErrNotFound too.
func (n *Nav) toKeep(r *http.Request) (at place, page handlers.Link, who string, err error) {
	if at, page, who, err = n.asked(r); err != nil {
		return at, page, who, err
	}
	if _, state, err := n.look(r.Context(), at); err != nil {
		return "", handlers.Link{}, "", err
	} else if state != there {
		return "", handlers.Link{}, "", handlers.ErrNotFound
	}
	return at, page, who, nil
}

// Bookmark answers Star: it keeps the page or lets it go, and goes back to it.
// A page over Config's NavBookmarks is refused with ErrFull, in a toast.
func (n *Nav) Bookmark(w http.ResponseWriter, r *http.Request) error {
	drop, ask := r.FormValue("drop") != "", n.toKeep
	if drop {
		ask = n.asked
	}
	at, page, who, err := ask(r)
	if err != nil {
		return err
	}
	back := page
	if from, err := url.Parse(r.Referer()); err == nil && from.EscapedPath() == page.URL() {
		back = page.With(from.Query()) // a table stays as it was filtered
	}
	// Before the write, which holds up every other: names come from elsewhere.
	mine, err := n.people.load(who)
	if err != nil {
		return err
	}
	states := map[place]state{}
	for _, p := range mine.Bookmarks {
		if _, states[p], err = n.look(r.Context(), p); err != nil {
			return err
		}
	}
	most := n.cfg.NavBookmarks()
	err = n.people.change(who, func(it *person) error {
		it.Bookmarks = slices.DeleteFunc(it.Bookmarks, func(p place) bool { return states[p] == gone || drop && p == at })
		if drop || slices.Contains(it.Bookmarks, at) {
			return nil
		}
		// Only those that they can see and so remove. One that came since the
		// names were read was looked at by the request that kept it: it is there.
		seen := 0
		for _, p := range it.Bookmarks {
			if states[p] == there {
				seen++
			}
		}
		if seen >= most {
			return ErrFull.With(most)
		}
		it.Bookmarks = append(it.Bookmarks, at)
		return nil
	})
	if errors.Is(err, ErrFull) {
		return components.Reply(w, r).Fail(err).Else(back)
	}
	if err != nil {
		return err
	}
	return components.Reply(w, r).Go(back)
}

// Visit answers ui's script, once a page is open: the page is the viewer's
// newest recent one.
func (n *Nav) Visit(w http.ResponseWriter, r *http.Request) error {
	at, _, who, err := n.toKeep(r)
	if err != nil {
		return err
	}
	mine, err := n.people.load(who)
	if err != nil {
		return err
	}
	// The page shown and the bookmarks aren't drawn among the recent ones, so
	// as many more are kept.
	if recent := n.cfg.NavRecent(); recent > 0 && (len(mine.Recent) == 0 || mine.Recent[0] != at) {
		err = n.people.change(who, func(it *person) error { it.visit(at, recent+len(it.Bookmarks)+1); return nil })
		if err != nil {
			return err
		}
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// Forget removes all that the menu keeps of who, for an app that erases a
// person.
func (n *Nav) Forget(_ context.Context, who string) error {
	n.names.forget(who)
	return n.people.forget(who)
}

func section(l line) layout.NavSectionSpec {
	s := layout.NavSection(l.label).Collapsible()
	if l.icon != nil {
		s = s.Icon(*l.icon)
	}
	return s
}

func starAttrs(ctx context.Context, to handlers.Link, label i18n.Ter) templ.Attributes {
	return templ.Attributes{"title": label.T(ctx), "form": "ui-action-form",
		"formaction": to.URL(), "hx-post": to.URL(), "hx-swap": "none"}
}
