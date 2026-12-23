package tables

import (
	"context"
	"errors"
	"net/http"

	"github.com/epistemer/models/listing"
)

// Serve answers a page whose list is this table (amendment A17,
// pages-interface.md §5): it binds the request, writes the CSV file when
// the request asks for it, runs list, which a generated List<Type> method
// is, and gives page the view and the status to answer with:
//
//	func (h *H) Orders(w http.ResponseWriter, r *http.Request) error {
//		return orders.Serve(w, r, h.Queries.ListOrderListView, func(status int, v tables.View[Order]) error {
//			return h.page(w, r, status, ordersPage(v))
//		})
//	}
//
// A page of two tables binds each with Bind, and so does a table with a Total
// column, whose page has to ask for the sums (Totals). A nil list or page
// panics.
func (t *Table[R]) Serve(w http.ResponseWriter, r *http.Request, list func(context.Context, listing.Source) ([]R, int64, error), page func(status int, v View[R]) error) error {
	if list == nil || page == nil {
		panic("tables: " + t.name + ": Serve with no list or no page")
	}
	st := t.Bind(r)
	if st.Exporting() {
		if err := st.WriteCSV(w, list); !errors.Is(err, ErrExportRejected) {
			return err
		}
	}
	if !st.Valid() {
		return page(st.Answer(w, r), st.Rejected())
	}
	rows, total, err := list(r.Context(), st)
	if err != nil {
		return err
	}
	return page(st.Answer(w, r), st.Page(rows, total))
}
