package remote_test

import (
	"context"
	stderrors "errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"
	"github.com/epistemer/models/listing"
	"github.com/epistemer/models/option"

	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/remote"
)

type toy struct {
	ID    int64
	Name  string
	Shop  int64
	Color string
}

type color string

func (c color) Value() string { return string(c) }
func (c color) Label() i18n.TKer {
	return i18n.Key("enum.color."+string(c), strings.ToUpper(string(c)))
}

var (
	cID    = column.Column[toy]{Name: "id", Kind: column.Integer, Get: func(t toy) column.Value { return column.Value{Int: t.ID} }}
	cName  = column.Column[toy]{Name: "name", Kind: column.Text, Get: func(t toy) column.Value { return column.Value{Text: t.Name} }}
	cShop  = column.Column[toy]{Name: "shop_id", Kind: column.Integer, Get: func(t toy) column.Value { return column.Value{Int: t.Shop} }}
	cColor = column.Column[toy]{Name: "color", Kind: column.Enum, Options: []option.SelectOption{color("red"), color("blue")},
		Get: func(t toy) column.Value { return column.Value{Enum: color(t.Color)} }}
	cBool = column.Column[toy]{Name: "electric", Kind: column.Bool, Get: func(toy) column.Value { return column.Value{} }}
)

// fake records each query and answers from rows: the search on Name, Eq
// filters on id and shop_id, Limit and Offset. The order is the rows'.
type fake struct {
	rows    []toy
	queries []listing.Query
	err     error
}

func (f *fake) list(_ context.Context, src listing.Source) ([]toy, int64, error) {
	q := src.ListingQuery()
	f.queries = append(f.queries, q)
	if f.err != nil {
		return nil, 0, f.err
	}
	var out []toy
	for _, t := range f.rows {
		if q.Search != "" && !strings.Contains(strings.ToLower(t.Name), strings.ToLower(q.Search)) {
			continue
		}
		keep := true
		for _, fl := range q.Filters {
			switch fl.Column {
			case "id":
				keep = keep && t.ID == fl.Value.(int64)
			case "name":
				keep = keep && t.Name == fl.Value.(string)
			case "shop_id":
				keep = keep && t.Shop == fl.Value.(int64)
			case "color":
				keep = keep && t.Color == fl.Value.(string)
			}
		}
		if keep {
			out = append(out, t)
		}
	}
	total := int64(len(out))
	if q.Offset < len(out) {
		out = out[q.Offset:]
	} else {
		out = nil
	}
	if q.Limit > 0 && len(out) > q.Limit {
		out = out[:q.Limit]
	}
	return out, total, nil
}

func toys(n int) []toy {
	out := make([]toy, n)
	for i := range out {
		out[i] = toy{ID: int64(i + 1), Name: fmt.Sprintf("Toy %02d", i+1), Shop: int64(i%2 + 1), Color: "red"}
	}
	return out
}

func serve(t *testing.T, s *remote.Source[toy], target string) (*httptest.ResponseRecorder, error) {
	t.Helper()
	w := httptest.NewRecorder()
	err := s.Serve(w, httptest.NewRequest("GET", target, nil))
	return w, err
}

func TestServePages(t *testing.T) {
	f := &fake{rows: toys(45)}
	s := remote.New(f.list, cID, cName)

	w, err := serve(t, s, "/toys/search?q=toy")
	if err != nil {
		t.Fatal(err)
	}
	body := w.Body.String()
	if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/html") {
		t.Errorf("answer: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	if n := strings.Count(body, `role="option"`); n != components.SuggestionLimit {
		t.Errorf("first page: %d options", n)
	}
	if !strings.Contains(body, `<li hidden data-ui-next="/toys/search?offset=20&amp;q=toy"></li></ul>`) {
		t.Errorf("first page's next link: %s", body)
	}
	q := f.queries[0]
	if q.Search != "toy" || strings.Join(q.SearchIn, ",") != "name" || q.Limit != components.SuggestionLimit+1 || q.Offset != 0 {
		t.Errorf("query: %+v", q)
	}
	if len(q.Sort) != 2 || q.Sort[0].Column != "name" || q.Sort[1].Column != "id" {
		t.Errorf("sort must end on the key: %+v", q.Sort)
	}

	w, _ = serve(t, s, "/toys/search?q=toy&offset=40")
	if body := w.Body.String(); strings.Count(body, `role="option"`) != 5 || strings.Contains(body, "data-ui-next") {
		t.Errorf("last page: %s", body)
	}
	if !strings.Contains(w.Body.String(), `data-value="45">Toy 45</li>`) {
		t.Errorf("last page's rows: %s", w.Body.String())
	}
}

