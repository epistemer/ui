// Package shop is the toy shop the spike runs: two views' rows in memory,
// their columns as models would generate them, the tables, the actions,
// and the handlers.
package toyshop

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"
	"github.com/epistemer/models/listing"
	"github.com/epistemer/models/option"

	"github.com/epistemer/ui/internal/testtext"
	"github.com/epistemer/ui/remote"
)

// noteArabic is a customer's note in a language other than the shop's.
var noteArabic = testtext.Arabic("The gift is for my sister.\nPlease don't put the bill in the box.\n\nThank you.")

// OrderStatus is an enum, as models generates them.
type OrderStatus string

const (
	Pending  OrderStatus = "pending"
	Paid     OrderStatus = "paid"
	Shipped  OrderStatus = "shipped"
	Refunded OrderStatus = "refunded"
)

var statusLabels = map[OrderStatus]i18n.TKer{
	Pending:  i18n.Key("enum.order_status.pending", "pending"),
	Paid:     i18n.Key("enum.order_status.paid", "paid"),
	Shipped:  i18n.Key("enum.order_status.shipped", "shipped"),
	Refunded: i18n.Key("enum.order_status.refunded", "refunded"),
}

func (s OrderStatus) Value() string    { return string(s) }
func (s OrderStatus) Label() i18n.TKer { return statusLabels[s] }
func AllOrderStatusOptions() []option.SelectOption {
	return []option.SelectOption{Pending, Paid, Shipped, Refunded}
}

// OrderListView is a row of order_list_view.
type OrderListView struct {
	ID         int64
	Email      string
	Customer   string
	CustomerID int64
	Status     OrderStatus
	Total      int64 // piastres
	PlacedAt   time.Time
	Assignee   string
	Tags       []string
	ProductIDs []int64 // its lines' products, an array the view works out; nil when it has none
}

// OrderListViewColumns is what models would generate for the view.
var OrderListViewColumns = struct {
	ID, Email, Customer, CustomerID, Status, Total, PlacedAt, Assignee, ProductIDs column.Column[OrderListView]
}{
	ID:         column.Column[OrderListView]{Name: "id", Label: i18n.Key("table.order_list_view.ID", "ID"), Kind: column.Integer, Get: func(o OrderListView) column.Value { return intOf(o.ID) }},
	Email:      column.Column[OrderListView]{Name: "email", Label: i18n.Key("table.order_list_view.Email", "Email"), Kind: column.Text, Get: func(o OrderListView) column.Value { return textOf(o.Email) }},
	Customer:   column.Column[OrderListView]{Name: "customer", Label: i18n.Key("table.order_list_view.Customer", "Customer"), Kind: column.Text, Get: func(o OrderListView) column.Value { return textOf(o.Customer) }},
	CustomerID: column.Column[OrderListView]{Name: "customer_id", Label: i18n.Key("table.order_list_view.CustomerID", "Customer"), Kind: column.Integer, Get: func(o OrderListView) column.Value { return intOf(o.CustomerID) }},
	Status:     column.Column[OrderListView]{Name: "status", Label: i18n.Key("table.order_list_view.Status", "Status"), Kind: column.Enum, Options: AllOrderStatusOptions(), Get: func(o OrderListView) column.Value { return enumOf(o.Status) }},
	Total:      column.Column[OrderListView]{Name: "total", Label: i18n.Key("table.order_list_view.Total", "Total"), Kind: column.Integer, Get: func(o OrderListView) column.Value { return intOf(o.Total) }},
	PlacedAt:   column.Column[OrderListView]{Name: "placed_at", Label: i18n.Key("table.order_list_view.PlacedAt", "Placed"), Kind: column.Date, Get: func(o OrderListView) column.Value { return timeOf(o.PlacedAt) }},
	Assignee: column.Column[OrderListView]{Name: "assignee", Label: i18n.Key("table.order_list_view.Assignee", "Assignee"), Kind: column.Text, Get: func(o OrderListView) column.Value {
		if o.Assignee == "" {
			return column.Value{Null: true}
		}
		return textOf(o.Assignee)
	}},
	ProductIDs: column.Column[OrderListView]{Name: "product_ids", Label: i18n.Key("table.order_list_view.ProductIDs", "Product"), Kind: column.Many, Elem: column.Integer, Get: column.Each(column.Integer, func(o OrderListView) any { return o.ProductIDs })},
}

