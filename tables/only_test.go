package tables_test

import (
	"database/sql/driver"
	"math"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"
	"github.com/epistemer/models/listing"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/tables"
	"github.com/epistemer/ui/tables/tablestest"
)

var (
	rate     = column.Column[order]{Name: "rate", Label: lbl("rate"), Kind: column.Number, Get: func(order) column.Value { return column.Value{} }}
	changed  = column.Column[order]{Name: "changed_at", Label: lbl("changed"), Kind: column.Time, Get: func(order) column.Value { return column.Value{} }}
	batch    = column.Column[order]{Name: "batch", Label: lbl("batch"), Kind: column.Text, Get: func(order) column.Value { return column.Value{} }}
	customer = column.Column[order]{Name: "customer_id", Label: lbl("customer"), Kind: column.Integer, Get: func(order) column.Value { return column.Value{} }}
)

// endless is an infinite date as a driver's type says it.
type endless string

func (e endless) Value() (driver.Value, error) { return string(e), nil }

// page is a link as a router generates one, whose route With keeps.
type page struct{ route, url string }

func (p page) URL() string { return p.url }
func (p page) With(q url.Values) page {
	rest, frag, has := strings.Cut(p.url, "#")
	path, _, _ := strings.Cut(rest, "?")
	if p.url = path + "?" + q.Encode(); has {
		p.url += "#" + frag
	}
	return p
}

func to(address string) page { return page{"orders.list", address} }

// every has a filter of each kind.
func every() *tables.Table[order] {
	names := &stubLabeler{names: map[string]string{"7": "Ann"}}
	return tables.New("orders", c.ID, tables.Col(c.Email),
		tables.Col(c.Status).Filter(), tables.Col(c.Total).Filter(), tables.Col(c.Placed).Filter(), tables.Col(c.Gift).Filter(),
		tables.Col(rate).Filter(), tables.Col(changed).Filter(), tables.Col(batch).Filter(),
		tables.Col(customer).Hidden().Filter().Remote(ui.URL("/customers/search"), names),
		tables.Col(productIDs).Hidden().Filter().Remote(ui.URL("/products/search"), names),
		tables.Col(states).Hidden().Filter(),
	).Label(i18n.Static("Orders"))
}

// What a link asks is what the page of the table then asks of the database.
func TestOnlyIsWhatTheTableReads(t *testing.T) {
	day := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		only []column.Only[order]
		want []listing.Filter
	}{
		"nothing":           {nil, nil},
		"an option":         {[]column.Only[order]{c.Status.Is(status("paid"))}, []listing.Filter{{Column: "status", Op: listing.Eq, Value: "paid"}}},
		"text":              {[]column.Only[order]{batch.Is("a&b=c #1/2%")}, []listing.Filter{{Column: "batch", Op: listing.Eq, Value: "a&b=c #1/2%"}}},
		"a bool":            {[]column.Only[order]{c.Gift.Is(false)}, []listing.Filter{{Column: "gift", Op: listing.Eq, Value: false}}},
		"another record":    {[]column.Only[order]{customer.Is(int64(math.MaxInt64))}, []listing.Filter{{Column: "customer_id", Op: listing.Eq, Value: int64(math.MaxInt64)}}},
		"one of many":       {[]column.Only[order]{productIDs.Has(7)}, []listing.Filter{{Column: "product_ids", Op: listing.Has, Value: int64(7)}}},
		"an option of many": {[]column.Only[order]{states.Has("pending")}, []listing.Filter{{Column: "states", Op: listing.Has, Value: "pending"}}},
		"integers from":     {[]column.Only[order]{c.Total.From(-5)}, []listing.Filter{{Column: "total", Op: listing.Ge, Value: -5}}},
		"integers to":       {[]column.Only[order]{c.Total.To(0)}, []listing.Filter{{Column: "total", Op: listing.Le, Value: 0}}},
		"one integer":       {[]column.Only[order]{c.Total.Is(5)}, []listing.Filter{{Column: "total", Op: listing.Ge, Value: 5}, {Column: "total", Op: listing.Le, Value: 5}}},
		"numbers": {[]column.Only[order]{rate.From(1e-7), rate.To(1e21)},
			[]listing.Filter{{Column: "rate", Op: listing.Ge, Value: 1e-7}, {Column: "rate", Op: listing.Le, Value: 1e21}}},
		"a number of many digits": {[]column.Only[order]{rate.Is(1234567.125)},
			[]listing.Filter{{Column: "rate", Op: listing.Ge, Value: 1234567.125}, {Column: "rate", Op: listing.Le, Value: 1234567.125}}},
		"days": {[]column.Only[order]{c.Placed.From(day), c.Placed.To(day.AddDate(0, 0, 6))},
			[]listing.Filter{{Column: "placed_at", Op: listing.Ge, Value: day}, {Column: "placed_at", Op: listing.Le, Value: day.AddDate(0, 0, 6)}}},
		"two columns": {[]column.Only[order]{c.Gift.Is(true), c.Status.Is(status("pending"))},
			[]listing.Filter{{Column: "status", Op: listing.Eq, Value: "pending"}, {Column: "gift", Op: listing.Eq, Value: true}}},
	} {
		for table, tb := range map[string]*tables.Table[order]{"": every(), " of a prefixed table": every().Prefixed()} {
			u, err := url.Parse(tb.Only(to("/orders"), tc.only...).URL())
			if err != nil || u.Path != "/orders" {
				t.Errorf("%s%s: %v, %v", name, table, u, err)
				continue
			}
			st := tablestest.Bind(t, tb, u.RawQuery)
			if got := tablestest.Query(st).Filters; !st.Valid() || !slices.Equal(got, tc.want) {
				t.Errorf("%s%s: %s asks %+v, want %+v; %v", name, table, u, got, tc.want, tablestest.Errors(st))
			}
		}
	}
}

