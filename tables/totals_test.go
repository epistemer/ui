package tables_test

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/tables"
	"github.com/epistemer/ui/tables/tablestest"
)

// The row of totals (amendment A19).

func egp(o order) i18n.Ter { return i18n.Static("EGP " + piastres(o)) }

var weight = column.Column[order]{Name: "weight", Label: lbl("Weight"), Kind: column.Number, Get: func(o order) column.Value {
	if o.ID == 0 {
		return column.Value{Null: true} // a sum over no weights
	}
	return column.Numeric("1.50")
}}

var totalled = tables.New("sums", c.ID,
	tables.Col(c.ID).Hidden(),
	tables.Col(c.Total).Amount(egp).CSV(piastres).Total(),
	tables.Col(c.Email).Searchable(),
	tables.Col(weight).Total(),
	tables.Col(c.Status).Filter(),
).Label(i18n.Static("Sums")).Exportable()

func panics(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if s, _ := recover().(string); !strings.HasPrefix(s, "tables: ") || !strings.Contains(s, want) {
			t.Errorf("panic %q, want one with %q", s, want)
		}
	}()
	f()
}

func TestTotalDeclarations(t *testing.T) {
	label := i18n.Static("X")
	for name, col := range map[string]tables.Column[order]{
		"an integer":            tables.Col(c.Total).Total(),
		"a number":              tables.Col(weight).Total(),
		"an amount":             tables.Col(c.Total).Total().Amount(egp),
		"sortable and filtered": tables.Col(c.Total).Total().Sortable().Filter(),
	} {
		if err := tables.New("x", c.ID, tables.Col(c.Email), col).Label(label).Check(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	link := func(order) ui.Link { return ui.URL("/x") }
	for want, col := range map[string]tables.Column[order]{
		`Total on "email", which isn't`:            tables.Col(c.Email).Total(),
		`Total on "status", which isn't`:           tables.Col(c.Status).Total(),
		`Total on "placed_at", which isn't`:        tables.Col(c.Placed).Total(),
		`Total on "gift", which isn't`:             tables.Col(c.Gift).Total(),
		`Total on "total", which is Hidden`:        tables.Col(c.Total).Total().Hidden(),
		`Total on "weight", which is Hidden`:       tables.Col(weight).Hidden().Total(),
		`Total on "total", a Link or Image column`: tables.Col(c.Total).Link(link).Total(),
		`Total on "id", a Link or Image column`:    tables.Col(c.ID).Image(link, egp).Total(),
	} {
		panics(t, want, func() { tables.New("x", c.ID, col) })
	}

	// Every shown column with a Total leaves no cell for the row's name; a
	// hidden column is no such cell.
	full := tables.New("full", c.ID, tables.Col(c.Total).Total(), tables.Col(weight).Total(), tables.Col(c.Email).Hidden()).Label(label)
	if err := full.Check(); err == nil || !strings.Contains(err.Error(), "full: every shown column has a Total") {
		t.Errorf("Check = %v", err)
	}
	panics(t, "every shown column has a Total", func() { full.Bind(httptest.NewRequest("GET", "/", nil)) })
}

func TestTotals(t *testing.T) {
	st := tablestest.Bind(t, totalled, "page=2")
	rows := []order{{ID: 7, Email: "a@shop.test", Total: 100}}
	v := st.Page(rows, 21)
	sum := order{Total: 123456, Email: "not shown"}
	w := v.Totals(sum)
	if v.Foot != nil {
		t.Error("Totals changed the view it was called on")
	}
	if w.Foot == nil || w.Foot.Sum != sum || len(w.Foot.Cells) != len(w.Columns) || len(w.Foot.Cells) != len(w.Rows[0].Cells) {
		t.Fatalf("foot %+v", w.Foot)
	}
	for i, h := range w.Columns {
		cell, body := w.Foot.Cells[i], w.Rows[0].Cells[i]
		if cell.Column != h.Name || cell.Kind != body.Kind || cell.Blank == h.Total || cell.Label {
			t.Errorf("cell %d under %+v: %+v", i, h, cell)
		}
		if cell.Blank && (!cell.Value.Null || cell.Value.Text != "") {
			t.Errorf("a blank cell with a value: %+v", cell)
		}
	}
	if got := w.Foot.Cells[0].Amount.T(context.Background()); got != "EGP 1234.56" {
		t.Errorf("amount %q", got)
	}
	if !w.Foot.Cells[2].Value.Null {
		t.Errorf("a null sum %+v", w.Foot.Cells[2])
	}

	// No rows, no foot: the grid isn't drawn.
	for name, e := range map[string]tables.View[order]{
		"no rows":  tablestest.Bind(t, totalled, "").Page(nil, 0),
		"no match": tablestest.Bind(t, totalled, "q=x").Page(nil, 0),
		"past end": tablestest.Bind(t, totalled, "page=9").Page(nil, 3),
		"rejected": tablestest.Bind(t, totalled, "status=lost").Rejected(),
	} {
		if e.Totals(sum).Foot != nil {
			t.Errorf("%s: a foot", name)
		}
	}
	panics(t, "orders: Totals on a table with no Total column", func() {
		tablestest.Bind(t, orders, "").Page(rows, 1).Totals(sum)
	})
	alone := totalled.Rows(context.Background(), rows)
	if alone.Foot != nil || alone.Columns[0].Total {
		t.Error("rows alone owe a total")
	}
	panics(t, "sums: Totals on a view of rows alone", func() { alone.Totals(sum) })
}

// TestTotalsCSV: the file holds the rows and no total, which a spreadsheet
// would add up again.
func TestTotalsCSV(t *testing.T) {
	l := &lister{rows: []order{{ID: 1, Email: "a@shop.test", Status: "paid", Total: 100}, {ID: 2, Email: "b@shop.test", Status: "paid", Total: 250}}}
	rec := httptest.NewRecorder()
	if err := tablestest.Bind(t, totalled, "export.as=csv").WriteCSV(rec, l.list); err != nil {
		t.Fatal(err)
	}
	want := "\uFEFFTotal,Email,Weight,Status\r\n1.00,a@shop.test,1.50,paid\r\n2.50,b@shop.test,1.50,paid\r\n"
	if got := rec.Body.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// TestNullAsksNothing: a null cell, of a row or of the foot, shows nothing,
// so the page's Amount, Link and Image aren't called with it.
func TestNullAsksNothing(t *testing.T) {
	null := func(name string, k column.Kind) column.Column[order] {
		return column.Column[order]{Name: name, Label: lbl(name), Kind: k, Get: func(order) column.Value { return column.Value{Null: true} }}
	}
	asked := func(what string) { t.Errorf("%s was asked about a null", what) }
	tb := tables.New("nulls", c.ID,
		tables.Col(c.Email),
		tables.Col(null("fee", column.Number)).Amount(func(order) i18n.Ter { asked("Amount"); return nil }).Total(),
		tables.Col(null("page", column.Text)).Link(func(order) ui.Link { asked("Link"); return nil }),
		tables.Col(null("photo", column.Text)).Image(func(order) ui.Link { asked("Image"); return nil }, func(order) i18n.Ter { asked("alt"); return nil }),
	).Label(lbl("Nulls"))
	r := httptest.NewRequest("GET", "/", nil)
	v := tb.Bind(r).Page([]order{{ID: 1}}, 1).Totals(order{})
	if n := len(v.Rows[0].Cells); n != 4 || len(v.Foot.Cells) != 4 {
		t.Errorf("%d cells, %d in the foot", n, len(v.Foot.Cells))
	}
}
