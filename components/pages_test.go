package components

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"
	"github.com/epistemer/models/option"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/forms"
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
		lacks(t, got, "Cancel")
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
		lacks(t, got, `type="submit"`)
	})
	t.Run("the address stays the action's", func(t *testing.T) {
		got := rendered(t, refusing(), Form(saveToy.To(post), nameForm()).Attrs(templ.Attributes{"action": "/elsewhere", "id": "toy"}))
		wants(t, got, `action="/toys/new"`, `id="toy"`)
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

func TestRowsSelectableNeedsALabel(t *testing.T) {
	tv := TableOf(tables.New("kinds", toyID, tables.Col(toyKind)).Label(i18n.Static("Kinds")))
	mustPanic(t, "no row label", func() { rendered(t, refusing(), tv.Rows([]toy{{ID: 1}}).Selectable()) })
}

func TestDetails(t *testing.T) {
	tv := TableOf(toysTable()).Tone(toyKind, func(r toy) elements.Tone { return elements.Success })
	bear := toy{ID: 1, Name: "Bear", Kind: "tin"}

	got := rendered(t, refusing(), tv.Details(bear))
	wants(t, got, "<dl", "Name", "Kind", `href="/makers/1"`, `data-tone="success"`, "tin")
	if strings.Index(got, "Name") > strings.Index(got, "Kind") {
		t.Error("the rows aren't in the columns' order")
	}
	got = rendered(t, templ.WithChildren(refusing(), DetailRow(i18n.Static("Age"))), tv.Details(bear, toyKind))
	wants(t, got, "Kind", "Age")
	lacks(t, got, "Bear")

	// No value, no badge; and a column the table doesn't show is a mistake.
	lacks(t, rendered(t, refusing(), tv.Details(toy{ID: 2, Name: "Kite"})), "ui-badge")
	mustPanic(t, "doesn't show", func() { rendered(t, refusing(), tv.Details(bear, toyID)) })
	mustPanic(t, "not an enum", func() { TableOf(toysTable()).Tone(toyName, nil) })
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
}
