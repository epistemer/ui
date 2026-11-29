package components

import (
	"context"
	"io"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/internal/links"
)

// TabsSpec is a row of navigation tabs (§7.4): the navigation pattern,
// links with aria-current, not APG Tabs. Children are Tab components.
//
//	@components.Tabs(label) {
//		@components.Tab(ui.URL("/stores/1")).Current(here == "info") { Details }
//		@components.Tab(ui.URL("/stores/1/orders")) { Orders @elements.Badge() { 12 } }
//	}
type TabsSpec struct {
	label i18n.Ter
	attrs templ.Attributes
}

// Tabs starts a row of tabs named label (the <nav>'s aria-label).
func Tabs(label i18n.Ter) TabsSpec { return TabsSpec{label: label} }

// Attrs adds attributes to the <nav>, merged as elements.Merge does.
func (t TabsSpec) Attrs(a templ.Attributes) TabsSpec {
	t.attrs = elements.Merge(t.attrs, nil, a)
	return t
}

func (t TabsSpec) Render(ctx context.Context, w io.Writer) error {
	if t.label == nil || strings.TrimSpace(t.label.T(ctx)) == "" {
		panic("components: Tabs with no label: a row of tabs needs its name")
	}
	own := templ.Attributes{"class": "ui-tabs", "aria-label": t.label.T(ctx)}
	return tabs(elements.Merge(own, []string{"aria-label"}, t.attrs)).Render(ctx, w)
}

// TabSpec is one tab: a link in its own list item. Children are its text,
// a count badge included.
type TabSpec struct {
	href    templ.SafeURL
	current bool
	why     i18n.Ter // Disabled's
	attrs   templ.Attributes
}

// Tab starts a tab leading to to. Rendering one with no address panics.
func Tab(to ui.Link) TabSpec { return TabSpec{href: links.Href(to)} }

// Current marks the tab of the page shown (aria-current="page").
func (t TabSpec) Current(c bool) TabSpec { t.current = c; return t }

// Disabled shows the tab without a link (aria-disabled), with why as its
// tooltip (A11 §6.1). It stays focusable, so the tooltip shows. A blank why
// panics at render, as does a tab both Current and Disabled.
func (t TabSpec) Disabled(why i18n.Ter) TabSpec { t.why = why; return t }

// Attrs adds attributes to the <a>, merged as elements.Merge does; the tab
// keeps href and aria-current.
func (t TabSpec) Attrs(a templ.Attributes) TabSpec {
	t.attrs = elements.Merge(t.attrs, nil, a)
	return t
}

func (t TabSpec) Render(ctx context.Context, w io.Writer) error {
	if t.why != nil {
		if t.current {
			panic("components: Tab both Current and Disabled: the page shown is never a disabled tab")
		}
		if strings.TrimSpace(t.why.T(ctx)) == "" {
			panic("components: Tab Disabled with a blank reason")
		}
		own := templ.Attributes{"class": "ui-tab", "role": "link", "aria-disabled": "true", "tabindex": "0"}
		return disabledTab(elements.Merge(own, []string{"href", "aria-current", "role", "aria-disabled"}, t.attrs), t.why).Render(ctx, w)
	}
	if t.href == "" {
		panic("components: Tab with no address: a tab is a link")
	}
	own := templ.Attributes{"class": "ui-tab", "href": t.href}
	if t.current {
		own["aria-current"] = "page"
	}
	return tab(elements.Merge(own, []string{"href", "aria-current"}, t.attrs)).Render(ctx, w)
}
