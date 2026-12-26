package tables

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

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
// stays.
//
// A filter that the table can't show would be left out of the page, which then
// lists every row. So Only panics on a column with no Filter here, and on a
// question that the column's filter can't ask. A filter of one value takes
// Is, or Has on a column of many values, and no blank text. One with a From
// and a To takes From, To and Is; that of moments takes none, since it has
// whole days in the person's zone: write its days into the address.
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
	q, set := u.Query(), map[string]bool{}
	for _, o := range only {
		params, text := t.asks(o)
		for _, p := range params {
			if set[p] {
				panic(fmt.Sprintf("tables: %s: Only asks %q twice, and its filter takes one answer", t.name, p))
			}
			set[p] = true
			q.Set(p, text)
		}
	}
	return to.With(q)
}

// asks is the parameters of o's filter that say it, and what they say.
func (t *Table[R]) asks(o column.Only[R]) (params []string, text string) {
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
		text = textOf(v, c.valueKind())
		if strings.TrimSpace(text) == "" {
			panic(fmt.Sprintf("tables: %s: Only asks for a blank %q, which is no filter: the page would list every row", t.name, f.Column))
		}
		return params, text
	case len(params) == 2 && c.c.Kind != column.Time && !endless(v):
		text = textOf(v, c.c.Kind)
		switch f.Op {
		case listing.Eq:
			return params, text
		case listing.Ge:
			return params[:1], text
		case listing.Le:
			return params[1:], text
		}
	}
	panic(fmt.Sprintf("tables: %s: Only asks %s %s, which the filter of %q can't", t.name, n, f.Op, f.Column))
}

// endless is whether v is an infinite date, an infinite number or not a number.
func endless(v column.Value) bool {
	return v.Text == "infinity" || v.Text == "-infinity" || math.IsInf(v.Num, 0) || math.IsNaN(v.Num)
}

// textOf is v as its filter's field reads it.
func textOf(v column.Value, k column.Kind) string {
	switch k {
	case column.Enum:
		return v.Enum.Value()
	case column.Integer:
		return strconv.FormatInt(v.Int, 10)
	case column.Number:
		return strconv.FormatFloat(v.Num, 'f', -1, 64)
	case column.Bool:
		return strconv.FormatBool(v.Bool)
	case column.Date:
		return v.Time.Format("2006-01-02")
	}
	return v.Text
}
