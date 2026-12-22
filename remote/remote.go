// Package remote declares a remote source once per record type: the
// type's listing.Labeler, and the answer to its search, so a search handler
// is one line and an app writes no Labeler (amendment A11 §3, ADR 0017).
//
//	customers := remote.New(q.ListCustomerListView, cc.ID, cc.Name).Search(cc.Name, cc.Email)
//
//	//h:route GET /customers/search
//	func (h *H) CustomerSearch(w http.ResponseWriter, r *http.Request) error {
//		return h.customers.Serve(w, r)
//	}
//
//	forms.Int("customer").Remote(adminroutes.CustomerSearch(), h.customers)
//
// A source is built where the queries are, in the app's constructor, and
// sealed by its first Serve or LabelOf.
//
// Scope narrows; it doesn't authorize. The search route's permission says
// who may search the type at all, and a Scope value is the client's. Which
// rows a user may see belongs in the list function, from the request's
// context; LabelOf takes no scope.
package remote

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"unicode/utf8"

	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"
	"github.com/epistemer/models/listing"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/internal/links"
)

// ErrScope is a search without one of its source's Scope values, or with
// one that doesn't parse for its column.
var ErrScope = errors.Key("errors.remote.scope", "the search's scope is missing or not valid", errors.Invalid)

// maxOffset is the largest offset Serve reads (A11 §3: 2³¹−1).
const maxOffset = math.MaxInt32

// Source answers a record type's search and names its rows. Declare it
// with New.
type Source[R any] struct {
	list   func(context.Context, listing.Source) ([]R, int64, error)
	key    column.Column[R]
	label  column.Column[R]
	text   func(R) string // Label's function, or nil: the label column names a row
	search []column.Column[R]
	sort   column.Column[R]
	desc   bool
	scope  []column.Column[R]
	sealed atomic.Bool
}

// New declares a source over a listing: key is the value a field holds, and
// label names a row. The key is an integer column, read as an int64, for a
// field of Number[int64], or a text column (A25), for a field of Text. models
// doesn't record a column's exact type, and the database refuses an id that
// doesn't fit it: give an integer key as bigint, and a uuid cast to text in
// the view. list is a generated List<Type> method (models' views), or anything
// with its signature. It panics on a nil list, a key of another kind, and a
// label that isn't text, an integer or an enum.
//
// Serve and LabelOf set listing.Query.NoTotal, so models skips the count of
// the matching rows (and returns a total of -1) that neither reads.
func New[R any](list func(context.Context, listing.Source) ([]R, int64, error), key, label column.Column[R]) *Source[R] {
	if list == nil {
		panic("remote: New: a nil list function")
	}
	if key.Kind != column.Integer && key.Kind != column.Text || key.Get == nil || key.Name == "" {
		panic(fmt.Sprintf("remote: New: key %q must be an integer or a text column", key.Name))
	}
	named("New's label", label)
	return &Source[R]{list: list, key: key, label: label, search: []column.Column[R]{label}, sort: label}
}

// named panics unless c is a text, integer or enum column with a getter.
func named[R any](what string, c column.Column[R]) {
	if c.Name == "" || c.Get == nil {
		panic(fmt.Sprintf("remote: %s: a column with no name or getter", what))
	}
	switch c.Kind {
	case column.Text, column.Integer, column.Enum:
	default:
		panic(fmt.Sprintf("remote: %s: column %q is %s; want text, an integer or an enum", what, c.Name, c.Kind))
	}
}

func (s *Source[R]) builder(what string) {
	if s.sealed.Load() {
		panic(fmt.Sprintf("remote: %s after the source's first use: declare a source once, in the app's constructor", what))
	}
}

// Label names a row by a function of it, in place of the label column's
// value: "Name <email>" so two people of one name can be told apart (A14,
// neozp D13, Confab F78). The text is data, not a translation key. The label
// column still names the default Search and Sort columns. It is what Serve
// shows and LabelOf answers. Like Search, it panics after the source's first
// use and on a nil function.
func (s *Source[R]) Label(f func(R) string) *Source[R] {
	s.builder("Label")
	if f == nil {
		panic("remote: Label: a nil function")
	}
	s.text = f
	return s
}

