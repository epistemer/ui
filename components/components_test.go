package components

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/elements"
	"rsc.io/qr"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	if err := c.Render(ui.WithIDs(context.Background(), ui.Sequence("t")), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func panics(t *testing.T, what string, c templ.Component) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s rendered", what)
		}
	}()
	c.Render(ui.WithIDs(context.Background(), ui.Sequence("t")), &strings.Builder{})
}

// panicsWith is panics for a panic whose message holds want.
func panicsWith(t *testing.T, what, want string, c templ.Component) {
	t.Helper()
	defer func() {
		if r := recover(); r == nil || !strings.Contains(fmt.Sprint(r), want) {
			t.Errorf("%s: got panic %v, want one with %q", what, r, want)
		}
	}()
	c.Render(ui.WithIDs(context.Background(), ui.Sequence("t")), &strings.Builder{})
}

func TestPanics(t *testing.T) {
	panics(t, "a dialog without a body", Dialog(i18n.Static("x")))
	panics(t, "a dialog without a title", Dialog(nil))
	panics(t, "a menu without items", Menu(i18n.Static("x")))
	panics(t, "a submitting link item", MenuItem().Href(ui.URL("/x")).Submit("f"))
	panics(t, "a toast in brand", Toast(i18n.Static("x")).Tone(elements.Brand))
	panics(t, "a toast without text", Toast(i18n.Static(" ")))
	panics(t, "tabs without a name", Tabs(nil))
	panicsWith(t, "a tab without an address", "no address", Tab(nil))
	panicsWith(t, "a tab with an empty address", "no address", Tab(ui.URL("")))
	panicsWith(t, "a tab with a refused address", "no address", Tab(ui.URL("javascript:alert(1)")))
	panics(t, "a detail row without a label", DetailRow(nil))
	panicsWith(t, "a dialog with a blank title", "no title", Dialog(i18n.Static(" ")))
	panicsWith(t, "a menu with a blank label", "no label", Menu(i18n.Static("")))
	panicsWith(t, "tabs with a blank name", "no label", Tabs(i18n.Static("\t")))
	panicsWith(t, "a detail row with a blank label", "no label", DetailRow(i18n.Static(" ")))
	defer func() {
		if recover() == nil {
			t.Error("Confirm with no question")
		}
	}()
	Confirm(context.Background(), i18n.Static(""))
}

func TestOwned(t *testing.T) {
	html := render(t, MenuItem().Submit("f").Attrs(templ.Attributes{"type": "button", "role": "x", "class": "mine"}))
	for _, want := range []string{`type="submit"`, `form="f"`, `role="menuitem"`, `class="ui-menu-item mine"`} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s: %s", want, html)
		}
	}
	for _, l := range []ui.Link{nil, ui.URL(""), ui.URL("javascript:void(0)")} {
		if html := render(t, MenuItem().Href(l)); strings.Contains(html, "href") || !strings.Contains(html, `type="button"`) {
			t.Errorf("an item with no address (%v) isn't a button: %s", l, html)
		}
	}
	html = render(t, MenuItem().Href(ui.URL("/x")).Disabled(true))
	if strings.Contains(html, "href") || !strings.Contains(html, `aria-disabled="true"`) {
		t.Errorf("disabled link item: %s", html)
	}
	html = render(t, Tab(ui.URL("/a")).Current(true).Attrs(templ.Attributes{"href": "/b", "aria-current": "false"}))
	if !strings.Contains(html, `href="/a"`) || !strings.Contains(html, `aria-current="page"`) {
		t.Errorf("tab: %s", html)
	}
	html = render(t, Toast(i18n.Static("Saved")).Tone(elements.Warning))
	if strings.Contains(html, "data-ui-timeout") || !strings.Contains(html, `data-tone="warning"`) {
		t.Errorf("a warning toast times out: %s", html)
	}
	if html := render(t, Toast(i18n.Static("Saved"))); !strings.Contains(html, `data-ui-timeout="6000"`) {
		t.Errorf("an info toast doesn't time out: %s", html)
	}
}

