package elements

import (
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
)

func TestLogo(t *testing.T) {
	shop := i18n.Static("Toy Shop")
	at := ui.URL("/logo.png")
	for name, c := range map[string]struct {
		logo LogoSpec
		want string
	}{
		"alone":                {Logo(shop, at), `<img alt="Toy Shop" class="ui-logo" src="/logo.png">`},
		"beside the name":      {Logo(shop, at).Decorative().Size(Small), `<img alt="" class="ui-logo" data-size="s" src="/logo.png">`},
		"no picture":           {Logo(shop, nil), `<span>Toy Shop</span>`},
		"no picture, and name": {Logo(shop, ui.URL("")).Decorative(), ``},
		"what it keeps":        {Logo(shop, at).Decorative().Attrs(templ.Attributes{"alt": "x", "aria-label": "x", "aria-hidden": "false", "role": "button", "src": "/x", "data-size": "l", "loading": "lazy"}), `<img alt="" class="ui-logo" loading="lazy" src="/logo.png">`},
		"a script":             {Logo(shop, ui.URL("javascript:alert(1)")), `<span>Toy Shop</span>`},
	} {
		if got := strings.ReplaceAll(render(t, c.logo), "/>", ">"); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
	panics(t, "a logo without a name", Logo(nil, at))
	panics(t, "a logo with a blank name", Logo(i18n.Static(" "), at))
	panics(t, "a logo of no size", Logo(shop, at).Size("huge"))
}