func TestServeReads(t *testing.T) {
	f := &fake{rows: toys(3)}
	s := remote.New(f.list, cID, cName)
	for _, tc := range []struct{ target, why string }{
		{"/s?offset=-3", "negative"},
		{"/s?offset=abc", "not a number"},
		{"/s?offset=2147483648", "past the largest offset"},
	} {
		if _, err := serve(t, s, tc.target); err != nil {
			t.Fatal(err)
		}
		if q := f.queries[len(f.queries)-1]; q.Offset != 0 {
			t.Errorf("%s: offset %d, want 0", tc.why, q.Offset)
		}
	}
	// An empty q lists the first page without a search.
	serve(t, s, "/s?q=%20%20")
	if q := f.queries[len(f.queries)-1]; q.Search != "" || q.SearchIn != nil {
		t.Errorf("blank q: %+v", q)
	}
	// The next link is local: leading slashes collapse to one.
	f.rows = toys(30)
	w, _ := serve(t, s, "//evil.example/s")
	if strings.Contains(w.Body.String(), "//evil") || !strings.Contains(w.Body.String(), `data-ui-next="/evil.example/s?offset=20"`) {
		t.Errorf("next link not local: %s", w.Body.String())
	}
}

// A path that holds a text key keeps it in the next page's link, whatever is
// in the key.
func TestNextLinkKeepsThePath(t *testing.T) {
	s := remote.New((&fake{rows: toys(30)}).list, cID, cName)
	for _, path := range []string{"/categories/c%23/toys", "/categories/a%3Fb/toys", "/categories/100%25%20off/toys", "/categories/a%2Fb/toys"} {
		w, err := serve(t, s, path+"?q=toy")
		if err != nil || !strings.Contains(w.Body.String(), `data-ui-next="`+path+`?offset=20&amp;q=toy"`) {
			t.Errorf("%s: %v, %s", path, err, w.Body.String()[max(0, w.Body.Len()-120):])
		}
	}
}

// Text that PostgreSQL holds nowhere is refused as a scope, and finds nothing
// as a search; it never reaches the listing, whose error would be a 500.
func TestServeTextThatNoRowHolds(t *testing.T) {
	f := &fake{rows: toys(3)}
	s := remote.New(f.list, cID, cName).Scope(cName)
	for _, bad := range []string{"%ff", "a%00b"} {
		if _, err := serve(t, s, "/s?name="+bad); !stderrors.Is(err, remote.ErrScope) {
			t.Errorf("a scope of %s: %v, want ErrScope", bad, err)
		}
		if w, err := serve(t, s, "/s?name=Toy&q="+bad); err != nil || strings.Contains(w.Body.String(), `role="option"`) {
			t.Errorf("a search for %s: %v, %s", bad, err, w.Body.String())
		}
	}
	if len(f.queries) != 0 {
		t.Errorf("the listing was asked: %+v", f.queries)
	}
}