// OrderView is a row of order_view: one order, for its own page. It holds
// what the list has no room for, such as the note.
type OrderView struct {
	ID         int64
	Email      string
	Customer   string
	CustomerID int64
	Status     OrderStatus
	Total      int64  // piastres
	Note       string // what the customer wrote with the order
	NoteLang   string // the language they wrote it in
}

// OrderViewColumns is what models would generate for the view.
var OrderViewColumns = struct {
	Customer, Status, Total, Note column.Column[OrderView]
}{
	Customer: column.Column[OrderView]{Name: "customer", Label: i18n.Key("table.order_view.Customer", "Customer"), Kind: column.Text, Get: func(o OrderView) column.Value { return textOf(o.Customer) }},
	Status:   column.Column[OrderView]{Name: "status", Label: i18n.Key("table.order_view.Status", "Status"), Kind: column.Enum, Options: AllOrderStatusOptions(), Get: func(o OrderView) column.Value { return enumOf(o.Status) }},
	Total:    column.Column[OrderView]{Name: "total", Label: i18n.Key("table.order_view.Total", "Total"), Kind: column.Integer, Get: func(o OrderView) column.Value { return intOf(o.Total) }},
	Note:     column.Column[OrderView]{Name: "note", Label: i18n.Key("table.order_view.Note", "Note"), Kind: column.Text, Get: func(o OrderView) column.Value { return textOf(o.Note) }},
}

// ToyListView is a row of toy_list_view.
type ToyListView struct {
	ID       int64
	Name     string
	Stock    int64
	Electric bool
}

var ToyListViewColumns = struct {
	ID, Name, Stock, Electric column.Column[ToyListView]
}{
	ID:       column.Column[ToyListView]{Name: "id", Label: i18n.Key("table.toy_list_view.ID", "ID"), Kind: column.Integer, Get: func(t ToyListView) column.Value { return intOf(t.ID) }},
	Name:     column.Column[ToyListView]{Name: "name", Label: i18n.Key("table.toy_list_view.Name", "Name"), Kind: column.Text, Get: func(t ToyListView) column.Value { return textOf(t.Name) }},
	Stock:    column.Column[ToyListView]{Name: "stock", Label: i18n.Key("table.toy_list_view.Stock", "Stock"), Kind: column.Integer, Get: func(t ToyListView) column.Value { return intOf(t.Stock) }},
	Electric: column.Column[ToyListView]{Name: "electric", Label: i18n.Key("table.toy_list_view.Electric", "Electric"), Kind: column.Bool, Get: func(t ToyListView) column.Value { return boolOf(t.Electric) }},
}

// Plain values, as generated getters build them.
func textOf(s string) column.Value    { return column.Value{Text: s} }
func intOf(n int64) column.Value      { return column.Value{Int: n} }
func boolOf(b bool) column.Value      { return column.Value{Bool: b} }
func timeOf(t time.Time) column.Value { return column.Value{Time: t, Null: t.IsZero()} }
func enumOf(o option.SelectOption) column.Value {
	return column.Value{Enum: o, Null: o == nil}
}

// CustomerListView is a customer row in the shop, as sqlc would generate
// it for a customer_list_view.
type CustomerListView struct {
	ID    int64
	Name  string
	Email string
}

// CustomerListViewColumns is the view's column set, as models generates it.
var CustomerListViewColumns = struct {
	ID, Name, Email column.Column[CustomerListView]
}{
	ID:    column.Column[CustomerListView]{Name: "id", Label: i18n.Key("table.customer_list_view.ID", "ID"), Kind: column.Integer, Get: func(c CustomerListView) column.Value { return intOf(c.ID) }},
	Name:  column.Column[CustomerListView]{Name: "name", Label: i18n.Key("table.customer_list_view.Name", "Name"), Kind: column.Text, Get: func(c CustomerListView) column.Value { return textOf(c.Name) }},
	Email: column.Column[CustomerListView]{Name: "email", Label: i18n.Key("table.customer_list_view.Email", "Email"), Kind: column.Text, Get: func(c CustomerListView) column.Value { return textOf(c.Email) }},
}

