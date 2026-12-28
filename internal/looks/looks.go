// Package looks measures ui's pages in a real browser (ADR 0024): the space
// between a page's parts, the height of its controls, what is inside what.
// The other tests read HTML and CSS, where two parts that touch look like two
// that don't. Not API.
package looks

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/icons"
	"github.com/epistemer/ui/inputs"
	"github.com/epistemer/ui/internal/toyshop"
	"github.com/epistemer/ui/layout"
	"github.com/epistemer/ui/tables"
)

//go:embed measure.js
var measure string

func say(s string) i18n.Ter { return i18n.Static(s) }

// part is a kind of part that a page puts one after another, each time with
// ids of its own.
type part struct {
	name string
	make func(ctx context.Context, n int) templ.Component
}

var parts = []part{
	{"section", func(ctx context.Context, n int) templ.Component {
		return components.Section(say("Delivery"), elements.Paragraph(say("Before noon.")), components.QR("BP-4711").Label(say("The parcel's code")), with(elements.Alert(), "Ring twice."), elements.Paragraph(say("By Bear Post.")))
	}},
	{"rows", func(ctx context.Context, n int) templ.Component {
		return components.TableOf(stock(n)).Rows(toys(ctx, stock(n)))
	}},
	{"rows in a section", func(ctx context.Context, n int) templ.Component {
		return components.Section(name(n), components.TableOf(stock(n)).Rows(toys(ctx, stock(n))))
	}},
	{"table", func(ctx context.Context, n int) templ.Component {
		t := stock(n)
		return components.TableOf(t).Page(t.Bind(request(ctx)).Page(toys(ctx, t), 40))
	}},
	{"alert", func(context.Context, int) templ.Component {
		return with(elements.Alert().Tone(elements.Warning), "Two toys are nearly gone.")
	}},
	{"tabs", func(ctx context.Context, n int) templ.Component {
		return components.ActionTabs(name(n), actions.Resolve(ctx, open.To(ui.URL("/order")), pay.To(ui.URL("/pay"))), ui.URL("/order"))
	}},
	{"form", func(ctx context.Context, n int) templ.Component {
		f := forms.New()
		f.Text("name").Label(say("Name"))
		f.Text("secret").Label(say("Password")).Hint(forms.KindPassword)
		return components.Form(save.To(route("/toys")), f).Cancel(ui.URL("/"))
	}},
	{"refused form", func(ctx context.Context, n int) templ.Component {
		f := forms.New()
		f.Text("name").Label(say("Name")).Required()
		f.Texts("sizes").Label(say("Sizes")).Required().Options(size("small"), size("large"))
		f.Text("note").Label(say("Note")).Hint(forms.KindMultiline)
		f.List("mails", func(g *forms.Form) *forms.Field[string] { return g.Text("mail").Label(say("Mail")) }).Label(say("Mails"))
		f.List("lines", func(g *forms.Form) [3]any {
			return [3]any{g.Text("toy").Label(say("Toy")), g.Int("count").Label(say("Count")), g.Text("why").Label(say("Why"))}
		}).Label(say("Lines"))
		r := httptest.NewRequest("POST", "/toys", strings.NewReader("mails[0].mail=a@example.com&lines[0].toy=Bear&lines[1].count=2"))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		f.Submit(ctx, r) // refused: it has no name
		return components.Form(save.To(route("/toys")), f).Cancel(ui.URL("/"))
	}},
	{"form in twos", func(ctx context.Context, n int) templ.Component {
		f := forms.New()
		f.Text("name").Label(say("Name"))
		f.Int("price").Label(say("Price")).Help(say("What the shop pays, without the tax and before any discount that Bear Post gives."))
		f.Text("kind").Label(say("Kind")).Options(size("small"), size("large"))
		f.Checkbox("fragile").Label(say("Fragile"))
		f.Text("story").Label(say("Story")).Hint(forms.KindMultiline)
		f.Date("from").Label(say("Sold from"))
		f.Files("photos").Label(say("Photos"))
		f.Group("maker", func(g *forms.Form) [3]any {
			g.Label(say("Maker"))
			return [3]any{g.Text("street").Label(say("Street")), g.Text("city").Label(say("City")), g.Bool("abroad").Label(say("Abroad"))}
		})
		return components.Form(save.To(route("/toys")), f).Cancel(ui.URL("/"))
	}},
	{"buttons", func(ctx context.Context, n int) templ.Component {
		return components.ActionButtons(actions.Resolve(ctx, open.To(ui.URL("/order")), pay.To(ui.URL("/pay"))))
	}},
	{"paragraph", func(context.Context, int) templ.Component {
		return elements.Paragraph(say("Every toy is counted on Sunday."))
	}},
	{"nothing yet", func(context.Context, int) templ.Component {
		return components.EmptyState(say("No toys yet.")).Icon(icons.Inbox())
	}},
}

