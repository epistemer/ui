package tables_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"
	"github.com/epistemer/models/listing"
	"github.com/epistemer/models/option"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/tables"
	"github.com/epistemer/ui/tables/tablestest"
)

// many is a column of many values, as models generates it for an array.
func many(name string, elem column.Kind, options ...option.SelectOption) column.Column[order] {
	return column.Column[order]{Name: name, Label: lbl(name), Kind: column.Many, Elem: elem, Options: options,
		Get: func(order) column.Value { return column.Value{Many: []column.Value{}} }}
}

var (
	productIDs = many("product_ids", column.Integer)
	batchRefs  = many("batches", column.Text)
	states     = many("states", column.Enum, state("paid"), state("pending"))
)

// state is an enum whose label isn't its value.
type state string

func (s state) Value() string    { return string(s) }
func (s state) Label() i18n.TKer { return i18n.Key("enum.test_state."+string(s), "Was "+string(s)) }

// TestManyFilter: a column of many values filters by one that it holds
// (A24): a record's id by its remote select, an enum's value by its select.
func TestManyFilter(t *testing.T) {
	products := &stubLabeler{names: map[string]string{"7": "Bear"}}
	batches := &stubLabeler{names: map[string]string{"b-1": "Monday's"}}
	tb := tables.New("orders", c.ID,
		tables.Col(c.Email),
		tables.Col(productIDs).Hidden().Filter().Remote(ui.URL("/products/search"), products),
		tables.Col(batchRefs).Hidden().Filter().Remote(ui.URL("/batches/search"), batches),
		tables.Col(states).Hidden().Filter(),
	).Label(i18n.Static("Orders")).Exportable()
	tablestest.Check(t, tb)

	st := tablestest.Bind(t, tb, "product_ids=7&batches=b-1&states=paid&other=1")
	if !st.Valid() {
		t.Fatalf("not valid: %v", tablestest.Errors(st))
	}
	want := []listing.Filter{
		{Column: "product_ids", Op: listing.Has, Value: int64(7)},
		{Column: "batches", Op: listing.Has, Value: "b-1"},
		{Column: "states", Op: listing.Has, Value: "paid"},
	}
	if got := tablestest.Query(st).Filters; !slices.Equal(got, want) {
		t.Errorf("filters %+v, want %+v", got, want)
	}

	v := st.Page([]order{{ID: 1, Email: "ann@example.com"}}, 1)
	if v.Err != nil {
		t.Fatal(v.Err)
	}
	var kinds []forms.Kind
	for _, f := range v.Filters {
		kinds = append(kinds, f.Kind())
	}
	if !slices.Equal(kinds, []forms.Kind{forms.KindRemote, forms.KindRemote, forms.KindSelect}) {
		t.Errorf("controls %v", kinds)
	}
	var chips []string
	for _, ch := range v.Chips {
		chips = append(chips, ch.Label.T(t.Context())+": "+ch.Value)
	}
	if !slices.Equal(chips, []string{"product_ids: Bear", "batches: Monday's", "states: Was paid"}) {
		t.Errorf("chips %q", chips)
	}
	if r := string(v.Chips[0].Remove); strings.Contains(r, "product_ids=") || !strings.Contains(r, "states=paid") {
		t.Errorf("remove link %q", r)
	}
	if v.Clear != "/?other=1" || hidden(v.Hidden) != "other=1" {
		t.Errorf("clear %q, hidden %q", v.Clear, hidden(v.Hidden))
	}
	// Hidden: neither a head nor a cell, on a page or in a record's rows.
	if len(v.Columns) != 1 || len(v.Rows[0].Cells) != 1 {
		t.Errorf("%d heads, %d cells", len(v.Columns), len(v.Rows[0].Cells))
	}
	if r := tb.Rows(t.Context(), []order{{ID: 1}}); len(r.Columns) != 1 || len(r.Rows[0].Cells) != 1 {
		t.Errorf("rows alone: %d heads, %d cells", len(r.Columns), len(r.Rows[0].Cells))
	}
	if q := tablestest.Query(tablestest.Bind(t, tb, "product_ids=&states=")); len(q.Filters) != 0 {
		t.Errorf("empty values filter: %+v", q.Filters)
	}
}

