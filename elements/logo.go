package elements

import (
	"context"
	"io"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/internal/links"
)

// LogoSpec is a brand's picture (amendment A44): as wide as it is, and as high as
// what stands beside it, such as the name in layout's AppBrand.
type LogoSpec struct {
	name       i18n.Ter
	src        ui.Link
	size       Size
	decorative bool
	attrs      templ.Attributes
}

// Logo starts the logo at src, of the brand named name:
//
//	@layout.AppBrand {
//		@elements.Logo(L10nShop, shop.Logo()).Decorative()
//		{ L10nShop.T(ctx) }
//	}
//
// With no address it writes the name as text, or nothing when it is Decorative:
// the name stands beside it already. An Avatar is a person's picture, which is
// cut round.
func Logo(name i18n.Ter, src ui.Link) LogoSpec { return LogoSpec{name: name, src: src} }

// Size sets the height: that of a button of the size.
func (l LogoSpec) Size(s Size) LogoSpec { l.size = s; return l }

// Decorative hides it from assistive technology, for a logo beside the name.
func (l LogoSpec) Decorative() LogoSpec { l.decorative = true; return l }

// Attrs adds attributes to the <img> or <span>, merged as Merge does. The logo
// keeps alt, role, aria-label, aria-hidden, src and data-size.
func (l LogoSpec) Attrs(at templ.Attributes) LogoSpec {
	l.attrs = Merge(l.attrs, nil, at)
	return l
}

var logoOwned = []string{"alt", "role", "aria-label", "aria-hidden", "src", "data-size"}

func (l LogoSpec) Render(ctx context.Context, w io.Writer) error {
	if l.name == nil || strings.TrimSpace(l.name.T(ctx)) == "" {
		panic("elements: Logo with no name: a logo needs the brand's name")
	}
	checkSize("Logo", l.size)
	src := links.Href(l.src)
	if src == "" {
		if l.decorative {
			return nil
		}
		return textSpan(Merge(templ.Attributes{}, logoOwned, l.attrs), l.name.T(ctx)).Render(ctx, w)
	}
	own := templ.Attributes{"class": "ui-logo", "src": string(src), "alt": l.name.T(ctx)}
	if l.decorative {
		own["alt"] = ""
	}
	if l.size != Medium {
		own["data-size"] = string(l.size)
	}
	return imgTag(Merge(own, logoOwned, l.attrs)).Render(ctx, w)
}
