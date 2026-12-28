package jstest

import (
	"os"
	"testing"

	"github.com/dop251/goja"
)

// menu is a browser's tab in a fake DOM: open(from, every, entries...) opens a page whose
// navigation leads to entries, answer is what its server says, and shown is what the
// entries have beside them. Time stands still but for pass.
const menu = `
globalThis.window = globalThis;
let stored = {}, off = false, heard, items, asked = 0, clock = 1e12, answer = { ok: true, counts: [] }, at;
Date.now = () => clock;
const pass = (ms) => { clock += ms; };
globalThis.sessionStorage = {
	getItem: (k) => { if (off) throw new Error("off"); return stored[k] ?? null; },
	setItem: (k, v) => { if (off) throw new Error("off"); stored[k] = String(v); },
	removeItem: (k) => { if (off) throw new Error("off"); delete stored[k]; },
};
globalThis.fetch = async (from, how) => {
	asked++;
	const now = answer;
	if (now.later) await new Promise((done) => { arrive = done; });
	return say(now);
};
const say = (answer) => {
	if (answer.breaks) throw new TypeError("no answer");
	return { ok: answer.ok, json: async () => { if (answer.page) throw new SyntaxError("<"); return { counts: answer.counts }; } };
};
globalThis.addEventListener = (n, f) => (heard["window:" + n] ??= []).push(f);
const span = () => ({ children: [], setAttribute(k, v) { this[k] = v; }, append(...c) { this.children.push(...c); } });
const entry = (href) => ({ href, has: [], getAttribute() { return this.href; }, append(c, more) { if (more) throw new Error("text that stays"); this.has.push(c); c.remove = () => { this.has = this.has.filter((x) => x !== c); }; } });
const within = (what) => (what.startsWith("details") ? [] : what === ".ui-nav-count" ? items.flatMap((i) => i.has) : items);
const fire = (n, e = {}) => { for (const f of heard[n] ?? []) f(e); };
function open(from, every, ...hrefs) {
	heard = {}; items = hrefs.map(entry);
	const nav = from && { dataset: { uiCounts: from, uiCountsEvery: String(every) }, querySelectorAll: within };
	globalThis.document = {
		readyState: "complete", hidden: false, documentElement: { lang: at ?? "en" },
		addEventListener: (n, f) => (heard[n] ??= []).push(f),
		querySelector: () => nav || null, createElement: span,
	};
	script();
}
const shown = () => items.map((i) => i.href + "=" + i.has.map((b) => b.children.map((c) => c.textContent ?? "").join("")).join("+")).join(" ") + " asked " + asked;
// visit is another page that the script stays for, as a boosted one, and arrive the
// answer of one with later.
const visit = (from, every, ...hrefs) => {
	items = hrefs.map(entry);
	const nav = from && { dataset: { uiCounts: from, uiCountsEvery: String(every) }, querySelectorAll: within };
	document.querySelector = () => nav || null;
	fire("htmx:afterSettle", { detail: { boosted: true } });
};
let arrive = () => {};
const three = { ok: true, counts: [{ to: "/orders", number: "3", says: "(3 waiting)" }, { to: "/gone", number: "9", says: "(9 waiting)" }] };
`

