package palette_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/handlers"
	"github.com/epistemer/handlers/handlerstest"
	"github.com/epistemer/i18n"
	"github.com/epistemer/i18n/i18ntest"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/palette"
)

var (
	lHome     = i18n.Key("route.pt.home", "Dashboard")
	lEvents   = i18n.Key("route.pt.events", "Events")
	lSearch   = i18n.Key("route.pt.events.search", "Find an event")
	lEdit     = i18n.Key("route.pt.events.edit", "Edit an event")
	lEditID   = i18n.Key("route_param.pt.events.edit.id", "Event")
	lTalk     = i18n.Key("route.pt.talks.show", "Show a talk")
	lTalkE    = i18n.Key("route_param.pt.talks.show.event", "Event number")
	lTalkN    = i18n.Key("route_param.pt.talks.show.n", "Talk number")
	lTalkD    = i18n.Key("route_param.pt.talks.show.draft", "Draft")
	lTrans    = i18n.Key("route.pt.translations", "Translations")
	lTransL   = i18n.Key("route_param.pt.translations.locale", "Language")
	lSecret   = i18n.Key("route.pt.secret", "Secret settings")
	lHidden   = i18n.Key("route.pt.hidden", "Hidden events page")
	lPalSrch  = i18n.Key("route.pt.palette", "Palette")
	upperCode = func(s string) (string, error) { return strings.ToUpper(s), nil }
)

func table() *handlers.Table {
	get := func(key string, l i18n.TKer, pattern string, auth handlers.Auth, ps ...handlers.Param) handlers.Route {
		return handlers.Route{Key: key, Method: "GET", Prefix: "/admin", Pattern: pattern, Surface: handlers.HTML,
			Auth: auth, Label: l, Searchable: true, Params: ps}
	}
	home := get("pt.home", lHome, "/", handlers.Session)
	events := get("pt.events", lEvents, "/events", handlers.Session)
	events.View = true
	search := get("pt.events.search", lSearch, "/events/search", handlers.Session)
	search.Searchable = false
	edit := get("pt.events.edit", lEdit, "/events/{id}/edit", handlers.Session,
		handlers.Param{Name: "id", Label: lEditID, Kind: handlers.KindInt, Bits: 64, From: "pt.events.search"})
	talk := get("pt.talks.show", lTalk, "/events/{event}/talks/{n}/{draft}", handlers.Session,
		handlers.Param{Name: "event", Label: lTalkE, Kind: handlers.KindInt, Bits: 32},
		handlers.Param{Name: "n", Label: lTalkN, Kind: handlers.KindUint, Bits: 64},
		handlers.Param{Name: "draft", Label: lTalkD, Kind: handlers.KindBool})
	trans := get("pt.translations", lTrans, "/translations/{locale}", handlers.Session,
		handlers.Param{Name: "locale", Label: lTransL, Kind: handlers.KindText, Canon: upperCode})
	trans.View = true
	secret := get("pt.secret", lSecret, "/secret", handlers.Permission)
	secret.Permission = "secret.read"
	hidden := get("pt.hidden", lHidden, "/hidden", handlers.Session)
	hidden.Searchable = false
	post := handlers.Route{Key: "pt.events.save", Method: "POST", Prefix: "/admin", Pattern: "/events", Surface: handlers.HTML, Auth: handlers.Session, Label: lEvents}
	return handlers.NewTable([]handlers.Route{home, events, search, edit, talk, trans, secret, hidden, post})
}

func newPalette(t *testing.T, opts ...palette.Option) (*palette.Palette, *i18n.Translator) {
	tr := i18ntest.New(t, i18n.Locale{Code: "en", NativeName: "English"})
	link := func(path string) handlers.Link {
		l, _ := handlers.NewTable([]handlers.Route{{Key: "pt.palette", Method: "GET", Pattern: path, Label: lPalSrch}}).Link("pt.palette", nil)
		return l
	}
	e := palette.Endpoints{
		Search: link("/admin/palette"),
		Form:   func(key string) handlers.Link { return link("/admin/palette/" + key + "/form") },
		Go:     func(key string) handlers.Link { return link("/admin/palette/" + key + "/go") },
	}
	return palette.New(table(), handlerstest.Guard{Session: true}, tr, e, opts...), tr
}

func request(t *testing.T, tr *i18n.Translator, target string, htmx bool) *http.Request {
	r := httptest.NewRequest("GET", target, nil).WithContext(i18ntest.Context(t, tr, "en"))
	r = r.WithContext(actions.Gate.With(ui.WithIDs(r.Context(), ui.Sequence("t")), actions.AllowAll))
	if htmx {
		r.Header.Set("HX-Request", "true")
	}
	return r
}

