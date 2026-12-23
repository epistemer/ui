package tables_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"
	"github.com/epistemer/models/listing"

	"github.com/epistemer/ui/internal/testtext"
	"github.com/epistemer/ui/tables"
	"github.com/epistemer/ui/tables/tablestest"
)

func piastres(o order) string {
	sign := ""
	n := o.Total
	if n < 0 {
		sign, n = "-", -n
	}
	return sign + strconv.FormatInt(n/100, 10) + "." + strconv.FormatInt(n%100+100, 10)[1:]
}

var exported = tables.New("sales", c.ID,
	tables.Col(c.ID),
	tables.Col(c.Email).Searchable().Sortable(),
	tables.Col(c.Status).Filter(),
	tables.Col(c.Total).Sortable().Filter().Amount(func(o order) i18n.Ter { return i18n.Static("EGP") }).CSV(piastres),
	tables.Col(c.Placed).Sortable().Filter(),
	tables.Col(c.Gift).Hidden().Filter(),
).Label(i18n.Static("Sales")).Sort(c.Placed, tables.Desc).Exportable()

// lister is a List<Type> over rows, recording each query it was asked.
type lister struct {
	rows    []order
	asked   []listing.Query
	failAt  int // the call that fails, from 1; 0 for none
	calls   int
	failErr error
}

func (l *lister) list(_ context.Context, src listing.Source) ([]order, int64, error) {
	l.calls++
	q := src.ListingQuery()
	l.asked = append(l.asked, q)
	if l.calls == l.failAt {
		return nil, 0, l.failErr
	}
	from := min(q.Offset, len(l.rows))
	to := len(l.rows)
	if q.Limit > 0 {
		to = min(from+q.Limit, len(l.rows))
	}
	return l.rows[from:to], -1, nil
}

