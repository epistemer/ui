package jstest

import (
	"os"
	"strings"
	"testing"

	"github.com/dop251/goja"
)

// tab is a browser's tab in a fake DOM: pages open one after another, each
// running the script anew, over one session storage. open(address, table,
// links...) answers where the page's links lead and what its table asked for.
const tab = `
globalThis.window = globalThis;
globalThis.CSS = { escape: (s) => String(s) };
globalThis.URL = class {
	constructor(to) {
		if (to.startsWith("http://[")) throw new TypeError("Invalid URL");
		const [, origin, rest] = /^(https?:\/\/[^\/]+)?(.*)$/.exec(to);
		this.origin = origin ?? "https://shop";
		const [path, hash] = rest.split("#");
		const at = path.indexOf("?");
		this.pathname = at < 0 ? path : path.slice(0, at);
		this.search = at < 0 ? "" : path.slice(at);
		this.hash = hash ? "#" + hash : "";
	}
};
let stored = {}, off = false, heard, asked, links;
globalThis.sessionStorage = {
	getItem: (k) => { if (off) throw new Error("off"); return stored[k] ?? null; },
	setItem: (k, v) => { if (off) throw new Error("off"); stored[k] = String(v); },
};
globalThis.history = { state: null, replaceState: (s, t, u) => go(u) };
globalThis.htmx = { ajax: (verb, path, to) => asked.push(verb + " " + path + " " + to.target + " " + to.select + " " + to.swap) };
globalThis.addEventListener = (n, f) => (heard["window:" + n] ??= []).push(f);
const go = (u) => { const at = new URL(u); globalThis.location = { origin: "https://shop", pathname: at.pathname, search: at.search, hash: at.hash, href: "https://shop" + u }; };
const fire = (n, e = {}) => { for (const f of heard[n] ?? []) f(e); };
const link = (href) => ({ href, dataset: {}, getAttribute() { return this.href; }, setAttribute(n, v) { this.href = v; } });
const where = () => links.map((l) => l.href).join(" ") + (asked.length ? " | " + asked.join(", ") : "");
function open(address, table, ...hrefs) {
	heard = {}; asked = []; links = hrefs.map(link); go(address);
	// true is a table with its controls; "rows" is one of rows in a form.
	const tables = table ? [{ id: "orders", own: table !== "rows" }] : [];
	const found = (s) => tables.filter((t) => t.own || !s.includes("data-ui-own"));
	globalThis.document = {
		readyState: "complete",
		addEventListener: (n, f) => (heard[n] ??= []).push(f),
		querySelector: (s) => found(s)[0] ?? null,
		querySelectorAll: (s) => (s === "a[data-ui-back]" ? links : found(s)),
	};
	script();
	return where();
}
// send presses a button: its form goes natively, or by the script, which answers.
const form = (method) => ({ getAttribute: (n) => (n === "method" ? method : null) });
const send = (method = "post") => fire("submit", { target: form(method) });
const ask = (verb, redirect) => {
	const detail = { requestConfig: { verb }, xhr: { getResponseHeader: () => redirect ?? null } };
	fire("htmx:beforeRequest", { detail });
	fire("htmx:afterRequest", { detail });
};
// filter is a table's own request: the address changes and new results settle.
const filter = (u) => { go(u); fire("htmx:afterSettle"); };
`