var (
	open = actions.New(say("Order")).Icon(icons.Eye())
	pay  = actions.New(say("Payments"))
	save = actions.New(say("Save"))
)

type size string

func (s size) Value() string                    { return string(s) }
func (s size) Label() i18n.TKer                 { return s }
func (s size) T(context.Context, ...any) string { return string(s) }
func (s size) K() string                        { return "ui.looks.size" }

// route is a POST address.
type route string

func (r route) URL() string  { return string(r) }
func (route) Method() string { return "POST" }

func with(c templ.Component, text string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return c.Render(templ.WithChildren(ctx, templ.Raw(html.EscapeString(text))), w)
	})
}

// name is a name of its own for the nth part, as a page gives each.
func name(n int) i18n.Ter { return say(fmt.Sprintf("Stock %d", n)) }

var tc = toyshop.ToyListViewColumns

func stock(n int) *tables.Table[toyshop.ToyListView] {
	return tables.New(fmt.Sprintf("stock%d", n), tc.ID,
		tables.Col(tc.Name).Searchable().Sortable(),
		tables.Col(tc.Stock).Sortable().Filter(),
		tables.Col(tc.Electric).Filter(),
	).Label(name(n)).Sizes(5, 10).Prefixed().Exportable()
}

func request(ctx context.Context) *http.Request {
	return httptest.NewRequest("GET", "/toys", nil).WithContext(ctx)
}

func toys(ctx context.Context, t *tables.Table[toyshop.ToyListView]) []toyshop.ToyListView {
	rows, _, _ := toyshop.NewStore().ListToyListView(ctx, t.Bind(request(ctx)))
	return rows
}

// pairs is an order of n kinds of part in which each comes straight after
// each, itself too, once: a de Bruijn sequence of windows of two, closed.
func pairs(n int) []int {
	var out []int
	for a := range n {
		out = append(out, a)
		for b := a + 1; b < n; b++ {
			out = append(out, a, b)
		}
	}
	return append(out, out[0])
}

// page is an app's page with every pair of parts.
func page() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		ctx = inputs.WithLabelCache(actions.Gate.With(ctx, actions.AllowAll))
		main := []templ.Component{with(layout.PageHeader(say("Orders")).Description(say("Of the last 30 days.")), "")}
		for i, p := range pairs(len(parts)) {
			main = append(main, parts[p].make(ctx, i))
		}
		return shell(templ.Join(main...)).Render(ctx, w)
	})
}

// Measured is the page as one file that measures itself under css, at three
// widths and in both directions: its body ends as <pre id="result">, "ok" or
// a line for each fault.
func Measured(css string) (string, error) {
	var b bytes.Buffer
	if err := page().Render(context.Background(), &b); err != nil {
		return "", err
	}
	inner := `<!doctype html><html lang="en" data-ui-ready><meta charset="utf-8"><title>Page</title><style>` + css + `</style><body>` + b.String()
	text, err := json.Marshal(inner) // escapes <, so nothing in it ends the script
	if err != nil {
		return "", err
	}
	return `<!doctype html><html lang="en"><meta charset="utf-8"><title>ui, measured</title><pre id="result">measuring</pre><script type="application/json" id="page">` +
		string(text) + `</script><script>` + measure + `</script></html>` + "\n", nil
}
