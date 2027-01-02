package components

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/actions/actionstest"
	"github.com/epistemer/ui/forms"
)

type link struct{ url, method string }

func (l link) URL() string    { return l.url }
func (l link) Method() string { return l.method }

var errRefused = errors.Key("errors.test.refused", "not now", errors.Conflict)

var (
	aView   = actions.New(i18n.Static("View"))
	aEdit   = actions.New(i18n.Static("Edit")).Primary()
	aOpen   = actions.New(i18n.Static("Reassign")).Dialog()
	aRefund = actions.New(i18n.Static("Refund")).Danger().Confirm(i18n.Static("Sure?"))
	aPut    = actions.New(i18n.Static("Archive"))
)

func items(t *testing.T, refundable bool) []actions.Item {
	var reason error
	if !refundable {
		reason = errRefused
	}
	return actions.Resolve(actionstest.Context(t),
		aView.To(ui.URL("/o/1")), aEdit.To(ui.URL("/o/1/edit")), aOpen.To(link{"/o/1/reassign", "GET"}),
		aPut.To(link{"/o/1/archive", "PUT"}), aRefund.To(link{"/o/1/refund", "POST"}).Unless(reason))
}

func TestActionButtons(t *testing.T) {
	html := render(t, ActionButtons(items(t, true)))
	for _, want := range []string{
		`<a class="ui-button" data-tone="neutral" data-variant="outline" href="/o/1">`,
		`class="ui-button" href="/o/1/edit"`,
		`hx-get="/o/1/reassign" hx-push-url="false" hx-swap="innerHTML" hx-sync="this:drop" hx-target="#ui-action-dialog-body"`,
		`form="ui-action-form" formaction="/o/1/archive" formmethod="post" hx-put="/o/1/archive" hx-swap="none" hx-sync="this:drop"`,
		`data-tone="danger"`, `data-ui-confirm=`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	html = render(t, ActionButtons(items(t, false)))
	refund := html[strings.Index(html, "Refund")-700:]
	if !strings.Contains(html, `aria-disabled="true"`) || strings.Contains(html, "/o/1/refund") || strings.Contains(refund, "data-ui-confirm") {
		t.Errorf("an unavailable item can still act:\n%s", html)
	}
	if !strings.Contains(html, "not now") {
		t.Error("the reason isn't shown")
	}
	if got := render(t, ActionButtons(nil)); strings.TrimSpace(got) != "" {
		t.Errorf("no items: %q", got)
	}
}

func TestActionMenu(t *testing.T) {
	html := render(t, ActionMenu(i18n.Static("Actions"), items(t, false)).ID("row-1-actions").LabelledBy("row-1-label"))
	for _, want := range []string{
		`aria-labelledby="row-1-actions row-1-label"`, `id="row-1-actions"`, `id="row-1-actions-menu"`,
		`data-ui-unavailable`, `class="ui-separator"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s", want)
		}
	}
	// Danger items last, after the separator.
	if strings.Index(html, "Refund") < strings.Index(html, "ui-separator") {
		t.Error("the danger item isn't last")
	}
	if got := render(t, ActionMenu(i18n.Static("Actions"), nil)); strings.TrimSpace(got) != "" {
		t.Errorf("no items: %q", got)
	}
	panicsWith(t, "a menu with a spaced id", "keyed id", Menu(i18n.Static("x")).ID("a b"))
	panicsWith(t, "an unavailable item with no reason", "blank Unavailable", MenuItem().Unavailable(i18n.Static(" ")))
}

// A menu with a trigger of its own takes the same items (A23): an account
// menu signs out with no form of the page's.
func TestMenuActions(t *testing.T) {
	menu := func(its []actions.Item) string {
		filled := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return MenuItems.Render(templ.WithChildren(ctx, MenuActions(its)), w)
		})
		return render(t, templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return Menu(i18n.Static("Account")).Render(templ.WithChildren(ctx, filled), w)
		}))
	}
	html := menu(items(t, true))
	for _, want := range []string{
		`href="/o/1"`, `form="ui-action-form" formaction="/o/1/archive"`, `type="submit"`, `class="ui-separator"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	if strings.Contains(html, "<form") {
		t.Error("the menu holds a form of its own")
	}
	if strings.Index(html, "Refund") < strings.Index(html, "ui-separator") {
		t.Error("the danger item isn't last")
	}
}

func req(hx bool, target string) (*httptest.ResponseRecorder, *http.Request) {
	r := httptest.NewRequest("POST", "/o/1/refund", nil)
	if hx {
		r.Header.Set("HX-Request", "true")
	}
	if target != "" {
		r.Header.Set("HX-Target", target)
	}
	return httptest.NewRecorder(), r
}

func TestReply(t *testing.T) {
	back := ui.URL("/orders")
	w, r := req(false, "")
	if Reply(w, r).Toast(i18n.Static("Done")).Remove("row-1").Else(back); w.Code != 303 || w.Header().Get("Location") != "/orders" {
		t.Errorf("without htmx: %d %v", w.Code, w.Header())
	}
	for _, c := range []struct {
		name   string
		reply  func(*ReplySpec) *ReplySpec
		status int
		hdr    map[string]string
		body   []string
	}{
		{"replace", func(a *ReplySpec) *ReplySpec {
			return a.Replace("row-1", templ.Raw(`<tr id="row-1"><td>x</td></tr>`)).Toast(i18n.Static("Saved"))
		}, 200, map[string]string{"HX-Retarget": "#row-1", "HX-Reswap": "outerHTML", "HX-Trigger-After-Settle": `{"ui-action-done":true}`}, []string{`<tr id="row-1">`, `hx-swap-oob`, "Saved"}},
		{"remove", func(a *ReplySpec) *ReplySpec { return a.Remove("row-1") }, 200, map[string]string{"HX-Retarget": "#row-1", "HX-Reswap": "delete"}, nil},
		{"refresh", func(a *ReplySpec) *ReplySpec { return a.Refresh("orders") }, 200, map[string]string{"HX-Reswap": "none", "HX-Trigger-After-Settle": `{"ui-action-done":true,"ui-table-refresh":{"id":"orders"}}`}, nil},
		{"fail", func(a *ReplySpec) *ReplySpec { return a.Toast(i18n.Static("Saved")).Fail(errRefused) }, 422, map[string]string{"HX-Reswap": "none", "HX-Trigger-After-Settle": ""}, []string{`data-tone="danger"`, "not now"}},
		{"nothing", func(a *ReplySpec) *ReplySpec { return a }, 200, map[string]string{"HX-Reswap": "none"}, nil},
	} {
		w, r := req(true, "")
		if err := c.reply(Reply(w, r)).Else(back); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if w.Code != c.status {
			t.Errorf("%s: status %d", c.name, w.Code)
		}
		for k, v := range c.hdr {
			if got := w.Header().Get(k); got != v {
				t.Errorf("%s: %s = %q, want %q", c.name, k, got, v)
			}
		}
		for _, b := range c.body {
			if !strings.Contains(w.Body.String(), b) {
				t.Errorf("%s: body lacks %s", c.name, b)
			}
		}
		if c.name == "fail" && strings.Contains(w.Body.String(), "Saved") {
			t.Error("fail kept the success toast")
		}
	}
	w, r = req(true, "")
	if Reply(w, r).Go(ui.URL("/orders/2")); w.Header().Get("HX-Redirect") != "/orders/2" {
		t.Errorf("go: %v", w.Header())
	}
	for _, u := range []string{"https://evil.example/", "//evil.example", "/\\evil.example", "/\t/evil.example", "/ /x"} {
		w, r := req(true, "")
		if err := Reply(w, r).Else(ui.URL(u)); err != ErrNotLocal || w.Body.Len() != 0 {
			t.Errorf("Else(%q): %v", u, err)
		}
	}
	for name, f := range map[string]func(*ReplySpec){
		"two changes": func(a *ReplySpec) { a.Remove("a").Refresh("t") },
		"Fail(nil)":   func(a *ReplySpec) { a.Fail(nil) },
		"a blank id":  func(a *ReplySpec) { a.Remove(" ") },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s didn't panic", name)
				}
			}()
			w, r := req(true, "")
			f(Reply(w, r))
		}()
	}
}

