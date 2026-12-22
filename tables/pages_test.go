package tables

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"
	"github.com/epistemer/models/listing"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
)

// Amendment A17: Serve, ui.Zone.

type visit struct {
	ID int64
	At time.Time
}

var (
	visitID = column.Column[visit]{Name: "id", Label: i18n.Key("t.id", "ID"), Kind: column.Integer, Get: func(v visit) column.Value { return column.Value{Int: v.ID} }}
	visitAt = column.Column[visit]{Name: "at", Label: i18n.Key("t.at", "At"), Kind: column.Time, Get: func(v visit) column.Value { return column.Value{Time: v.At} }}
)

func visits() *Table[visit] {
	return New("visits", visitID, Col(visitAt).Filter()).Label(i18n.Static("Visits")).Exportable()
}

func TestServe(t *testing.T) {
	tb := visits()
	at := time.Date(2026, 3, 1, 23, 30, 0, 0, time.UTC)
	var asked []listing.Query
	list := func(_ context.Context, src listing.Source) ([]visit, int64, error) {
		asked = append(asked, src.ListingQuery())
		return []visit{{1, at}}, 1, nil
	}
	serve := func(target string, list func(context.Context, listing.Source) ([]visit, int64, error)) (*httptest.ResponseRecorder, int, *View[visit], error) {
		w := httptest.NewRecorder()
		status, got := 0, (*View[visit])(nil)
		err := tb.Serve(w, httptest.NewRequest(http.MethodGet, target, nil), list, func(s int, v View[visit]) error {
			status, got = s, &v
			return nil
		})
		return w, status, got, err
	}

	if _, status, v, err := serve("/visits", list); err != nil || status != http.StatusOK || v == nil || len(v.Rows) != 1 || len(asked) != 1 {
		t.Errorf("a page: %d %v %v, asked %d times", status, v, err, len(asked))
	}
	asked = nil
	if _, status, v, err := serve("/visits?at.from=nope", list); err != nil || status != http.StatusUnprocessableEntity || !v.Rejected || asked != nil {
		t.Errorf("a filter that doesn't parse: %d %v, asked %v", status, err, asked)
	}
	w, _, v, err := serve("/visits?export.as=csv", list)
	if err != nil || v != nil || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/csv") || !strings.Contains(w.Body.String(), "2026-03-01T23:30:00Z") {
		t.Errorf("the file: %v %v\n%s", v, err, w.Body)
	}
	untouched := func(w *httptest.ResponseRecorder) bool {
		return w.Body.Len() == 0 && w.Header().Get("Content-Type") == "" && w.Header().Get("Content-Disposition") == ""
	}
	asked = nil
	if w, status, v, err := serve("/visits?export.as=csv&at.from=nope", list); err != nil || status != http.StatusUnprocessableEntity || !v.Rejected || !untouched(w) || asked != nil {
		t.Errorf("a rejected export answers as the page: %d %v %v, asked %v", status, err, w.Header(), asked)
	}
	boom := errors.New("down")
	fail := func(context.Context, listing.Source) ([]visit, int64, error) { return nil, 0, boom }
	for _, target := range []string{"/visits", "/visits?export.as=csv"} {
		if w, _, v, err := serve(target, fail); !errors.Is(err, boom) || v != nil || !untouched(w) {
			t.Errorf("%s: a failed list gave %v, %v", target, v, err)
		}
	}
	// A missing function panics before anything is asked, also where the request
	// wouldn't have called it.
	page := func(int, View[visit]) error { return nil }
	for what, call := range map[string]func(r *http.Request) error{
		"list": func(r *http.Request) error { return visits().Serve(w, r, nil, page) },
		"page": func(r *http.Request) error { return visits().Serve(w, r, list, nil) },
	} {
		for _, target := range []string{"/visits", "/visits?export.as=csv", "/visits?at.from=nope"} {
			asked = nil
			func() {
				defer func() {
					if p := recover(); p != "tables: visits: Serve with no list or no page" || asked != nil {
						t.Errorf("no %s, %s: panic %v, asked %v", what, target, p, asked)
					}
				}()
				_ = call(httptest.NewRequest(http.MethodGet, target, nil))
			}()
		}
	}
}