func TestHowMuchWaitsInTheNavigation(t *testing.T) {
	src, err := os.ReadFile("../../theme/js/counts.js")
	if err != nil {
		t.Fatal(err)
	}
	const got, none = "/orders=3(3 waiting) /toys=", "/orders= /toys="
	for name, tc := range map[string]struct{ first, then, want string }{
		"beside its entry":               {`answer = three; open("/n", 1000, "/orders", "/toys")`, ``, got + " asked 1"},
		"another page asks nothing":      {`answer = three; open("/n", 1000, "/orders", "/toys")`, `pass(999); open("/n", 1000, "/orders", "/toys")`, got + " asked 1"},
		"another page once they are old": {`open("/n", 1000, "/orders", "/toys")`, `answer = three; pass(1000); open("/n", 1000, "/orders", "/toys")`, got + " asked 2"},
		"a page left open asks nothing":  {`answer = three; open("/n", 1000, "/orders", "/toys")`, `pass(9e6)`, got + " asked 1"},
		"use of it asks, once":           {`answer = three; open("/n", 1000, "/orders", "/toys")`, `answer = { ok: true, counts: [] }; pass(1000); fire("keydown"); fire("pointermove")`, none + " asked 2"},
		"use before they are old counts": {`open("/n", 1000, "/orders", "/toys")`, `fire("keydown"); pass(1000); answer = three; fire("scroll")`, got + " asked 2"},
		"not while it isn't seen":        {`answer = three; open("/n", 1000, "/orders", "/toys")`, `pass(1000); document.hidden = true; fire("visibilitychange")`, got + " asked 1"},
		"seen again":                     {`open("/n", 1000, "/orders", "/toys")`, `pass(1000); document.hidden = true; fire("visibilitychange"); document.hidden = false; answer = three; fire("visibilitychange")`, got + " asked 2"},
		"a refusal takes them off":       {`answer = three; open("/n", 1000, "/orders", "/toys")`, `answer = { ok: false }; pass(1000); fire("keydown")`, none + " asked 2"},
		"no answer takes them off":       {`answer = three; open("/n", 1000, "/orders", "/toys")`, `answer = { breaks: true }; pass(1000); fire("keydown")`, none + " asked 2"},
		"an answer that isn't one":       {`answer = three; open("/n", 1000, "/orders", "/toys")`, `answer = { ok: true, page: true }; pass(1000); fire("keydown")`, none + " asked 2"},
		"and it isn't asked at each use": {`answer = { breaks: true }; open("/n", 1000, "/orders", "/toys")`, `fire("keydown"); fire("keydown")`, none + " asked 1"},
		"another language asks":          {`answer = three; open("/n", 1000, "/orders", "/toys")`, `at = "fr"; answer = { ok: false }; open("/n", 1000, "/orders", "/toys")`, none + " asked 2"},
		"a clock set back asks":          {`answer = three; open("/n", 1000, "/orders", "/toys")`, `pass(-5000); fire("keydown")`, got + " asked 2"},
		"a boosted page has them":        {`answer = three; open("/n", 1000, "/orders", "/toys")`, `items = [entry("/orders"), entry("/toys")]; fire("htmx:afterSettle", { detail: { boosted: true } })`, got + " asked 1"},
		"the next to sign in":            {`answer = three; open("/n", 1000, "/orders", "/toys")`, `visit(null, 0); answer = { ok: true, counts: [] }; visit("/n", 1000, "/orders", "/toys")`, none + " asked 2"},
		"also with the storage cleared":  {`answer = three; open("/n", 1000, "/orders", "/toys")`, `stored = {}; answer = { ok: true, counts: [] }; visit("/n", 1000, "/orders", "/toys")`, none + " asked 2"},
		"also after a page loaded anew":  {`answer = three; open("/n", 1000, "/orders", "/toys")`, `open(null, 0); answer = { ok: true, counts: [] }; open("/n", 1000, "/orders", "/toys")`, none + " asked 2"},
		"an answer that comes after":     {`answer = { ...three, later: true }; open("/n", 1000, "/orders", "/toys")`, `visit(null, 0); arrive(); answer = { ok: true, counts: [] }; visit("/n", 1000, "/orders", "/toys")`, none + " asked 2"},
		"none is kept of it":             {`answer = { ...three, later: true }; open("/n", 1000, "/orders", "/toys")`, `visit(null, 0); arrive()`, " asked 1"},
		"a language changed meanwhile":   {`answer = { ...three, later: true }; open("/n", 1000, "/orders", "/toys")`, `document.documentElement.lang = "fr"; answer = { ok: true, counts: [{ to: "/orders", number: "3", says: "fr" }] }; visit("/n", 1000, "/orders", "/toys"); arrive()`, "/orders=3fr /toys= asked 2"},
		"back to a page of the history":  {`answer = three; open("/n", 1000, "/orders", "/toys")`, `items = [entry("/orders"), entry("/toys")]; fire("htmx:historyRestore")`, got + " asked 1"},
		"an answer with a hole":          {`answer = { ok: true, counts: [null, ...three.counts] }; open("/n", 1000, "/orders", "/toys")`, ``, got + " asked 1"},
		"no storage":                     {`off = true; answer = three; open("/n", 1000, "/orders", "/toys")`, `fire("keydown")`, got + " asked 1"},
		"a storage that isn't ours":      {`stored["ui-counts"] = "7"; answer = three; open("/n", 1000, "/orders", "/toys")`, ``, got + " asked 1"},
		"a navigation without them":      {`open(null, 0, "/orders", "/toys")`, `fire("keydown")`, none + " asked 0"},
	} {
		t.Run(name, func(t *testing.T) {
			vm := goja.New()
			if _, err := vm.RunString(menu + "\nfunction script() {" + string(src) + "\n}\n" + tc.first); err != nil {
				t.Fatal(err)
			}
			if _, err := vm.RunString(tc.then); err != nil { // after what the first one asked was answered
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
