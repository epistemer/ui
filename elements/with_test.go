package elements_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui/elements"
)

func TestWith(t *testing.T) {
	draw := func(ctx context.Context, c templ.Component) string {
		t.Helper()
		var b strings.Builder
		if err := c.Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	text := func(s string) templ.Component { return elements.Text(i18n.Static(s)) }
	alert := elements.Alert().Tone(elements.Warning)
	got := draw(t.Context(), elements.With(alert, text("first"), nil, text("<two>")))
	if want := draw(templ.WithChildren(t.Context(), templ.Join(text("first"), text("<two>"))), alert); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if !strings.Contains(got, "&lt;two&gt;") {
		t.Errorf("the text isn't escaped in %s", got)
	}
	// Each child sees its own children, not the ones it stands among.
	if got := draw(t.Context(), elements.With(alert, elements.Badge(), text("first"))); strings.Count(got, "first") != 1 {
		t.Errorf("a child drew its siblings: %s", got)
	}
	// Children given from outside are replaced.
	if got := draw(templ.WithChildren(t.Context(), text("outer")), elements.With(alert, text("first"))); strings.Contains(got, "outer") {
		t.Errorf("drew the outer children: %s", got)
	}
}
