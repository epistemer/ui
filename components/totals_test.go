package components

import (
	"context"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"
	nethtml "golang.org/x/net/html"
	"golang.org/x/net/html/atom"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/tables"
)

// The row of totals (amendment A19).

type sale struct {
	ID    int64
	Toy   string
	Count int64
	Fees  int64
	Empty bool // no fees at all
}

var (
	saleID    = column.Column[sale]{Name: "id", Label: i18n.Key("t.id", "ID"), Kind: column.Integer, Get: func(s sale) column.Value { return column.Value{Int: s.ID} }}
	saleToy   = column.Column[sale]{Name: "toy", Label: i18n.Key("t.toy", "Toy"), Kind: column.Text, Get: func(s sale) column.Value { return column.Value{Text: s.Toy} }}
	saleCount = column.Column[sale]{Name: "count", Label: i18n.Key("t.count", "Count"), Kind: column.Integer, Get: func(s sale) column.Value { return column.Value{Int: s.Count} }}
	saleFees  = column.Column[sale]{Name: "fees", Label: i18n.Key("t.fees", "Fees"), Kind: column.Integer, Get: func(s sale) column.Value { return column.Value{Int: s.Fees, Null: s.Empty} }}
	feesText  = func(s sale) i18n.Ter { return i18n.Static("EGP " + strconv.FormatInt(s.Fees, 10)) }
)

var (
	trs    = regexp.MustCompile(`(?s)<tr[ >].*?</tr>`)
	tcells = regexp.MustCompile(`(?s)<(?:td|th)[ >].*?</(?:td|th)>`)
)

// headAndFoot are the cells of the head's row and the foot's.
func headAndFoot(t *testing.T, html string) (head, foot []string) {
	t.Helper()
	cut := func(tag string) []string {
		_, in, ok := strings.Cut(html, "<"+tag+">")
		in, _, closed := strings.Cut(in, "</"+tag+">")
		if !ok || !closed {
			t.Fatalf("no <%s> in\n%s", tag, html)
		}
		rows := trs.FindAllString(in, -1)
		if len(rows) != 1 {
			t.Fatalf("%d rows in <%s>", len(rows), tag)
		}
		return tcells.FindAllString(rows[0], -1)
	}
	return cut("thead"), cut("tfoot")
}