// A value that isn't of the column's kind, or an option not offered, is
// rejected as on a column of one value.
func TestManyRejected(t *testing.T) {
	l := &stubLabeler{}
	tb := tables.New("orders", c.ID,
		tables.Col(c.Email),
		tables.Col(productIDs).Hidden().Filter().Remote(ui.URL("/products/search"), l),
		tables.Col(states).Hidden().Filter(),
	).Label(i18n.Static("Orders"))
	one := tables.New("orders", c.ID,
		tables.Col(c.Email),
		tables.Col(c.Total).Filter().Remote(ui.URL("/products/search"), l),
		tables.Col(c.Status).Filter(),
	).Label(i18n.Static("Orders"))

	st := tablestest.Bind(t, tb, "product_ids=x&states=lost")
	if st.Valid() || len(tablestest.Query(st).Filters) != 0 || l.calls != 0 {
		t.Fatalf("bound: %+v, %d labels asked", tablestest.Query(st).Filters, l.calls)
	}
	want := strings.NewReplacer("total:", "product_ids:", "status:", "states:").
		Replace(strings.Join(tablestest.Errors(tablestest.Bind(t, one, "total=x&status=lost")), ";"))
	if got := strings.Join(tablestest.Errors(st), ";"); got != want || !strings.Contains(got, "states: errors.forms.not_an_option") {
		t.Errorf("errors %q, want %q", got, want)
	}
}

// What a column of many values can't do is refused, with what to do instead.
func TestManyMistakes(t *testing.T) {
	search, l := ui.URL("/search"), &stubLabeler{}
	for _, tc := range []struct {
		name string
		c    tables.Column[order]
		want string
	}{
		{"shown", tables.Col(states).Filter(),
			`tables: orders: "states" holds many values, which a cell can't show: make it Hidden()`},
		{"sorted", tables.Col(productIDs).Hidden().Sortable(),
			`tables: orders: Sortable on "product_ids", which holds many values`},
		{"integers with no search", tables.Col(productIDs).Hidden().Filter(),
			`tables: orders: a filter on "product_ids", which holds many values, needs Remote`},
		{"text with no search", tables.Col(batchRefs).Hidden().Filter(),
			`tables: orders: a filter on "batches", which holds many values, needs Remote`},
		{"values that no filter takes", tables.Col(many("ratios", column.Number)).Hidden().Filter(),
			`tables: orders: a filter on "ratios", whose values are number: they are text, integer or enum`},
		{"an enum with a search", tables.Col(states).Hidden().Filter().Remote(search, l),
			`tables: orders: Remote on "states", which isn't text or an integer`},
		{"a search with no filter", tables.Col(productIDs).Hidden().Remote(search, l),
			`tables: orders: Remote on "product_ids" without Filter()`},
	} {
		err := tables.New("orders", c.ID, tables.Col(c.Email), tc.c).Label(i18n.Static("Orders")).Check()
		if err == nil || err.Error() != tc.want {
			t.Errorf("%s: %v, want %s", tc.name, err, tc.want)
		}
	}
	for name, col := range map[string]tables.Column[order]{
		"Searchable": tables.Col(batchRefs).Hidden().Searchable(),
		"Amount":     tables.Col(productIDs).Hidden().Amount(func(order) i18n.Ter { return nil }),
	} {
		func() {
			defer func() {
				if msg, _ := recover().(string); !strings.Contains(msg, name+" on ") {
					t.Errorf("%s: panic %q", name, msg)
				}
			}()
			tables.New("orders", c.ID, col)
		}()
	}
	// A column of many values that nothing asks about may stay hidden.
	tablestest.Check(t, tables.New("orders", c.ID, tables.Col(c.Email), tables.Col(productIDs).Hidden()).Label(i18n.Static("Orders")))
}