// note is what a customer wrote with an order, and in which language.
type note struct{ text, lang string }

// Store holds the shop's rows.
type Store struct {
	mu        sync.Mutex
	orders    []OrderListView
	notes     map[int64]note // an order's, by its id
	toys      []ToyListView
	customers []CustomerListView
	keys      map[[sha256.Size]byte]string // a till's name by its key's hash
	exports   map[string]export            // the files people asked for, by a random key

	customerSrc *remote.Source[CustomerListView]
	productSrc  *remote.Source[ToyListView]
}

var (
	names = []string{"Layla Adel", "Omar Nabil", "Mona Saeed", "Karim Fawzy", "Nour Hassan", "Youssef Ali", "Salma Tarek", "Hana Mostafa"}
	// extraNames fill out the customer directory past SuggestionLimit so
	// search answers can exercise the "more" sentinel without shifting the
	// seeded orders above.
	extraNames = []string{
		"Bassem Aziz", "Carla Ruiz", "Dina Farouk", "Elias Berg",
		"Fatma Nour", "Gus Holm", "Ann Lee", "Ilse Vos",
		"Jamal Odeh", "Kira Novak", "Laila Haddad", "Nils Lund",
		"Petra Kos", "Rana Adel",
	}
	toyNames = []string{"Bear", "Train", "Kite", "Robot", "Puzzle", "Drum", "Yo-yo", "Blocks", "Car", "Doll", "Rocket", "Boat"}
)

// NewStore fills a store with the same rows every time.
func NewStore() *Store {
	s := &Store{keys: map[[sha256.Size]byte]string{}}
	day := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	statuses := []OrderStatus{Paid, Pending, Shipped, Paid, Refunded, Paid, Pending}
	for i := range 57 {
		var products []int64 // every tenth order has no line
		if i%10 != 9 {
			products = []int64{int64(1 + i%len(toyNames)), int64(1 + (i+5)%len(toyNames))}
		}
		n := names[i%len(names)]
		first := strings.ToLower(strings.Fields(n)[0])
		s.orders = append(s.orders, OrderListView{
			ID: int64(1001 + i), Email: fmt.Sprintf("%s%d@example.com", first, i+1), Customer: n,
			CustomerID: int64(1 + i%len(names)), Status: statuses[i%len(statuses)],
			Total: int64(2500 + (i*7919)%40000), PlacedAt: day.AddDate(0, 0, i%21), ProductIDs: products,
		})
	}
	s.notes = map[int64]note{s.orders[0].ID: {text: noteArabic, lang: "ar"}}
	for i, n := range append(slices.Clone(names), extraNames...) {
		first := strings.ToLower(strings.Fields(n)[0])
		s.customers = append(s.customers, CustomerListView{
			ID:    int64(1 + i),
			Name:  n,
			Email: fmt.Sprintf("%s@example.com", first),
		})
	}
	for i, n := range toyNames {
		s.toys = append(s.toys, ToyListView{ID: int64(1 + i), Name: n, Stock: int64((i * 37) % 60), Electric: i%3 == 1})
	}
	// One source per record type (A11 §3): its search and its Labeler.
	s.customerSrc = remote.New(s.ListCustomerListView, cc.ID, cc.Name).Search(cc.Name, cc.Email)
	s.productSrc = remote.New(s.ListToyListView, tc.ID, tc.Name)
	return s
}

var defaultStore = NewStore()

// apply runs a listing query over rows in Go, as models would in SQL.
func apply[R any](rows []R, cols map[string]column.Column[R], q listing.Query) ([]R, int64) {
	var out []R
	for _, r := range rows {
		if q.Search != "" {
			hit := false
			for _, n := range q.SearchIn {
				if strings.Contains(strings.ToLower(cols[n].Get(r).Text), strings.ToLower(q.Search)) {
					hit = true
				}
			}
			if !hit {
				continue
			}
		}
		keep := true
		for _, f := range q.Filters {
			if !match(cols[f.Column], r, f) {
				keep = false
			}
		}
		if keep {
			out = append(out, r)
		}
	}
	slices.SortStableFunc(out, func(a, b R) int {
		for _, s := range q.Sort {
			c := compare(cols[s.Column], a, b)
			if s.Desc {
				c = -c
			}
			if c != 0 {
				return c
			}
		}
		return 0
	})
	total := len(out)
	if q.Offset > len(out) {
		out = nil
	} else {
		out = out[q.Offset:]
	}
	if q.Limit > 0 && len(out) > q.Limit {
		out = out[:q.Limit]
	}
	return out, int64(total)
}

