package jstest

import (
	"os"
	"testing"

	"github.com/dop251/goja"
)

// visits is a browser's tab in a fake DOM: open(at) loads a page whose navigation asks for
// visits under at, or one that asks for none, and sent is what the server was told.
const visits = `
globalThis.window = globalThis;
globalThis.URLSearchParams = class { constructor(o) { this.o = o; } toString() { return Object.entries(this.o).map((kv) => kv.join("=")).join("&"); } };
let heard = {}, sent = [], page, off = false, how;
globalThis.fetch = (to, asked) => {
	how = asked;
	sent.push([how.method, to, String(how.body)].join(" "));
	return off ? Promise.reject(new TypeError("no answer")) : Promise.resolve({});
};
globalThis.addEventListener = (n, f) => (heard["window:" + n] ??= []).push(f);
globalThis.document = {
	addEventListener: (n, f) => (heard[n] ??= []).push(f),
	querySelector: () => page ?? null,
};
const fire = (n, e = {}) => { for (const f of heard[n] ?? []) f(e); };
const draw = (at) => { page = at && { dataset: { uiNavVisit: "/menu/visit", uiNavAt: at } }; };
const open = (at) => { heard = {}; draw(at); script(); fire("window:pageshow"); };
const shown = () => sent.join(", ");
`

func TestAPageTellsThatItWasOpened(t *testing.T) {
	src, err := os.ReadFile("../../theme/js/visits.js")
	if err != nil {
		t.Fatal(err)
	}
	const orders, toy = "POST /menu/visit at=orders.list", "POST /menu/visit at=toys.view?id=7"
	for name, tc := range map[string]struct{ do, want string }{
		"once it is there":           {`open("orders.list")`, orders},
		"not before":                 {`draw("orders.list"); script()`, ""},
		"another page":               {`open("orders.list"); open("toys.view?id=7")`, orders + ", " + toy},
		"one that htmx brings":       {`open("orders.list"); draw("toys.view?id=7"); fire("htmx:afterSettle", { detail: { boosted: true } })`, orders + ", " + toy},
		"a part that htmx brings":    {`open("orders.list"); fire("htmx:afterSettle", { detail: {} })`, orders},
		"back to one of the history": {`open("orders.list"); draw("toys.view?id=7"); fire("htmx:historyRestore")`, orders + ", " + toy},
		"back to one that was kept":  {`open("orders.list"); fire("window:pageshow", { persisted: true })`, orders + ", " + orders},
		"a page without a menu":      {`open(null)`, ""},
		"with no answer":             {`off = true; open("orders.list")`, orders},
		// It goes on when the page is left at once, and follows nobody to a sign-in page.
		"as it is left": {`open("orders.list"); sent = [how.keepalive, how.redirect]`, "true, manual"},
	} {
		t.Run(name, func(t *testing.T) {
			vm := goja.New()
			if _, err := vm.RunString(visits + "\nfunction script() {" + string(src) + "\n}\n" + tc.do); err != nil {
				t.Fatal(err)
			}
			v, err := vm.RunString("shown()")
			if err != nil {
				t.Fatal(err)
			}
			if got := v.String(); got != tc.want {
				t.Errorf("%q, want %q", got, tc.want)
			}
		})
	}
}