func TestAPageOfTablesAsItWasLeft(t *testing.T) {
	src, err := os.ReadFile("../../theme/js/left.js")
	if err != nil {
		t.Fatal(err)
	}
	const restored = ` | GET /orders?state=new #orders #orders outerHTML`
	for name, tc := range map[string]struct{ run, want string }{
		"a way back opens it as it was left": {`open("/orders?state=new&page=2", true); open("/orders/5", false, "/", "/orders")`, "/ /orders?state=new&page=2"},
		"also when the script filtered it":   {`open("/orders", true); filter("/orders?q=ball"); open("/orders/5", false, "/orders")`, "/orders?q=ball"},
		"the filters taken off":              {`open("/orders?state=new", true); filter("/orders"); open("/orders/5", false, "/orders")`, "/orders"},
		"opened afresh from the menu":        {`open("/orders?state=new", true); open("/orders", true); open("/orders/5", false, "/orders")`, "/orders"},
		"nothing to restore from the menu":   {`open("/orders?state=new", true); open("/orders/5", false); open("/orders", true)`, ""},
		"a link with a query of its own":     {`open("/orders?state=new", true); open("/orders/5", false, "/orders?state=old")`, "/orders?state=old"},
		"another site's":                     {`open("/orders?state=new", true); open("/orders/5", false, "https://other/orders")`, "https://other/orders"},
		"a page without a table":             {`open("/orders/5?tab=2", false); open("/orders/5/edit", false, "/orders/5")`, "/orders/5"},
		"each its own":                       {`open("/toys?a=1", true); open("/orders?b=2", true); open("/orders/5", false, "/toys", "/orders")`, "/toys?a=1 /orders?b=2"},
		"left again, seen by an older page": {`open("/orders?state=new", true); open("/orders/5", false, "/orders");
			const left = JSON.parse(stored["ui-left"]); left.pages = [["/orders", "?state=old"]]; stored["ui-left"] = JSON.stringify(left);
			fire("window:pageshow", { persisted: true }); where()`, "/orders?state=old"},
		"after a form that was sent":          {`open("/orders?state=new", true); open("/orders/5", false); send(); open("/orders", true)`, restored},
		"by the button's method":              {`open("/orders?state=new", true); open("/orders/5", false); fire("submit", { target: form("get"), submitter: { getAttribute: () => "post" } }); open("/orders", true)`, restored},
		"after an action by the script":       {`open("/orders?state=new", true); ask("post", "/orders"); open("/orders", true)`, restored},
		"the address is right after it":       {`open("/orders?state=new", true); send(); open("/orders", true); location.pathname + location.search`, "/orders?state=new"},
		"and is remembered":                   {`open("/orders?state=new", true); send(); open("/orders", true); fire("htmx:afterSettle"); open("/orders/5", false, "/orders")`, "/orders?state=new"},
		"a search isn't sent":                 {`open("/orders?state=new", true); send("get"); open("/orders", true)`, ""},
		"a form's own rows are the form's":    {`open("/tag?selected=1&selected=2", "rows"); send(); open("/tag", "rows", "/tag")`, "/tag"},
		"a form with a control named method":  {`open("/orders?state=new", true); fire("submit", { target: { ...form("post"), method: {} } }); open("/orders", true)`, restored},
		"by a method in capitals":             {`open("/orders?state=new", true); send("POST"); open("/orders", true)`, restored},
		"a request of a verb in capitals":     {`open("/orders?state=new", true); ask("GET", "/orders"); open("/orders", true)`, ""},
		"the place on the page stays":         {`open("/orders?state=new", true); send(); open("/orders#last", true); location.search + location.hash`, "?state=new#last"},
		"a link that is no address":           {`open("/orders?state=new", true); open("/orders/5", false, "http://[", "/orders")`, "http://[ /orders?state=new"},
		"a storage of pages that aren't ours": {`stored["ui-left"] = '{"pages":[null,7,["/orders","?q=1"]]}'; open("/orders/5", false, "/orders")`, "/orders?q=1"},
		"a boosted form that failed": {`open("/orders?state=new", true);
			const detail = { requestConfig: { verb: "post" }, boosted: true, successful: false, xhr: { getResponseHeader: () => null } };
			fire("htmx:beforeRequest", { detail }); fire("htmx:afterRequest", { detail }); open("/orders", true)`, ""},
		"a boosted form with no answer": {`open("/orders?state=new", true);
			const detail = { requestConfig: { verb: "post" }, boosted: true, xhr: { getResponseHeader: () => null } };
			fire("htmx:beforeRequest", { detail }); fire("htmx:afterRequest", { detail }); open("/orders", true)`, ""},
		"after a boosted form": {`open("/orders?state=new", true);
			const detail = { requestConfig: { verb: "post" }, boosted: true, successful: true, xhr: { getResponseHeader: () => null } };
			fire("htmx:beforeRequest", { detail }); fire("htmx:afterRequest", { detail }); go("/orders"); fire("htmx:afterSettle", { detail }); where()`, restored},
		"an action answered on its page": {`open("/orders?state=new", true); ask("post"); open("/orders", true)`, ""},
		"a form that was held back":      {`open("/orders?state=new", true); fire("submit", { defaultPrevented: true, target: form("post") }); open("/orders", true)`, ""},
		"once only":                      {`open("/orders?state=new", true); send(); open("/orders/5", false); open("/orders", true)`, ""},
		"an answer that says how":        {`open("/orders?state=new", true); send(); open("/orders?state=done", true)`, ""},
		"no storage":                     {`off = true; open("/orders?state=new", true); send(); open("/orders", true, "/orders")`, "/orders"},
		"a storage that isn't ours":      {`stored["ui-left"] = "7"; open("/orders/5", false, "/orders")`, "/orders"},
		"not without end": {`for (let i = 0; i < 80; i++) open("/toys/" + i + "?q=1", true);
			JSON.parse(stored["ui-left"]).pages.length + " " + open("/x", false, "/toys/0", "/toys/79")`, "50 /toys/0 /toys/79?q=1"},
	} {
		t.Run(name, func(t *testing.T) {
			v, err := goja.New().RunString(tab + "\nfunction script() {" + string(src) + "\n}\n" + tc.run)
			if err != nil {
				t.Fatal(err)
			}
			if got := v.String(); got != tc.want {
				t.Errorf("%q, want %q", got, tc.want)
			}
		})
	}
}