func TestServeScope(t *testing.T) {
	f := &fake{rows: toys(10)}
	s := remote.New(f.list, cID, cName).Scope(cShop, cColor)
	for _, target := range []string{"/s", "/s?shop_id=1", "/s?shop_id=x&color=red", "/s?shop_id=1&color=green"} {
		w, err := serve(t, s, target)
		if !stderrors.Is(err, remote.ErrScope) || errors.KindOf(err) != errors.Invalid {
			t.Errorf("%s: err %v, want ErrScope (invalid)", target, err)
		}
		if w.Body.Len() != 0 || w.Code != 200 && w.Code != 0 {
			t.Errorf("%s: wrote before the error: %d %q", target, w.Code, w.Body.String())
		}
	}
	w, err := serve(t, s, "/s?shop_id=2&color=red&other=x")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(w.Body.String(), `role="option"`); n != 5 {
		t.Errorf("scoped: %d options: %s", n, w.Body.String())
	}
	q := f.queries[len(f.queries)-1]
	if len(q.Filters) != 2 || q.Filters[0] != (listing.Filter{Column: "shop_id", Op: listing.Eq, Value: int64(2)}) || q.Filters[1].Value != "red" {
		t.Errorf("scope filters: %+v", q.Filters)
	}
	// A next link carries the scope, and only q, offset and the scope.
	f.rows = nil
	for i := range 30 {
		f.rows = append(f.rows, toy{ID: int64(i + 1), Name: "T", Shop: 2, Color: "red"})
	}
	w, _ = serve(t, s, "/s?shop_id=2&color=red&other=x")
	if !strings.Contains(w.Body.String(), `data-ui-next="/s?color=red&amp;offset=20&amp;shop_id=2"`) {
		t.Errorf("scoped next link: %s", w.Body.String())
	}
}

func TestServeSortAndBounds(t *testing.T) {
	f := &fake{rows: toys(30)}
	// Sorting by the key itself sorts once; a descending sort keeps the
	// key's tie-break ascending.
	serve(t, remote.New(f.list, cID, cName).Sort(cID, true), "/s")
	if q := f.queries[0]; len(q.Sort) != 1 || q.Sort[0] != (listing.Sort{Column: "id", Desc: true}) {
		t.Errorf("sort by the key: %+v", q.Sort)
	}
	serve(t, remote.New(f.list, cID, cName).Sort(cName, true), "/s")
	if q := f.queries[1]; len(q.Sort) != 2 || q.Sort[0] != (listing.Sort{Column: "name", Desc: true}) || q.Sort[1] != (listing.Sort{Column: "id"}) {
		t.Errorf("descending sort: %+v", q.Sort)
	}
	// The largest offset is read, and gives no next link past it.
	s := remote.New(f.list, cID, cName)
	serve(t, s, "/s?offset=2147483647")
	if q := f.queries[len(f.queries)-1]; q.Offset != 2147483647 {
		t.Errorf("largest offset: %d", q.Offset)
	}
	big := &fake{}
	for i := range 21 {
		big.rows = append(big.rows, toy{ID: int64(i + 1), Name: "T"})
	}
	edge := func(_ context.Context, src listing.Source) ([]toy, int64, error) {
		big.queries = append(big.queries, src.ListingQuery())
		return big.rows, 21, nil
	}
	w, _ := serve(t, remote.New(edge, cID, cName), "/s?offset=2147483627")
	if !strings.Contains(w.Body.String(), `offset=2147483647`) {
		t.Errorf("the last offset that has a next page: %s", w.Body.String())
	}
	w, _ = serve(t, remote.New(edge, cID, cName), "/s?offset=2147483628")
	if strings.Contains(w.Body.String(), "data-ui-next") {
		t.Errorf("a next offset past 2³¹−1: %s", w.Body.String())
	}
}

