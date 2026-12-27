package components

import (
	"context"
	"io"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/tables"
)

// A record's page (amendment A26).

type plush struct{ v column.Value }

// plushCol is a column of kind k whose value is the row's.
func plushCol(name string, k column.Kind) column.Column[plush] {
	return column.Column[plush]{Name: name, Label: i18n.Key("t.plush."+name, name), Kind: k, Get: func(p plush) column.Value { return p.v }}
}

type plushSize struct{}

func (plushSize) Value() string    { return "large" }
func (plushSize) Label() i18n.TKer { return i18n.Key("t.large", "Large") }

var (
	plushKey = column.Column[plush]{Name: "id", Label: i18n.Key("t.id", "ID"), Kind: column.Integer, Get: func(plush) column.Value { return column.Value{Int: 7} }}
	plushDay = time.Date(2026, 12, 22, 23, 30, 0, 0, time.UTC)

	cellOf  = regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)
	valueOf = regexp.MustCompile(`(?s)<dd class="ui-detail-value">(.*?)</dd>`)
)

// inner is the one match of re in html.
func inner(t *testing.T, re *regexp.Regexp, html string) string {
	t.Helper()
	m := re.FindAllStringSubmatch(html, -1)
	if len(m) != 1 {
		t.Fatalf("%d of %s in\n%s", len(m), re, html)
	}
	return m[0][1]
}

// A fact's value is the table's cell of the same column, whatever it holds.
func TestAFactIsItsTablesCell(t *testing.T) {
	to := func(plush) ui.Link { return ui.URL("/plush/7") }
	price := func(plush) i18n.Ter { return i18n.Static("EGP 5.00") }
	src := func(plush) ui.Link { return ui.URL("/plush/7.png") }
	alt := func(plush) i18n.Ter { return i18n.Static("A bear") }
	text, number := plushCol("name", column.Text), plushCol("n", column.Integer)

	cairo := time.FixedZone("Cairo", 2*60*60)
	open, shut := ui.Zone.With(refusing(), cairo), ui.Zone.With(refusing("/plush/7"), cairo)
	for name, c := range map[string]struct {
		col  tables.Column[plush]
		v    column.Value
		has  string // what the value must hold, so that two blanks don't pass
		lack string
		ctx  context.Context
	}{
		"text":           {col: tables.Col(text), v: column.Value{Text: "Bear <3"}, has: "Bear &lt;3"},
		"blank text":     {col: tables.Col(text), v: column.Value{Text: " "}, has: "ui-empty"},
		"null":           {col: tables.Col(number).Amount(price), v: column.Value{Null: true}, has: "ui-empty", lack: "EGP"},
		"integer":        {col: tables.Col(number), v: column.Value{Int: 12}, has: "12"},
		"number":         {col: tables.Col(plushCol("w", column.Number)), v: column.Value{Text: "1.50"}, has: "1.50"},
		"amount":         {col: tables.Col(number).Amount(price), v: column.Value{Int: 500}, has: "EGP 5.00"},
		"bool":           {col: tables.Col(plushCol("soft", column.Bool)), v: column.Value{Bool: true}, has: `data-value="true"`},
		"date":           {col: tables.Col(plushCol("day", column.Date)), v: column.Value{Time: plushDay}, has: "2026-12-22"},
		"time, in zone":  {col: tables.Col(plushCol("at", column.Time)), v: column.Value{Time: plushDay}, has: "2026-12-23T01:30"},
		"infinite time":  {col: tables.Col(plushCol("at", column.Time)), v: column.Value{Text: "infinity"}, has: "infinity"},
		"enum":           {col: tables.Col(plushCol("size", column.Enum)), v: column.Value{Enum: plushSize{}}, has: `<span class="ui-text">Large</span>`, lack: "ui-badge"},
		"link":           {col: tables.Col(text).Link(to), v: column.Value{Text: "Bear"}, has: `href="/plush/7"`},
		"refused link":   {col: tables.Col(text).Link(to), v: column.Value{Text: "Bear"}, has: "Bear", lack: "href", ctx: shut},
		"linked integer": {col: tables.Col(number).Link(to), v: column.Value{Int: 12}, has: `href="/plush/7"`},
		"image":          {col: tables.Col(text).Image(src, alt), v: column.Value{Text: "x"}, has: `alt="A bear"`, lack: "data-ui-zoom"},
		"zoomed image":   {col: tables.Col(text).Image(src, alt).Zoom(), v: column.Value{Text: "x"}, has: "data-ui-zoom"},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := c.ctx
			if ctx == nil {
				ctx = open
			}
			table := TableOf(tables.New("plush", plushKey, c.col).Label(i18n.Static("Plush")))
			facts := FactsOf(i18n.Static("Plush"), c.col)
			if err := facts.Check(); err != nil {
				t.Fatal(err)
			}
			html := rendered(t, ctx, facts.Of(plush{c.v}))
			got, want := inner(t, valueOf, html), inner(t, cellOf, rendered(t, ctx, table.Rows([]plush{{c.v}})))
			if strings.TrimSpace(got) != strings.TrimSpace(want) {
				t.Errorf("the fact is\n%s\nand the cell\n%s", got, want)
			}
			wants(t, got, c.has)
			if c.lack != "" {
				lacks(t, got, c.lack)
			}
			lacks(t, html, "<td", "<table", "data-kind")
		})
	}
}