// A request that fails says so with the page's own words, once.
func TestAFailedRequestSaysSo(t *testing.T) {
	src, err := os.ReadFile("../../theme/js/failed.js")
	if err != nil {
		t.Fatal(err)
	}
	const harness = `
	const heard = {}, shown = [];
	const words = { content: { cloneNode: () => { const said = { remove: () => shown.splice(shown.indexOf(said), 1) }; return said; } } };
	let has = true, now = 0;
	globalThis.performance = { now: () => now };
	globalThis.document = {
		addEventListener: (n, f) => { heard[n] = f; },
		getElementById: (id) => (has && id === "ui-failed" ? words : null),
		querySelectorAll: () => [...shown],
		body: { append: (said) => shown.push(said) },
	};
	`
	v, err := goja.New().RunString(harness + string(src) + `
	const out = [];
	for (const n of ["htmx:responseError", "htmx:unexpectedResponse", "htmx:sendError", "htmx:timeout"]) { heard[n]({ detail: {} }); out.push(shown.length); shown.length = 0; now += 1000; }
	heard["htmx:sendError"]({ detail: {} }); now += 1000; heard["htmx:sendError"]({ detail: {} }); out.push(shown.length); shown.length = 0; now += 1000;
	heard["htmx:sendError"]({ detail: {} }); shown.length = 0; now += 10; heard["htmx:sendError"]({ detail: {} }); out.push(shown.length); now += 1000;
	heard["htmx:responseError"]({ detail: { uiSaid: true } }); out.push(shown.length);
	has = false; heard["htmx:sendError"]({ detail: {} }); out.push(shown.length);
	out.join(" ")`)
	if err != nil {
		t.Fatal(err)
	}
	if got := v.String(); got != "1 1 1 1 1 0 0 0" {
		t.Errorf("answered, refused, not sent, late, twice, together, said already, no words: %s", got)
	}
	// It hears a failure after the parts that say it beside their control.
	all, err := os.ReadFile("../../theme/js/ui.js")
	if err != nil {
		t.Fatal(err)
	}
	if last := strings.LastIndex(string(all), "\nimport "); !strings.HasPrefix(string(all)[last:], "\nimport \"./failed.js\"") {
		t.Error("failed.js isn't the last import of ui.js")
	}
	// A table puts its address right before left.js remembers it.
	if table, left := strings.Index(string(all), "import \"./table.js\""), strings.Index(string(all), "import \"./left.js\""); table < 0 || left < table {
		t.Error("left.js isn't imported after table.js")
	}
}
