package toyshop

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/icons"
	"github.com/epistemer/ui/tables"
)

// route stands in for handlers' generated link: a URL and a method.
type route struct{ url, method string }

func (r route) URL() string    { return r.url }
func (r route) Method() string { return r.method }

// Prefix is where cmd/catalog mounts the shop.
const Prefix = "/shop"

func get(f string, a ...any) route  { return route{Prefix + fmt.Sprintf(f, a...), "GET"} }
func post(f string, a ...any) route { return route{Prefix + fmt.Sprintf(f, a...), "POST"} }

// Routes, as handlers would generate their builders.
func OrderRoute(id int64) route        { return get("/orders/%d", id) }
func OrderNewRoute() route             { return get("/orders/new") }
func OrderNewPost() route              { return post("/orders/new") }
func OrderRefund(id int64) route       { return post("/orders/%d/refund", id) }
func OrderReassign(id int64) route     { return get("/orders/%d/reassign", id) }
func OrderReassignPost(id int64) route { return post("/orders/%d/reassign", id) }
func OrderDelete(id int64) route       { return post("/orders/%d/delete", id) }
func OrderArchive(id int64) route      { return post("/orders/%d/archive", id) }
func OrdersShip() route                { return post("/orders/ship") }
func OrdersTag() route                 { return get("/orders/tag") }
func OrdersTagPost() route             { return post("/orders/tag") }
func CustomerRoute(id int64) route     { return get("/customers/%d", id) }
func CustomersRoute() route            { return get("/customers") }
func CustomerSearchRoute() route       { return get("/customers/search") }
func ProductSearchRoute() route        { return get("/products/search") }
func FileRoute(key string) route       { return get("/files/%s", key) }
func OrdersRoute() route               { return get("/orders") }
func ToysExport() route                { return post("/toys/export") }
func StoreKeyNew() route               { return get("/keys/new") }
func StoreKeyNewPost() route           { return post("/keys/new") }

// Gate stands in for a guard: it refuses archiving, as a guard without
// the permission would.
func Gate(l ui.Link) bool { return !strings.HasSuffix(l.URL(), "/archive") }

// ErrNotPaid is the state rule the refund handler runs too.
var ErrNotPaid = errors.Key("errors.shop.not_paid", "only a paid order can be refunded", errors.Conflict)

// CanRefund is the rule behind Refund, for the button and the handler.
func CanRefund(s OrderStatus) error {
	if s != Paid {
		return ErrNotPaid
	}
	return nil
}

var (
	View     = actions.New(i18n.Key("page.orders.view", "View")).Icon(icons.Eye())
	Refund   = actions.New(i18n.Key("page.orders.refund", "Refund")).Danger().Confirm(i18n.Key("page.orders.refund_question", "Refund this order?"))
	Reassign = actions.New(i18n.Key("page.orders.reassign", "Reassign")).Dialog()
	Delete   = actions.New(i18n.Key("page.orders.delete", "Delete")).Danger().Confirm(i18n.Key("page.orders.delete_question", "Delete this order?"))
	Archive  = actions.New(i18n.Key("page.orders.archive", "Archive"))
	Ship     = actions.New(i18n.Key("page.orders.ship", "Mark shipped")).Primary().Confirm(i18n.Key("page.orders.ship_question", "Mark the selected orders shipped?"))
	Tag      = actions.New(i18n.Key("page.orders.tag", "Tag")).Dialog()

	ExportToys  = actions.New(i18n.Key("page.toys.export", "Export toys")).Icon(icons.Download())
	NewStoreKey = actions.New(i18n.Key("page.keys.new", "New store key")).Dialog()

	// Each form's submit is an action too, behind the same gate.
	saveReassign = actions.New(i18n.Key("page.orders.reassign", "Reassign")).Primary()
	saveTag      = actions.New(i18n.Key("page.orders.tag", "Tag")).Primary()
	makeStoreKey = actions.New(i18n.Key("page.keys.create", "Make key")).Primary()
	createOrder  = actions.New(i18n.Key("page.orders.create", "Create order")).Primary()
)

// orderActions are an order's, in its list row's menu and on its page.
func orderActions(ctx context.Context, id int64, s OrderStatus) []actions.Item {
	return actions.Resolve(ctx,
		View.To(OrderRoute(id)),
		Reassign.To(OrderReassign(id)),
		Archive.To(OrderArchive(id)),
		Refund.To(OrderRefund(id)).Unless(CanRefund(s)),
		Delete.To(OrderDelete(id)).If(s != Shipped),
	)
}

func bulkOrderActions(ctx context.Context) []actions.Item {
	return actions.Resolve(ctx, Ship.To(OrdersShip()), Tag.To(OrdersTag()))
}