// Search names the columns the typed text is looked for in; default: the
// label column. Like Sort and Scope, it panics after the source's first
// Serve or LabelOf.
func (s *Source[R]) Search(c ...column.Column[R]) *Source[R] {
	s.builder("Search")
	if len(c) == 0 {
		panic("remote: Search: no columns")
	}
	for _, x := range c {
		named("Search", x)
	}
	s.search = slices.Clone(c)
	return s
}

// Sort is the suggestions' order; default: the label. The key always ends
// it, so pages never skip or repeat a row.
func (s *Source[R]) Sort(c column.Column[R], desc bool) *Source[R] {
	s.builder("Sort")
	named("Sort", c)
	s.sort, s.desc = c, desc
	return s
}

// Scope makes the search link's own query filter the rows with Eq on these
// columns (a parent's id). Each is required: a search without it answers
// 400 (ErrScope). W5. It panics on no column, a column twice, a column named
// q or offset, and an enum column without options. LabelOf takes no scope:
// it names any row the list function returns.
func (s *Source[R]) Scope(c ...column.Column[R]) *Source[R] {
	s.builder("Scope")
	if len(c) == 0 {
		panic("remote: Scope: no columns")
	}
	seen := map[string]bool{}
	for _, x := range c {
		named("Scope", x)
		if seen[x.Name] {
			panic(fmt.Sprintf("remote: Scope: column %q twice", x.Name))
		}
		seen[x.Name] = true
		if x.Kind == column.Enum && len(x.Options) == 0 {
			panic(fmt.Sprintf("remote: Scope: enum column %q has no options to check a value against", x.Name))
		}
		if x.Name == "q" || x.Name == "offset" {
			panic(fmt.Sprintf("remote: Scope: column %q would shadow the search's own parameter", x.Name))
		}
	}
	s.scope = slices.Clone(c)
	return s
}

// LabelOf implements listing.Labeler: one listing with Eq on the key and a
// limit of 1. It answers ("", false, nil) for an id that can't name a row
// (for an integer key, text that doesn't parse as an int64; for a text key,
// nothing, or bytes that no text in the database holds) or one that names no
// row, and the listing's error otherwise.
func (s *Source[R]) LabelOf(ctx context.Context, id string) (string, bool, error) {
	s.sealed.Store(true)
	key, ok := s.keyOf(id)
	if !ok {
		return "", false, nil
	}
	rows, _, err := s.list(ctx, listing.Query{
		Filters: []listing.Filter{{Column: s.key.Name, Op: listing.Eq, Value: key}},
		Limit:   1,
		NoTotal: true,
	})
	if err != nil || len(rows) == 0 {
		return "", false, err
	}
	return s.name(rows[0]).T(ctx), true, nil
}

// keyOf reads an id as the key column's value.
func (s *Source[R]) keyOf(id string) (any, bool) {
	if s.key.Kind == column.Text {
		return id, id != "" && storable(id)
	}
	n, err := strconv.ParseInt(strings.TrimSpace(id), 10, 64)
	return n, err == nil
}

// storable reports whether a text in the database can hold s. PostgreSQL holds
// UTF-8 with no zero byte, and answers a query that sends anything else with
// an error, which would be the app's 500 for a client's mistake.
func storable(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}

// idOf is a row's key as a field's value.
func (s *Source[R]) idOf(row R) string {
	v := s.key.Get(row)
	if s.key.Kind == column.Text {
		return v.Text
	}
	return strconv.FormatInt(v.Int, 10)
}