func TestZone(t *testing.T) {
	cairo := time.FixedZone("EET", 2*60*60)
	tb := visits()
	at := time.Date(2026, 3, 1, 23, 30, 0, 0, time.UTC) // March 2 in the zone
	query := func(ctx context.Context) []listing.Filter {
		r := httptest.NewRequest(http.MethodGet, "/visits?at.from=2026-03-02&at.to=2026-03-02", nil)
		return tb.Bind(r.WithContext(ctx)).ListingQuery().Filters
	}
	in := func(at time.Time, fs []listing.Filter) bool {
		from, to := fs[0].Value.(time.Time), fs[1].Value.(time.Time)
		return !at.Before(from) && at.Before(to)
	}
	ctx := context.Background()
	for at, want := range map[time.Time]bool{
		at: false,
		time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC):         true,
		time.Date(2026, 3, 2, 23, 59, 59, 999999, time.UTC): true,
		time.Date(2026, 3, 3, 0, 0, 0, 0, time.UTC):         false,
	} {
		if in(at, query(ctx)) != want {
			t.Errorf("with no zone, %v is in UTC's day: %v", at, !want)
		}
	}
	if got := tb.Row(ctx, visit{1, at}).Cells[0].Value.Time; got.Location() != time.UTC {
		t.Errorf("with no zone, the cell's time moved to %v", got)
	}
	ctx = ui.Zone.With(ctx, cairo)
	if !in(at, query(ctx)) {
		t.Error("the filter's day isn't the zone's")
	}
	if got := tb.Row(ctx, visit{1, at}).Cells[0].Value.Time.Format(time.DateTime); got != "2026-03-02 01:30:00" {
		t.Errorf("the cell shows %s", got)
	}
	if got := exportCell(ctx, tb.cols[0], visit{1, at}); got != "2026-03-02T01:30:00+02:00" {
		t.Errorf("the file has %s", got)
	}
}

// A filter's day is every moment whose date in the zone is that day, also
// where the clocks change at midnight.
func TestAFiltersDayWhereTheClocksChange(t *testing.T) {
	tb := visits()
	for _, tc := range []struct{ zone, day string }{
		{"America/Havana", "2026-03-08"},   // 00:00 is skipped
		{"America/Santiago", "2026-09-06"}, // the same
		{"Asia/Amman", "2021-10-29"},       // 00:00 comes twice
		{"Asia/Gaza", "2020-10-24"},        // the same
		{"Africa/Cairo", "2026-04-24"},     // 00:00 is skipped
		{"Africa/Cairo", "2026-10-30"},     // 00:00 is the hour before's second
		{"Europe/London", "2026-03-29"},
		{"Pacific/Apia", "2011-12-31"}, // the day before doesn't exist
		{"UTC", "2026-01-01"},
	} {
		zone, err := time.LoadLocation(tc.zone)
		if err != nil {
			t.Fatal(err)
		}
		ctx := ui.Zone.With(context.Background(), zone)
		r := httptest.NewRequest(http.MethodGet, "/visits?at.from="+tc.day+"&at.to="+tc.day, nil).WithContext(ctx)
		fs := tb.Bind(r).ListingQuery().Filters
		if len(fs) != 2 || fs[0].Op != listing.Ge || fs[1].Op != listing.Lt {
			t.Fatalf("%s: %v", tc.zone, fs)
		}
		from, to := fs[0].Value.(time.Time), fs[1].Value.(time.Time)
		day, _ := time.Parse(time.DateOnly, tc.day)
		for at := day.Add(-30 * time.Hour); at.Before(day.Add(54 * time.Hour)); at = at.Add(15 * time.Minute) {
			if got, want := !at.Before(from) && at.Before(to), at.In(zone).Format(time.DateOnly) == tc.day; got != want {
				t.Errorf("%s on %s: %s is in the day: %v", tc.zone, tc.day, at.In(zone), got)
				break
			}
		}
	}
}

func TestACellWithNoAddressAsksNoGate(t *testing.T) {
	tb := New("visits", visitID, Col(column.Column[visit]{Name: "name", Label: i18n.Key("t.name", "Name"), Kind: column.Text,
		Get: func(visit) column.Value { return column.Value{Text: "x"} }}).Link(func(visit) ui.Link { return ui.URL("") })).Label(i18n.Static("Visits"))
	ctx := actions.Gate.With(context.Background(), func(l interface{ URL() string }) bool {
		t.Errorf("the gate was asked about %q", l.URL())
		return true
	})
	if got := tb.Row(ctx, visit{ID: 1}).Cells[0].Link; got != "" {
		t.Errorf("a link to %q", got)
	}
}

// A time that links to its record is in the request's zone, with its link or
// without it.
func TestALinkedTimeIsInTheZone(t *testing.T) {
	tb := New("visits", visitID, Col(visitAt).Link(func(visit) ui.Link { return ui.URL("/visits/1") })).Label(i18n.Static("Visits"))
	zone := ui.Zone.With(context.Background(), time.FixedZone("EET", 2*60*60))
	at := time.Date(2026, 3, 1, 23, 30, 0, 0, time.UTC)
	for want, may := range map[string]bool{"/visits/1": true, "": false} {
		cell := tb.Row(actions.Gate.With(zone, func(ui.Link) bool { return may }), visit{1, at}).Cells[0]
		if got := cell.Value.Time.Format(time.DateTime); got != "2026-03-02 01:30:00" || string(cell.Link) != want {
			t.Errorf("allowed %v: %s, a link to %q", may, got, cell.Link)
		}
	}
}