func TestSuggestions(t *testing.T) {
	makeOpts := func(n int) []Suggestion {
		out := make([]Suggestion, n)
		for i := range n {
			out[i] = Suggestion{
				Value: fmt.Sprintf("v-%d", i+1),
				Label: i18n.Static(fmt.Sprintf("Option %d", i+1)),
			}
		}
		return out
	}

	html20 := render(t, Suggestions(makeOpts(SuggestionLimit)...))
	if strings.Count(html20, `role="option"`) != SuggestionLimit {
		t.Errorf("20 items: got %d options", strings.Count(html20, `role="option"`))
	}
	if strings.Contains(html20, "data-ui-more") {
		t.Errorf("20 items should not render data-ui-more: %s", html20)
	}
	if !strings.Contains(html20, `<li role="option" aria-selected="false" data-value="v-20">Option 20</li>`) {
		t.Errorf("20 items missing 20th option: %s", html20)
	}

	html21 := render(t, Suggestions(makeOpts(SuggestionLimit+1)...))
	if strings.Count(html21, `role="option"`) != SuggestionLimit {
		t.Errorf("21 items: got %d options, want %d", strings.Count(html21, `role="option"`), SuggestionLimit)
	}
	if strings.Contains(html21, "Option 21") {
		t.Errorf("21 items rendered 21st option: %s", html21)
	}
	if strings.Contains(html21, "data-ui-more") || strings.Contains(html21, "data-ui-next") {
		t.Errorf("Suggestions renders no more or next item (A11 §4): %s", html21)
	}

	// SuggestionPage ends the list with the next page's hidden item, inside
	// the <ul>, so the combobox's hx-select keeps it (review 0030, 1).
	page := render(t, SuggestionPage(ui.URL("/c/search?q=a&offset=20"), makeOpts(SuggestionLimit)...))
	if !strings.HasSuffix(strings.TrimSpace(page), `<li hidden data-ui-next="/c/search?q=a&amp;offset=20"></li></ul>`) {
		t.Errorf("SuggestionPage's next item: %s", page)
	}
	if last := render(t, SuggestionPage(nil, makeOpts(2)...)); last != render(t, Suggestions(makeOpts(2)...)) {
		t.Errorf("SuggestionPage(nil) should be Suggestions: %s", last)
	}
}

// QR is one SVG drawn from the encoder's own grid, named for a screen
// reader, with the key beside it as text (A14, Confab F54).
func TestQR(t *testing.T) {
	const uri = "otpauth://totp/Bricks:ada@example.org?secret=JBSWY3DPEHPK3PXP&issuer=Bricks"
	html := render(t, QR(uri).Label(i18n.Static("QR code for your authenticator app")).Secret(i18n.Static("Or enter this key"), "JBSWY3DPEHPK3PXP"))
	for _, want := range []string{
		`<figure class="ui-qr-figure">`, `role="img"`, `aria-label="QR code for your authenticator app"`,
		`class="ui-qr-secret" dir="ltr" translate="no"`, "JBSW Y3DP EHPK 3PXP", "Or enter this key", "<code",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("no %q:\n%s", want, html)
		}
	}
	if strings.Contains(html, "<script") {
		t.Error("QR needs no script")
	}
	// The path draws exactly the encoder's dark modules, inside a quiet zone.
	code, err := qr.Encode(uri, qr.M)
	if err != nil {
		t.Fatal(err)
	}
	size := code.Size + 8
	if !strings.Contains(html, fmt.Sprintf(`viewBox="0 0 %d %d"`, size, size)) {
		t.Errorf("viewBox is the grid and a quiet zone of 4 (%d):\n%s", size, html)
	}
	d := html[strings.Index(html, ` d="`)+4:]
	d = d[:strings.Index(d, `"`)]
	got := map[[2]int]bool{}
	for _, seg := range strings.Split(strings.TrimSuffix(d, "z"), "z") {
		var x, y, w int
		if _, err := fmt.Sscanf(seg, "M%d %dh%dv1h-%d", &x, &y, &w, new(int)); err != nil {
			t.Fatalf("segment %q: %v", seg, err)
		}
		for i := 0; i < w; i++ {
			got[[2]int{x + i - 4, y - 4}] = true
		}
	}
	for y := 0; y < code.Size; y++ {
		for x := 0; x < code.Size; x++ {
			if got[[2]int{x, y}] != code.Black(x, y) {
				t.Fatalf("module (%d,%d): drawn %v, encoded %v", x, y, got[[2]int{x, y}], code.Black(x, y))
			}
		}
	}
	if got := render(t, QR(uri).Label(i18n.Static("QR"))); strings.Contains(got, "figcaption") {
		t.Errorf("no secret, no caption:\n%s", got)
	}
	if got := render(t, QR("<&>").Label(i18n.Static(`a "name"`))); !strings.Contains(got, `aria-label="a &#34;name&#34;"`) {
		t.Errorf("the label is escaped:\n%s", got)
	}
}

func TestQRRefusals(t *testing.T) {
	panics(t, "a QR with no label", QR("x"))
	panics(t, "a QR of no text", QR("").Label(i18n.Static("QR")))
	panics(t, "a secret with no label", QR("x").Label(i18n.Static("QR")).Secret(nil, "ABCD"))
	var b strings.Builder
	if err := QR(strings.Repeat("x", 5000)).Label(i18n.Static("QR")).Render(context.Background(), &b); err != ErrQRTooLong {
		t.Errorf("a text too long for the largest code: %v", err)
	}
}
