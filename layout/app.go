package layout

import (
	"bytes"
	"context"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/icons"
	"github.com/epistemer/ui/internal/links"
)

// The app shell's slots (§8.2). AppMain is required; the others render
// what they're filled with, and an unfilled AppNav leaves out the
// navigation and its toggle.
var (
	AppBrand = ui.NewSlot()
	AppNav   = ui.NewSlot()
	AppBar   = ui.NewSlot()
	AppMain  = ui.NewSlot()
	// AppLocale holds a LocaleMenu, at the start of the bar's end (A11 §6.1).
	AppLocale = ui.NewSlot()
)

// AppSpec is the app shell being described: a bar with the brand, the
// navigation toggle and the bar's end; the navigation; and #ui-main. The
// confirmation dialog, the toast region, and the action form and dialog
// (amendment A6) follow, outside #ui-main.
//
// On narrow screens the navigation is a drawer from the start edge, a
// non-modal disclosure the ui script opens through the toggle's
// aria-expanded and closes on Esc, a click outside it, choosing an item,
// htmx:afterSwap and the screen widening. Until the script has run, the
// navigation is a plain block above the content. On wide screens it is a
// static column.
type AppSpec struct {
	attrs  templ.Attributes
	counts ui.Link
	every  time.Duration
}

// App starts the app shell.
func App() AppSpec { return AppSpec{} }

// Attrs adds attributes to the outer <div class="ui-app">, merged as
// elements.Merge does.
func (a AppSpec) Attrs(at templ.Attributes) AppSpec {
	a.attrs = elements.Merge(a.attrs, nil, at)
	return a
}

// Counts has the navigation say how much waits behind its entries: the script reads
// from, which NavCounts answers, and puts each number on the entry of its address
// (amendment A31). It keeps them for the tab, so that opening a page asks nothing, and
// reads them again once they are older than every, when somebody uses the page. A
// page that is left open asks nothing either, so it doesn't keep its session alive. A
// page without them, as that of signing in, makes the tab forget them.
//
// Rendering an every that isn't at least a second panics. A viewer who may not open from
// has no numbers.
func (a AppSpec) Counts(from ui.Link, every time.Duration) AppSpec {
	a.counts, a.every = from, every
	return a
}

func (a AppSpec) countAttrs(ctx context.Context) templ.Attributes {
	if a.counts == nil {
		return nil
	}
	if a.every < time.Second {
		panic("layout: App.Counts that reads more often than every second")
	}
	href := links.Href(a.counts)
	if href == "" || !actions.Allowed(ctx, a.counts) {
		return nil
	}
	return templ.Attributes{
		"data-ui-counts":        string(href),
		"data-ui-counts-every":  strconv.FormatInt(a.every.Milliseconds(), 10),
		"data-ui-counts-inside": appInside.T(ctx),
	}
}

func (a AppSpec) Render(ctx context.Context, w io.Writer) error {
	return ui.Slotted(app(a), AppBrand, AppNav, AppBar, AppLocale, AppMain).Render(ctx, w)
}

func requireMain(ctx context.Context) error {
	if !AppMain.Filled(ctx) {
		panic("layout: App without AppMain: fill it with the page's content")
	}
	return nil
}

// NavItemSpec is a link in the app's navigation. Children are its text
// and icon.
type NavItemSpec struct {
	link    ui.Link
	href    templ.SafeURL
	current bool
	attrs   templ.Attributes
}

// NavItem starts a link to to. Rendering one with no address panics.
func NavItem(to ui.Link) NavItemSpec { return NavItemSpec{link: to, href: links.Href(to)} }

// Current marks the item as the page shown when c is true
// (aria-current="page").
func (n NavItemSpec) Current(c bool) NavItemSpec { n.current = c; return n }

// Attrs adds attributes to the <a>, merged as elements.Merge does; the
// item keeps href and aria-current.
func (n NavItemSpec) Attrs(a templ.Attributes) NavItemSpec {
	n.attrs = elements.Merge(n.attrs, nil, a)
	return n
}

var navItemOwned = []string{"href", "aria-current"}

func (n NavItemSpec) Render(ctx context.Context, w io.Writer) error {
	if n.href == "" {
		panic("layout: NavItem with no address: a navigation item is a link")
	}
	if !actions.Allowed(ctx, n.link) {
		return nil
	}
	own := templ.Attributes{"class": "ui-nav-item", "href": n.href}
	if n.current {
		own["aria-current"] = "page"
	}
	return navLink(elements.Merge(own, navItemOwned, n.attrs)).Render(ctx, w)
}

var navSectionID = ui.NewID("nav-section")

// NavSectionSpec is a named group of navigation items. Children are the
// items.
type NavSectionSpec struct {
	label       i18n.Ter
	icon        templ.Component // nil for none
	collapsible bool
	attrs       templ.Attributes
}

// NavSection starts a group named label. A section can hold sections, to any
// depth: each is set in from the one around it.
func NavSection(label i18n.Ter) NavSectionSpec { return NavSectionSpec{label: label} }

// Icon draws i before the section's name (amendment A37).
func (n NavSectionSpec) Icon(i icons.IconSpec) NavSectionSpec {
	n.icon = i.Attrs(templ.Attributes{"class": "ui-nav-section-icon"})
	return n
}

// Collapsible makes the section a disclosure (<details>) that is open when
// one of its items is Current (A11 §6.1). The script keeps in the browser which
// ones somebody opened or closed, by the label's key, or by its text where it has
// none (A36). One that nobody touched is closed, or open with
//
//	.Attrs(templ.Attributes{"open": true})
func (n NavSectionSpec) Collapsible() NavSectionSpec { n.collapsible = true; return n }

// Attrs adds attributes to the group's <div>, merged as elements.Merge
// does; the group keeps role and aria-labelledby.
func (n NavSectionSpec) Attrs(a templ.Attributes) NavSectionSpec {
	n.attrs = elements.Merge(n.attrs, nil, a)
	return n
}

var navSectionOwned = []string{"role", "aria-labelledby"}

func (n NavSectionSpec) Render(ctx context.Context, w io.Writer) error {
	if n.label == nil || strings.TrimSpace(n.label.T(ctx)) == "" {
		panic("layout: NavSection with no label: a group needs its name")
	}
	var buf bytes.Buffer
	children, ctx := templ.GetChildren(ctx), templ.ClearChildren(ctx)
	if err := children.Render(ctx, &buf); err != nil {
		return err
	}
	if len(bytes.TrimSpace(buf.Bytes())) == 0 {
		return nil
	}
	if n.collapsible {
		key := n.label.T(ctx)
		if k, ok := n.label.(i18n.Ker); ok {
			key = k.K()
		}
		open := bytes.Contains(buf.Bytes(), []byte(`aria-current="page"`))
		// Open with the current item; otherwise a caller may open it by Attrs.
		own := templ.Attributes{"class": "ui-nav-section", "data-ui-collapsible": key}
		owned := []string{"role", "aria-labelledby"}
		if open {
			own["open"], own["data-ui-current"] = true, ""
			owned = append(owned, "open", "data-ui-current")
		}
		return navDisclosure(elements.Merge(own, owned, n.attrs), n, templ.Raw(buf.String())).Render(ctx, w)
	}
	return navSection(n, templ.Raw(buf.String())).Render(ctx, w)
}

func (n NavSectionSpec) attributes(ctx context.Context) templ.Attributes {
	own := templ.Attributes{"class": "ui-nav-section", "role": "group", "aria-labelledby": navSectionID.Part(ctx, "label")}
	return elements.Merge(own, navSectionOwned, n.attrs)
}
