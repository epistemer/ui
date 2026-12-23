package toyshop

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/forms/files"
	"github.com/epistemer/ui/forms/rule"
	"github.com/epistemer/ui/inputs"
	"github.com/epistemer/ui/tables"
	"github.com/epistemer/ui/theme"
)

const maxOrderBody = 3 << 19 // 1.5 MiB

var boxPNG []byte

func init() {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{R: 0x3b, G: 0x82, B: 0xf6, A: 0xff})
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	boxPNG = buf.Bytes()
}

// App serves the shop.
type App struct {
	Store *Store
	Theme *theme.Theme // its Head loads htmz and ui's config (A11 §2)
}

// Mount registers the shop's routes on mux, under Prefix.
func (a *App) Mount(mux *http.ServeMux) {
	h := func(f func(http.ResponseWriter, *http.Request) error) http.Handler {
		return a.gate(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := f(w, r); err != nil {
				var big *http.MaxBytesError
				if errors.As(err, &big) {
					http.Error(w, err.Error(), http.StatusRequestEntityTooLarge)
					return
				}
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}))
	}
	mux.Handle("GET "+Prefix+"/orders", h(a.orders))
	mux.Handle("GET "+Prefix+"/orders/new", h(a.newOrder))
	mux.Handle("POST "+Prefix+"/orders/new", http.MaxBytesHandler(h(a.newOrder), maxOrderBody))
	mux.Handle("GET "+Prefix+"/orders/{id}", h(a.order))
	mux.Handle("POST "+Prefix+"/orders/{id}/refund", h(a.refund))
	mux.Handle("POST "+Prefix+"/orders/{id}/delete", h(a.delete))
	mux.Handle("GET "+Prefix+"/orders/{id}/reassign", h(a.reassign))
	mux.Handle("POST "+Prefix+"/orders/{id}/reassign", h(a.reassign))
	mux.Handle("POST "+Prefix+"/orders/{id}/archive", h(func(w http.ResponseWriter, r *http.Request) error {
		http.Error(w, "forbidden", http.StatusForbidden) // the guard's answer
		return nil
	}))
	mux.Handle("POST "+Prefix+"/orders/ship", h(a.ship))
	mux.Handle("GET "+Prefix+"/orders/tag", h(a.tag))
	mux.Handle("POST "+Prefix+"/orders/tag", h(a.tag))
	mux.Handle("GET "+Prefix+"/customers", h(a.customers))
	mux.Handle("POST "+Prefix+"/toys/export", h(a.exportToys))
	mux.Handle("GET "+Prefix+"/keys/new", h(a.newStoreKey))
	mux.Handle("POST "+Prefix+"/keys/new", h(a.newStoreKey))
	mux.Handle("GET "+Prefix+"/customers/search", h(a.customerSearch))
	mux.Handle("GET "+Prefix+"/customers/{id}", h(a.customer))
	mux.Handle("GET "+Prefix+"/products/search", h(a.productSearch))
	mux.Handle("GET "+Prefix+"/files/{key}", h(a.file))
}

// gate sets the request's actions gate and label cache, as a middleware
// from the guard would.
func (a *App) gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := inputs.WithLabelCache(actions.Gate.With(r.Context(), Gate))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (a *App) page(w http.ResponseWriter, r *http.Request, status int, title i18n.Ter, body templ.Component) error {
	var b bytes.Buffer
	if err := pageTmpl(a.Theme, title, body).Render(r.Context(), &b); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err := w.Write(b.Bytes())
	return err
}

func fragment(w http.ResponseWriter, r *http.Request, status int, c templ.Component) error {
	var b bytes.Buffer
	if err := c.Render(r.Context(), &b); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err := w.Write(b.Bytes())
	return err
}

