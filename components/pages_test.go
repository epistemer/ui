package components

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"
	"github.com/epistemer/models/option"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/inputs"
	"github.com/epistemer/ui/tables"
)

// The pieces of a page that holds no HTML (amendment A17).

type methodLink struct{ url, method string }

func (l methodLink) URL() string    { return l.url }
func (l methodLink) Method() string { return l.method }

func refusing(urls ...string) context.Context {
	return actions.Gate.With(context.Background(), func(l ui.Link) bool {
		for _, u := range urls {
			if l.URL() == u {
				return false
			}
		}
		return true
	})
}

func rendered(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var b bytes.Buffer
	if err := c.Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func wants(t *testing.T, got string, in ...string) {
	t.Helper()
	for _, w := range in {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in\n%s", w, got)
		}
	}
}

func lacks(t *testing.T, got string, out ...string) {
	t.Helper()
	for _, w := range out {
		if strings.Contains(got, w) {
			t.Errorf("has %q in\n%s", w, got)
		}
	}
}

func mustPanic(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r == nil || !strings.Contains(r.(string), want) {
			t.Errorf("panic %v, want one with %q", r, want)
		}
	}()
	f()
}

var saveToy = actions.New(i18n.Static("Save"))

func nameForm() *forms.Form {
	f := forms.New()
	f.Text("name").Label(i18n.Static("Name")).Required()
	return f
}

