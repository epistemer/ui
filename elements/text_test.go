package elements

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
)

func text(t *testing.T, ctx context.Context, c templ.Component) string {
	t.Helper()
	var b bytes.Buffer
	if err := c.Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestParagraphAndList(t *testing.T) {
	ctx := context.Background()
	if got := text(t, ctx, Paragraph(i18n.Static("a < b"))); got != `<p class="ui-paragraph">a &lt; b</p>` {
		t.Errorf("Paragraph: %s", got)
	}
	got := text(t, ctx, Paragraph(i18n.Static("x")).Muted().Attrs(templ.Attributes{"id": "note"}))
	if !strings.Contains(got, "data-muted") || !strings.Contains(got, `id="note"`) {
		t.Errorf("Muted: %s", got)
	}
	for _, c := range []templ.Component{Paragraph(nil), Paragraph(i18n.Static(" ")), List(), List(nil), List(Paragraph(nil), templ.NopComponent)} {
		if got := text(t, ctx, c); got != "" {
			t.Errorf("nothing to say wrote %s", got)
		}
	}
	if got := text(t, ctx, List(Text(i18n.Static("a")), nil, Text(i18n.Static("b")))); strings.Count(got, "<li>") != 2 {
		t.Errorf("List: %s", got)
	}
}