func TestServeLabelKinds(t *testing.T) {
	f := &fake{rows: []toy{{ID: 7, Color: "red"}, {ID: 8, Color: ""}}}
	cMaybe := column.Column[toy]{Name: "color", Kind: column.Enum, Options: cColor.Options, Get: func(t toy) column.Value {
		if t.Color == "" {
			return column.Value{Null: true}
		}
		return column.Value{Enum: color(t.Color)}
	}}
	w, _ := serve(t, remote.New(f.list, cID, cMaybe), "/s")
	if body := w.Body.String(); !strings.Contains(body, `data-value="7">RED</li>`) || !strings.Contains(body, `data-value="8"></li>`) {
		t.Errorf("enum labels: %s", body)
	}
	w, _ = serve(t, remote.New(f.list, cID, cID), "/s")
	if !strings.Contains(w.Body.String(), `data-value="7">7</li>`) {
		t.Errorf("integer label: %s", w.Body.String())
	}
}

func TestServeError(t *testing.T) {
	boom := stderrors.New("boom")
	f := &fake{err: boom}
	w, err := serve(t, remote.New(f.list, cID, cName), "/s")
	if !stderrors.Is(err, boom) || w.Body.Len() != 0 {
		t.Errorf("err %v, body %q", err, w.Body.String())
	}
}

func TestLabelOf(t *testing.T) {
	f := &fake{rows: toys(3)}
	s := remote.New(f.list, cID, cName)
	ctx := context.Background()
	if name, ok, err := s.LabelOf(ctx, "2"); name != "Toy 02" || !ok || err != nil {
		t.Errorf("found: %q %v %v", name, ok, err)
	}
	q := f.queries[0]
	if q.Limit != 1 || len(q.Filters) != 1 || q.Filters[0] != (listing.Filter{Column: "id", Op: listing.Eq, Value: int64(2)}) {
		t.Errorf("LabelOf's query: %+v", q)
	}
	for _, id := range []string{"9", "abc", "", "1.5"} {
		if name, ok, err := s.LabelOf(ctx, id); name != "" || ok || err != nil {
			t.Errorf("%q: %q %v %v, want no row and no error", id, name, ok, err)
		}
	}
	if len(f.queries) != 2 {
		t.Errorf("an id that can't parse must not reach the listing: %d queries", len(f.queries))
	}
	f.err = stderrors.New("boom")
	if _, _, err := s.LabelOf(ctx, "1"); err == nil {
		t.Error("the listing's error is LabelOf's")
	}
	// A source is a comparable listing.Labeler.
	var l listing.Labeler = s
	if l != listing.Labeler(s) {
		t.Error("not comparable")
	}
}

// A record whose id is text, such as a category's slug (A25): the field holds
// the text as it is.
func TestTextKey(t *testing.T) {
	f := &fake{rows: toys(3)}
	s := remote.New(f.list, cName, cID)
	ctx := context.Background()
	if name, ok, err := s.LabelOf(ctx, "Toy 02"); name != "2" || !ok || err != nil {
		t.Errorf("found: %q %v %v", name, ok, err)
	}
	if q := f.queries[0]; len(q.Filters) != 1 || q.Filters[0] != (listing.Filter{Column: "name", Op: listing.Eq, Value: "Toy 02"}) {
		t.Errorf("LabelOf's query: %+v", q)
	}
	if _, ok, err := s.LabelOf(ctx, "Toy 09"); ok || err != nil {
		t.Errorf("no such row: %v %v", ok, err)
	}
	asked := len(f.queries)
	for _, id := range []string{"", "a\x00b", "\xff"} {
		if name, ok, err := s.LabelOf(ctx, id); name != "" || ok || err != nil {
			t.Errorf("%q: %q %v %v, want no row and no error", id, name, ok, err)
		}
	}
	if len(f.queries) != asked {
		t.Error("an id that no text holds must not reach the listing")
	}
	w, err := serve(t, s, "/s")
	if err != nil || !strings.Contains(w.Body.String(), `data-value="Toy 02">2</li>`) {
		t.Errorf("%v: %s", err, w.Body.String())
	}
}

