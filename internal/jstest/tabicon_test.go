package jstest

import "testing"

// brandPage is a page with what the app shows as its brand, and the head's tags.
func brandPage(brand, head string) string {
	return `
const sheet = (href) => Object.assign(el("link", { rel: "stylesheet" }), { href });
const picture = (w, h, alt = "") => Object.assign(el("img", {}), { naturalWidth: w, naturalHeight: h, currentSrc: "https://app/logo.png", alt, decode: async () => {} });
document.head = el("head", {}, sheet("https://app/ui/0a1b/ui.css"), sheet("https://app/ui/theme/0a1b2c.css")` + head + `);
document.append(document.head);
document.body.append(` + brand + `);
const icons = () => document.head.querySelectorAll("link").filter((l) => (l.rel ?? l.attrs.rel) === "icon").map((l) => l.href).join(" ");
`
}

func TestTheTabShowsTheBrand(t *testing.T) {
	for name, tc := range map[string]struct{ brand, head, want string }{
		"a name":           {`el("div", { class: "ui-app-brand" }, " bricks & co")`, "", "https://app/ui/theme/0a1b2c/B.svg"},
		"signing in":       {`el("div", { class: "ui-auth-brand" }, "7 Bricks")`, "", "https://app/ui/theme/0a1b2c/7.svg"},
		"another script":   {`el("div", { class: "ui-app-brand" }, "\u03a9")`, "", "https://app/ui/theme/0a1b2c/%CE%A9.svg"},
		"a picture":        {`el("div", { class: "ui-app-brand" }, picture(64, 64), "Bricks")`, "", "https://app/logo.png"},
		"a wide picture":   {`el("div", { class: "ui-app-brand" }, picture(300, 60, "Bricks"))`, "", "https://app/ui/theme/0a1b2c/B.svg"},
		"a broken picture": {`el("div", { class: "ui-app-brand" }, picture(0, 0, "Bricks"))`, "", "https://app/ui/theme/0a1b2c/B.svg"},
		"no brand":         {`el("div", {}, "Bricks")`, "", ""},
		"its own icon":     {`el("div", { class: "ui-app-brand" }, "Bricks")`, `, Object.assign(el("link", { rel: "icon" }), { href: "https://app/own.ico" })`, "https://app/own.ico"},
	} {
		t.Run(name, func(t *testing.T) {
			page(t, "../../theme/js/tabicon.js", brandPage(tc.brand, tc.head))(`icons()`, tc.want)
		})
	}
}