func TestSafeCell(t *testing.T) {
	for in, want := range map[string]string{
		"":                     "",
		"=1+1":                 "'=1+1",
		"+cmd":                 "'+cmd",
		"-cmd|' /C calc":       "'-cmd|' /C calc",
		"@SUM(A1)":             "'@SUM(A1)",
		"\t=1":                 "'\t'=1",
		"\r=1":                 "'\r=1",
		"\n=1":                 "'\n=1",
		"-99.00":               "-99.00",
		"+20":                  "+20",
		"-.5":                  "-.5",
		"-1e5":                 "-1e5",
		"-Infinity":            "'-Infinity",
		"-0x1p3":               "'-0x1p3",
		"a=1":                  "a=1",
		testtext.Arabic("ali"): testtext.Arabic("ali"),
		// A spreadsheet that separates on ';' or a tab reads what follows
		// one as a new cell (review of 2026-12-14).
		"a;=HYPERLINK(\"x\")": "a;'=HYPERLINK(\"x\")",
		"a\t@SUM(A1)":         "a\t'@SUM(A1)",
		"=1;=2":               "'=1;'=2",
		"a;-cmd":              "a;'-cmd",
		"a;-12.50;b":          "a;-12.50;b",
		"a;;+x":               "a;;'+x",
		"a; =1":               "a; =1",
		"a;b=1":               "a;b=1",
	} {
		if got := tables.SafeCell(in); got != want {
			t.Errorf("SafeCell(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCSVWriter(t *testing.T) {
	var b bytes.Buffer
	w := tables.NewCSVWriter(&b)
	if err := w.Write("a", "b,c", `say "hi"`); err != nil {
		t.Fatal(err)
	}
	if err := w.Write("line\nbreak", "=2*3", "-4.50"); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	want := "\uFEFFa,\"b,c\",\"say \"\"hi\"\"\"\r\n\"line\r\nbreak\",'=2*3,-4.50\r\n"
	if b.String() != want {
		t.Errorf("got  %q\nwant %q", b.String(), want)
	}
	// No record, no byte-order mark.
	var empty bytes.Buffer
	if err := tables.NewCSVWriter(&empty).Flush(); err != nil || empty.Len() != 0 {
		t.Errorf("empty: %q %v", empty.String(), err)
	}
}

func TestWriteCSV(t *testing.T) {
	placed := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	l := &lister{}
	for i := range 2500 {
		l.rows = append(l.rows, order{ID: int64(i + 1), Email: "u" + strconv.Itoa(i) + "@shop.test", Status: "paid", Total: int64(i*100 + 5), Placed: placed})
	}
	l.rows[0].Email = "=HYPERLINK(\"x\")"
	l.rows[1].Total = -1250
	l.rows[2].Status = ""
	l.rows[2].Placed = time.Time{}

	st := tablestest.Bind(t, exported, "q=u&status=paid&sort=-total&page=3&size=50&export.as=csv")
	if !st.Exporting() {
		t.Fatal("not Exporting")
	}
	rec := httptest.NewRecorder()
	if err := st.WriteCSV(rec, l.list); err != nil {
		t.Fatal(err)
	}

	// Three calls of a thousand, never counting, with the state's
	// search, filters and sort and none of its paging.
	if len(l.asked) != 3 {
		t.Fatalf("%d calls", len(l.asked))
	}
	for i, q := range l.asked {
		if q.Limit != 1000 || q.Offset != i*1000 || !q.NoTotal {
			t.Errorf("call %d: limit %d offset %d total %v", i, q.Limit, q.Offset, !q.NoTotal)
		}
		if q.Search != "u" || len(q.Filters) != 1 || q.Filters[0].Column != "status" || q.Sort[0].Column != "total" || !q.Sort[0].Desc || q.Sort[1].Column != "id" {
			t.Errorf("call %d: %+v", i, q)
		}
	}

	h := rec.Result().Header
	if h.Get("Content-Type") != "text/csv; charset=utf-8" || h.Get("Content-Disposition") != `attachment; filename="sales.csv"` ||
		h.Get("Cache-Control") != "no-store" || h.Get("X-Content-Type-Options") != "nosniff" || rec.Code != http.StatusOK {
		t.Errorf("%d %v", rec.Code, h)
	}
	body := rec.Body.String()
	const byteOrderMark = "\xEF\xBB\xBF"
	if !strings.HasPrefix(body, byteOrderMark) {
		t.Fatal("no byte-order mark")
	}
	lines := strings.Split(strings.TrimSuffix(strings.TrimPrefix(body, byteOrderMark), "\r\n"), "\r\n")
	if len(lines) != 2501 {
		t.Fatalf("%d lines", len(lines))
	}
	for i, want := range []string{
		"ID,Email,Status,Total,Placed", // labels; the hidden Gift column isn't there
		`1,"'=HYPERLINK(""x"")",paid,0.05,2026-12-09`,
		"2,u1@shop.test,paid,-12.50,2026-12-09",
		"3,u2@shop.test,,2.05,",
		"2500,u2499@shop.test,paid,2499.05,2026-12-09",
	} {
		got := lines[i]
		if i == 4 {
			got = lines[2500]
		}
		if got != want {
			t.Errorf("line %d = %q, want %q", i, got, want)
		}
	}
}

func TestWriteCSVKinds(t *testing.T) {
	type row struct{ v column.Value }
	get := func(r row) column.Value { return r.v }
	key := column.Column[row]{Name: "k", Label: lbl("K"), Kind: column.Text, Get: func(row) column.Value { return column.Value{Text: "k"} }}
	cairo := time.FixedZone("EET", 2*3600)
	at := time.Date(2026, 12, 11, 22, 5, 0, 0, cairo)
	for _, tc := range []struct {
		kind column.Kind
		v    column.Value
		want string
	}{
		{column.Number, column.Numeric("12345678901234567890.123456"), "12345678901234567890.123456"},
		{column.Number, column.Value{Num: 0.1}, "0.1"},
		{column.Number, column.Value{Num: -2.5}, "-2.5"},
		{column.Integer, column.Value{Int: -7}, "-7"},
		{column.Time, column.Value{Time: at}, "2026-12-11T22:05:00+02:00"},
		{column.Time, column.Value{Time: at.Add(time.Millisecond)}, "2026-12-11T22:05:00.001+02:00"},
		{column.Date, column.Value{Time: time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)}, "2026-12-11"},
		{column.Date, column.Infinite(1), "infinity"},
		{column.Date, column.Infinite(-1), "'-infinity"},
		{column.Bool, column.Value{Bool: true}, "Yes"},
		{column.Bool, column.Value{}, "No"},
		{column.Text, column.Value{Text: "@x"}, "'@x"},
		{column.Bool, column.Value{Null: true, Bool: true}, ""},
		{column.Number, column.Value{Null: true, Text: "1"}, ""},
	} {
		tbl := tables.New("kinds", key, tables.Col(column.Column[row]{Name: "v", Label: lbl("V"), Kind: tc.kind, Get: get})).
			Label(i18n.Static("Kinds")).Exportable()
		rec := httptest.NewRecorder()
		l := func(context.Context, listing.Source) ([]row, int64, error) { return []row{{tc.v}}, -1, nil }
		if err := tablestest.Bind(t, tbl, "").WriteCSV(rec, l); err != nil {
			t.Fatal(err)
		}
		if got := strings.Split(rec.Body.String(), "\r\n")[1]; got != tc.want {
			t.Errorf("%v %+v = %q, want %q", tc.kind, tc.v, got, tc.want)
		}
	}
}

func TestWriteCSVRefuses(t *testing.T) {
	l := &lister{rows: []order{{ID: 1}}}
	rec := httptest.NewRecorder()
	if err := tablestest.Bind(t, orders, "").WriteCSV(rec, l.list); !errors.Is(err, tables.ErrNotExportable) || rec.Body.Len() != 0 || l.calls != 0 {
		t.Errorf("not exportable: %v %q", err, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	if err := tablestest.Bind(t, exported, "placed_at.from=nope&export.as=csv").WriteCSV(rec, l.list); !errors.Is(err, tables.ErrExportRejected) || rec.Body.Len() != 0 || l.calls != 0 {
		t.Errorf("rejected: %v %q", err, rec.Body.String())
	}
	boom := errors.New("boom")
	l = &lister{rows: make([]order, 1500), failAt: 1, failErr: boom}
	rec = httptest.NewRecorder()
	if err := tablestest.Bind(t, exported, "").WriteCSV(rec, l.list); err != boom || rec.Body.Len() != 0 || rec.Header().Get("Content-Type") != "" {
		t.Errorf("first call: %v %q", err, rec.Body.String())
	}
	// A failure after the first bytes aborts the response, and is logged,
	// since net/http logs nothing for http.ErrAbortHandler.
	var logged bytes.Buffer
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(slog.New(slog.NewTextHandler(&logged, nil)))
	l = &lister{rows: make([]order, 1500), failAt: 2, failErr: boom}
	rec = httptest.NewRecorder()
	func() {
		defer func() {
			if r := recover(); r != http.ErrAbortHandler {
				t.Errorf("later call: recovered %v", r)
			}
		}()
		_ = tablestest.Bind(t, exported, "").WriteCSV(rec, l.list)
	}()
	if !strings.HasPrefix(rec.Body.String(), "\uFEFFID,") {
		t.Errorf("later call: %q", rec.Body.String()[:20])
	}
	if log := logged.String(); !strings.Contains(log, "level=ERROR") || !strings.Contains(log, "err=boom") || !strings.Contains(log, "table=sales") || !strings.Contains(log, "rows=1000") {
		t.Errorf("later call logged %q", log)
	}
}

func TestExportingAndLink(t *testing.T) {
	if tablestest.Bind(t, orders, "export.as=csv").Exporting() {
		t.Error("orders isn't Exportable")
	}
	if tablestest.Bind(t, exported, "export.as=pdf").Exporting() || tablestest.Bind(t, exported, "").Exporting() {
		t.Error("Exporting without export.as=csv")
	}
	pre := tables.New("pre", c.ID, tables.Col(c.Email)).Label(i18n.Static("Pre")).Prefixed().Exportable()
	if !tablestest.Bind(t, pre, "pre.export.as=csv").Exporting() || tablestest.Bind(t, pre, "export.as=csv").Exporting() {
		t.Error("a prefixed table's parameter")
	}

	st := tablestest.Bind(t, exported, "status=paid&sort=-total&page=2&other=1&export.as=csv")
	rows := []order{{ID: 1, Email: "a@shop.test"}}
	v := st.Page(rows, 30)
	if !strings.Contains(string(v.Export), "export.as=csv") || !strings.Contains(string(v.Export), "status=paid") ||
		!strings.Contains(string(v.Export), "sort=-total") || !strings.Contains(string(v.Export), "other=1") || strings.Contains(string(v.Export), "page=") {
		t.Errorf("Export %q", v.Export)
	}
	if strings.Contains(v.URL, "export.as") || strings.Contains(string(v.Pager.Next), "export.as") || strings.Contains(string(v.Columns[1].Link), "export.as") {
		t.Errorf("a link carries export.as: %q %q", v.URL, v.Pager.Next)
	}
	for _, h := range v.Hidden {
		if h[0] == "export.as" {
			t.Error("the state form carries export.as")
		}
	}
	if v := st.Page(nil, 0); v.Export != "" {
		t.Errorf("no rows, yet Export %q", v.Export)
	}
	if v := tablestest.Bind(t, orders, "").Page(rows, 1); v.Export != "" {
		t.Errorf("not exportable, yet Export %q", v.Export)
	}
	if v := tablestest.Bind(t, exported, "placed_at.from=nope").Rejected(); v.Export != "" {
		t.Errorf("rejected, yet Export %q", v.Export)
	}
}

func TestExportCheck(t *testing.T) {
	money := func(o order) i18n.Ter { return i18n.Static("EGP") }
	bad := tables.New("bad", c.ID, tables.Col(c.Total).Amount(money)).Label(i18n.Static("Bad")).Exportable()
	if err := bad.Check(); err == nil || !strings.Contains(err.Error(), "no CSV") {
		t.Errorf("Check = %v", err)
	}
	// Hidden, or not exportable, it needs none.
	for _, ok := range []*tables.Table[order]{
		tables.New("hidden", c.ID, tables.Col(c.Email), tables.Col(c.Total).Amount(money).Hidden()).Label(i18n.Static("H")).Exportable(),
		tables.New("plain", c.ID, tables.Col(c.Total).Amount(money)).Label(i18n.Static("P")),
	} {
		if err := ok.Check(); err != nil {
			t.Errorf("Check = %v", err)
		}
	}
}
