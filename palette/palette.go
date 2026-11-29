package palette

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/handlers"
	"github.com/epistemer/handlers/middleware"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/listing"

	"github.com/epistemer/ui/components"
)

// The palette's own text.
var (
	title     = i18n.Key("ui.palette.title", "Search pages")
	openLabel = i18n.Key("ui.palette.go", "Open")
	searchFor = i18n.Key("ui.palette.search", "Search for")
)

// Endpoints are the app's three routes that call Search, Form and Go (P8).
type Endpoints struct {
	Search handlers.Link
	Form   func(key string) handlers.Link
	Go     func(key string) handlers.Link
}

type options struct {
	labels map[string]listing.Labeler
	page   func(r *http.Request, title i18n.Ter, body templ.Component) templ.Component
}

// Option configures New.
type Option func(*options)

// Labels names the records of a source for the remote select of the
// parameters it suggests (P5). Without it, the palette passes a labeler
// that answers the value itself.
func Labels(source string, l listing.Labeler) Option {
	return func(o *options) {
		if l != nil {
			o.labels[source] = l
		}
	}
}

// Page wraps what Search, Form and Go answer to a request without htmx
// (A10.4) in the app's shell. Without it they answer the bare fragment.
func Page(shell func(r *http.Request, title i18n.Ter, body templ.Component) templ.Component) Option {
	return func(o *options) { o.page = shell }
}

// Palette answers the palette from a route table.
type Palette struct {
	t    *handlers.Table
	g    handlers.Guard
	tr   *i18n.Translator
	e    Endpoints
	opts options
}

// New is the palette over t's routes, admitted by g (nil admits only
// public routes, as Table.Search does), searched in tr, and answered
// through the app's endpoints e. It panics when t, tr or an endpoint is
// missing.
func New(t *handlers.Table, g handlers.Guard, tr *i18n.Translator, e Endpoints, opts ...Option) *Palette {
	if t == nil || tr == nil {
		panic("palette: New needs a table and a translator")
	}
	if e.Search.URL() == "" || e.Form == nil || e.Go == nil {
		panic("palette: New needs the Search, Form and Go endpoints")
	}
	p := &Palette{t: t, g: g, tr: tr, e: e, opts: options{labels: map[string]listing.Labeler{}}}
	for _, o := range opts {
		o(&p.opts)
	}
	return p
}

// Element is components.Palette on the Search endpoint.
func (p *Palette) Element() components.PaletteSpec { return components.Palette(p.e.Search) }

// page reports whether a request wants a whole page: one without htmx.
func page(r *http.Request) bool { return !middleware.HTMX(r) }

// admit is the guard's check for this request, or the public routes only.
func (p *Palette) admit(r *http.Request) (func(handlers.Route) bool, error) {
	if p.g == nil {
		return func(rt handlers.Route) bool { return rt.Auth == handlers.Public }, nil
	}
	a, err := p.g.Admit(r)
	if err != nil {
		return nil, err
	}
	if a == nil {
		return func(rt handlers.Route) bool { return rt.Auth == handlers.Public }, nil
	}
	return a, nil
}

// searchable is a page the palette may offer and open: a searchable GET
// route of the HTML surface.
func searchable(rt handlers.Route) bool {
	return rt.Searchable && rt.Method == http.MethodGet && rt.Surface == handlers.HTML
}

// entity is a route the palette asks a record for inline: not a view, one
// parameter, with a source.
func entity(rt handlers.Route) bool {
	return !rt.View && len(rt.Params) == 1 && rt.Params[0].From != "" && rt.Params[0].Kind != handlers.KindBool
}

// mode reads the query's mode, or the prefix of its text (P6).
func mode(v url.Values) (m, text string) {
	text = v.Get("q")
	switch v.Get("mode") {
	case "view", "entity", "all":
		return v.Get("mode"), strings.TrimSpace(text)
	case "":
		switch {
		case strings.HasPrefix(text, "/"):
			return "view", strings.TrimSpace(text[1:])
		case strings.HasPrefix(text, "@"):
			return "entity", strings.TrimSpace(text[1:])
		}
	}
	return "all", strings.TrimSpace(text)
}