func TestSearch(t *testing.T) {
	p, tr := newPalette(t)
	run := func(q string, htmx bool) string {
		t.Helper()
		w := httptest.NewRecorder()
		if err := p.Search(w, request(t, tr, "/admin/palette?"+q, htmx)); err != nil {
			t.Fatal(err)
		}
		if w.Code != 200 {
			t.Fatalf("status %d", w.Code)
		}
		return w.Body.String()
	}

	all := run("q=", true)
	for _, want := range []string{
		`data-ui-go="/admin/"`,                               // no parameters
		`data-ui-go="/admin/events"`,                         // a view, in all mode, opens
		`data-ui-chip-source="/admin/events/search"`,         // an entity route
		`data-ui-chip-go="/admin/palette/pt.events.edit/go"`, //
		`data-ui-chip-param="id"`,                            //
		`data-ui-form="/admin/palette/pt.talks.show/form"`,   // several parameters
		`data-ui-form="/admin/palette/pt.translations/form"`, // a view with a parameter
	} {
		if !strings.Contains(all, want) {
			t.Errorf("all: missing %s in\n%s", want, all)
		}
	}
	for _, not := range []string{"Secret settings", "Hidden events page", "Find an event"} {
		if strings.Contains(all, not) {
			t.Errorf("all: %q is listed but shouldn't be:\n%s", not, all)
		}
	}

	views := run("q=/", true)
	if !strings.Contains(views, `data-ui-chip-view="/admin/events"`) || !strings.Contains(views, `data-ui-form="/admin/palette/pt.translations/form"`) || strings.Contains(views, "Dashboard") {
		t.Errorf("views:\n%s", views)
	}

	entities := run("q=edit&mode=entity", true)
	if !strings.Contains(entities, "Edit an event") || strings.Contains(entities, "Show a talk") {
		t.Errorf("entities:\n%s", entities)
	}

	bogus := run("q=/orders&mode=bogus", true)
	if !strings.Contains(bogus, "No pages") && strings.Contains(bogus, "data-ui-chip-view") {
		t.Errorf("an unknown mode is all, the text taken as typed:\n%s", bogus)
	}

	page := run("q=@", false)
	if !strings.Contains(page, `<ul class="ui-palette-links">`) || !strings.Contains(page, `href="/admin/palette/pt.events.edit/form"`) || strings.Contains(page, "data-ui-chip") {
		t.Errorf("no-script answer:\n%s", page)
	}
}

func TestSearchLeavesOutARefusedSource(t *testing.T) {
	tr := i18ntest.New(t, i18n.Locale{Code: "en", NativeName: "English"})
	tb := table()
	// The source needs a permission the person doesn't have.
	rts := tb.Routes()
	for i := range rts {
		if rts[i].Key == "pt.events.search" {
			rts[i].Auth, rts[i].Permission = handlers.Permission, "events.find"
		}
	}
	link := func(path string) handlers.Link {
		l, _ := handlers.NewTable([]handlers.Route{{Key: "x", Pattern: path}}).Link("x", nil)
		return l
	}
	p := palette.New(handlers.NewTable(rts), handlerstest.Guard{Session: true}, tr, palette.Endpoints{
		Search: link("/admin/palette"),
		Form:   func(key string) handlers.Link { return link("/admin/palette/" + key + "/form") },
		Go:     func(key string) handlers.Link { return link("/admin/palette/" + key + "/go") },
	})
	w := httptest.NewRecorder()
	if err := p.Search(w, request(t, tr, "/admin/palette?q=@", true)); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(w.Body.String(), "Edit an event") {
		t.Errorf("@ lists an entity route whose source is refused:\n%s", w.Body.String())
	}
	w = httptest.NewRecorder()
	_ = p.Search(w, request(t, tr, "/admin/palette?q=edit", true))
	if !strings.Contains(w.Body.String(), `data-ui-form="/admin/palette/pt.events.edit/form"`) {
		t.Errorf("all mode should offer the form:\n%s", w.Body.String())
	}
	w = httptest.NewRecorder()
	_ = p.Form(w, request(t, tr, "/admin/palette/pt.events.edit/form", true), "pt.events.edit")
	if strings.Contains(w.Body.String(), "ui-combobox") || !strings.Contains(w.Body.String(), `inputmode="numeric"`) {
		t.Errorf("a refused source's field should be its kind's:\n%s", w.Body.String())
	}
}

func TestFormRefuses(t *testing.T) {
	p, tr := newPalette(t)
	for _, key := range []string{"pt.missing", "pt.hidden", "pt.secret", "pt.events.save"} {
		for _, call := range []func(http.ResponseWriter, *http.Request, string) error{p.Form, p.Go} {
			err := call(httptest.NewRecorder(), request(t, tr, "/x", true), key)
			if err != handlers.ErrNotFound {
				t.Errorf("%s: err = %v, want ErrNotFound", key, err)
			}
		}
	}
}