func TestFacts(t *testing.T) {
	name, n := plushCol("name", column.Text), plushCol("n", column.Integer)
	title := i18n.Static("Bear & Co")
	bear := plush{column.Value{Text: "Bear", Int: 3}}

	t.Run("a card with the title, the facts in order and more", func(t *testing.T) {
		got := rendered(t, refusing(), FactsOf(title, FactCol(name), FactCol(n)).
			Of(bear, Fact(i18n.Static("Seen"), elements.Text(i18n.Static("twice"))), nil, Fact(i18n.Static("Lost"), nil)))
		wants(t, got, "ui-card-header", "<h2", "Bear &amp; Co")
		last := 0
		for _, s := range []string{"</h2>", "<dl", ">name<", "Bear</", ">n<", ">3<", ">Seen<", ">twice<", ">Lost<", "ui-empty", "</dl>"} {
			i := strings.Index(got[last:], s)
			if i < 0 {
				t.Fatalf("no %q after the one before it in\n%s", s, got)
			}
			last += i
		}
	})
	t.Run("a Cell of its own", func(t *testing.T) {
		facts := FactsOf(title, FactCol(name), FactCol(n)).
			Cell(name, func(p plush) templ.Component { return elements.Prose(p.v.Text) })
		got := rendered(t, refusing(), facts.Of(bear))
		wants(t, got, `<p class="ui-paragraph">Bear</p>`, ">3<")
		lacks(t, got, "ui-empty")
		// Prose writes nothing for a blank text, and a fact says so.
		wants(t, rendered(t, refusing(), facts.Of(plush{})), "ui-empty")
	})
	t.Run("a value's error is the page's", func(t *testing.T) {
		boom := errors.Key("t.boom", "boom", errors.Internal)
		bad := templ.ComponentFunc(func(context.Context, io.Writer) error { return boom })
		var b strings.Builder
		if err := FactsOf(title, FactCol(name)).Of(bear, Fact(i18n.Static("X"), bad)).Render(refusing(), &b); !errors.Is(err, boom) {
			t.Errorf("err = %v", err)
		}
	})
}

func TestFactsMistakes(t *testing.T) {
	name, n := plushCol("name", column.Text), plushCol("n", column.Integer)
	many, bare := plushCol("ids", column.Many), plushCol("bare", column.Text)
	many.Elem, bare.Label = column.Integer, nil
	blankLabel, unread := plushCol("blank", column.Text), plushCol("unread", column.Text)
	blankLabel.Label, unread.Get = i18n.Key("t.blank", " "), nil
	title := i18n.Static("Bear")
	badge := func(plush) templ.Component { return elements.Empty() }
	for want, facts := range map[string]*FactsView[plush]{
		"no title":               FactsOf(nil, FactCol(name)),
		"needs its name":         FactsOf(i18n.Static(" "), FactCol(name)),
		"no columns":             FactsOf[plush](title),
		`"name" is listed`:       FactsOf(title, FactCol(name), FactCol(n), FactCol(name)),
		`Cell on "n"`:            FactsOf(title, FactCol(name)).Cell(n, badge),
		`Searchable on "name"`:   FactsOf(title, FactCol(n), FactCol(name).Searchable()),
		`Sortable on "name"`:     FactsOf(title, FactCol(name).Sortable()),
		`Filter on "name"`:       FactsOf(title, FactCol(name).Filter()),
		`Remote on "n"`:          FactsOf(title, FactCol(n).Remote(ui.URL("/s"), noLabels{})),
		`Hidden on "name"`:       FactsOf(title, FactCol(name).Hidden()),
		`Total on "n"`:           FactsOf(title, FactCol(n).Total()),
		`CSV on "n"`:             FactsOf(title, FactCol(n).CSV(func(plush) string { return "" })),
		`"ids" holds many`:       FactsOf(title, FactCol(many)),
		`"bare" has no label`:    FactsOf(title, FactCol(bare)),
		`"blank" has no label`:   FactsOf(title, FactCol(blankLabel)),
		`"unread" has no Get`:    FactsOf(title, FactCol(unread)),
		`"name" with no address`: FactsOf(title, FactCol(name).Image(nil, func(plush) i18n.Ter { return title })),
		`Amount on "name"`:       FactsOf(title, FactCol(name).Amount(func(plush) i18n.Ter { return title })),
		`Zoom on "name", which`:  FactsOf(title, FactCol(name).Zoom()),
	} {
		if err := facts.Check(); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Check() = %v, want one with %q", err, want)
		}
		mustPanic(t, want, func() { facts.Of(plush{}) })
	}
}

