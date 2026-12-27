package toyshop

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/epistemer/models/listing"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/actions/actionstest"
	"github.com/epistemer/ui/inputs"
	"github.com/epistemer/ui/tables"
	"github.com/epistemer/ui/tables/tablestest"
	"github.com/epistemer/ui/theme"
	"github.com/epistemer/ui/uitest"
)

func gated(ctx context.Context) context.Context {
	return inputs.WithLabelCache(actions.Gate.With(ctx, Gate))
}

// css is ui's stylesheet, for CheckSelectors.
func css(t *testing.T) string {
	t.Helper()
	th, err := theme.New("/ui/", theme.Defaults{})
	if err != nil {
		t.Fatal(err)
	}
	head := uitest.Render(t, th.Head())
	href := regexp.MustCompile(`href="(/ui/[^"]+/ui\.css)"`).FindStringSubmatch(head)
	w := httptest.NewRecorder()
	th.ServeHTTP(w, httptest.NewRequest("GET", href[1], nil))
	return w.Body.String()
}

// external are ids the shell renders, outside a table.
var external = uitest.External("ui-action-form", "ui-action-dialog-body", "ui-toasts")

func check(t *testing.T, name, html, styles string) {
	t.Helper()
	uitest.Golden(t, name, html)
	uitest.CheckIDs(t, html, external)
	uitest.CheckNames(t, html)
	uitest.CheckSelectors(t, html, styles)
}

func bind[R any](t *testing.T, tb *tables.Table[R], query string) *tables.State[R] {
	r := httptest.NewRequest("GET", Prefix+"/orders?"+query, nil)
	return tb.Bind(r.WithContext(gated(r.Context())))
}

func TestOrdersTable(t *testing.T) {
	styles := css(t)
	s := NewStore()
	for _, c := range []struct{ name, query string }{
		{"orders-default", ""},
		{"orders-filtered", "q=layla&status=paid&sort=-total&toys.q=r"},
		{"orders-page-2", "page=2&size=25"},
		{"orders-no-match", "q=nobody"},
		{"orders-past-end", "page=9"},
	} {
		t.Run(c.name, func(t *testing.T) {
			st := bind(t, Orders, c.query)
			if !st.Valid() {
				t.Fatalf("%s didn't bind", c.query)
			}
			rows, total, _ := s.ListOrderListView(context.Background(), st)
			sum, _ := s.SumOrderListView(context.Background(), st)
			html := uitest.Render(t, OrdersView.Page(st.Page(rows, total).Totals(sum)), uitest.Context(gated))
			check(t, c.name, html, styles)
		})
	}
	t.Run("orders-rejected", func(t *testing.T) {
		st := bind(t, Orders, "placed_at.from=2026-11-15&placed_at.to=2026-11-02&status=lost")
		if st.Valid() {
			t.Fatal("a reversed range and an unknown status bound")
		}
		html := uitest.Render(t, OrdersView.Page(st.Rejected()), uitest.Context(gated))
		if strings.Contains(html, "<tbody") || strings.Contains(html, "ui-pagination") {
			t.Error("a rejected state shows rows or a pager")
		}
		check(t, "orders-rejected", html, styles)
	})
	t.Run("toys-prefixed", func(t *testing.T) {
		st := bind(t, Toys, "toys.q=r&toys.stock.from=10&toys.electric=true&q=layla")
		rows, total, _ := s.ListToyListView(context.Background(), st)
		html := uitest.Render(t, ToysView.Page(st.Page(rows, total)))
		if !strings.Contains(html, `name="q" value="layla"`) {
			t.Error("the orders' search isn't kept in the toys' state form")
		}
		check(t, "toys-prefixed", html, styles)
	})
}

func TestActions(t *testing.T) {
	s := NewStore()
	paid, _ := s.Order(1001)
	pending, _ := s.Order(1002)
	items := orderActions(actionstest.Context(t, actionstest.Refuse(OrderArchive(1001))), paid.ID, paid.Status)
	actionstest.Assert(t, items, View, Reassign, Refund, Delete)
	items = orderActions(actionstest.Context(t), pending.ID, pending.Status)
	actionstest.Assert(t, items, View, Reassign, Archive, Refund, Delete)
	if actionstest.Unavailable(items, Refund) != ErrNotPaid {
		t.Error("a pending order's refund isn't unavailable by ErrNotPaid")
	}
	tablestest.Check(t, Orders)
	tablestest.Check(t, Toys)
}