// Serve answers a search: it reads q, offset and the Scope columns from
// the request's query, lists components.SuggestionLimit+1 rows and writes
// components.SuggestionPage, with the next page's link when there are
// more. An error is returned before anything is written, so the app's
// error page or handlers' ErrorPage answers it. A bad Scope value or a
// missing one is ErrScope, an errors.Invalid (400).
func (s *Source[R]) Serve(w http.ResponseWriter, r *http.Request) error {
	s.sealed.Store(true)
	q := r.URL.Query()
	text := strings.TrimSpace(q.Get("q"))
	offset := 0
	if n, err := strconv.ParseInt(q.Get("offset"), 10, 32); err == nil && n >= 0 {
		offset = int(n)
	}
	query := listing.Query{
		Sort:   []listing.Sort{{Column: s.sort.Name, Desc: s.desc}},
		Limit:  components.SuggestionLimit + 1,
		Offset: offset,
		// Neither Serve nor LabelOf reads the total: skip its COUNT(*) (A14,
		// models v0.6.0's A6).
		NoTotal: true,
	}
	if s.sort.Name != s.key.Name {
		query.Sort = append(query.Sort, listing.Sort{Column: s.key.Name})
	}
	if text != "" {
		query.Search = text
		for _, c := range s.search {
			query.SearchIn = append(query.SearchIn, c.Name)
		}
	}
	scope := url.Values{}
	for _, c := range s.scope {
		raw := q.Get(c.Name)
		v, ok := parse(c, raw)
		if !ok {
			return ErrScope
		}
		query.Filters = append(query.Filters, listing.Filter{Column: c.Name, Op: listing.Eq, Value: v})
		scope.Set(c.Name, raw)
	}
	var rows []R
	if storable(text) { // else no row has it
		var err error
		if rows, _, err = s.list(r.Context(), query); err != nil {
			return err
		}
	}
	var link ui.Link
	if len(rows) > components.SuggestionLimit {
		rows = rows[:components.SuggestionLimit]
		// A next page while its offset is one Serve reads.
		if offset <= maxOffset-components.SuggestionLimit {
			link = nextLink(links.Local(r.URL), text, offset+components.SuggestionLimit, scope)
		}
	}
	opts := make([]components.Suggestion, 0, len(rows))
	for _, row := range rows {
		opts = append(opts, components.Suggestion{
			Value: s.idOf(row),
			Label: s.name(row),
		})
	}
	var b bytes.Buffer
	if err := components.SuggestionPage(link, opts...).Render(r.Context(), &b); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write(b.Bytes())
	return err
}

// nextLink is the next page's local address: the request's path, as
// links.Local gives it, and a query of q, the offset and the Scope values
// only.
func nextLink(path, text string, offset int, scope url.Values) ui.Link {
	v := url.Values{}
	for k, vs := range scope {
		v[k] = vs
	}
	if text != "" {
		v.Set("q", text)
	}
	v.Set("offset", strconv.Itoa(offset))
	return ui.URL(path + "?" + v.Encode())
}

// parse reads a Scope value for its column's kind.
func parse[R any](c column.Column[R], raw string) (any, bool) {
	if raw == "" {
		return nil, false
	}
	switch c.Kind {
	case column.Integer:
		n, err := strconv.ParseInt(raw, 10, 64)
		return n, err == nil
	case column.Enum:
		for _, o := range c.Options {
			if o.Value() == raw {
				return raw, true
			}
		}
		return nil, false
	default:
		return raw, storable(raw)
	}
}

// name is a row's name by its label column's kind: an enum's own label,
// else the text or the number, which are data (i18n.Static).
func (s *Source[R]) name(row R) i18n.Ter {
	if s.text != nil {
		return i18n.Static(s.text(row))
	}
	v := s.label.Get(row)
	if v.Null {
		return i18n.Static("")
	}
	switch s.label.Kind {
	case column.Enum:
		if v.Enum == nil {
			return i18n.Static("")
		}
		return v.Enum.Label()
	case column.Integer:
		return i18n.Static(strconv.FormatInt(v.Int, 10))
	}
	return i18n.Static(v.Text)
}