var (
	ordersTitle    = i18n.Key("page.orders.title", "Orders")
	customersTitle = i18n.Key("page.customers.title", "Customers")
	orderNewTitle  = i18n.Key("page.orders.new_title", "New order")
	refunded       = i18n.Key("page.orders.refunded", "The order was refunded.")
	deleted        = i18n.Key("page.orders.deleted", "The order was deleted.")
	reassigned     = i18n.Key("page.orders.reassigned", "The order was reassigned.")
	shipped        = i18n.Key("page.orders.shipped", "The orders were marked shipped.")
	tagged         = i18n.Key("page.orders.tagged", "The orders were tagged.")
	assigneeLabel  = i18n.Key("page.orders.assignee", "Assignee")
	tagLabel       = i18n.Key("page.orders.tag_name", "Tag")
	customerLabel  = i18n.Key("page.orders.customer", "Customer")
	receiptLabel   = i18n.Key("page.orders.receipt", "Receipts")
	receiptHelp    = i18n.Key("page.orders.receipt_help", "PNG, JPEG or PDF, up to 1 MB each.")
	linesLabel     = i18n.Key("page.orders.lines", "Order lines")
	productLabel   = i18n.Key("page.orders.product", "Product")
	qtyLabel       = i18n.Key("page.orders.qty", "Quantity")
	storeKeyTitle  = i18n.Key("page.keys.title", "New store key")
	storeKeyOnce   = i18n.Key("page.keys.once", "The till signs in with this key. Copy it now: it isn't shown again.")
	tillLabel      = i18n.Key("page.keys.till", "Till")
)

func (a *App) orders(w http.ResponseWriter, r *http.Request) error {
	st, ts := Orders.Bind(r), Toys.Bind(r)
	// The CSV export answers from the page's own handler, so it passes
	// the same permission check (A16).
	if st.Exporting() {
		if err := st.WriteCSV(w, a.Store.ListOrderListView); err != tables.ErrExportRejected {
			return err
		}
	}
	var ov tables.View[OrderListView]
	if st.Valid() {
		rows, total, sum, err := a.Store.OrdersWithSum(r.Context(), st)
		if err != nil {
			return err
		}
		ov = st.Page(rows, total).Totals(sum)
	} else {
		ov = st.Rejected()
	}
	var tv tables.View[ToyListView]
	if ts.Valid() {
		rows, total, err := a.Store.ListToyListView(r.Context(), ts)
		if err != nil {
			return err
		}
		tv = ts.Page(rows, total)
	} else {
		tv = ts.Rejected()
	}
	status := max(st.Answer(w, r), ts.Answer(w, r))
	return a.page(w, r, status, ordersTitle, ordersPage(OrdersView.Page(ov), ToysView.Page(tv)))
}

func id(r *http.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}

func (a *App) order(w http.ResponseWriter, r *http.Request) error {
	o, ok := a.Store.Order(id(r))
	if !ok {
		http.NotFound(w, r)
		return nil
	}
	return a.page(w, r, http.StatusOK, i18n.Static(o.Email), orderPage(o, orderActions(r.Context(), o)))
}

func (a *App) customers(w http.ResponseWriter, r *http.Request) error {
	return Customers.Serve(w, r, a.Store.ListCustomerListView, func(status int, v tables.View[CustomerListView]) error {
		return a.page(w, r, status, customersTitle, customersPage(CustomersView.Page(v)))
	})
}

func (a *App) customer(w http.ResponseWriter, r *http.Request) error {
	return a.page(w, r, http.StatusOK, i18n.Static("Customer "+r.PathValue("id")), customerPage(r.PathValue("id")))
}

func (a *App) refund(w http.ResponseWriter, r *http.Request) error {
	o, ok := a.Store.Order(id(r))
	if !ok {
		http.NotFound(w, r)
		return nil
	}
	if err := CanRefund(o); err != nil {
		return components.Reply(w, r).Fail(err).Else(OrdersRoute())
	}
	a.Store.Update(o.ID, func(o *OrderListView) { o.Status = Refunded })
	// Refresh, not Replace: a list filtered by status has one order less, and
	// so another total (A19).
	return components.Reply(w, r).Toast(refunded).Refresh(Orders.ID()).Else(OrdersRoute())
}

func (a *App) delete(w http.ResponseWriter, r *http.Request) error {
	if !a.Store.Delete(id(r)) {
		http.NotFound(w, r)
		return nil
	}
	// Refresh, not Remove: the orders' total changes with the row (A19).
	return components.Reply(w, r).Toast(deleted).Refresh(Orders.ID()).Else(OrdersRoute())
}

func reassignForm() (*forms.Form, *forms.Field[string]) {
	f := forms.New()
	return f, f.Text("assignee").Label(assigneeLabel).Required().Is(rule.MinLen(2))
}

