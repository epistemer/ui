package ui

import (
	"context"
	"time"
)

// Zone is the location times are shown in, set once per request
// (amendment A17):
//
//	ctx = ui.Zone.With(ctx, cairo)
//
// elements.DateTime, a table's Time cells, its filters' days and its CSV
// export read it. With none, a time is shown in its own location and a
// filter's day is UTC's, as before. A date (column.Date) has no location,
// and a form's time field has its own (forms.TimeIn).
var Zone = NewProvider[*time.Location](nil)

// InZone is t in the request's Zone, or t itself without one.
func InZone(ctx context.Context, t time.Time) time.Time {
	if z := Zone.Value(ctx); z != nil && !t.IsZero() {
		return t.In(z)
	}
	return t
}
