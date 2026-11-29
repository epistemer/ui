package layout

import (
	"context"
	"io"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/internal/links"
)

// LocaleMenuSpec is the locale menu (A11 §6.1).
type LocaleMenuSpec struct {
	set templ.SafeURL
}

// LocaleMenu lists the request's locales (i18n.Codes) by native name, as
// one POST form to set, the app's route that sets i18n's cookie and
// redirects back with a 303. Each locale is a submit button, name
// "locale", value its code. A GET never changes a locale (W13, neozp D9).
//
// A hidden "back" holds the page's local path and query: the script sets
// it from the live address as the form submits, since a table may have
// changed it. Without script it is empty, and the handler goes back to
// the Referer instead. Either way the handler must check it is local
// (handlers' middleware.Redirect does).
//
// With two locales it is a single button for the other; with fewer, or
// without a Translator in the context, nothing. Place it in AppLocale or
// AuthLocale.
func LocaleMenu(set ui.Link) LocaleMenuSpec { return LocaleMenuSpec{set: links.Href(set)} }

func (l LocaleMenuSpec) Render(ctx context.Context, w io.Writer) error {
	if l.set == "" {
		panic("layout: LocaleMenu with no address: the form posts to the app's route that sets the locale")
	}
	codes := i18n.Codes(ctx)
	if len(codes) < 2 {
		return nil
	}
	current := i18n.Code(ctx).Code
	return localeMenu(l.set, codes, current).Render(ctx, w)
}

// other is the locale that isn't current, for a two-locale menu.
func other(codes []i18n.Locale, current string) i18n.Locale {
	if codes[0].Code == current {
		return codes[1]
	}
	return codes[0]
}

func localeItemAttrs(c i18n.Locale, current string) templ.Attributes {
	checked := "false"
	if c.Code == current {
		checked = "true"
	}
	return templ.Attributes{
		"type":         "submit",
		"class":        "ui-menu-item ui-locale-item",
		"role":         "menuitemradio",
		"tabindex":     "-1",
		"aria-checked": checked,
		"name":         "locale",
		"value":        c.Code,
	}
}

// localeDir is a locale's direction, for its native name.
func localeDir(c i18n.Locale) string {
	if c.RTL {
		return "rtl"
	}
	return "ltr"
}
