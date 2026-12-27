package tables

import (
	"fmt"
	"math"
	"math/big"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/epistemer/models/column"
	"github.com/epistemer/models/listing"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/internal/links"
)

// Address is a link that takes a query and stays what it is, as the ones that
// handlers generates do: the gate still knows its route.
type Address[L any] interface {
	ui.Link
	With(url.Values) L
}

// Only is the link to, which leads to the page of this table, with the
// table's filters set (A29):
//
//	Orders.Only(routes.OrderList(), models.OrderViewColumns.State.Is(models.OrderStatePaid))
//
// The person sees the filters, and can take them off. What to has in its query
// stays, but for the table's page.
//
// A filter that the table can't show would be left out of the page, which then
// lists every row. So Only panics on a column with no Filter here, and on a
// question that the column's filter can't ask. A filter of one value takes
// Is, or Has on a column of many values. One with a From and a To takes From,
// To and Is; that of moments takes none, since it has whole days in the
// person's zone: write its days into the address.
//
// A value that the filter's field can't hold gives L's zero value, a link with no
// address, which every component shows as text: blank text or one with space
// around it, a number or a day without end, a number of more digits than a
// float64 has. A link made for each row meets such a value sooner or later.
func (t *Table[R]) Only[L Address[L]](to L, only ...column.Only[R]) L {
	t.use()
	href := string(links.Href(to))
	if href == "" {
		panic(fmt.Sprintf("tables: %s: Only on a link with no address", t.name))
	}
	if len(only) == 0 {
		return to
	}
	u, err := url.Parse(href)
	if err != nil {
		panic(fmt.Sprintf("tables: %s: Only on %q: %v", t.name, href, err))
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		panic(fmt.Sprintf("tables: %s: Only on %q: %v", t.name, href, err))
	}
	q.Del(t.param("page")) // of another list
	set, says := map[string]bool{}, true
	for _, o := range only {
		params, text, ok := t.asks(o)
		says = says && ok
		for _, p := range params {
			if set[p] {
				panic(fmt.Sprintf("tables: %s: Only asks %q twice, and its filter takes one answer", t.name, p))
			}
			set[p] = true
			q.Set(p, text)
		}
	}
	if !says {
		var none L
		return none
	}
	return to.With(q)
}

// asks is the parameters of o's filter that say it, and what they say; ok is
// false for a value that they can't.
func (t *Table[R]) asks(o column.Only[R]) (params []string, text string, ok bool) {
	f, v := o.Filter(), o.Value()
	c, ok := t.column(f.Column)
	if !ok || !c.filter {
		panic(fmt.Sprintf("tables: %s: Only asks for %q, which has no filter here: the page would list every row", t.name, f.Column))
	}
	n := t.param(f.Column)
	is := listing.Eq
	if c.many() {
		is = listing.Has
	}
	switch params := (filter[R]{c: c}).params(t); {
	case len(params) == 1 && f.Op == is:
		text, ok = textOf(v, c.valueKind())
		return params, text, ok
	case len(params) == 2 && c.c.Kind != column.Time:
		text, ok = textOf(v, c.c.Kind)
		switch f.Op {
		case listing.Eq:
			return params, text, ok
		case listing.Ge:
			return params[:1], text, ok
		case listing.Le:
			return params[1:], text, ok
		}
	}
	panic(fmt.Sprintf("tables: %s: Only asks %s %s, which the filter of %q can't", t.name, n, f.Op, f.Column))
}

// dayFormat is a day as a date filter's field reads it.
const dayFormat = "2006-01-02"

// textOf is v as its filter's field reads it. ok is false where the field
// would read something else, or nothing.
func textOf(v column.Value, k column.Kind) (text string, ok bool) {
	switch k {
	case column.Enum:
		text = v.Enum.Value()
	case column.Integer:
		return strconv.FormatInt(v.Int, 10), true
	case column.Number:
		text = strconv.FormatFloat(v.Num, 'f', -1, 64)
		return text, !math.IsInf(v.Num, 0) && !math.IsNaN(v.Num) && (v.Text == "" || sameNumber(v.Text, text))
	case column.Bool:
		return strconv.FormatBool(v.Bool), true
	case column.Date:
		text = v.Time.Format(dayFormat)
		_, err := time.Parse(dayFormat, text) // no year of five digits, and none before 0
		return text, err == nil && v.Text != "infinity" && v.Text != "-infinity"
	default:
		text = v.Text
	}
	return text, text != "" && text == strings.TrimSpace(text)
}

// sameNumber is whether the digits of a numeric, whose value a float64 may only
// come near, are the number that text has.
func sameNumber(digits, text string) bool {
	a, okA := new(big.Rat).SetString(digits)
	b, okB := new(big.Rat).SetString(text)
	return okA && okB && a.Cmp(b) == 0
}
