package tables

import (
	"context"
	"iter"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/epistemer/models/column"
	"github.com/epistemer/models/listing"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/forms"
)

// State is a request's state of a table: search, filters, sort, page and
// size, bound from the query string. It is a listing.Source.
type State[R any] struct {
	t         *Table[R]
	ctx       context.Context
	path      string
	query     url.Values
	search    string
	sort      string
	desc      bool
	page      int
	size      int
	form      *forms.Form
	filters   []filter[R]
	valid     bool
	chipsDone bool
	chips     []chip
	chipErr   error
	rawExport string // export.as as asked (A16)
}

// Bind reads r's query string (§3.3). Its first call seals the table and
// panics on what Check reports.
func (t *Table[R]) Bind(r *http.Request) *State[R] {
	t.use()
	q := r.URL.Query()
	st := &State[R]{t: t, ctx: r.Context(), path: localPath(r.URL.Path), query: q, page: 1}
	if t.searches() { // else q is someone else's on the page
		st.search = strings.TrimSpace(q.Get(t.param("q")))
	}
	if utf8.RuneCountInString(st.search) > 200 {
		st.search = string([]rune(st.search)[:200])
	}
	st.sort, st.desc = t.sort, t.desc
	if s := q.Get(t.param("sort")); s != "" {
		name, desc := strings.CutPrefix(s, "-")
		if c, ok := t.column(name); ok && c.sortable {
			st.sort, st.desc = name, desc
		}
	}
	if n, err := strconv.Atoi(q.Get(t.param("page"))); err == nil && n > 1 {
		st.page = min(n, maxPage) // no offset overflows
	}
	// Any size from 1 to the largest on offer, clamped (A11 §5, W8); a
	// size that isn't a number is the first. A size that differs from the
	// one the page was rendered with (size.was) goes back to page 1, so a
	// changed size keeps §3.3's rule whichever button submits it.
	st.size = t.sizes[0]
	if n, err := strconv.Atoi(strings.TrimSpace(q.Get(t.param("size")))); err == nil {
		st.size = min(max(n, 1), slices.Max(t.sizes))
	}
	if was, err := strconv.Atoi(q.Get(t.sizeWas())); err == nil && was != st.size {
		st.page = 1
	}
	st.form, st.filters = t.filterForm()
	st.form.Bind(forms.FromValues(q))
	st.valid = st.form.Validate(r.Context())
	st.rawExport = strings.TrimSpace(q.Get(t.exportParam()))
	st.query = st.normalised(q)
	return st
}

// maxPage caps the page, so the offset can't overflow.
const maxPage = 1 << 20

// normalised is the query links are built from: empty values dropped, and
// the sort, size and page as bound, so junk never travels on.
func (st *State[R]) normalised(q url.Values) url.Values {
	t := st.t
	out := url.Values{}
	for k, vs := range q {
		for _, v := range vs {
			if strings.TrimSpace(v) != "" {
				out.Add(k, v)
			}
		}
	}
	out.Del(t.param("sort"))
	if st.sort != "" && (st.sort != t.sort || st.desc != t.desc) {
		v := st.sort
		if st.desc {
			v = "-" + v
		}
		out.Set(t.param("sort"), v)
	}
	out.Del(t.param("size"))
	out.Del(t.sizeWas())
	if st.size != t.sizes[0] {
		out.Set(t.param("size"), strconv.Itoa(st.size))
	}
	out.Del(t.exportParam())
	out.Del(t.param("page"))
	if st.page > 1 {
		out.Set(t.param("page"), strconv.Itoa(st.page))
	}
	return out
}

// localPath is a request's path as an address on this site: one leading
// slash, never a scheme or a host (§3.3).
func localPath(p string) string {
	return "/" + strings.TrimLeft(p, "/\\")
}

// Valid is false when a filter's value doesn't parse.
func (st *State[R]) Valid() bool { return st.valid }

// Errors are the filters' errors.
func (st *State[R]) Errors() iter.Seq[*forms.FieldError] { return st.form.Errors() }

// Answer sets what the response needs and returns its status: 422 when
// the state isn't valid, else 200. A rejected state answering a request
// that targeted only the results retargets it to the whole table, so the
// error shows (§3.2).
func (st *State[R]) Answer(w http.ResponseWriter, r *http.Request) int {
	if st.valid {
		return http.StatusOK
	}
	if r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-Target") == st.t.resultsID() {
		w.Header().Set("HX-Retarget", "#"+st.t.ID())
		w.Header().Set("HX-Reselect", "#"+st.t.ID())
	}
	return http.StatusUnprocessableEntity
}

