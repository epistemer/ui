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
	if _, status, v, err := serve("/visits?export.as=csv&at.from=nope", list); err != nil || status != http.StatusUnprocessableEntity || !v.Rejected {
		t.Errorf("a rejected export answers as the page: %d %v", status, err)
	}
	boom := errors.New("down")
	fail := func(context.Context, listing.Source) ([]visit, int64, error) { return nil, 0, boom }
	for _, target := range []string{"/visits", "/visits?export.as=csv"} {
		if _, _, v, err := serve(target, fail); !errors.Is(err, boom) || v != nil {
			t.Errorf("%s: a failed list gave %v, %v", target, v, err)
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
	in := func(fs []listing.Filter) bool {
		from, to := fs[0].Value.(time.Time), fs[1].Value.(time.Time)
		return !at.Before(from) && at.Before(to)
	}
	ctx := context.Background()
	if in(query(ctx)) {
		t.Error("with no zone, a day isn't UTC's")
	}
	if got := tb.Row(ctx, visit{1, at}).Cells[0].Value.Time; got.Location() != time.UTC {
		t.Errorf("with no zone, the cell's time moved to %v", got)
	}
	ctx = ui.Zone.With(ctx, cairo)
	if !in(query(ctx)) {
		t.Error("the filter's day isn't the zone's")
	}
	if got := tb.Row(ctx, visit{1, at}).Cells[0].Value.Time.Format(time.DateTime); got != "2026-03-02 01:30:00" {
		t.Errorf("the cell shows %s", got)
	}
	if got := exportCell(ctx, tb.cols[0], visit{1, at}); got != "2026-03-02T01:30:00+02:00" {
		t.Errorf("the file has %s", got)
	}
}