func TestInActionDialog(t *testing.T) {
	_, r := req(true, "ui-action-dialog-body")
	_, plain := req(false, "ui-action-dialog-body")
	_, other := req(true, "orders")
	if !InActionDialog(r) || InActionDialog(plain) || InActionDialog(other) {
		t.Error("InActionDialog")
	}
	_ = context.Background
}

func TestDialogOrPage(t *testing.T) {
	title := i18n.Static("Reassign order")
	form := Form(actions.New(i18n.Static("Save")).To(link{"/orders/1/reassign", "POST"}), forms.New()).Cancel(ui.URL("/orders/1"))
	serve := func(hx bool, target string, status int, body templ.Component) (*httptest.ResponseRecorder, bool) {
		w, r := req(hx, target)
		r = r.WithContext(actions.Gate.With(r.Context(), actions.AllowAll))
		paged := false
		err := DialogOrPage(w, r, status, title, body, func(status int, body templ.Component) error {
			paged = true
			w.WriteHeader(status)
			return templ.Join(templ.Raw("<html>"), body).Render(r.Context(), w)
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := w.Header().Get("Vary"); got != "HX-Request, HX-Target, HX-Boosted" {
			t.Errorf("Vary = %q: a cache would mix up the two answers", got)
		}
		return w, paged
	}
	// What asks the user to correct something is shown; a sign-in that ended, a
	// body too large and a fault of the server are the scripts' to answer.
	for _, c := range []struct{ status, dialog int }{{200, 200}, {422, 422}, {409, 422}, {400, 422}, {403, 422}, {401, 401}, {413, 413}, {500, 500}, {503, 503}} {
		w, paged := serve(true, actionDialogBodyID, c.status, form)
		if paged || w.Code != c.dialog || w.Header().Get("Content-Type") != "text/html; charset=utf-8" {
			t.Errorf("%d in the dialog: paged %v, %d %v", c.status, paged, w.Code, w.Header())
		}
		wants(t, w.Body.String(), `id="ui-action-dialog-title"`, "Reassign order", `hx-post="/orders/1/reassign"`, `hx-target="#ui-action-dialog-body"`)
		lacks(t, w.Body.String(), `href="/orders/1"`, "<html>")
	}
	for _, c := range []struct {
		hx     bool
		target string
		status int
	}{{false, "", 409}, {false, actionDialogBodyID, 409}, {true, "ui-main", 422}, {true, "", 422}} {
		w, paged := serve(c.hx, c.target, http.StatusConflict, form)
		if !paged || w.Code != c.status {
			t.Errorf("%+v on its page: paged %v, %d", c, paged, w.Code)
		}
		wants(t, w.Body.String(), "<html>", "Cancel", `action="/orders/1/reassign"`)
		lacks(t, w.Body.String(), "ui-action-dialog-title", "hx-post")
	}

	// A form deeper in the body answers in the dialog too, and one that says it
	// answers on its page does that.
	w, _ := serve(true, actionDialogBodyID, 200, Section(i18n.Static("Who"), form))
	wants(t, w.Body.String(), `hx-post="/orders/1/reassign"`)
	w, _ = serve(true, actionDialogBodyID, 200, form.InDialog(false))
	lacks(t, w.Body.String(), "hx-post", "hx-target")

	// A link in the form goes where it leads, not into the dialog, and one that a
	// boosted body sends anyway gets the page.
	w, _ = serve(true, actionDialogBodyID, 200, form)
	wants(t, w.Body.String(), `hx-disinherit="hx-target hx-swap hx-sync"`)
	boosted, r := req(true, actionDialogBodyID)
	r.Header.Set("HX-Boosted", "true")
	paged := false
	if err := DialogOrPage(boosted, r, 200, title, form, func(int, templ.Component) error { paged = true; return nil }); err != nil || !paged {
		t.Errorf("a boosted link in the dialog: paged %v, %v", paged, err)
	}

	// What fails to render writes nothing, so the app's error page can.
	boom := errRefused
	rec, r := req(true, actionDialogBodyID)
	err := DialogOrPage(rec, r, 200, title, templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, _ = io.WriteString(w, "half")
		return boom
	}), func(int, templ.Component) error { return nil })
	if !errors.Is(err, boom) || rec.Body.Len() != 0 || len(rec.Header()) != 0 {
		t.Errorf("a body that fails: %v, wrote %q %v", err, rec.Body, rec.Header())
	}
	page := func(int, templ.Component) error { return nil }
	mustPanic(t, "no title", func() { _ = DialogOrPage(rec, r, 200, nil, form, page) })
	mustPanic(t, "a blank title", func() { _ = DialogOrPage(rec, r, 200, i18n.Static(" "), form, page) })
	mustPanic(t, "no body", func() { _ = DialogOrPage(rec, r, 200, title, nil, page) })
	mustPanic(t, "no page", func() { _ = DialogOrPage(rec, r, 200, title, form, nil) })
}

func TestUnavailableItemInert(t *testing.T) {
	html := render(t, MenuItem().Href(ui.URL("/x")).Submit("f").
		Attrs(templ.Attributes{"data-hx-post": "/x", "HX-Get": "/y", "commandfor": "d", "command": "show-modal", "popovertarget": "p", "data-ui-confirm": "q", "data-keep": "1"}).
		Unavailable(i18n.Static("not now")))
	for _, gone := range []string{"href", "data-hx-post", "hx-get", "HX-Get", "commandfor", "show-modal", "popovertarget", "data-ui-confirm", `type="submit"`, `form="f"`} {
		if strings.Contains(html, gone) {
			t.Errorf("an unavailable item keeps %s:\n%s", gone, html)
		}
	}
	if !strings.Contains(html, `data-keep="1"`) {
		t.Error("an unavailable item lost an attribute it may keep")
	}
}