// The link keeps its route, by which a gate knows it, and what its address has,
// but for the filter that is asked.
func TestOnlyKeepsTheAddress(t *testing.T) {
	for address, want := range map[string]string{
		"/orders":                           "/orders?status=paid",
		"/orders?lang=ar&status=pending":    "/orders?lang=ar&status=paid",
		"/orders?lang=ar&page=3":            "/orders?lang=ar&status=paid",
		"/orders?total.from=5#orders":       "/orders?status=paid&total.from=5#orders",
		"https://shop.example/a%2Fb/orders": "https://shop.example/a%2Fb/orders?status=paid",
	} {
		if got := every().Only(to(address), c.Status.Is("paid")); got != (page{"orders.list", want}) {
			t.Errorf("%s: %v, want %s, the same route's", address, got, want)
		}
	}
	if got := every().Prefixed().Only(to("/"), c.Total.From(5)).URL(); got != "/?orders.total.from=5" {
		t.Errorf("a prefixed table: %s", got)
	}
}

// A row's value that no filter can say gives a link with no address: a page
// that draws the row neither fails nor leads to other rows than it says.
func TestOnlyOfAValueThatNoFilterSays(t *testing.T) {
	for name, o := range map[string]column.Only[order]{
		"no text":                 batch.Is(""),
		"blank text":              batch.Is(" "),
		"text that is trimmed":    batch.Is(" B-1 "),
		"an endless day":          c.Placed.From(endless("infinity")),
		"one before all":          c.Placed.To(endless("-infinity")),
		"a day of a far year":     c.Placed.Is(time.Date(12026, 1, 2, 0, 0, 0, 0, time.UTC)),
		"a day before the years":  c.Placed.Is(time.Date(-44, 3, 15, 0, 0, 0, 0, time.UTC)),
		"an endless number":       rate.From(math.Inf(1)),
		"no number":               rate.Is(math.NaN()),
		"a number of more digits": rate.Is("12345678901234567.89"),
	} {
		if got := every().Only(to("/orders"), c.Gift.Is(true), o); got != (page{}) {
			t.Errorf("%s: %v, want a link with no address", name, got)
		}
	}
	if got := every().Only(to("/orders"), rate.Is("12.340")); got.url != "/orders?rate.from=12.34&rate.to=12.34" {
		t.Errorf("digits that a filter holds: %v", got)
	}
	// The question is still the program's to get right, whatever the value.
	func() {
		defer func() {
			if recover() == nil {
				t.Error("a question that the filter can't ask, of a blank text, went through")
			}
		}()
		every().Only(to("/orders"), batch.Not(""))
	}()
}

func TestOnlyRefuses(t *testing.T) {
	at := to("/orders")
	day := time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)
	for want, ask := range map[string]func(){
		`asks for "email", which has no filter here`:             func() { every().Only(at, c.Email.Is("ann@example.com")) },
		`asks for "id", which has no filter here`:                func() { every().Only(at, c.ID.Is(1)) },
		`asks status <>, which the filter of "status" can't`:     func() { every().Only(at, c.Status.Not("paid")) },
		`asks customer_id >=, which the filter of "customer_id"`: func() { every().Only(at, customer.From(3)) },
		`asks total <, which the filter of "total" can't`:        func() { every().Only(at, c.Total.Before(3)) },
		`asks changed_at >=, which the filter of "changed_at"`:   func() { every().Only(at, changed.From(day)) },
		`asks "status" twice`:                                    func() { every().Only(at, c.Status.Is("paid"), c.Status.Is("pending")) },
		`asks "total.from" twice`:                                func() { every().Only(at, c.Total.Is(3), c.Total.From(1)) },
		`Only on "/orders?a=%zz"`:                                func() { every().Only(to("/orders?a=%zz"), c.Gift.Is(true)) },
		`Only on a link with no address`:                         func() { every().Only(page{}, c.Gift.Is(true)) },
		`orders has no Label`:                                    func() { tables.New("orders", c.ID, tables.Col(c.Gift).Filter()).Only(at, c.Gift.Is(true)) },
	} {
		func() {
			defer func() {
				if got, _ := recover().(string); !strings.Contains(got, want) {
					t.Errorf("it says %q, want %q", got, want)
				}
			}()
			ask()
		}()
	}
}