func TestFormFields(t *testing.T) {
	p, tr := newPalette(t)
	w := httptest.NewRecorder()
	if err := p.Form(w, request(t, tr, "/admin/palette/pt.talks.show/form", true), "pt.talks.show"); err != nil {
		t.Fatal(err)
	}
	html := w.Body.String()
	for _, want := range []string{
		`hx-get="/admin/palette/pt.talks.show/go"`,
		`<h2 class="ui-dialog-title">Show a talk</h2>`,
		`name="event"`,        // a 32-bit int: a number input
		`type="number"`,       //
		`inputmode="numeric"`, // the 64-bit uint: numeric text
		`name="draft"`,        // a bool: a checkbox
		`type="checkbox"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}

	w = httptest.NewRecorder()
	_ = p.Form(w, request(t, tr, "/admin/palette/pt.events.edit/form", true), "pt.events.edit")
	if html := w.Body.String(); !strings.Contains(html, `data-ui-search="/admin/events/search"`) || strings.Contains(html, `inputmode="numeric"`) {
		t.Errorf("an admitted source is a remote select without inputmode:\n%s", html)
	}

	w = httptest.NewRecorder()
	_ = p.Form(w, request(t, tr, "/admin/palette/pt.translations/form", true), "pt.translations")
	if html := w.Body.String(); !strings.Contains(html, `name="q"`) {
		t.Errorf("a view's form has q:\n%s", html)
	}
}

func TestGo(t *testing.T) {
	p, tr := newPalette(t)
	goTo := func(key string, v url.Values, htmx bool) *httptest.ResponseRecorder {
		t.Helper()
		w := httptest.NewRecorder()
		if err := p.Go(w, request(t, tr, "/admin/palette/"+key+"/go?"+v.Encode(), htmx), key); err != nil {
			t.Fatal(err)
		}
		return w
	}

	w := goTo("pt.talks.show", url.Values{"event": {"7"}, "n": {"18446744073709551615"}}, false)
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/admin/events/7/talks/18446744073709551615/false" {
		t.Errorf("redirect = %d %q", w.Code, w.Header().Get("Location"))
	}

	w = goTo("pt.talks.show", url.Values{"event": {"7"}, "n": {"1"}, "draft": {"true"}}, true)
	if w.Code != http.StatusNoContent || w.Header().Get("HX-Redirect") != "/admin/events/7/talks/1/true" {
		t.Errorf("htmx redirect = %d %q", w.Code, w.Header().Get("HX-Redirect"))
	}

	w = goTo("pt.translations", url.Values{"locale": {"fr"}, "q": {"save"}}, false)
	if w.Header().Get("Location") != "/admin/translations/FR?q=save" {
		t.Errorf("a view with q = %q", w.Header().Get("Location"))
	}

	w = goTo("pt.events.edit", url.Values{"id": {"42"}}, false)
	if w.Header().Get("Location") != "/admin/events/42/edit" {
		t.Errorf("entity go = %q", w.Header().Get("Location"))
	}

	for name, v := range map[string]url.Values{
		"missing":    {"event": {"7"}},
		"too large":  {"event": {"3000000000"}, "n": {"1"}},
		"not a uint": {"event": {"7"}, "n": {"-1"}},
	} {
		w := goTo("pt.talks.show", v, true)
		if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), `class="ui-palette-param-form"`) {
			t.Errorf("%s: %d\n%s", name, w.Code, w.Body.String())
		}
	}
	w = goTo("pt.events.edit", url.Values{"id": {"x"}}, true)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "Event is not valid") {
		t.Errorf("a bad remote value: %d\n%s", w.Code, w.Body.String())
	}
}

func TestPageWrapsWithoutHTMX(t *testing.T) {
	shell := func(r *http.Request, title i18n.Ter, body templ.Component) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, _ = w.Write([]byte("<main data-path=\"" + r.URL.Path + "\" data-title=\"" + title.T(ctx) + "\">"))
			if err := body.Render(ctx, w); err != nil {
				return err
			}
			_, err := w.Write([]byte("</main>"))
			return err
		})
	}
	p, tr := newPalette(t, palette.Page(shell))
	w := httptest.NewRecorder()
	_ = p.Form(w, request(t, tr, "/admin/palette/pt.talks.show/form", false), "pt.talks.show")
	if !strings.HasPrefix(w.Body.String(), `<main data-path="/admin/palette/pt.talks.show/form" data-title="Show a talk">`) {
		t.Errorf("page:\n%s", w.Body.String())
	}
	w = httptest.NewRecorder()
	_ = p.Form(w, request(t, tr, "/admin/palette/pt.talks.show/form", true), "pt.talks.show")
	if strings.HasPrefix(w.Body.String(), "<main") {
		t.Errorf("an htmx answer is a fragment:\n%s", w.Body.String())
	}
}