func TestTableTotals(t *testing.T) {
	const blank, name = "<td></td>", `<th scope="row">Total</th>`
	const before = `<td data-kind="number"><span class="ui-visually-hidden">Total </span>`
	view := actions.New(i18n.Static("View"))
	rowActions := func(ctx context.Context, s sale) []actions.Item {
		return actions.Resolve(ctx, view.To(ui.URL("/sales/1")))
	}
	bulk := func(ctx context.Context) []actions.Item { return actions.Resolve(ctx, view.To(ui.URL("/sales"))) }
	rows := []sale{{ID: 1, Toy: "Bear", Count: 2, Fees: 5}}
	fees := `<td data-kind="number"><bdi class="ui-amount">EGP 900</bdi></td>`

	for _, tc := range []struct {
		name  string
		table *tables.Table[sale]
		cell  func(sale) templ.Component // the fees' custom cell
		sum   sale
		want  []string
	}{
		{"the name before the totals",
			tables.New("sales", saleID, tables.Col(saleToy), tables.Col(saleCount).Total(), tables.Col(saleFees).Amount(feesText).Total()),
			nil, sale{Toy: "never shown", Count: 40, Fees: 900},
			[]string{name, `<td data-kind="number"><span class="ui-text">40</span></td>`, fees}},
		{"the name after the first total, and a column without one",
			tables.New("sales", saleID, tables.Col(saleFees).Amount(feesText).Total(), tables.Col(saleToy), tables.Col(saleCount)),
			nil, sale{Count: 40, Fees: 900}, []string{before + `<bdi class="ui-amount">EGP 900</bdi></td>`, name, blank}},
		{"under checkboxes, actions and a hidden column",
			tables.New("sales", saleID, tables.Col(saleID).Hidden(), tables.Col(saleToy), tables.Col(saleFees).Amount(feesText).Total()).Actions(rowActions).Bulk(bulk),
			nil, sale{Fees: 900}, []string{blank, name, fees, blank}},
		{"a null sum",
			tables.New("sales", saleID, tables.Col(saleToy), tables.Col(saleFees).Amount(feesText).Total()),
			nil, sale{Empty: true}, []string{name, `<td data-kind="number"><span class="ui-empty"`}},
		{"a custom cell",
			tables.New("sales", saleID, tables.Col(saleToy), tables.Col(saleFees).Total()),
			func(s sale) templ.Component { return templ.Raw("<b>" + strconv.FormatInt(s.Fees, 10) + "</b>") },
			sale{Fees: 900}, []string{name, `<td data-kind="number"><b>900</b></td>`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tb := tc.table.Label(i18n.Static("Sales"))
			tv := TableOf(tb)
			if tc.cell != nil {
				tv.Cell(saleFees, tc.cell)
			}
			r := httptest.NewRequest("GET", "/sales", nil).WithContext(refusing())
			html := rendered(t, r.Context(), tv.Page(tb.Bind(r).Page(rows, 30).Totals(tc.sum)))
			head, foot := headAndFoot(t, html)
			if len(head) != len(foot) || len(foot) != len(tc.want) {
				t.Fatalf("%d heads, %d foot cells, want %d\n%s", len(head), len(foot), len(tc.want), html)
			}
			for i, w := range tc.want {
				if !strings.HasPrefix(foot[i], w) {
					t.Errorf("cell %d = %s, want %s", i, foot[i], w)
				}
			}
			// The foot is in the results, so a sort or a page swaps it too.
			if !inside(t, html, "sales-results", atom.Tfoot) {
				t.Error("the foot is outside the results")
			}
			// Rows alone show no total and need none.
			lacks(t, rendered(t, r.Context(), tv.Rows(rows)), "<tfoot")
		})
	}
}

// inside reports whether the element with id holds a tag.
func inside(t *testing.T, page, id string, tag atom.Atom) bool {
	t.Helper()
	doc, err := nethtml.Parse(strings.NewReader(page))
	if err != nil {
		t.Fatal(err)
	}
	for n := range doc.Descendants() {
		if !slices.Contains(n.Attr, nethtml.Attribute{Key: "id", Val: id}) {
			continue
		}
		for in := range n.Descendants() {
			if in.DataAtom == tag {
				return true
			}
		}
	}
	return false
}

func TestTableTotalsForgotten(t *testing.T) {
	tb := tables.New("sales", saleID, tables.Col(saleToy).Searchable(), tables.Col(saleCount).Filter(), tables.Col(saleFees).Total()).Label(i18n.Static("Sales"))
	tv := TableOf(tb)
	bind := func(query string) *tables.State[sale] {
		return tb.Bind(httptest.NewRequest("GET", "/sales?"+query, nil).WithContext(refusing()))
	}
	mustPanic(t, `table sales: the column "fees" has a Total`, func() {
		rendered(t, refusing(), tv.Page(bind("").Page([]sale{{ID: 1}}, 1)))
	})
	// Nothing to add up, nothing forgotten.
	for name, v := range map[string]tables.View[sale]{
		"no rows":  bind("").Page(nil, 0),
		"no match": bind("q=x").Page(nil, 0),
		"past end": bind("page=9").Page(nil, 3),
		"rejected": bind("count.from=x").Rejected(),
	} {
		t.Run(name, func(t *testing.T) {
			lacks(t, rendered(t, refusing(), tv.Page(v)), "<tfoot")
			lacks(t, rendered(t, refusing(), tv.Page(v.Totals(sale{Fees: 1}))), "<tfoot")
		})
	}
}