func (a *App) reassign(w http.ResponseWriter, r *http.Request) error {
	o, ok := a.Store.Order(id(r))
	if !ok {
		http.NotFound(w, r)
		return nil
	}
	f, who := reassignForm()
	status := http.StatusOK
	if r.Method == http.MethodPost {
		if f.Submit(r.Context(), r) {
			a.Store.Update(o.ID, func(o *OrderListView) { o.Assignee = who.Value() })
			return components.Reply(w, r).Toast(reassigned).Refresh(Orders.ID()).Else(OrdersRoute())
		}
		status = http.StatusUnprocessableEntity
	} else if o.Assignee != "" {
		who.Set(o.Assignee)
	}
	inDialog := components.InActionDialog(r)
	body := reassignBody(o, f, inDialog)
	if inDialog {
		return fragment(w, r, status, body)
	}
	return a.page(w, r, status, i18n.Static("Reassign"), body)
}

// keys reads the selection's keys as order ids.
func keys(r *http.Request) []int64 {
	var out []int64
	for _, s := range Orders.Selected(r) {
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func (a *App) ship(w http.ResponseWriter, r *http.Request) error {
	chosen := keys(r)
	if len(chosen) == 0 {
		return components.Reply(w, r).Fail(errNothing).Else(OrdersRoute())
	}
	for _, n := range chosen {
		if o, ok := a.Store.Order(n); !ok || o.Status == Refunded {
			// All or nothing: one refused order refuses the request.
			return components.Reply(w, r).Fail(errCantShip).Else(OrdersRoute())
		}
	}
	for _, n := range chosen {
		a.Store.Update(n, func(o *OrderListView) { o.Status = Shipped })
	}
	return components.Reply(w, r).Toast(shipped).Refresh(Orders.ID()).Else(OrdersRoute())
}

func tagForm() (*forms.Form, *forms.Field[string]) {
	f := forms.New()
	return f, f.Text("tag").Label(tagLabel).Required()
}

func (a *App) tag(w http.ResponseWriter, r *http.Request) error {
	chosen := keys(r)
	f, name := tagForm()
	status := http.StatusOK
	if r.Method == http.MethodPost {
		if f.Submit(r.Context(), r) && len(chosen) > 0 {
			for _, n := range chosen {
				a.Store.Update(n, func(o *OrderListView) { o.Tags = append(o.Tags, name.Value()) })
			}
			return components.Reply(w, r).Toast(tagged).Refresh(Orders.ID()).Else(OrdersRoute())
		}
		status = http.StatusUnprocessableEntity
	}
	var rows []OrderListView
	for _, n := range chosen {
		if o, ok := a.Store.Order(n); ok {
			rows = append(rows, o)
		}
	}
	inDialog := components.InActionDialog(r)
	body := tagBody(rows, f, inDialog)
	if inDialog {
		return fragment(w, r, status, body)
	}
	return a.page(w, r, status, i18n.Static("Tag"), body)
}

// newStoreKey makes the key a till signs in with. The key is in the answer
// to this POST and nowhere else: no redirect, no flash, no cache, and the
// store keeps its hash.
func (a *App) newStoreKey(w http.ResponseWriter, r *http.Request) error {
	f := forms.New()
	till := f.Text("till").Label(tillLabel).Required()
	inDialog := components.InActionDialog(r)
	status, body := http.StatusOK, storeKeyBody(f, inDialog)
	if r.Method == http.MethodPost {
		if f.Submit(r.Context(), r) {
			w.Header().Set("Cache-Control", "no-store")
			body = storeKeyMade(till.Value(), a.Store.NewKey(till.Value()))
		} else {
			status = http.StatusUnprocessableEntity
		}
	}
	if inDialog {
		return fragment(w, r, status, body)
	}
	return a.page(w, r, status, storeKeyTitle, body)
}

func (a *App) customerSearch(w http.ResponseWriter, r *http.Request) error {
	return a.Store.Customers().Serve(w, r)
}

func (a *App) productSearch(w http.ResponseWriter, r *http.Request) error {
	return a.Store.Products().Serve(w, r)
}

func (a *App) file(w http.ResponseWriter, r *http.Request) error {
	switch r.PathValue("key") {
	case "receipt-pdf":
		w.Header().Set("Content-Type", "application/pdf")
		_, err := w.Write([]byte("%PDF-1.4\n%%EOF\n"))
		return err
	case "box-png":
		w.Header().Set("Content-Type", "image/png")
		_, err := w.Write(boxPNG)
		return err
	}
	if file, ok := a.Store.Export(clerk(r), r.PathValue("key"), time.Now()); ok {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="toys.csv"`)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, err := w.Write(file)
		return err
	}
	http.NotFound(w, r)
	return nil
}

// clerk stands in for the session, which this shop doesn't have: a name
// nothing has checked. An app takes the person its sign-in proved.
func clerk(r *http.Request) string {
	name, _, _ := r.BasicAuth()
	return name
}

// exportToys is ExportAs's handler (A22): it saves the file and leads to it.
// The browser saves what it is led to, and the page stays.
func (a *App) exportToys(w http.ResponseWriter, r *http.Request) error {
	var file bytes.Buffer
	switch err := Toys.Bind(r).WriteFile(&file, a.Store.ListToyListView); {
	case err == tables.ErrExportRejected:
		return components.Reply(w, r).Fail(err).Else(OrdersRoute())
	case err != nil:
		return err
	}
	return components.Reply(w, r).Go(FileRoute(a.Store.SaveExport(clerk(r), file.Bytes(), time.Now())))
}

type orderLine struct {
	Product *forms.Field[int64]
	Qty     *forms.Field[int]
}

type orderForm struct {
	*forms.Form
	Customer *forms.Field[int64]
	Receipt  *forms.Field[files.Upload]
	Lines    *forms.List[orderLine]
}

func (a *App) newOrderForm() *orderForm {
	stored := []files.Stored{
		{Key: "receipt-pdf", Name: "receipt.pdf", Href: FileRoute("receipt-pdf")},
		{Key: "box-png", Name: "box.png", Href: FileRoute("box-png"), Image: true},
	}
	of := &orderForm{Form: forms.New()}
	of.Customer = of.Number[int64]("customer_id").Label(customerLabel).
		Required().
		Remote(CustomerSearchRoute(), a.Store.Customers()).
		Is(rule.New(func(_ context.Context, id int64) error {
			if _, ok := a.Store.CustomerName(id); !ok {
				return errUnknownCustomer
			}
			return nil
		}))
	of.Receipt = of.Uploads("receipt", stored).Label(receiptLabel).
		Help(receiptHelp).
		Is(rule.Files(rule.MaxSize(1<<20), rule.ContentType("image/png", "image/jpeg", "application/pdf")))
	of.Lines = of.List("lines", func(g *forms.Form) orderLine {
		return orderLine{
			Product: g.Number[int64]("product_id").Label(productLabel).
				Required().
				Remote(ProductSearchRoute(), a.Store.Products()).
				Is(rule.New(func(_ context.Context, id int64) error {
					if _, ok := a.Store.ProductName(id); !ok {
						return errUnknownProduct
					}
					return nil
				})),
			Qty: g.Int("qty").Label(qtyLabel).Required().Is(rule.Min(1)),
		}
	}).Label(linesLabel).MinItems(1).MaxItems(5)
	return of
}

func (a *App) newOrder(w http.ResponseWriter, r *http.Request) error {
	of := a.newOrderForm()
	status := http.StatusOK
	var summary string
	if r.Method == http.MethodPost {
		if !of.Submit(r.Context(), r) {
			var big *http.MaxBytesError
			if errors.As(of.Err(), &big) {
				return of.Err()
			}
			status = http.StatusUnprocessableEntity
		} else {
			u := of.Receipt.Value()
			kept := make([]string, len(u.Kept))
			for i, k := range u.Kept {
				kept[i] = k.Key
			}
			keptText := "none"
			if len(kept) > 0 {
				keptText = strings.Join(kept, ", ")
			}
			custName, ok := a.Store.CustomerName(of.Customer.Value())
			if !ok {
				custName = strconv.FormatInt(of.Customer.Value(), 10)
			}
			summary = fmt.Sprintf("Order saved for %s: %d lines, kept [%s], added %d.", custName, len(of.Lines.Items()), keptText, len(u.Added))
		}
	}
	return a.page(w, r, status, orderNewTitle, orderNewPage(of.Form, summary))
}
