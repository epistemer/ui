package components

import (
	"context"
	"encoding/json"
	"io"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/elements"
)

// The palette's own text (palette-interface.md §2).
var (
	paletteLabel             = i18n.Key("ui.components.palette.label", "Search pages")
	palettePlaceholder       = i18n.Key("ui.components.palette.placeholder", "Search pages; / for lists, @ for records")
	palettePlaceholderView   = i18n.Key("ui.components.palette.placeholder_view", "Type and press Enter to search")
	palettePlaceholderEntity = i18n.Key("ui.components.palette.placeholder_entity", "Search records")
	paletteRemoveChip        = i18n.Key("ui.components.palette.remove_chip", "Remove")
	paletteEmpty             = i18n.Key("ui.components.palette.empty", "No pages found")
	paletteFailed            = i18n.Key("ui.components.palette.failed", "Search failed")
	paletteResults           = i18n.Key("ui.components.palette.results", "%d results")
	paletteMore              = i18n.Key("ui.components.palette.more", "Keep typing to narrow them.")
)

var paletteID = ui.NewID("palette")

// PaletteSpec is the palette being described (amendment A10).
type PaletteSpec struct {
	search ui.Link
	attrs  templ.Attributes
}

// Palette is the search box of an app's top bar: place it in layout.AppBar.
// search answers its queries with PaletteItems (palette-interface.md §2).
// Without script it is a GET form to search, whose answer is a page of
// PaletteLinks.
func Palette(search ui.Link) PaletteSpec { return PaletteSpec{search: search} }

// Attrs adds attributes to <ui-palette>, merged as elements.Merge does; the
// palette keeps its data-ui-search and data-ui-texts.
func (p PaletteSpec) Attrs(a templ.Attributes) PaletteSpec {
	p.attrs = elements.Merge(p.attrs, nil, a)
	return p
}

func (p PaletteSpec) Render(ctx context.Context, w io.Writer) error {
	if p.search == nil || p.search.URL() == "" {
		panic("components: Palette with no search link: the palette needs where to ask")
	}
	return palette(p).Render(ctx, w)
}

func (p PaletteSpec) rootAttrs(ctx context.Context) templ.Attributes {
	own := templ.Attributes{
		"class":          "ui-palette",
		"data-ui-search": p.search.URL(),
		"data-ui-texts":  paletteTexts(ctx),
	}
	return elements.Merge(own, []string{"data-ui-search", "data-ui-texts"}, p.attrs)
}

func paletteTexts(ctx context.Context) string {
	b, _ := json.Marshal(map[string]string{
		"placeholder":       palettePlaceholder.T(ctx),
		"placeholderView":   palettePlaceholderView.T(ctx),
		"placeholderEntity": palettePlaceholderEntity.T(ctx),
		"removeChip":        paletteRemoveChip.T(ctx),
		"none":              paletteEmpty.T(ctx),
		"failed":            paletteFailed.T(ctx),
		"results":           paletteResults.T(ctx),
		"more":              paletteMore.T(ctx),
	})
	return string(b)
}

// PaletteItem is one answer of the palette's search. Exactly one of Go,
// Form and Chip is set.
type PaletteItem struct {
	Label i18n.Ter
	Go    ui.Link      // opens at once
	Form  ui.Link      // a fragment holding the parameter form, shown in the palette's dialog
	Chip  *PaletteChip // keeps the route in the box, then asks for more
}

// PaletteChip is a route held in the box: a view, which Enter opens with
// the typed text as its search (View), or an entity route, whose record is
// searched at Source and opened at Go with the chosen value as Param.
// Exactly one of View and Source is set; Go and Param go with Source.
type PaletteChip struct {
	View   ui.Link // a view: opened with ?q=<text>
	Source ui.Link // an entity route: ui's suggestions protocol (R5)
	Go     ui.Link // an entity route: ...?<Param>=<value>
	Param  string
}

// PaletteItems renders a search's answer: <ul data-ui-palette-items> of
// <li role="option" aria-selected="false"> with data-ui-go, data-ui-form,
// or data-ui-chip-* attributes, up to SuggestionLimit, then <li
// data-ui-more hidden> when there were more. An item with none or more
// than one of Go, Form and Chip, or a chip with both View and Source,
// panics, as ui's other misuses do.
func PaletteItems(items ...PaletteItem) templ.Component {
	for _, it := range items {
		checkPaletteItem(it)
	}
	return paletteItems(items)
}

// PaletteLinks renders an answer as a page's list of links, for a request
// without htmx: Go as itself, and Form as its fragment's address, which
// then answers a whole page, up to SuggestionLimit. A chip can't be followed without script, so an
// item with a Chip panics. ui/palette answers views as Go and entity routes
// as Form there.
func PaletteLinks(items ...PaletteItem) templ.Component {
	for _, it := range items {
		checkPaletteItem(it)
		if it.Chip != nil {
			panic("components: PaletteLinks with a chip: a chip needs script; answer a view as Go and an entity route as Form")
		}
	}
	return paletteLinks(items)
}

// set is a link that names an address: a zero handlers.Link is a non-nil
// ui.Link without one.
func set(l ui.Link) bool { return l != nil && l.URL() != "" }

func checkPaletteItem(it PaletteItem) {
	if it.Go != nil && !set(it.Go) || it.Form != nil && !set(it.Form) {
		panic("components: PaletteItem with an empty link")
	}
	n := 0
	if it.Go != nil {
		n++
	}
	if it.Form != nil {
		n++
	}
	if it.Chip != nil {
		n++
		c := it.Chip
		switch {
		case c.View != nil && c.Source != nil:
			panic("components: PaletteChip with both View and Source")
		case c.View == nil && c.Source == nil:
			panic("components: PaletteChip with neither View nor Source")
		case c.Source != nil && (!set(c.Source) || !set(c.Go) || c.Param == ""):
			panic("components: PaletteChip with a Source needs Go and Param")
		case c.View != nil && (!set(c.View) || c.Go != nil || c.Param != ""):
			panic("components: PaletteChip with a View takes no Go or Param")
		}
	}
	if n != 1 {
		panic("components: PaletteItem needs exactly one of Go, Form and Chip")
	}
	if it.Label == nil {
		panic("components: PaletteItem with no label")
	}
}

func paletteItemAttrs(it PaletteItem) templ.Attributes {
	a := templ.Attributes{"role": "option", "aria-selected": "false"}
	switch {
	case it.Go != nil:
		a["data-ui-go"] = it.Go.URL()
	case it.Form != nil:
		a["data-ui-form"] = it.Form.URL()
	case it.Chip.View != nil:
		a["data-ui-chip-view"] = it.Chip.View.URL()
	default:
		a["data-ui-chip-source"] = it.Chip.Source.URL()
		a["data-ui-chip-go"] = it.Chip.Go.URL()
		a["data-ui-chip-param"] = it.Chip.Param
	}
	return a
}

func paletteLinkHref(it PaletteItem) templ.SafeURL {
	if it.Go != nil {
		return templ.URL(it.Go.URL())
	}
	return templ.URL(it.Form.URL())
}
