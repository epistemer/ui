package elements

import (
	"context"
	"io"
	"slices"

	"github.com/a-h/templ"
)

// With gives a component its children, for a page written in Go, which has no
// other way to say them (amendment A26):
//
//	elements.With(elements.Alert().Tone(elements.Warning), elements.Text(L10nClosedToday))
//
// In a templ file it is @elements.Alert() { … }. A nil child is left out.
func With(parent templ.Component, children ...templ.Component) templ.Component {
	body := templ.Join(slices.DeleteFunc(slices.Clone(children), func(c templ.Component) bool { return c == nil })...)
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return parent.Render(templ.WithChildren(ctx, body), w)
	})
}