// Search answers the element: Table.Search over searchable routes,
// filtered by mode, as PaletteItems; without htmx, as a page of
// PaletteLinks.
func (p *Palette) Search(w http.ResponseWriter, r *http.Request) error {
	m, text := mode(r.URL.Query())
	admit, err := p.admit(r)
	if err != nil {
		return err
	}
	sourceOK := func(key string) (handlers.Link, bool) {
		src, ok := p.t.ByKey(key)
		if !ok || !admit(src) {
			return handlers.Link{}, false
		}
		l, err := p.t.Link(key, nil)
		return l, err == nil
	}
	hits, err := p.t.Search(r, p.g, p.tr, handlers.Query{
		Text:  text,
		Limit: components.SuggestionLimit + 1,
		Only: func(rt handlers.Route) bool {
			if !searchable(rt) {
				return false
			}
			switch m {
			case "view":
				return rt.View
			case "entity":
				if !entity(rt) {
					return false
				}
				_, ok := sourceOK(rt.Params[0].From)
				return ok // a record this person can't search for isn't offered
			}
			return true
		},
	})
	if err != nil {
		return err
	}
	whole := page(r)
	items := make([]components.PaletteItem, 0, len(hits))
	for _, h := range hits {
		rt := h.Route
		it := components.PaletteItem{Label: i18n.Static(h.Text)}
		switch {
		case len(rt.Params) == 0 && rt.View && m == "view" && !whole:
			it.Chip = &components.PaletteChip{View: h.Link}
		case len(rt.Params) == 0:
			it.Go = h.Link
		case entity(rt):
			src, ok := sourceOK(rt.Params[0].From)
			if ok && !whole {
				it.Chip = &components.PaletteChip{Source: src, Go: p.e.Go(rt.Key), Param: rt.Params[0].Name}
			} else {
				it.Form = p.e.Form(rt.Key)
			}
		default:
			it.Form = p.e.Form(rt.Key)
		}
		items = append(items, it)
	}
	if !whole {
		return write(w, r, http.StatusOK, components.PaletteItems(items...))
	}
	return write(w, r, http.StatusOK, p.wrap(r, title, components.PaletteLinks(items...)))
}

// target is the route a form or a go names, when the palette may open it
// for this request; otherwise not found, so it never says a route exists
// to someone it would refuse (A10.2).
func (p *Palette) target(r *http.Request, key string) (handlers.Route, func(handlers.Route) bool, error) {
	rt, ok := p.t.ByKey(key)
	if !ok || !searchable(rt) {
		return handlers.Route{}, nil, handlers.ErrNotFound
	}
	admit, err := p.admit(r)
	if err != nil {
		return handlers.Route{}, nil, err
	}
	if !admit(rt) {
		return handlers.Route{}, nil, handlers.ErrNotFound
	}
	return rt, admit, nil
}

// Form renders the parameter form of the route with this key, as a
// fragment for the palette's dialog, or as a page without htmx.
func (p *Palette) Form(w http.ResponseWriter, r *http.Request, key string) error {
	rt, admit, err := p.target(r, key)
	if err != nil {
		return err
	}
	pf := p.build(rt, admit)
	return p.answer(w, r, http.StatusOK, rt, pf)
}

// Go reads the form, builds the link with Table.Link, and redirects with
// handlers/middleware.Redirect; a bad value answers 422 with the form.
func (p *Palette) Go(w http.ResponseWriter, r *http.Request, key string) error {
	rt, admit, err := p.target(r, key)
	if err != nil {
		return err
	}
	pf := p.build(rt, admit)
	if !pf.form.Submit(r.Context(), r) {
		return p.answer(w, r, http.StatusUnprocessableEntity, rt, pf)
	}
	l, err := p.t.Link(rt.Key, pf.values())
	if err != nil {
		pf.form.Fail(err)
		return p.answer(w, r, http.StatusUnprocessableEntity, rt, pf)
	}
	if pf.q != nil {
		if q := strings.TrimSpace(pf.q.Value()); q != "" {
			l = l.With(url.Values{"q": {q}})
		}
	}
	return middleware.Redirect(w, r, l)
}

func (p *Palette) answer(w http.ResponseWriter, r *http.Request, status int, rt handlers.Route, pf *paramForm) error {
	body := paramFormView(rt, p.e.Go(rt.Key), pf)
	if page(r) {
		return write(w, r, status, p.wrap(r, rt.Label, body))
	}
	return write(w, r, status, body)
}

func (p *Palette) wrap(r *http.Request, t i18n.Ter, body templ.Component) templ.Component {
	if p.opts.page == nil {
		return body
	}
	return p.opts.page(r, t, body)
}

func write(w http.ResponseWriter, r *http.Request, status int, c templ.Component) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	return c.Render(r.Context(), w)
}

// valueLabeler is the labeler of a source without Labels: the value is its
// own name.
type valueLabeler struct{}

func (valueLabeler) LabelOf(_ context.Context, id string) (string, bool, error) {
	return id, id != "", nil
}