// Label names a row by a function of it (A14, F78): what Serve shows and
// LabelOf answers, while the search still reads the label column.
func TestLabelFunction(t *testing.T) {
	f := &fake{rows: toys(3)}
	s := remote.New(f.list, cID, cName).Label(func(t toy) string { return fmt.Sprintf("%s <shop %d>", t.Name, t.Shop) })
	if name, ok, err := s.LabelOf(context.Background(), "2"); name != "Toy 02 <shop 2>" || !ok || err != nil {
		t.Errorf("LabelOf: %q %v %v", name, ok, err)
	}
	w, err := serve(t, s, "/s?q=toy")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(w.Body.String(), "Toy 01 &lt;shop 1&gt;") {
		t.Errorf("Serve doesn't show the function's text (escaped):\n%s", w.Body.String())
	}
	if q := f.queries[len(f.queries)-1]; q.Search != "toy" || len(q.SearchIn) != 1 || q.SearchIn[0] != "name" {
		t.Errorf("the search still reads the label column: %+v", q)
	}
}

// Neither Serve nor LabelOf reads the total, so neither asks for it (A14).
func TestNoTotal(t *testing.T) {
	f := &fake{rows: toys(3)}
	s := remote.New(f.list, cID, cName)
	if _, err := serve(t, s, "/s?q=toy"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.LabelOf(context.Background(), "1"); err != nil {
		t.Fatal(err)
	}
	if len(f.queries) != 2 {
		t.Fatalf("%d queries", len(f.queries))
	}
	for i, q := range f.queries {
		if !q.NoTotal {
			t.Errorf("query %d asks for the total: %+v", i, q)
		}
	}
}

func TestEnumLabel(t *testing.T) {
	f := &fake{rows: []toy{{ID: 1, Color: "blue"}}}
	s := remote.New(f.list, cID, cColor)
	if name, ok, _ := s.LabelOf(context.Background(), "1"); name != "BLUE" || !ok {
		t.Errorf("enum label: %q %v", name, ok)
	}
}

func TestDeclarationPanics(t *testing.T) {
	f := &fake{}
	for name, fn := range map[string]func(){
		"bool key":    func() { remote.New(f.list, cBool, cName) },
		"enum key":    func() { remote.New(f.list, cColor, cName) },
		"nil list":    func() { remote.New[toy](nil, cID, cName) },
		"bool label":  func() { remote.New(f.list, cID, cBool) },
		"bool search": func() { remote.New(f.list, cID, cName).Search(cBool) },
		"no search":   func() { remote.New(f.list, cID, cName).Search() },
		"bool sort":   func() { remote.New(f.list, cID, cName).Sort(cBool, false) },
		"scope q": func() {
			remote.New(f.list, cID, cName).Scope(column.Column[toy]{Name: "q", Kind: column.Text, Get: cName.Get})
		},
		"nil label func": func() { remote.New(f.list, cID, cName).Label(nil) },
		"label after use": func() {
			s := remote.New(f.list, cID, cName)
			serve(t, s, "/s")
			s.Label(func(toy) string { return "" })
		},
		"after Serve":      func() { s := remote.New(f.list, cID, cName); serve(t, s, "/s"); s.Search(cName) },
		"after LabelOf":    func() { s := remote.New(f.list, cID, cName); s.LabelOf(context.Background(), "1"); s.Sort(cName, true) },
		"getter-less name": func() { remote.New(f.list, cID, column.Column[toy]{Name: "n", Kind: column.Text}) },
		"no scope":         func() { remote.New(f.list, cID, cName).Scope() },
		"scope twice":      func() { remote.New(f.list, cID, cName).Scope(cShop, cShop) },
		"scope offset": func() {
			remote.New(f.list, cID, cName).Scope(column.Column[toy]{Name: "offset", Kind: column.Integer, Get: cID.Get})
		},
		"bool scope": func() { remote.New(f.list, cID, cName).Scope(cBool) },
		"optionless enum": func() {
			remote.New(f.list, cID, cName).Scope(column.Column[toy]{Name: "c", Kind: column.Enum, Get: cColor.Get})
		},
		"scope after use": func() { s := remote.New(f.list, cID, cName); serve(t, s, "/s"); s.Scope(cShop) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			fn()
		}()
	}
}
