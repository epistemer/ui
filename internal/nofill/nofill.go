// Package nofill tells the fields of a form that the browser is to put nothing
// of the reader's own in them, as the form's autocomplete="off" asks. A browser
// heeds that word for each field but a password, which has to say it itself.
// Not API.
package nofill

import (
	"context"

	"github.com/epistemer/ui"
)

var current = ui.NewProvider(false)

// With returns ctx for the fields of such a form.
func With(ctx context.Context) context.Context { return current.With(ctx, true) }

// Asked reports whether the form around ctx asks for it.
func Asked(ctx context.Context) bool { return current.Value(ctx) }