func egp(piastres int64) i18n.Ter {
	return i18n.Static(fmt.Sprintf("EGP %d.%02d", piastres/100, piastres%100))
}

func money(o OrderListView) i18n.Ter { return egp(o.Total) }

// exactTotal is the total's exact decimal, for the CSV export.
func exactTotal(o OrderListView) string { return fmt.Sprintf("%d.%02d", o.Total/100, o.Total%100) }

var Orders = tables.New("orders", oc.ID,
	tables.Col(oc.Email).Searchable().Sortable(),
	tables.Col(oc.Customer).Searchable().Link(func(o OrderListView) ui.Link { return CustomerRoute(o.CustomerID) }),
	tables.Col(oc.CustomerID).Hidden().Filter().Remote(CustomerSearchRoute(), defaultStore.Customers()),
	tables.Col(oc.Status).Filter(),
	tables.Col(oc.Total).Sortable().Amount(money).CSV(exactTotal).Total(),
	tables.Col(oc.PlacedAt).Sortable().Filter(),
	tables.Col(oc.Assignee),
	tables.Col(oc.ProductIDs).Hidden().Filter().Remote(ProductSearchRoute(), defaultStore.Products()),
).
	Label(i18n.Key("page.orders.title", "Orders")).
	RowLabel(oc.Email).
	Sort(oc.PlacedAt, tables.Desc).
	Sizes(10, 25, 50).
	Actions(func(ctx context.Context, o OrderListView) []actions.Item { return orderActions(ctx, o.ID, o.Status) }).
	Bulk(bulkOrderActions).
	Exportable()

var Toys = tables.New("toys", tc.ID,
	tables.Col(tc.Name).Searchable().Sortable(),
	tables.Col(tc.Stock).Sortable().Filter(),
	tables.Col(tc.Electric).Filter(),
).
	Label(i18n.Key("page.toys.title", "Toys")).
	Sizes(5, 10).
	ExportAs(func(context.Context) actions.Bound { return ExportToys.To(ToysExport()) }).
	Prefixed()

// Chosen is the orders a bulk form is about: a few rows the handler
// already has, ticked inside the form (A17).
var Chosen = tables.New("chosen", oc.ID,
	tables.Col(oc.Email),
	tables.Col(oc.Customer),
	tables.Col(oc.Total).Amount(money),
).
	Label(i18n.Key("page.orders.chosen", "Chosen orders")).
	RowLabel(oc.Email).
	Empty(i18n.Key("page.orders.none_chosen", "No orders chosen."))

func orderKeys(rows []OrderListView) []string {
	out := make([]string, len(rows))
	for i, o := range rows {
		out[i] = strconv.FormatInt(o.ID, 10)
	}
	return out
}

// Customers is a page of one table, which Serve answers whole.
var Customers = tables.New("customers", cc.ID,
	tables.Col(cc.Name).Searchable().Sortable().Link(func(c CustomerListView) ui.Link { return CustomerRoute(c.ID) }),
	tables.Col(cc.Email).Searchable(),
).
	Label(customersTitle).
	Exportable()

// statusBadge is a status in its tone, for a list's Cell and a record's.
func statusBadge(s OrderStatus) templ.Component {
	tone := map[OrderStatus]elements.Tone{Paid: elements.Success, Pending: elements.Warning, Refunded: elements.Neutral, Shipped: elements.Info}[s]
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return elements.Badge().Tone(tone).Render(templ.WithChildren(ctx, templ.Raw(templ.EscapeString(s.Label().T(ctx)))), w)
	})
}

var (
	OrdersView    = components.TableOf(Orders).Cell(oc.Status, func(o OrderListView) templ.Component { return statusBadge(o.Status) })
	ToysView      = components.TableOf(Toys)
	ChosenView    = components.TableOf(Chosen)
	CustomersView = components.TableOf(Customers)
)

// OrderFacts is an order's page, over a view of its own (A26).
var OrderFacts = components.FactsOf(i18n.Key("page.orders.details", "Details"),
	components.FactCol(ov.Customer).Link(func(o OrderView) ui.Link { return CustomerRoute(o.CustomerID) }),
	components.FactCol(ov.Status),
	components.FactCol(ov.Total).Amount(func(o OrderView) i18n.Ter { return egp(o.Total) }),
	components.FactCol(ov.Note),
).
	Cell(ov.Status, func(o OrderView) templ.Component { return statusBadge(o.Status) }).
	Cell(ov.Note, func(o OrderView) templ.Component { return elements.Prose(o.Note).Lang(o.NoteLang) })
