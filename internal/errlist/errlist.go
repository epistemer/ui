// Package errlist collects the errors that the fields of one form show, in
// the page's order, so that ui/components can say above the form how many
// there are and link to each. Not API.
package errlist

import (
	"context"

	"github.com/epistemer/ui"
)

// Entry is an error a field shows, and the id of what a link to it goes to.
type Entry struct {
	ID    string
	Path  string
	Label string
	Err   error
}

// List is a form's errors.
type List struct{ Entries []Entry }

var current = ui.NewProvider[*List](nil)

// With returns ctx with an empty list that the fields under it fill.
func With(ctx context.Context) (context.Context, *List) {
	l := &List{}
	return current.With(ctx, l), l
}

// Add adds e to the form's list; outside one it does nothing.
func Add(ctx context.Context, e Entry) {
	if l := current.Value(ctx); l != nil {
		l.Entries = append(l.Entries, e)
	}
}