func compare[R any](c column.Column[R], a, b R) int {
	x, y := c.Get(a), c.Get(b)
	switch c.Kind {
	case column.Integer:
		return cmp.Compare(x.Int, y.Int)
	case column.Date, column.Time:
		return x.Time.Compare(y.Time)
	case column.Bool:
		return cmp.Compare(fmt.Sprint(x.Bool), fmt.Sprint(y.Bool))
	case column.Enum:
		return cmp.Compare(x.Enum.Value(), y.Enum.Value())
	}
	return cmp.Compare(strings.ToLower(x.Text), strings.ToLower(y.Text))
}

func match[R any](c column.Column[R], r R, f listing.Filter) bool {
	v := c.Get(r)
	var d int
	switch c.Kind {
	case column.Integer:
		var want int64
		switch x := f.Value.(type) {
		case int:
			want = int64(x)
		case int64:
			want = x
		}
		d = cmp.Compare(v.Int, want)
	case column.Date, column.Time:
		d = v.Time.Compare(f.Value.(time.Time))
	case column.Bool:
		return f.Op == listing.Eq && v.Bool == f.Value.(bool)
	case column.Many: // of integers, the shop's only ones
		return f.Op == listing.Has && slices.ContainsFunc(v.Many, func(x column.Value) bool { return x.Int == f.Value.(int64) })
	case column.Enum:
		return f.Op == listing.Eq && v.Enum.Value() == f.Value.(string)
	default:
		return f.Op == listing.Eq && v.Text == f.Value.(string)
	}
	switch f.Op {
	case listing.Eq:
		return d == 0
	case listing.Ge:
		return d >= 0
	case listing.Le:
		return d <= 0
	case listing.Lt:
		return d < 0
	case listing.Gt:
		return d > 0
	}
	return d != 0
}

func columns[R any](cs ...column.Column[R]) map[string]column.Column[R] {
	m := map[string]column.Column[R]{}
	for _, c := range cs {
		m[c.Name] = c
	}
	return m
}

var (
	oc        = OrderListViewColumns
	ov        = OrderViewColumns
	tc        = ToyListViewColumns
	cc        = CustomerListViewColumns
	orderCols = columns(oc.ID, oc.Email, oc.Customer, oc.CustomerID, oc.Status, oc.Total, oc.PlacedAt, oc.Assignee, oc.ProductIDs)
	toyCols   = columns(tc.ID, tc.Name, tc.Stock, tc.Electric)
	custCols  = columns(cc.ID, cc.Name, cc.Email)
)

// OrdersWithSum is a page of orders and SumOrderListView's sum, both of one
// moment, as a read-only transaction gives them (A19).
func (s *Store) OrdersWithSum(ctx context.Context, src listing.Source) (rows []OrderListView, total int64, sum OrderListView, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rows, total, err = s.listOrders(ctx, src); err != nil {
		return nil, 0, sum, err
	}
	sum, err = s.sumOrders(ctx, src)
	return rows, total, sum, err
}

// ListOrderListView is the generated List method, over a listing.Source.
func (s *Store) ListOrderListView(ctx context.Context, src listing.Source) ([]OrderListView, int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listOrders(ctx, src)
}

func (s *Store) listOrders(_ context.Context, src listing.Source) ([]OrderListView, int64, error) {
	rows, total := apply(s.orders, orderCols, src.ListingQuery())
	return rows, total, nil
}

// SumOrderListView is a row of sums over every order src's search and
// filters select, for the orders' foot (A19): its Total, and nothing else.
// The app writes such a query itself. src asks for a page, so its limit and
// offset go first: a sum with them would be the page's.
func (s *Store) SumOrderListView(ctx context.Context, src listing.Source) (OrderListView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sumOrders(ctx, src)
}

func (s *Store) sumOrders(_ context.Context, src listing.Source) (OrderListView, error) {
	q := src.ListingQuery()
	q.Limit, q.Offset = 0, 0
	rows, _ := apply(s.orders, orderCols, q)
	var sum OrderListView
	for _, o := range rows {
		sum.Total += o.Total
	}
	return sum, nil
}

