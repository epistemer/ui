package stories

import (
	"context"
	"io"
	"net/http/httptest"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/listing"

	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/inputs"
	"github.com/epistemer/ui/internal/toyshop"
	"github.com/epistemer/ui/tables"
)

var shopStore = toyshop.NewStore()

// ordersTable renders the toy shop's orders for a query string, as its
// handler would.
func ordersTable(query string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		r := httptest.NewRequest("GET", toyshop.Prefix+"/orders?"+query, nil)
		ctx = inputs.WithLabelCache(actions.Gate.With(ctx, toyshop.Gate))
		st := toyshop.Orders.Bind(r.WithContext(ctx))
		v := st.Rejected()
		if st.Valid() {
			rows, total, _ := shopStore.ListOrderListView(ctx, st)
			sum, _ := shopStore.SumOrderListView(ctx, st)
			v = st.Page(rows, total).Totals(sum)
		}
		if err := toyshop.OrdersView.Page(v).Render(ctx, w); err != nil {
			return err
		}
		return shellParts().Render(ctx, w)
	})
}

// stock is a table with a total and neither checkboxes nor actions (A19).
var (
	stock = tables.New("stock", toyshop.ToyListViewColumns.ID,
		tables.Col(toyshop.ToyListViewColumns.Name),
		tables.Col(toyshop.ToyListViewColumns.Stock).Total(),
		tables.Col(toyshop.ToyListViewColumns.Electric),
	).Label(i18n.Static("Stock")).Sizes(5)
	stockView = components.TableOf(stock)
)

// stockTable is its second page, under the total of all three.
func stockTable() templ.Component {
	return open(func(ctx context.Context) templ.Component {
		st := stock.Bind(httptest.NewRequest("GET", toyshop.Prefix+"/stock?page=2", nil).WithContext(ctx))
		rows, n, _ := shopStore.ListToyListView(ctx, st)
		all, _, _ := shopStore.ListToyListView(ctx, listing.Query{})
		var sum toyshop.ToyListView // the app's own query adds up; this stands in for it
		for _, t := range all {
			sum.Stock += t.Stock
		}
		return stockView.Page(st.Page(rows, n).Totals(sum))
	})
}

// toysTable has its export as an action (A22), and is one of two tables of
// its page.
func toysTable() templ.Component {
	return open(func(ctx context.Context) templ.Component {
		st := toyshop.Toys.Bind(httptest.NewRequest("GET", toyshop.Prefix+"/orders?q=layla&toys.stock.from=1&toys.sort=-stock", nil).WithContext(ctx))
		rows, n, _ := shopStore.ListToyListView(ctx, st)
		return templ.Join(toyshop.ToysView.Page(st.Page(rows, n)), shellParts())
	})
}

// pager renders the orders' pager alone, without its table.
func pager(query string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		r := httptest.NewRequest("GET", toyshop.Prefix+"/orders?"+query, nil)
		ctx = actions.Gate.With(ctx, toyshop.Gate)
		st := toyshop.Orders.Bind(r.WithContext(ctx))
		rows, total, _ := shopStore.ListOrderListView(ctx, st)
		p := st.Page(rows, total).Pager
		p.Target = "" // alone on its page: plain links
		return components.Pagination(p).Render(ctx, w)
	})
}