func TestForm(t *testing.T) {
	post, list := methodLink{"/toys/new", "POST"}, ui.URL("/toys")

	t.Run("a page's form", func(t *testing.T) {
		got := rendered(t, refusing(), Form(saveToy.To(post), nameForm()).Cancel(list))
		wants(t, got, `action="/toys/new"`, `method="post"`, `name="name"`, `type="submit"`, `href="/toys"`)
		lacks(t, got, "enctype", "hx-post", "ui-alert")
	})
	t.Run("not there when the gate refuses it", func(t *testing.T) {
		if got := rendered(t, refusing("/toys/new"), Form(saveToy.To(post), nameForm()).Cancel(list)); got != "" {
			t.Errorf("a refused form rendered %s", got)
		}
	})
	t.Run("no Cancel to a page the viewer can't open", func(t *testing.T) {
		lacks(t, rendered(t, refusing("/toys"), Form(saveToy.To(post), nameForm()).Cancel(list)), "/toys\"", "Cancel")
	})
	t.Run("errors", func(t *testing.T) {
		f := nameForm()
		r := httptest.NewRequest("POST", "/toys/new", strings.NewReader(url.Values{"name": {""}}.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if f.Submit(r.Context(), r) {
			t.Fatal("an empty required field submitted")
		}
		got := rendered(t, refusing(), Form(saveToy.To(post), f))
		wants(t, got, `aria-invalid="true"`)
		f.Fail(errors.Key("test.taken", "another toy has this name", errors.Conflict))
		wants(t, rendered(t, refusing(), Form(saveToy.To(post), f)), "ui-alert", "another toy has this name", `aria-invalid="true"`)
	})
	t.Run("files, in a list's rows too", func(t *testing.T) {
		f := forms.New()
		f.File("photo").Label(i18n.Static("Photo"))
		wants(t, rendered(t, refusing(), Form(saveToy.To(post), f)), `enctype="multipart/form-data"`)

		type row struct{ x any }
		f = forms.New()
		f.List("pages", func(g *forms.Form) row { return row{g.File("scan").Label(i18n.Static("Scan"))} }).Label(i18n.Static("Pages"))
		wants(t, rendered(t, refusing(), Form(saveToy.To(post), f)), `enctype="multipart/form-data"`)
	})
	t.Run("in the action dialog", func(t *testing.T) {
		got := rendered(t, refusing(), Form(saveToy.To(post), nameForm()).Cancel(list).InDialog(true))
		wants(t, got, `hx-post="/toys/new"`, `hx-target="#ui-action-dialog-body"`)
		// Cancel closes the dialog, whether or not the page's form has one,
		// and goes nowhere.
		for _, f := range []FormSpec{Form(saveToy.To(post), nameForm()), Form(saveToy.To(post), nameForm()).Cancel(list)} {
			got := rendered(t, refusing(), f.InDialog(true))
			wants(t, got, `command="close" commandfor="ui-action-dialog"`, "Cancel")
			lacks(t, got, `href="/toys"`)
		}
	})
	t.Run("a GET form", func(t *testing.T) {
		got := rendered(t, refusing(), Form(saveToy.To(list), nameForm()).InDialog(true))
		wants(t, got, `method="get"`)
		lacks(t, got, "hx-post")
	})
	t.Run("children take the place of the fields", func(t *testing.T) {
		ctx := templ.WithChildren(refusing(), templ.Raw(`<b>mine</b>`))
		got := rendered(t, ctx, Form(saveToy.To(post), nameForm()))
		wants(t, got, "<b>mine</b>", `type="submit"`)
		lacks(t, got, `name="name"`)
	})
	t.Run("the submit is the action", func(t *testing.T) {
		del := actions.New(i18n.Static("Delete")).Danger().Confirm(i18n.Static("Delete it?"))
		wants(t, rendered(t, refusing(), Form(del.To(post), nameForm())), `data-tone="danger"`, `data-ui-confirm="Delete it?"`)
		got := rendered(t, refusing(), Form(del.To(post).Unless(errors.Key("test.sold", "it is sold", errors.Conflict)), nameForm()))
		wants(t, got, `aria-disabled="true"`, "it is sold")
		// Enter in the field presses the first submit button, which refuses.
		if at := strings.Index(got, `<button type="submit" disabled hidden>`); at < 0 || strings.Count(got, `type="submit"`) != 1 {
			t.Errorf("an unavailable form can be submitted: %s", got)
		}
	})
	t.Run("the address stays the action's", func(t *testing.T) {
		got := rendered(t, refusing(), Form(saveToy.To(post), nameForm()).Attrs(templ.Attributes{"action": "/elsewhere", "id": "toy"}))
		wants(t, got, `action="/toys/new"`, `id="toy"`)
		at := templ.Attributes{"hx-post": "/elsewhere", "hx-target": "#other", "hx-delete": "/toys/1",
			"data-hx-post": "/elsewhere", "data-hx-target": "#other", "data-hx-swap": "none"}
		lacks(t, rendered(t, refusing(), Form(saveToy.To(post), nameForm()).Attrs(at)), "/elsewhere", "/toys/1")
		at["hx-sync"], at["data-hx-sync"], at["hx-disinherit"], at["data-hx-disinherit"] = "#other", "#other", "#other", "#other"
		got = rendered(t, refusing(), Form(saveToy.To(post), nameForm()).InDialog(true).Attrs(at))
		wants(t, got, `hx-post="/toys/new"`, `hx-target="#ui-action-dialog-body"`)
		lacks(t, got, "/elsewhere", "#other", "data-hx-")
	})
	t.Run("two presses are one request", func(t *testing.T) {
		// On a page too, whose body may be boosted (A39).
		wants(t, rendered(t, refusing(), Form(saveToy.To(post), nameForm())), `hx-disinherit="hx-sync"`, `hx-sync="this:drop"`)
		lacks(t, rendered(t, refusing(), Form(saveToy.To(methodLink{"/toys", "GET"}), nameForm())), "hx-sync")
	})
	t.Run("off is for a password too", func(t *testing.T) {
		const fresh = `autocomplete="new-password"`
		key := func() *forms.Form {
			f := forms.New()
			f.Text("account").Label(i18n.Static("Account"))
			f.Text("key").Label(i18n.Static("Key")).Hint(forms.KindPassword)
			f.Group("more", func(g *forms.Form) *forms.Field[string] {
				return g.Text("code").Label(i18n.Static("Code")).Hint(forms.KindPassword)
			})
			return f
		}
		off := "off"
		for _, c := range []struct {
			value any
			want  int
		}{{off, 2}, {" OFF", 2}, {&off, 2}, {templ.KV(off, true), 2}, {templ.KV(off, false), 0}, {"on", 0}, {(*string)(nil), 0}, {true, 0}} {
			for _, dialog := range []bool{false, true} {
				got := rendered(t, refusing(), Form(saveToy.To(post), key()).InDialog(dialog).Attrs(templ.Attributes{"autocomplete": c.value}))
				if n := strings.Count(got, fresh); n != c.want {
					t.Errorf("autocomplete=%#v: %d passwords are safe from a saved login, want %d: %s", c.value, n, c.want, got)
				}
			}
		}
		// In the rows of a list, the blank one that a script adds too, and above the fields.
		rows := forms.New()
		rows.List("keys", func(g *forms.Form) *forms.Field[string] {
			return g.Text("key").Label(i18n.Static("Key")).Hint(forms.KindPassword)
		}).Label(i18n.Static("Keys")).MinItems(1)
		above := inputs.Field(slices.Collect(key().Controls())[1])
		got := rendered(t, refusing(), Form(saveToy.To(post), rows).Before(above).Attrs(templ.Attributes{"autocomplete": "off"}))
		if n, all := strings.Count(got, fresh), strings.Count(got, `type="password"`); n != all || all != 3 {
			t.Errorf("%d of %d passwords are safe from a saved login, want 3 of 3: %s", n, all, got)
		}
		// A sign-in form is for the browser to fill.
		lacks(t, rendered(t, refusing(), Form(saveToy.To(post), key())), "autocomplete")
		// A field that says it itself keeps what it says.
		f := key()
		own := templ.WithChildren(refusing(), inputs.Field(slices.Collect(f.Controls())[1]).Attrs(templ.Attributes{"autocomplete": "one-time-code"}))
		got = rendered(t, own, Form(saveToy.To(post), f).Attrs(templ.Attributes{"autocomplete": "off"}))
		wants(t, got, `autocomplete="one-time-code"`)
		lacks(t, got, fresh)
	})
	t.Run("what no form can send panics", func(t *testing.T) {
		mustPanic(t, "GET or POST", func() { rendered(t, refusing(), Form(saveToy.To(methodLink{"/toys/1", "DELETE"}), nameForm())) })
		mustPanic(t, "Dialog action", func() {
			rendered(t, refusing(), Form(actions.New(i18n.Static("Edit")).Dialog().To(list), nameForm()))
		})
		mustPanic(t, "no form", func() { Form(saveToy.To(post), nil) })
	})
}

type kind string

func (k kind) Value() string    { return string(k) }
func (k kind) Label() i18n.TKer { return i18n.Key("test.kind."+string(k), string(k)) }

type toy struct {
	ID    int64
	Name  string
	Maker int64
	Kind  kind
}

var (
	toyID   = column.Column[toy]{Name: "id", Label: i18n.Key("t.id", "ID"), Kind: column.Integer, Get: func(r toy) column.Value { return column.Value{Int: r.ID} }}
	toyName = column.Column[toy]{Name: "name", Label: i18n.Key("t.name", "Name"), Kind: column.Text, Get: func(r toy) column.Value { return column.Value{Text: r.Name} }}
	toyKind = column.Column[toy]{Name: "kind", Label: i18n.Key("t.kind", "Kind"), Kind: column.Enum, Options: []option.SelectOption{kind("wood"), kind("tin")}, Get: func(r toy) column.Value {
		if r.Kind == "" {
			return column.Value{Null: true}
		}
		return column.Value{Enum: r.Kind}
	}}
)

func toysTable() *tables.Table[toy] {
	return tables.New("toys", toyID,
		tables.Col(toyName).Link(func(r toy) ui.Link { return ui.URL("/makers/1") }),
		tables.Col(toyKind),
	).Label(i18n.Static("Toys"))
}

func TestRows(t *testing.T) {
	rows := []toy{{ID: 1, Name: "Bear"}, {ID: 2, Name: "Kite"}}
	tv := TableOf(toysTable().Empty(i18n.Static("No toys yet.")))

	got := rendered(t, refusing(), tv.Rows(rows))
	wants(t, got, `id="toys"`, `id="toys-row-1"`, "Bear", "Kite", "<caption")
	lacks(t, got, "<form", "ui-pagination", `type="search"`, "checkbox")

	wants(t, rendered(t, refusing(), tv.Rows(nil)), "<caption", "No toys yet.", `colspan="2"`)
	wants(t, rendered(t, refusing(), tv.Rows(rows).Key("a b").Label(i18n.Static("Old toys"))), `id="toys-rows-a_20b"`, "Old toys")

	got = rendered(t, refusing(), tv.Rows(rows).Selectable("2"))
	wants(t, got, `checked name="selected" type="checkbox" value="2"`, `name="selected" type="checkbox" value="1"`)
	lacks(t, got, `form="`, `checked name="selected" type="checkbox" value="1"`)
	lacks(t, rendered(t, refusing(), tv.Rows(nil).Selectable()), "checkbox")
}

// TestLinkOnEveryKind: a linked column of any kind shows in the link what it
// shows without one.
func TestLinkOnEveryKind(t *testing.T) {
	day := time.Date(2026, 12, 22, 9, 30, 0, 0, time.UTC)
	cell := func(t *testing.T, k column.Kind, v column.Value, linked bool) string {
		col := column.Column[toy]{Name: "it", Label: i18n.Key("t.it", "It"), Kind: k, Get: func(toy) column.Value { return v }}
		if k == column.Enum {
			col.Options = []option.SelectOption{kind("wood")}
		}
		c := tables.Col(col)
		if linked {
			c = c.Link(func(toy) ui.Link { return ui.URL("/toys/1") })
		}
		got := rendered(t, refusing(), TableOf(tables.New("toys", toyID, c).Label(i18n.Static("Toys"))).Rows([]toy{{ID: 1}}))
		_, got, _ = strings.Cut(got, "<tbody")
		_, got, _ = strings.Cut(got, "<td")
		_, got, _ = strings.Cut(got, ">")
		got, _, ok := strings.Cut(got, "</td>")
		if !ok {
			t.Fatal("no cell")
		}
		return got
	}
	const open = `<a class="ui-link" href="/toys/1">`
	for name, c := range map[string]struct {
		kind  column.Kind
		value column.Value
	}{
		"integer":           {column.Integer, column.Value{Int: 1001}},
		"zero":              {column.Integer, column.Value{}},
		"number":            {column.Number, column.Value{Num: 12.5}},
		"numeric":           {column.Number, column.Numeric("12.50")},
		"bool":              {column.Bool, column.Value{Bool: true}},
		"date":              {column.Date, column.Value{Time: day}},
		"date out of range": {column.Date, column.Value{Text: "infinity"}},
		"time":              {column.Time, column.Value{Time: day}},
		"time out of range": {column.Time, column.Value{Text: "-infinity"}},
		"enum":              {column.Enum, column.Value{Enum: kind("wood")}},
	} {
		if got, want := cell(t, c.kind, c.value, true), open+cell(t, c.kind, c.value, false)+"</a>"; got != want {
			t.Errorf("%s: got %s, want %s", name, got, want)
		}
	}
	if got := cell(t, column.Text, column.Value{Text: "Bear"}, true); got != open+"Bear</a>" {
		t.Errorf("text: %s", got)
	}
	// With nothing to show there is nothing to click.
	for _, k := range []column.Kind{column.Text, column.Date, column.Time, column.Enum} {
		if got := cell(t, k, column.Value{}, true); strings.Contains(got, "<a") || !strings.Contains(got, "ui-empty") {
			t.Errorf("an empty value of kind %v: %s", k, got)
		}
	}
}

func TestRowsSelectableNeedsALabel(t *testing.T) {
	tv := TableOf(tables.New("kinds", toyID, tables.Col(toyKind)).Label(i18n.Static("Kinds")))
	mustPanic(t, "no row label", func() { rendered(t, refusing(), tv.Rows([]toy{{ID: 1}}).Selectable()) })
	mustPanic(t, "no row label", func() { rendered(t, refusing(), tv.Rows(nil).Selectable()) }) // before there is a row
}

// A row action's answer has the shape of the rows it goes into.
func TestARowOfRows(t *testing.T) {
	tv := TableOf(toysTable())
	bear := toy{ID: 1, Name: "Bear", Kind: "tin"}
	rows := tv.Rows([]toy{bear}).Selectable("1")
	page, row := rendered(t, refusing(), rows), rendered(t, refusing(), rows.Row(bear))
	if !strings.Contains(page, row) {
		t.Errorf("the row alone isn't the row in the table:\n%s\n%s", row, page)
	}
	wants(t, row, `type="checkbox"`, "checked", `id="`+rows.RowID("1")+`"`)
	lacks(t, rendered(t, refusing(), tv.Rows(nil).Row(bear)), "checkbox")

	// One that its action left with no action keeps the table's shape: a
	// one-time action, such as a cancellation.
	once := TableOf(toysTable().Actions(func(ctx context.Context, x toy) []actions.Item {
		if x.Kind == "sold" {
			return nil
		}
		return actions.Resolve(ctx, actions.New(i18n.Static("Sell")).To(ui.URL("/toys/sell")))
	}))
	sold := toy{ID: 1, Name: "Bear", Kind: "sold"}
	for what, gone := range map[string]string{"page": rendered(t, refusing(), once.Row(sold)), "rows": rendered(t, refusing(), once.Rows(nil).Row(sold))} {
		had := rendered(t, refusing(), once.Rows([]toy{bear}).Row(bear))
		if n := strings.Count(gone, "<td"); n != strings.Count(had, "<td") {
			t.Errorf("%s: a row with no action left has %d cells, and had %d", what, n, strings.Count(had, "<td"))
		}
	}

	// Under a key a record can be on the page twice: no id repeats.
	keyed := rows.Key("chosen")
	if keyed.RowID("1") == rows.RowID("1") {
		t.Error("a key doesn't set its rows' ids apart")
	}
	both := page + rendered(t, refusing(), keyed)
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`\bid="([^"]+)"`).FindAllStringSubmatch(both, -1) {
		if seen[m[1]] {
			t.Errorf("the id %s is there twice", m[1])
		}
		seen[m[1]] = true
	}
	wants(t, rendered(t, refusing(), keyed.Row(bear)), `id="`+keyed.RowID("1")+`"`)
}

func TestALinkTheGateRefusesIsText(t *testing.T) {
	tv := TableOf(toysTable())
	rows := []toy{{ID: 1, Name: "Bear"}}
	wants(t, rendered(t, refusing(), tv.Rows(rows)), `href="/makers/1"`)
	got := rendered(t, refusing("/makers/1"), tv.Rows(rows))
	wants(t, got, "Bear")
	lacks(t, got, "href=")
}

func TestATableWithNothingToSearchHasNoSearchBox(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/toys", nil).WithContext(refusing())
	tb := toysTable()
	got := rendered(t, r.Context(), TableOf(tb).Page(tb.Bind(r).Page([]toy{{ID: 1, Name: "Bear"}}, 1)))
	lacks(t, got, `type="search"`, "ui-table-tools", "Search")
	wants(t, got, `id="toys-state"`)

	// Nor does it take the q of another search on the page for its own.
	r = httptest.NewRequest(http.MethodGet, "/toys?q=bear", nil).WithContext(refusing())
	v := toysTable().Bind(r).Page([]toy{{ID: 1, Name: "Bear"}}, 1)
	if slices.Contains(v.Own, "q") || !slices.Contains(v.Hidden, [2]string{"q", "bear"}) || v.Clear != "" {
		t.Errorf("another search's q: own %v, hidden %v, clear %q", v.Own, v.Hidden, v.Clear)
	}
}
