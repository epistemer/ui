package theme

import (
	"strings"
	"testing"
)

// rule is the text of the first block that opens with sel, nested blocks
// included, or "" when the stylesheet has none.
func rule(css, sel string) string {
	i := strings.Index(css, "\n"+sel+" {")
	if i < 0 {
		return ""
	}
	i++
	depth, j := 0, strings.Index(css[i:], "{")+i
	for k := j; k < len(css); k++ {
		switch css[k] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return css[i : k+1]
			}
		}
	}
	return ""
}

func stylesheet(t *testing.T, name string) string {
	t.Helper()
	b, err := assetFS.ReadFile("css/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Three bugs Confab's use found (patch release after A14), each fixed in the
// stylesheet and checked in a browser (headless Chrome, LTR and RTL). The
// browser can't run in this module's tests, so these pin the rules.

// The palette's chip sits inside the bar: the form is the one bordered box,
// holding the chip and then the input, which draws no box of its own.
func TestPaletteBarIsOneBox(t *testing.T) {
	css := stylesheet(t, "components.css")
	form := rule(css, ".ui-palette-form")
	for _, want := range []string{"border: 1px solid", "border-radius:", "display: flex", ":focus-within", "& > .ui-input", "border: 0;", "background-color: transparent"} {
		if !strings.Contains(form, want) {
			t.Errorf(".ui-palette-form lacks %q:\n%s", want, form)
		}
	}
}

// A one-line select draws its chevron one spacing unit in from the end edge
// and the text stops short of it, mirrored in RTL.
func TestSelectChevronIsInset(t *testing.T) {
	css := stylesheet(t, "inputs.css")
	i := strings.Index(css, "&:is(select):not([multiple], [size])")
	if i < 0 {
		t.Fatal("no select rule in .ui-input")
	}
	sel := css[i:]
	sel = sel[:strings.Index(sel, "\n\t}\n")+4]
	for _, want := range []string{"appearance: none", "padding-inline-end:", "var(--ui-space-3)", "background-position:", "&:dir(rtl)", "@media (forced-colors: active)", "appearance: auto"} {
		if !strings.Contains(sel, want) {
			t.Errorf("the select rule lacks %q:\n%s", want, sel)
		}
	}
}

// The table scroller is a stacking context of its own, so its sticky headers
// (z-index 1) can't paint over the app's navigation drawer (z-index 1, earlier
// in the tree).
func TestTableScrollIsolates(t *testing.T) {
	scroll := rule(stylesheet(t, "components.css"), ".ui-table-scroll")
	if !strings.Contains(scroll, "isolation: isolate") {
		t.Errorf(".ui-table-scroll doesn't isolate:\n%s", scroll)
	}
}

// The pager's size box counts what .ui-input takes from its width. At 6ch, two
// digits were cut off: the padding, the border and Chrome's spin buttons left
// room for about one.
func TestPageSizeBoxFitsItsNumber(t *testing.T) {
	pad := "padding-inline: var(--ui-space-3)"
	if in := rule(stylesheet(t, "inputs.css"), ".ui-input"); !strings.Contains(in, pad) {
		t.Errorf(".ui-input's padding changed: .ui-pagination-size-input counts %q", pad)
	}
	box := rule(stylesheet(t, "components.css"), ".ui-pagination-size-input")
	for _, want := range []string{"4ch", "var(--ui-space-3) * 2", "1.5em", "flex: none"} {
		if !strings.Contains(box, want) {
			t.Errorf(".ui-pagination-size-input lacks %q:\n%s", want, box)
		}
	}
}
