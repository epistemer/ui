package jstest

import (
	"os"
	"testing"

	"github.com/dop251/goja"
)

// sections is a browser in a fake DOM: open(names...) is a page whose navigation has
// sections of these names, "+" before one that is open and "*" before the one with the
// page shown; read is the rest of it arriving; press is somebody at a section's name;
// and shown is what is open.
const sections = `
globalThis.window = globalThis;
let stored = {}, off = false, heard, list, watch;
globalThis.localStorage = {
	getItem: (k) => { if (off) throw new Error("off"); return stored[k] ?? null; },
	setItem: (k, v) => { if (off) throw new Error("off"); stored[k] = String(v); },
};
globalThis.Element = class { closest() { return this.name; } };
globalThis.MutationObserver = class { constructor(f) { this.f = f; } observe() { watch = this.f; } disconnect() { watch = null; } };
globalThis.addEventListener = (n, f) => (heard["window:" + n] ??= []).push(f);
const fire = (n, e = {}) => { for (const f of heard[n] ?? []) f(e); };
const make = (names) => names.map((n) => ({ current: n.startsWith("*"), open: /^[*+]/.test(n), dataset: { uiCollapsible: n.replace(/^[*+]/, "") } }));
function open(...names) {
	heard = {}; list = [];
	globalThis.document = {
		addEventListener: (n, f) => (heard[n] ??= []).push(f),
		querySelectorAll: () => list.filter((s) => !s.current),
	};
	script();
	for (const s of make(names)) { list.push(s); watch(); }
}
const read = () => fire("DOMContentLoaded");
const bring = (...names) => { list = make(names); fire("htmx:afterSwap"); };
const press = (name, more) => {
	const s = list.find((s) => s.dataset.uiCollapsible === name), target = new Element();
	target.name = { parentElement: s };
	fire("click", { target, ...more });
	if (!more?.defaultPrevented) s.open = !s.open;
};
const shown = () => list.map((s) => (s.open ? "+" : "-") + s.dataset.uiCollapsible).join(" ");
`

func TestSectionsStayAsTheyWereLeft(t *testing.T) {
	src, err := os.ReadFile("../../theme/js/sections.js")
	if err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct{ do, want string }{
		"nothing pressed":               {`open("a", "+b"); read()`, "-a +b"},
		"another page":                  {`open("a", "+b"); read(); press("a"); press("b"); open("a", "+b")`, "+a -b"},
		"one that htmx brings":          {`open("a", "+b"); read(); press("a"); press("b"); bring("a", "+b")`, "+a -b"},
		"pressed twice":                 {`open("a"); read(); press("a"); press("a"); open("+a")`, "-a"},
		"the page's own is open":        {`open("+a"); read(); press("a"); open("*a"); read()`, "+a"},
		"until it is pressed":           {`open("*a"); read(); press("a"); fire("htmx:afterSettle")`, "-a"},
		"while the page still comes":    {`open("a", "b"); press("a"); watch()`, "+a -b"},
		"a press that was taken":        {`open("a"); read(); press("a", { defaultPrevented: true }); open("a")`, "-a"},
		"another tab's isn't lost":      {`open("a", "b"); read(); stored["ui-sections"] = '{"b":true}'; press("a"); open("a", "b")`, "+a +b"},
		"back from the browser's cache": {`open("a"); read(); stored["ui-sections"] = '{"a":true}'; fire("window:pageshow", { persisted: true })`, "+a"},
		"no storage":                    {`off = true; open("a"); read(); press("a"); bring("a")`, "+a"},
		"a storage that isn't ours":     {`stored["ui-sections"] = "7"; open("a"); read(); press("a"); open("a")`, "+a"},
		"nor JSON":                      {`stored["ui-sections"] = "{"; open("a"); read(); press("a"); open("a")`, "+a"},
		"a name that objects have":      {`open("constructor"); read()`, "-constructor"},
	} {
		t.Run(name, func(t *testing.T) {
			vm := goja.New()
			if _, err := vm.RunString(sections + "\nfunction script() {" + string(src) + "\n}\n" + tc.do); err != nil {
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