// ListingQuery is the query models runs.
func (st *State[R]) ListingQuery() listing.Query {
	q := listing.Query{Search: st.search}
	if st.search != "" {
		for _, c := range st.t.cols {
			if c.searchable {
				q.SearchIn = append(q.SearchIn, c.c.Name)
			}
		}
		if len(q.SearchIn) == 0 {
			q.Search = ""
		}
	}
	if st.valid {
		for _, f := range st.filters {
			n, is := f.c.c.Name, listing.Eq
			if f.c.many() {
				is = listing.Has
			}
			add := func(op listing.Op, v any) { q.Filters = append(q.Filters, listing.Filter{Column: n, Op: op, Value: v}) }
			switch {
			case f.i64 != nil:
				if v, ok := f.i64.Get(); ok {
					add(is, v)
				}
			case f.text != nil:
				if v, ok := f.text.Get(); ok && v != "" {
					add(is, v)
				}
			case f.b != nil:
				if v, ok := f.b.Get(); ok {
					add(is, v)
				}
			case f.ifrom != nil:
				if v, ok := f.ifrom.Get(); ok {
					add(listing.Ge, v)
				}
				if v, ok := f.ito.Get(); ok {
					add(listing.Le, v)
				}
			case f.ffrom != nil:
				if v, ok := f.ffrom.Get(); ok {
					add(listing.Ge, v)
				}
				if v, ok := f.fto.Get(); ok {
					add(listing.Le, v)
				}
			case f.dfrom != nil:
				if v, ok := f.dfrom.Get(); ok {
					if f.c.c.Kind == column.Time {
						v = st.dayStart(v)
					}
					add(listing.Ge, v)
				}
				if v, ok := f.dto.Get(); ok {
					if f.c.c.Kind == column.Time {
						add(listing.Lt, st.dayStart(v.AddDate(0, 0, 1))) // the whole last day
					} else {
						add(listing.Le, v)
					}
				}
			}
		}
	}
	if st.sort != "" {
		q.Sort = append(q.Sort, listing.Sort{Column: st.sort, Desc: st.desc})
	}
	if st.sort != st.t.key.Name {
		// The key ends every sort, in its direction, so paging is stable.
		q.Sort = append(q.Sort, listing.Sort{Column: st.t.key.Name, Desc: st.desc})
	}
	if !st.t.unpaged {
		q.Limit = st.size
		q.Offset = (st.page - 1) * st.size
	}
	return q
}

// dayStart is when a filter's day begins: in the request's ui.Zone (A17),
// or UTC.
func (st *State[R]) dayStart(d time.Time) time.Time {
	if z := ui.Zone.Value(st.ctx); z != nil {
		return midnight(d, z)
	}
	return d
}

// midnight is the first moment of a date in zone. Where the clocks skip
// midnight that is when they change (Havana, in March), and where they show
// it twice the first of the two (Amman, in October): time.Date gives an hour
// of the day before, or leaves one of the day out.
func midnight(date time.Time, zone *time.Location) time.Time {
	wall := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	// No zone is a day from UTC, so its clock is behind wall here. From here
	// on, each stretch between two changes of the clocks has one offset.
	near := wall.Add(-24 * time.Hour).In(zone)
	for {
		_, offset := near.Zone()
		_, end := near.ZoneBounds()
		t := wall.Add(-time.Duration(offset) * time.Second)
		if t.Before(near) {
			return near // the clocks have just gone past it
		}
		if end.IsZero() || t.Before(end) {
			return t.In(zone)
		}
		near = end
	}
}

// active reports whether the search or any filter is set.
func (st *State[R]) active() bool {
	if st.search != "" {
		return true
	}
	for _, f := range st.filters {
		for _, p := range f.params(st.t) {
			if strings.TrimSpace(st.query.Get(p)) != "" {
				return true
			}
		}
	}
	return false
}

// with is the current address with params set ("" deletes one); a change
// to anything but the page goes back to page 1.
func (st *State[R]) with(set map[string]string) string {
	q := url.Values{}
	for k, v := range st.query {
		q[k] = slices.Clone(v)
	}
	if _, paging := set[st.t.param("page")]; !paging {
		q.Del(st.t.param("page"))
	}
	for k, v := range set {
		if v == "" {
			q.Del(k)
		} else {
			q.Set(k, v)
		}
	}
	if len(q) == 0 {
		return st.path
	}
	return st.path + "?" + q.Encode()
}