func TestOrderCard(t *testing.T) {
	s := NewStore()
	o, _ := s.OrderView(1002) // pending: refund unavailable
	html := uitest.Render(t, orderPage(o), uitest.Context(gated))
	if !strings.Contains(html, `aria-disabled="true"`) || strings.Contains(html, `formaction="/shop/orders/1002/refund"`) {
		t.Error("an unavailable request can still post")
	}
	check(t, "order-card", html, css(t))
	if err := OrderFacts.Check(); err != nil {
		t.Error(err)
	}

	// The note is its own language's, and an order without one says so.
	noted, _ := s.OrderView(1001)
	if got := uitest.Render(t, orderPage(noted), uitest.Context(gated)); !strings.Contains(got, `lang="ar"`) || strings.Contains(got, "ui-empty") || !strings.Contains(html, "ui-empty") {
		t.Errorf("an order's note:\n%s", got)
	}
}

// server is the shop with stable ids.
func server(t *testing.T) (http.Handler, *Store) {
	th, err := theme.New("/ui/", theme.Defaults{})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	app := &App{Store: NewStore(), Theme: th}
	app.Mount(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mux.ServeHTTP(w, r.WithContext(ui.WithIDs(r.Context(), ui.Sequence("t"))))
	}), app.Store
}

func do(h http.Handler, method, target, body string, hx map[string]string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range hx {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

var hx = map[string]string{"HX-Request": "true"}

func TestAnswers(t *testing.T) {
	h, s := server(t)
	if w := do(h, "POST", "/shop/orders/1001/refund", "", nil); w.Code != 303 || w.Header().Get("Location") != "/shop/orders" {
		t.Errorf("refund without htmx: %d %q", w.Code, w.Header().Get("Location"))
	}
	s.Update(1008, func(o *OrderListView) { o.Status = Paid })
	w := do(h, "POST", "/shop/orders/1008/refund", "", hx)
	body := w.Body.String()
	if w.Code != 200 || !strings.Contains(w.Header().Get("HX-Trigger-After-Settle"), `"ui-table-refresh":{"id":"orders"}`) || !strings.Contains(body, `hx-swap-oob="beforeend:#ui-toasts"`) {
		t.Errorf("refund with htmx: %d %v\n%s", w.Code, w.Header(), body)
	}
	if w := do(h, "POST", "/shop/orders/1008/refund", "", hx); w.Code != 422 || !strings.Contains(w.Body.String(), `data-tone="danger"`) {
		t.Errorf("a second refund: %d", w.Code)
	}
	if w := do(h, "POST", "/shop/orders/1003/delete", "", hx); !strings.Contains(w.Header().Get("HX-Trigger-After-Settle"), `"ui-table-refresh":{"id":"orders"}`) {
		t.Errorf("delete: %v", w.Header())
	}
	if w := do(h, "POST", "/shop/orders/ship", "selected=1004&selected=1006", hx); !strings.Contains(w.Header().Get("HX-Trigger-After-Settle"), `"ui-table-refresh":{"id":"orders"}`) {
		t.Errorf("ship: %d %v", w.Code, w.Header())
	}
	dlg := map[string]string{"HX-Request": "true", "HX-Target": "ui-action-dialog-body"}
	if w := do(h, "GET", "/shop/orders/1002/reassign", "", dlg); w.Code != 200 || strings.Contains(w.Body.String(), "<html") || !strings.Contains(w.Body.String(), `id="ui-action-dialog-title"`) {
		t.Errorf("the dialog's form: %d", w.Code)
	}
	if w := do(h, "POST", "/shop/orders/1002/reassign", "assignee=", dlg); w.Code != 422 || strings.Contains(w.Body.String(), "<html") {
		t.Errorf("a failed form in the dialog: %d", w.Code)
	}
	if w := do(h, "POST", "/shop/orders/1002/reassign", "assignee=Mona", dlg); w.Code != 200 || !strings.Contains(w.Header().Get("HX-Trigger-After-Settle"), "ui-table-refresh") {
		t.Errorf("reassigned: %d %v", w.Code, w.Header())
	}
	if w := do(h, "POST", "/shop/orders/1002/reassign", "assignee=", nil); w.Code != 422 || !strings.Contains(w.Body.String(), "<html") {
		t.Errorf("a failed form without htmx: %d", w.Code)
	}
	// What a Dialog action opens is a page too, under one heading, and its
	// form can be left there.
	for _, c := range []struct{ path, title string }{
		{"/shop/orders/1002/reassign", "Reassign order #1002"}, {"/shop/orders/tag?selected=1001", "Tag 1 orders"}, {"/shop/keys/new", "New store key"},
	} {
		in, on := do(h, "GET", c.path, "", dlg).Body.String(), do(h, "GET", c.path, "", nil).Body.String()
		if !strings.Contains(in, c.title+"</h2>") || !strings.Contains(in, `command="close" commandfor="ui-action-dialog"`) || strings.Contains(in, "<html") {
			t.Errorf("%s in the dialog: %s", c.path, in)
		}
		if !strings.Contains(on, c.title+"</h1>") || !strings.Contains(on, "Cancel") || strings.Contains(on, "ui-action-dialog-title\">") {
			t.Errorf("%s on its page: %s", c.path, on)
		}
	}
	if w := do(h, "GET", "/shop/orders/tag?selected=1001&selected=1002", "", nil); !strings.Contains(w.Body.String(), `checked name="selected" type="checkbox" value="1002"`) {
		t.Error("the tag page lost the selection")
	}
	if w := do(h, "GET", "/shop/orders?placed_at.from=x", "", nil); w.Code != 422 {
		t.Errorf("a junk date: %d", w.Code)
	}
	w = do(h, "GET", "/shop/orders?q=a&placed_at.from=x", "", map[string]string{"HX-Request": "true", "HX-Target": "orders-results"})
	if w.Code != 422 || w.Header().Get("HX-Retarget") != "#orders" || w.Header().Get("HX-Reselect") != "#orders" {
		t.Errorf("a rejected search: %d %v", w.Code, w.Header())
	}
}

func TestOrdersPage(t *testing.T) {
	h, _ := server(t)
	html := do(h, "GET", "/shop/orders", "", nil).Body.String()
	uitest.CheckIDs(t, html)
	uitest.CheckNames(t, html)
	uitest.CheckSelectors(t, html, css(t))

	// Remote customer filter binds, filters rows, and renders the chip with the customer's name.
	w := do(h, "GET", "/shop/orders?customer_id=1", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("filtered orders: %d", w.Code)
	}
	filtered := w.Body.String()
	if !strings.Contains(filtered, "Customer: Layla Adel") || strings.Contains(filtered, "Omar Nabil") {
		t.Errorf("customer filter chip/rows mismatch:\n%s", filtered)
	}
	uitest.CheckIDs(t, filtered)
	uitest.CheckNames(t, filtered)
	uitest.CheckSelectors(t, filtered, css(t))
}

// TestOrdersByProduct: the orders that have a product among their lines, by
// one declared filter on the view's array (A24).
func TestOrdersByProduct(t *testing.T) {
	h, s := server(t)
	const kite = 3
	var with []int64
	rows, _, _ := s.ListOrderListView(t.Context(), listing.Query{Sort: []listing.Sort{{Column: oc.ID.Name}}})
	for _, o := range rows {
		if slices.Contains(o.ProductIDs, kite) {
			with = append(with, o.ID)
		}
	}
	if len(with) == 0 || len(with) == len(rows) {
		t.Fatalf("%d of %d orders have the product: the filter would show nothing", len(with), len(rows))
	}
	w := do(h, "GET", "/shop/orders?size=50&product_ids=3", "", nil)
	html := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(html, "Product: Kite") {
		t.Fatalf("%d, or no chip with the product's name:\n%s", w.Code, html)
	}
	for _, o := range rows {
		if got, want := strings.Contains(html, fmt.Sprintf(`id="orders-row-%d"`, o.ID)), slices.Contains(with, o.ID); got != want {
			t.Errorf("order %d shown %v, want %v", o.ID, got, want)
		}
	}
	uitest.CheckIDs(t, html)
	uitest.CheckNames(t, html)
	uitest.CheckSelectors(t, html, css(t))
	if w := do(h, "GET", "/shop/orders?product_ids=kite", "", nil); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("a product that isn't an id: %d", w.Code)
	}
}

// TestOrdersTotal: the foot is the sum of what the search and filters
// select, on whichever page, and follows a row that goes (A19).
func TestOrdersTotal(t *testing.T) {
	h, s := server(t)
	foot := regexp.MustCompile(`(?s)<tfoot>.*<bdi class="ui-amount">([^<]+)</bdi>.*</tfoot>`)
	shown := func(query string) string {
		t.Helper()
		m := foot.FindStringSubmatch(do(h, "GET", "/shop/orders?"+query, "", nil).Body.String())
		if m == nil {
			t.Fatalf("%q: no total", query)
		}
		return m[1]
	}
	// The orders added up here, one by one.
	added := func(keep func(OrderListView) bool) string {
		var sum OrderListView
		for id := int64(1001); id <= 1057; id++ {
			if o, ok := s.Order(id); ok && keep(o) {
				sum.Total += o.Total
			}
		}
		return money(sum).T(context.Background())
	}
	all := added(func(OrderListView) bool { return true })
	paid := added(func(o OrderListView) bool { return o.Status == Paid })
	layla := added(func(o OrderListView) bool { return o.Customer == "Layla Adel" })
	if all == paid || all == layla {
		t.Fatal("the filters select everything")
	}
	for query, want := range map[string]string{
		"": all, "page=2": all, "page=6": all, "size=50": all, "sort=-total": all,
		"status=paid": paid, "status=paid&page=2": paid,
		"q=layla": layla, "customer_id=1": layla,
	} {
		if got := shown(query); got != want {
			t.Errorf("%q: %s, want %s", query, got, want)
		}
	}
	do(h, "POST", "/shop/orders/1003/delete", "", hx)
	if got := shown(""); got == all || got != added(func(OrderListView) bool { return true }) {
		t.Errorf("after a delete: %s", got)
	}
	for _, query := range []string{"q=nobody", "page=99", "placed_at.from=x"} {
		if html := do(h, "GET", "/shop/orders?"+query, "", nil).Body.String(); strings.Contains(html, "<tfoot") {
			t.Errorf("%q: a foot under no rows", query)
		}
	}
}

func TestOrdersExport(t *testing.T) {
	h, _ := server(t)
	html := do(h, "GET", "/shop/orders?status=paid&sort=-total", "", nil).Body.String()
	link := regexp.MustCompile(`id="orders-export" href="([^"]+)" download`).FindStringSubmatch(html)
	if link == nil {
		t.Fatalf("no export link:\n%s", html)
	}
	href := strings.ReplaceAll(link[1], "&amp;", "&")
	if !strings.Contains(href, "export.as=csv") || !strings.Contains(href, "status=paid") {
		t.Errorf("href %q", href)
	}
	w := do(h, "GET", href, "", nil)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "text/csv; charset=utf-8" {
		t.Fatalf("%d %v", w.Code, w.Header())
	}
	lines := strings.Split(strings.TrimSuffix(w.Body.String(), "\r\n"), "\r\n")
	if lines[0] != "\uFEFFEmail,Customer,Status,Total,Placed,Assignee" {
		t.Errorf("header %q", lines[0])
	}
	page := do(h, "GET", "/shop/orders?status=paid", "", nil).Body.String()
	total := regexp.MustCompile(`(\d+)–(\d+) of (\d+)`).FindStringSubmatch(page)
	if total == nil || strconv.Itoa(len(lines)-1) != total[3] {
		t.Errorf("%d rows, the page says %v", len(lines)-1, total)
	}
	var last float64 = 1e18
	for _, l := range lines[1:] {
		f := strings.Split(l, ",")
		if f[2] != "paid" {
			t.Errorf("status %q in %q", f[2], l)
		}
		n, err := strconv.ParseFloat(f[3], 64)
		if err != nil || n > last || !regexp.MustCompile(`^\d+\.\d\d$`).MatchString(f[3]) {
			t.Errorf("total %q after %v", f[3], last)
		}
		last = n
	}
	// A filter that doesn't parse answers as the page does.
	if w := do(h, "GET", "/shop/orders?placed_at.from=nope&export.as=csv", "", nil); w.Code != http.StatusUnprocessableEntity || strings.Contains(w.Header().Get("Content-Type"), "csv") {
		t.Errorf("rejected export: %d %v", w.Code, w.Header())
	}
}

// TestToysExport: the action saves the file of what the page shows, of every
// page and in its order, and leads to it, with script and without (A22).
func TestToysExport(t *testing.T) {
	h, _ := server(t)
	html := do(h, "GET", "/shop/orders?q=layla&toys.stock.from=1&toys.sort=-stock&toys.size=5&toys.page=2", "", nil).Body.String()
	_, button, _ := strings.Cut(html, `<div class="ui-table-export">`)
	button, _, _ = strings.Cut(button, "</div>")
	at := regexp.MustCompile(`formaction="([^"]+)"`).FindStringSubmatch(button)
	if at == nil || !strings.Contains(button, `id="toys-export"`) || !strings.Contains(button, `hx-post="`+at[1]+`"`) {
		t.Fatalf("no export button:\n%s", button)
	}
	address := strings.ReplaceAll(at[1], "&amp;", "&")
	if address != "/shop/toys/export?toys.sort=-stock&toys.stock.from=1" {
		t.Errorf("address %q", address)
	}
	want := slices.DeleteFunc(NewStore().toys, func(t ToyListView) bool { return t.Stock < 1 })
	slices.SortStableFunc(want, func(a, b ToyListView) int { return cmp.Or(cmp.Compare(b.Stock, a.Stock), cmp.Compare(a.ID, b.ID)) })
	if len(want) <= 5 {
		t.Fatal("the toys fit on one page")
	}
	lines := "\uFEFFName,Stock,Electric\r\n"
	for _, toy := range want {
		lines += fmt.Sprintf("%s,%d,%s\r\n", toy.Name, toy.Stock, map[bool]string{true: "Yes", false: "No"}[toy.Electric])
	}
	for name, c := range map[string]struct {
		headers map[string]string
		code    int
		leads   string
	}{"script": {hx, 204, "HX-Redirect"}, "no script": {nil, 303, "Location"}} {
		w := do(h, "POST", address, "", c.headers)
		file := do(h, "GET", w.Header().Get(c.leads), "", nil)
		if w.Code != c.code || file.Code != 200 || file.Header().Get("Content-Disposition") != `attachment; filename="toys.csv"` {
			t.Fatalf("%s: %d %v, then %d %v", name, w.Code, w.Header(), file.Code, file.Header())
		}
		if file.Body.String() != lines {
			t.Errorf("%s: got\n%s\nwant\n%s", name, file.Body.String(), lines)
		}
	}
	if w := do(h, "POST", "/shop/toys/export?toys.stock.from=x", "", hx); w.Code != 422 || !strings.Contains(w.Body.String(), `data-tone="danger"`) {
		t.Errorf("rejected: %d %s", w.Code, w.Body.String())
	}
}

// TestExportIsPrivate: a file is for who asked for it, for a while, and the
// shop keeps a few.
func TestExportIsPrivate(t *testing.T) {
	h, _ := server(t)
	as := func(name string) map[string]string {
		return map[string]string{"Authorization": "Basic " + base64.StdEncoding.EncodeToString([]byte(name+":"))}
	}
	file := do(h, "POST", "/shop/toys/export", "", as("mona")).Header().Get("Location")
	for name, c := range map[string]struct {
		headers map[string]string
		code    int
	}{"mona": {as("mona"), 200}, "omar": {as("omar"), 404}, "nobody": {nil, 404}} {
		if w := do(h, "GET", file, "", c.headers); w.Code != c.code || (c.code != 200 && strings.Contains(w.Body.String(), "Stock")) {
			t.Errorf("%s: %d", name, w.Code)
		}
	}

	s, now := NewStore(), time.Now()
	there := func(key string, at time.Time) bool { _, ok := s.Export("mona", key, at); return ok }
	first := s.SaveExport("mona", []byte("a"), now)
	if !there(first, now.Add(exportFor-1)) || there(first, now.Add(exportFor)) {
		t.Error("the file isn't there for its time, or is after it")
	}
	var last string
	for i := range exportsKept {
		last = s.SaveExport("mona", []byte("a"), now.Add(time.Duration(i+1)))
	}
	if there(first, now) || !there(last, now) || len(s.exports) != exportsKept {
		t.Errorf("%d files, the first there: %v, the last: %v", len(s.exports), there(first, now), there(last, now))
	}
	s.SaveExport("mona", nil, now.Add(2*exportFor))
	if len(s.exports) != 1 {
		t.Errorf("%d files after their time", len(s.exports))
	}
}

func postMultipart(h http.Handler, target string, fields [][2]string, files []struct {
	field, name string
	data        []byte
}) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for _, kv := range fields {
		_ = mw.WriteField(kv[0], kv[1])
	}
	for _, f := range files {
		fw, _ := mw.CreateFormFile(f.field, f.name)
		_, _ = fw.Write(f.data)
	}
	_ = mw.Close()
	r := httptest.NewRequest(http.MethodPost, target, &body)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestOrderNewPage(t *testing.T) {
	h, _ := server(t)
	styles := css(t)

	// GET renders cleanly with stored files, remote selects, and one blank line.
	w := do(h, http.MethodGet, "/shop/orders/new", "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /shop/orders/new: %d", w.Code)
	}
	html := w.Body.String()
	uitest.CheckIDs(t, html)
	uitest.CheckNames(t, html)
	uitest.CheckSelectors(t, html, styles)
	for _, want := range []string{
		`data-ui-search="/shop/customers/search"`,
		`data-ui-search="/shop/products/search"`,
		`name="receipt.keep" value="receipt-pdf" checked`,
		`name="receipt.keep" value="box-png" checked`,
		`src="/shop/files/box-png"`,
		`name="lines[0].product_id"`,
		`name="lines[0].qty"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("GET /shop/orders/new missing %q", want)
		}
	}

	// Stored file route serves both files and 404s unknown keys.
	if fw := do(h, http.MethodGet, "/shop/files/receipt-pdf", "", nil); fw.Code != http.StatusOK || fw.Header().Get("Content-Type") != "application/pdf" {
		t.Errorf("receipt-pdf: %d %q", fw.Code, fw.Header().Get("Content-Type"))
	}
	if fw := do(h, http.MethodGet, "/shop/files/box-png", "", nil); fw.Code != http.StatusOK || fw.Header().Get("Content-Type") != "image/png" {
		t.Errorf("box-png: %d %q", fw.Code, fw.Header().Get("Content-Type"))
	}
	if fw := do(h, http.MethodGet, "/shop/files/missing", "", nil); fw.Code != http.StatusNotFound {
		t.Errorf("missing file: %d", fw.Code)
	}

	// Failed POST (missing customer) returns 422, preserves keep states, and shows the lost note.
	failed := postMultipart(h, "/shop/orders/new", [][2]string{
		{"receipt.keep", "receipt-pdf"},
		{"lines[0].product_id", "1"},
		{"lines[0].qty", "2"},
	}, []struct {
		field, name string
		data        []byte
	}{
		{"receipt", "extra.pdf", []byte("%PDF-1.4\n%%EOF\n")},
	})
	if failed.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid POST: got %d, want 422", failed.Code)
	}
	fhtml := failed.Body.String()
	uitest.CheckIDs(t, fhtml)
	uitest.CheckNames(t, fhtml)
	uitest.CheckSelectors(t, fhtml, styles)
	if !strings.Contains(fhtml, `value="receipt-pdf" checked`) {
		t.Error("kept file receipt-pdf wasn't preserved as checked")
	}
	if strings.Contains(fhtml, `value="box-png" checked`) {
		t.Error("unchecked file box-png became checked again")
	}
	if !strings.Contains(fhtml, "ui-upload-lost") || !strings.Contains(fhtml, "Choose the files again") {
		t.Error("lost note missing on failed upload form")
	}

	// Valid POST renders a success alert summarizing customer, line count, kept keys and added count.
	ok := postMultipart(h, "/shop/orders/new", [][2]string{
		{"customer_id", "1"},
		{"receipt.keep", "box-png"},
		{"lines[0].product_id", "1"},
		{"lines[0].qty", "2"},
		{"lines[1].product_id", "4"},
		{"lines[1].qty", "3"},
	}, []struct {
		field, name string
		data        []byte
	}{
		{"receipt", "invoice.pdf", []byte("%PDF-1.4\n%%EOF\n")},
	})
	if ok.Code != http.StatusOK {
		t.Fatalf("valid POST: got %d, want 200\n%s", ok.Code, ok.Body.String())
	}
	ohtml := ok.Body.String()
	uitest.CheckIDs(t, ohtml)
	uitest.CheckNames(t, ohtml)
	uitest.CheckSelectors(t, ohtml, styles)
	for _, want := range []string{
		`data-tone="success"`,
		"Layla Adel",
		"2 lines",
		"box-png",
		"added 1",
	} {
		if !strings.Contains(ohtml, want) {
			t.Errorf("valid POST missing %q in:\n%s", want, ohtml)
		}
	}

	// Body over the 1.5 MiB limit answers 413.
	big := postMultipart(h, "/shop/orders/new", [][2]string{
		{"customer_id", "1"},
		{"lines[0].product_id", "1"},
		{"lines[0].qty", "1"},
	}, []struct {
		field, name string
		data        []byte
	}{
		{"receipt", "huge.pdf", bytes.Repeat([]byte("a"), maxOrderBody+1024)},
	})
	if big.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized POST: got %d, want 413", big.Code)
	}
}

func TestSearchHandlers(t *testing.T) {
	h, _ := server(t)

	// Customer search filters by q (case-insensitive).
	w := do(h, http.MethodGet, "/shop/customers/search?q=LAYLA", "", nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "data-ui-suggestions") || !strings.Contains(w.Body.String(), `data-value="1"`) || !strings.Contains(w.Body.String(), "Layla Adel") || strings.Contains(w.Body.String(), "data-ui-more") {
		t.Errorf("customer search q=LAYLA: %d\n%s", w.Code, w.Body.String())
	}

	// The handler is one line over the store's remote source (A11 §3):
	// 22 customers page as 20, then 2, through the next link.
	w = do(h, http.MethodGet, "/shop/customers/search", "", nil)
	body := w.Body.String()
	if w.Code != http.StatusOK || strings.Count(body, `role="option"`) != 20 || !strings.Contains(body, `<li hidden data-ui-next="/shop/customers/search?offset=20"></li></ul>`) {
		t.Errorf("customer search, page 1: %d\n%s", w.Code, body)
	}
	w = do(h, http.MethodGet, "/shop/customers/search?offset=20", "", nil)
	if body := w.Body.String(); strings.Count(body, `role="option"`) != 2 || strings.Contains(body, "data-ui-next") {
		t.Errorf("customer search, page 2: %s", body)
	}
	// The email is searched too.
	w = do(h, http.MethodGet, "/shop/customers/search?q=petra@", "", nil)
	if body := w.Body.String(); strings.Count(body, `role="option"`) != 1 || !strings.Contains(body, "Petra Kos") {
		t.Errorf("customer search by email: %s", body)
	}
	// The source is the Labeler: no Labeler of the app's own.
	if name, ok, err := NewStore().Customers().LabelOf(context.Background(), "1"); name != "Layla Adel" || !ok || err != nil {
		t.Errorf("LabelOf: %q %v %v", name, ok, err)
	}

	// Product search filters by q.
	w = do(h, http.MethodGet, "/shop/products/search?q=rob", "", nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "data-ui-suggestions") || !strings.Contains(w.Body.String(), `data-value="4"`) || !strings.Contains(w.Body.String(), "Robot") || strings.Contains(w.Body.String(), "data-ui-more") {
		t.Errorf("product search q=rob: %d\n%s", w.Code, w.Body.String())
	}
}
