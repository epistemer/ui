package elements

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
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

func TestDateTimeInTheZone(t *testing.T) {
	at := time.Date(2026, 3, 1, 23, 30, 0, 0, time.UTC)
	if got := text(t, context.Background(), DateTime(at)); !strings.Contains(got, "2026-03-01 23:30") {
		t.Errorf("with no zone: %s", got)
	}
	ctx := ui.Zone.With(context.Background(), time.FixedZone("EET", 7200))
	if got := text(t, ctx, DateTime(at)); !strings.Contains(got, "2026-03-02 01:30") || !strings.Contains(got, "+02:00") {
		t.Errorf("in the zone: %s", got)
	}
}

func TestCode(t *testing.T) {
	if got, want := text(t, context.Background(), Code("A<1>")), `<code class="ui-code" dir="ltr">A&lt;1&gt;</code>`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if got := text(t, context.Background(), Code(" ")); !strings.Contains(got, "ui-empty") {
		t.Errorf("a blank code isn't Empty: %s", got)
	}
}
