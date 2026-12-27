package components

import (
	"strings"
	"testing"

	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
)

func TestPalette(t *testing.T) {
	html := render(t, Palette(ui.URL("/admin/palette")).Attrs(map[string]any{"data-testid": "p"}))
	for _, want := range []string{
		`<ui-palette class="ui-palette" data-testid="p" data-ui-search="/admin/palette"`,
		`data-testid="p"`,
		`<search><form class="ui-palette-form ui-input-box" method="get" action="/admin/palette">`,
		`name="q"`,
		`role="listbox"`,
		`<dialog class="ui-dialog ui-palette-dialog" aria-label="Search pages">`,
		`&#34;placeholderView&#34;:&#34;Type and press Enter to search&#34;`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	// The label names the input, and the listbox's id is the one the input will control.
	if !strings.Contains(html, `for="palette--t-1-input"`) || !strings.Contains(html, `id="palette--t-1-input"`) {
		t.Errorf("label and input ids don't match:\n%s", html)
	}
	panics(t, "no search link", Palette(nil))
}

func TestPaletteItems(t *testing.T) {
	l := i18n.Static
	html := render(t, PaletteItems(
		PaletteItem{Label: l("Talks"), Go: ui.URL("/admin/talks")},
		PaletteItem{Label: l("Edit an event"), Form: ui.URL("/admin/palette/events.edit/form")},
		PaletteItem{Label: l("Speakers"), Chip: &PaletteChip{View: ui.URL("/admin/speakers")}},
		PaletteItem{Label: l("Speaker"), Chip: &PaletteChip{Source: ui.URL("/admin/speakers/search"), Go: ui.URL("/admin/palette/speakers.show/go"), Param: "id"}},
	))
	for _, want := range []string{
		`<ul data-ui-palette-items>`,
		`<li aria-selected="false" data-ui-go="/admin/talks" role="option">Talks</li>`,
		`data-ui-form="/admin/palette/events.edit/form" role="option">Edit an event</li>`,
		`data-ui-chip-view="/admin/speakers" role="option">Speakers</li>`,
		`data-ui-chip-source="/admin/speakers/search"`,
		`data-ui-chip-go="/admin/palette/speakers.show/go"`,
		`data-ui-chip-param="id"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}

	many := make([]PaletteItem, SuggestionLimit+1)
	for i := range many {
		many[i] = PaletteItem{Label: l("x"), Go: ui.URL("/x")}
	}
	html = render(t, PaletteItems(many...))
	if strings.Count(html, `role="option"`) != SuggestionLimit || !strings.Contains(html, "<li data-ui-more hidden></li>") {
		t.Errorf("over the limit: %s", html)
	}

	for name, it := range map[string]PaletteItem{
		"nothing":           {Label: l("x")},
		"two":               {Label: l("x"), Go: ui.URL("/a"), Form: ui.URL("/b")},
		"no label":          {Go: ui.URL("/a")},
		"chip both":         {Label: l("x"), Chip: &PaletteChip{View: ui.URL("/a"), Source: ui.URL("/b"), Go: ui.URL("/c"), Param: "id"}},
		"chip neither":      {Label: l("x"), Chip: &PaletteChip{}},
		"source without go": {Label: l("x"), Chip: &PaletteChip{Source: ui.URL("/b")}},
		"empty link":        {Label: l("x"), Go: ui.URL("")},
		"view with go":      {Label: l("x"), Chip: &PaletteChip{View: ui.URL("/a"), Go: ui.URL("/b"), Param: "id"}},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("PaletteItems(%s) didn't panic", name)
				}
			}()
			PaletteItems(it)
		})
	}
}

func TestPaletteLinks(t *testing.T) {
	l := i18n.Static
	html := render(t, PaletteLinks(
		PaletteItem{Label: l("Talks"), Go: ui.URL("/admin/talks")},
		PaletteItem{Label: l("Edit an event"), Form: ui.URL("/admin/palette/events.edit/form")},
	))
	for _, want := range []string{
		`<ul class="ui-palette-links">`,
		`<li><a href="/admin/talks">Talks</a></li>`,
		`<li><a href="/admin/palette/events.edit/form">Edit an event</a></li>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("missing %s in\n%s", want, html)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("PaletteLinks with a chip didn't panic")
		}
	}()
	PaletteLinks(PaletteItem{Label: l("x"), Chip: &PaletteChip{View: ui.URL("/a")}})
}