// A Cell that gives no component shows nothing, not the column's own value.
func TestACellMayShowNothing(t *testing.T) {
	name := plushCol("name", column.Text)
	v := FactsOf(i18n.Static("Bear"), FactCol(name)).Cell(name, func(plush) templ.Component { return nil })
	got := rendered(t, refusing(), v.Of(plush{column.Value{Text: "secret"}}))
	wants(t, got, "ui-empty")
	lacks(t, got, "secret")
	// Every request shares the declaration, so no request may change it.
	mustPanic(t, "after the FactsOf's first use", func() { v.Cell(name, nil) })
}

type noLabels struct{}

func (noLabels) LabelOf(context.Context, string) (string, bool, error) { return "", false, nil }

func TestActionTabs(t *testing.T) {
	label := i18n.Static("Order")
	details, payments, refunds := actions.New(i18n.Static("Details")), actions.New(i18n.Static("Payments")), actions.New(i18n.Static("Refunds"))
	unpaid := errors.Key("t.unpaid", "not paid yet", errors.Conflict)
	tabs := func(ctx context.Context, current ui.Link) string {
		return rendered(t, ctx, ActionTabs(label, actions.Resolve(ctx,
			details.To(ui.URL("/o/1")),
			payments.To(ui.URL("/o/1/payments")),
			refunds.To(ui.URL("/o/1/refunds")).Unless(unpaid),
		), current))
	}

	got := tabs(refusing(), ui.URL("/o/1/payments"))
	wants(t, got, `aria-label="Order"`, `href="/o/1"`, "Details", `aria-disabled="true"`, "not paid yet")
	lacks(t, got, `href="/o/1/refunds"`)
	if n := strings.Count(got, "aria-current"); n != 1 || !regexp.MustCompile(`<a[^>]*aria-current="page"[^>]*href="/o/1/payments"`).MatchString(got) {
		t.Errorf("%d current tabs, want the payments' alone:\n%s", n, got)
	}
	lacks(t, tabs(refusing("/o/1/payments"), ui.URL("/o/1")), "Payments", "/o/1/payments")
	// The page shown stays current though its action is unavailable.
	got = tabs(refusing(), ui.URL("/o/1/refunds"))
	wants(t, got, `aria-current="page"`)
	lacks(t, got, "aria-disabled")
	lacks(t, tabs(refusing(), nil), "aria-current")

	if got := rendered(t, refusing(), ActionTabs(label, nil, ui.URL("/o/1"))); got != "" {
		t.Errorf("no items rendered %s", got)
	}
	mustPanic(t, "with no label", func() { rendered(t, refusing(), ActionTabs(i18n.Static(" "), nil, nil)) })
	mustPanic(t, "no label", func() {
		rendered(t, refusing(), ActionTabs(label, []actions.Item{{URL: "/o/1", Kind: actions.Navigate}}, nil))
	})
	// An item with no address is no page, so it isn't the page shown when the
	// page shown has none either.
	lacks(t, rendered(t, refusing(), ActionTabs(label, []actions.Item{{Label: label, Kind: actions.Navigate, Reason: unpaid}}, nil)), "aria-current")
	for _, a := range []actions.Bound{
		details.To(methodLink{"/o/1", "POST"}),
		actions.New(i18n.Static("Details")).Dialog().To(ui.URL("/o/1")),
	} {
		mustPanic(t, "a tab is a page", func() {
			rendered(t, refusing(), ActionTabs(label, actions.Resolve(refusing(), a), nil))
		})
	}
}