// ListToyListView is the generated List method of the toys' view.
func (s *Store) ListToyListView(_ context.Context, src listing.Source) ([]ToyListView, int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, total := apply(s.toys, toyCols, src.ListingQuery())
	return rows, total, nil
}

// ListCustomerListView is the generated List method of the customers' view.
func (s *Store) ListCustomerListView(_ context.Context, src listing.Source) ([]CustomerListView, int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rows, total := apply(s.customers, custCols, src.ListingQuery())
	return rows, total, nil
}

// Order returns one order.
func (s *Store) Order(id int64) (OrderListView, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.orders, func(o OrderListView) bool { return o.ID == id })
	if i < 0 {
		return OrderListView{}, false
	}
	return s.orders[i], true
}

// OrderView returns the row of one order's page.
func (s *Store) OrderView(id int64) (OrderView, bool) {
	o, ok := s.Order(id)
	n := s.notes[id] // written once, by NewStore
	return OrderView{
		ID: o.ID, Email: o.Email, Customer: o.Customer, CustomerID: o.CustomerID, Status: o.Status, Total: o.Total,
		Note: n.text, NoteLang: n.lang,
	}, ok
}

// Update changes one order.
func (s *Store) Update(id int64, f func(*OrderListView)) (OrderListView, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.orders, func(o OrderListView) bool { return o.ID == id })
	if i < 0 {
		return OrderListView{}, false
	}
	f(&s.orders[i])
	return s.orders[i], true
}

// Delete removes one order.
func (s *Store) Delete(id int64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.orders)
	s.orders = slices.DeleteFunc(s.orders, func(o OrderListView) bool { return o.ID == id })
	return len(s.orders) < n
}

// NewKey makes a key for a till and keeps only its hash, so the answer to
// this call is the one place the key can be read.
func (s *Store) NewKey(till string) string {
	key := "toy-" + rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys[sha256.Sum256([]byte(key))] = till
	return key
}

// An export is a file somebody asked for (A22): theirs alone, and for a while.
type export struct {
	by   string
	file []byte
	at   time.Time
}

const (
	exportsKept = 20               // files at a time, the oldest going first
	exportFor   = 15 * time.Minute // how long a file is there
)

// SaveExport keeps a file for by, who asked for it, and returns its key. An
// app keeps it in its file storage, and records the export in the same
// transaction.
func (s *Store) SaveExport(by string, file []byte, now time.Time) string {
	key := "export-" + rand.Text()
	s.mu.Lock()
	defer s.mu.Unlock()
	oldest := ""
	for k, e := range s.exports {
		if now.Sub(e.at) >= exportFor {
			delete(s.exports, k)
		} else if oldest == "" || e.at.Before(s.exports[oldest].at) {
			oldest = k
		}
	}
	if len(s.exports) >= exportsKept {
		delete(s.exports, oldest)
	}
	if s.exports == nil {
		s.exports = map[string]export{}
	}
	s.exports[key] = export{by, file, now}
	return key
}

// Export returns the file by asked for, while it is there. The key isn't
// enough: an address ends up in logs and histories.
func (s *Store) Export(by, key string, now time.Time) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.exports[key]
	if !ok || e.by != by || now.Sub(e.at) >= exportFor {
		return nil, false
	}
	return e.file, true
}

// KeyOf returns the till that signs in with key.
func (s *Store) KeyOf(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	till, ok := s.keys[sha256.Sum256([]byte(key))]
	return till, ok
}

// CustomerName returns a customer's display name by id.
func (s *Store) CustomerName(id int64) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.customers {
		if c.ID == id {
			return c.Name, true
		}
	}
	return "", false
}

// ProductName returns a toy product's name by id.
func (s *Store) ProductName(id int64) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.toys {
		if t.ID == id {
			return t.Name, true
		}
	}
	return "", false
}

// Customers is the customers' remote source: their search and their
// Labeler, one value per store, so a table or form compares it.
func (s *Store) Customers() *remote.Source[CustomerListView] { return s.customerSrc }

// Products is the toys' remote source.
func (s *Store) Products() *remote.Source[ToyListView] { return s.productSrc }
