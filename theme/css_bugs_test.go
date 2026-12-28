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

// The palette's chip sits inside the bar, as an icon, an eye or a cross does
// in any input: the box around them is the one bordered box, and the input in
// it draws none of its own.
func TestInputBoxIsOneBox(t *testing.T) {
	css := stylesheet(t, "inputs.css")
	box := rule(css, ".ui-input-box")
	for _, want := range []string{"border: var(--ui-border-width) solid", "border-radius:", "display: flex", "min-block-size: var(--ui-control-height)", "&:has(> .ui-input:focus-visible)", "& > .ui-input {", "border: 0;", "background-color: transparent", "outline: 0"} {
		if !strings.Contains(box, want) {
			t.Errorf(".ui-input-box lacks %q:\n%s", want, box)
		}
	}
}

// Everything that stands in one row with a button or an input is as tall as
// it: they read one token, whatever the size of their text.
func TestControlsShareOneHeight(t *testing.T) {
	for _, tc := range []struct{ file, sel string }{
		{"elements.css", ".ui-button"},
		{"inputs.css", ".ui-input"},
		{"inputs.css", ".ui-input-box"},
		{"elements.css", ".ui-avatar"},
		{"layout.css", ".ui-app-nav-toggle"},
	} {
		if r := rule(stylesheet(t, tc.file), tc.sel); !strings.Contains(r, "block-size: var(--ui-control-height);") {
			t.Errorf("%s: %s is not as tall as the other controls:\n%s", tc.file, tc.sel, r)
		}
	}
}

// No component spaces itself from its neighbours, so the page does it for all
// of them; without this, a card, a table and an alert stand edge to edge.
func TestPagePartsStandApart(t *testing.T) {
	main := rule(stylesheet(t, "layout.css"), ".ui-app-main")
	if !strings.Contains(main, "~ :not(div:empty, a, button, span) {\n\t\tmargin-block-start: var(--ui-space-5);") {
		t.Errorf(".ui-app-main doesn't space its parts:\n%s", main)
	}
	if body := rule(stylesheet(t, "reset.css"), "body"); !strings.Contains(body, "margin: 0;") {
		t.Errorf("the page keeps the browser's own margin: %q", body)
	}
}

// A card and a table stand one above the other: one corner, one inset, so a
// page has one left edge.
func TestCardAndTableShareTheirEdge(t *testing.T) {
	card, scroll := rule(stylesheet(t, "elements.css"), ".ui-card"), rule(stylesheet(t, "components.css"), ".ui-table-scroll")
	for name, r := range map[string]string{".ui-card": card, ".ui-table-scroll": scroll} {
		if !strings.Contains(r, "border-radius: var(--ui-radius-m);") {
			t.Errorf("%s has a corner of its own:\n%s", name, r)
		}
	}
	if r := rule(stylesheet(t, "components.css"), ".ui-table-grid"); strings.Count(r, "var(--ui-space-4)") < 3 {
		t.Errorf("the caption, the first cell and the last don't take the card's inset:\n%s", r)
	}
	if r := rule(stylesheet(t, "elements.css"), ".ui-card-header,\n.ui-card-body,\n.ui-card-footer"); !strings.Contains(r, "padding: var(--ui-space-4);") {
		t.Errorf("a card's parts don't share one inset:\n%s", r)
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

// The rows of a table that is cards are flex boxes: the rule that takes the
// table apart weighs less than the ones that lay its rows out. With a class in
// its :is(), it won over them, and the heads to sort by stood one a line.
func TestCardsRowsAreFlex(t *testing.T) {
	css := stylesheet(t, "components.css")
	i := strings.Index(css, ".ui-table[data-ui-cards] {")
	if i < 0 {
		t.Fatal("no rule for a table that is cards")
	}
	apart := css[i:]
	apart = apart[:strings.Index(apart, "display: block;")]
	if is := apart[strings.LastIndex(apart, "& :is("):]; strings.Contains(is, ".ui-") {
		t.Errorf("the rule that takes the table apart weighs a class: %s", is)
	}
}