// A link that a page words itself asks the gate as a Link column does.
func TestAllowedLink(t *testing.T) {
	to, text := ui.URL("/o/1"), i18n.Static("Order <1>")
	wants(t, rendered(t, refusing(), AllowedLink(to, text)), `<a class="ui-link" href="/o/1">Order &lt;1&gt;</a>`)
	got := rendered(t, refusing("/o/1"), AllowedLink(to, text))
	wants(t, got, "Order &lt;1&gt;")
	lacks(t, got, "<a", "/o/1")
	for _, none := range []ui.Link{nil, ui.URL(""), ui.URL("javascript:alert(1)")} {
		lacks(t, rendered(t, refusing(), AllowedLink(none, text)), "<a", "href")
	}
	wants(t, rendered(t, refusing(), AllowedLink(to, i18n.Static(" "))), "ui-empty")
}

func TestSection(t *testing.T) {
	title := i18n.Static("Parts <a>")
	got := rendered(t, refusing(), Section(title, elements.Text(i18n.Static("one")), nil, elements.Text(i18n.Static("two"))))
	wants(t, got, `<h2`, "Parts &lt;a&gt;", "one", "two")
	if strings.Index(got, "one") > strings.Index(got, "two") {
		t.Errorf("the parts are out of order in\n%s", got)
	}
	// What is drawn inside a component with children doesn't get those children.
	part := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error { return templ.GetChildren(ctx).Render(ctx, w) })
	lacks(t, rendered(t, templ.WithChildren(refusing(), elements.Text(i18n.Static("outer"))), Section(title, part)), "outer")
	for _, none := range []i18n.Ter{nil, i18n.Static(" ")} {
		mustPanic(t, "Section with no title", func() { rendered(t, refusing(), Section(none, part)) })
		mustPanic(t, "Facts with no title", func() { rendered(t, refusing(), Facts(none, Fact(title, part))) })
	}
}

func TestFactsWithoutAView(t *testing.T) {
	title := i18n.Static("Answer")
	fee := Fact(i18n.Static("Fee"), elements.Text(i18n.Static("2.50")))
	got := rendered(t, refusing(), Facts(title, fee, nil))
	if of := rendered(t, refusing(), FactsOf(title, FactCol(plushCol("fee", column.Text))).Of(plush{column.Value{Text: "2.50"}})); strings.ReplaceAll(of, ">fee<", ">Fee<") != got {
		t.Errorf("Facts draws\n%s\nand FactsOf\n%s", got, of)
	}
	none := rendered(t, refusing(), Facts(title))
	wants(t, none, "Answer", "ui-empty")
	lacks(t, none, "<dl")
}

// A table in a section of the same name says it once, to a screen reader
// only; one with a name of its own shows it.
func TestSectionSaysItsTablesNameOnce(t *testing.T) {
	rows := TableOf(toysTable()).Rows([]toy{{ID: 1, Name: "Bear"}})
	const hidden = `class="ui-visually-hidden">Toys</caption>`
	wants(t, rendered(t, refusing(), Section(i18n.Static("Toys"), rows)), ">Toys</h2>", hidden)
	lacks(t, rendered(t, refusing(), Section(i18n.Static("In the shop"), rows)), hidden)
	lacks(t, rendered(t, refusing(), rows), hidden)
}

func TestFormBefore(t *testing.T) {
	f := forms.New()
	f.Text("why").Label(i18n.Static("Why"))
	send := actions.New(i18n.Key("t.send", "Send")).To(ui.URL("/send"))
	rows := elements.Text(i18n.Static("the <rows>"))
	got := rendered(t, refusing(), Form(send, f).Before(rows, nil))
	form, part, field := strings.Index(got, "<form"), strings.Index(got, "the &lt;rows&gt;"), strings.Index(got, `name="why"`)
	if form < 0 || part < form || field < part {
		t.Errorf("form at %d, the part at %d, the field at %d in\n%s", form, part, field, got)
	}
	// Children still take the fields' place, after the parts.
	got = rendered(t, templ.WithChildren(refusing(), elements.Text(i18n.Static("mine"))), Form(send, f).Before(rows))
	if part, mine := strings.Index(got, "the &lt;rows&gt;"), strings.Index(got, "mine"); part < 0 || mine < part {
		t.Errorf("the part at %d, the children at %d in\n%s", part, mine, got)
	}
	lacks(t, got, `name="why"`)
	if got := rendered(t, refusing("/send"), Form(send, f).Before(rows)); strings.TrimSpace(got) != "" {
		t.Errorf("a form the viewer may not send draws %s", got)
	}
}
