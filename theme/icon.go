package theme

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// tabIcon is the icon that a browser tab shows for an app with none of its own:
// letter, the first of the app's name, on the brand's colour. name is
// "<letter>.svg", from an address that anyone can write, so only a single letter
// or digit is one.
func (r *runtimeTheme) tabIcon(name string) ([]byte, bool) {
	letter, ok := strings.CutSuffix(name, ".svg")
	c, size := utf8.DecodeRuneInString(letter)
	if !ok || size != len(letter) || c == utf8.RuneError || !unicode.IsLetter(c) && !unicode.IsNumber(c) {
		return nil, false
	}
	brand := derive(mustHex(validColor(r.cfg.ThemeBrandColor(), accentDefault("brand"))), schemeLight)
	return fmt.Appendf(nil, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">`+
		`<rect width="32" height="32" rx="7" fill="%s"/>`+
		`<text x="16" y="23" text-anchor="middle" font-family="system-ui, sans-serif" font-size="20" font-weight="700" fill="%s">%c</text></svg>`,
		brand.Fill.hex(), brand.On.hex(), c), true
}
