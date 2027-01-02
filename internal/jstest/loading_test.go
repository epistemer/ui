package jstest

import "testing"

// loadingPage is a page with a form, actions, a link, a table and an export, and a
// clock that the test moves on with pass. post submits the form and says whether the
// browser sends it; ask is a press on an action, and says whether htmx sends it, with
// its answer still to come; signs is what the person sees and hears.
const loadingPage = `
let clock = 0;
const timers = new Map();
globalThis.performance = { now: () => clock };
globalThis.setTimeout = (f, ms, ...args) => (timers.set(timers.size + 1, { at: clock + ms, run: () => f(...args) }), timers.size);
globalThis.clearTimeout = (id) => { if (timers.has(id)) timers.get(id).run = null; };
const pass = (ms) => {
	const end = clock + ms;
	for (;;) {
		const next = [...timers.values()].filter((t) => t.run && t.at <= end).sort((a, b) => a.at - b.at)[0];
		if (!next) break;
		const run = next.run;
		next.run = null;
		clock = Math.max(clock, next.at);
		run();
	}
	clock = end;
	return signs();
};
const left = {};
globalThis.navigation = { addEventListener: (type, f) => (left[type] = f) };
globalThis.addEventListener = (type, f) => (left[type] = f);
globalThis.location = { href: "https://a.test/toys" };
globalThis.URL = class { constructor(to, base) { this.href = /^https?:/.test(to) ? to : "https://a.test" + to; } };

const save = el("button", { class: "ui-button", type: "submit" }), form = el("form", { method: "post", action: "/toys", class: "ui-form" }, save);
const own = el("button", { class: "ui-button", type: "submit" }), hand = el("form", { method: "post", action: "/file" }, own);
const sure = el("button", { class: "ui-button", type: "submit", "data-ui-busy": "" }), long = el("form", { method: "post", action: "/long" }, sure);
const action = el("button", { class: "ui-button" }), item = el("a", { class: "ui-menu-item" }), link = el("a", { class: "ui-button" });
const csv = el("button", { class: "ui-button" }), sort = el("a", {}), apply = el("button", { class: "ui-button" });
const results = el("div", { class: "ui-table-results" }, sort, el("div", { class: "ui-table-export" }, csv));
const table = el("ui-table", {}, results, el("dialog", {}, apply));
const box = el("ui-combobox", {}), body = el("div", {}), words = el("p", { id: "ui-loading", "data-ui-text": "Loading" });
document.getElementById = (id) => document.querySelector("[id=" + id + "]");
document.body.append(form, hand, long, action, item, link, table, box, body, words);

const named = { save, own, sure, action, item, link, csv, apply };
const signs = () => [
	document.documentElement.hasAttribute("data-ui-loading") && "bar",
	...Object.entries(named).map(([name, b]) => b.hasAttribute("data-ui-waits") && name + (b.getAttribute("aria-busy") === "true" ? "" : ", not busy")),
	words.textContent,
].filter(Boolean).join(" ") || "nothing";

const press = (f = form, submitter) => {
	const e = new Event("submit", { bubbles: true, submitter });
	f.dispatchEvent(e);
	left.submit(e);
	return e.defaultPrevented ? "no" : "sent";
};
const post = (f, submitter) => {
	const was = press(f, submitter);
	pass(0);
	return was;
};
// The browser says so when it loads a page.
const goes = (url = "https://a.test/after", more = {}) => left.navigate({ destination: { sameDocument: false, url }, downloadRequest: null, ...more });

let told = 0;
document.addEventListener("htmx:confirm", () => told++);
const ask = (elt, type = "click", { target = document.body, submitter, boosted = false, from = elt } = {}) => {
	if (!elt.dispatchEvent(new Event("htmx:confirm", { bubbles: true, detail: { elt } }))) return "no";
	const ends = [], xhr = { addEventListener: (_, f) => ends.push(f), end: () => ends.forEach((f) => f()) };
	elt.dispatchEvent(new Event("htmx:beforeSend", { bubbles: true, detail: { elt, target, xhr, boosted, requestConfig: { triggeringEvent: type && { type, submitter, target: from } } } }));
	elt.xhr = xhr;
	return "sent";
};
// answer is one to what elt asked: with a header, it leads to another page.
const answer = (elt, header, to = "/after") => {
	const xhr = Object.assign(elt.xhr, { getResponseHeader: (n) => (n === header ? to : null) });
	elt.dispatchEvent(new Event("htmx:beforeOnLoad", { bubbles: true, detail: { elt, xhr } }));
	xhr.end();
	return pass(0);
};
`

func loading(t *testing.T, cases map[string]struct{ run, want string }) {
	t.Helper()
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			page(t, "../../theme/js/loading.js", loadingPage)(tc.run, tc.want)
		})
	}
}

func TestWhatIsSentIsSentOnce(t *testing.T) {
	loading(t, map[string]struct{ run, want string }{
		"a form":                          {`post() + " " + post()`, "sent no"},
		"a form, at once":                 {`press() + " " + press()`, "sent no"},
		"a busy button, at once":          {`press(long, sure) + " " + press(long, sure)`, "sent no"},
		"a form for this tab":             {`form.setAttribute("target", "_SELF"); post() + " " + post()`, "sent no"},
		"a button for this tab":           {`form.setAttribute("target", "_blank"); const by = el("button", { formtarget: "" }); post(form, by) + " " + post(form, by)`, "sent no"},
		"a form, when the page stayed":    {`post(); pass(10_001); post()`, "sent"},
		"a form, and the person stops":    {`post(); left.navigateerror(); pass(0); post()`, "sent"},
		"a form, and back to the page":    {`post(); left.pageshow({ persisted: true }); post()`, "sent"},
		"a form before the last picture":  {`post(); left.pageshow({ persisted: false }); post()`, "no"},
		"a form, and then another page":   {`post(); goes(); pass(400); left.navigateerror(); goes(); pass(0); post()`, "sent"},
		"a busy form, and then a file":    {`post(long, sure); goes(); ask(csv); answer(csv, "HX-Redirect", "/toys.csv"); left.navigateerror(); goes("https://a.test/toys.csv"); pass(400) + " " + post(long, sure)`, "nothing sent"},
		"a busy form, and then another":   {`post(long, sure); goes(); post(hand, own); left.navigateerror(); goes(); pass(400) + " " + post(long, sure)`, "bar sent"},
		"a busy form, and then an action": {`post(long, sure); goes(); ask(action); answer(action, "HX-Redirect"); left.navigateerror(); goes(); pass(400) + " " + post(long, sure)`, "action sent"},
		"a busy form to a mail":           {`post(long, sure); goes("mailto:a@a.test"); pass(400) + " " + post(long, sure)`, "nothing sent"},
		"a page's push while it waits":    {`post(); goes(); left.navigateerror(); goes("", { destination: { sameDocument: true, url: "https://a.test/toys?sort=name" } }); pass(0); post()`, "no"},
		"a form after a file came":        {`post(); left.navigateerror(); goes(); pass(0); post()`, "no"},
		"a search":                        {`form.setAttribute("method", "get"); post() + " " + post()`, "sent sent"},
		"a button with a method":          {`form.setAttribute("method", "get"); const by = el("button", { formmethod: "post" }); post(form, by) + " " + post(form, by)`, "sent no"},
		"a form for another tab":          {`form.setAttribute("target", "_blank"); post() + " " + post()`, "sent sent"},
		"a form of a dialog":              {`form.setAttribute("method", "dialog"); post(form, save) + " " + post(form, save) + " " + pass(400)`, "sent sent nothing"},
		"a form that an app's script has": {`document.addEventListener("submit", (e) => { if (!globalThis.proved) e.preventDefault(); }); const first = post(form, save); const seen = pass(400); globalThis.proved = true; first + " " + seen + " " + post()`, "no nothing sent"},
		"and that it sends at once":       {`let next = ""; document.addEventListener("submit", (e) => { if (next) return; e.preventDefault(); next = "again"; next = press(form, save); }); post() + " " + next + " " + pass(400)`, "no sent save"},
		"and that another listener has":   {`const ui = left.submit; left.submit = (e) => { ui(e); if (!globalThis.proved) e.preventDefault(); }; const first = post(form, save); const seen = pass(400); globalThis.proved = true; first + " " + seen + " " + post()`, "no nothing sent"},
		"a busy button's search":          {`long.setAttribute("method", "get"); post(long, sure) + " " + post(long, sure)`, "sent no"},
		"a busy button, for long":         {`post(long, sure); goes(); pass(59_000) + " " + post(long, sure) + " " + pass(1_000) + " " + post(long, sure)`, "sure Loading no nothing sent"},
		"a busy button that htmx has":     {`ask(long, "submit", { submitter: sure }) + " " + ask(long, "submit", { submitter: sure }) + " " + answer(long) + " " + ask(long)`, "sent no nothing sent"},
		"and a file fails meanwhile":      {`ask(long, "submit", { submitter: sure }); left.navigateerror(); pass(0); ask(long, "submit", { submitter: sure })`, "no"},
		"and another form goes":           {`ask(long, "submit", { submitter: sure }); post(hand, own); goes(); ask(long, "submit", { submitter: sure })`, "no"},
		"a form, a mail, and a push":      {`post(long, sure); goes("mailto:a@a.test"); post(); goes(); goes("", { destination: { sameDocument: true, url: "https://a.test/toys#top" } }); post()`, "no"},
		"and a mail, then a push":         {`ask(action); answer(action, "HX-Redirect", "mailto:a@a.test"); goes("mailto:a@a.test"); ask(item); answer(item, "HX-Redirect"); goes(); goes("", { destination: { sameDocument: true, url: "https://a.test/toys#top" } }); ask(item)`, "no"},
		"an action":                       {`ask(action); answer(action, ""); ask(action)`, "sent"},
		"an action that leads on":         {`ask(action); answer(action, "HX-Redirect"); ask(action) + " " + told`, "no 1"},
		"an action that loads the page":   {`ask(action); answer(action, "HX-Refresh", "true"); ask(action)`, "no"},
		"an action that doesn't":          {`ask(action); answer(action, "HX-Refresh", "false"); ask(action)`, "sent"},
		"another action than that":        {`ask(action); answer(action, "HX-Redirect"); ask(item)`, "sent"},
		"an export, whose page stays":     {`ask(csv); answer(csv, "HX-Redirect"); ask(csv)`, "sent"},
		"a picker, whose dialog stays":    {`action.addEventListener("htmx:beforeOnLoad", (e) => e.preventDefault()); ask(action); answer(action, "HX-Redirect"); ask(action)`, "sent"},
	})
}

func TestAWaitShows(t *testing.T) {
	loading(t, map[string]struct{ run, want string }{
		"a page, soon there":            {`ask(link, "click", { boosted: true }); pass(299)`, "nothing"},
		"a page":                        {`ask(link, "click", { boosted: true }); pass(300)`, "bar"},
		"a page, for long":              {`ask(link, "click", { boosted: true }); pass(1000)`, "bar Loading"},
		"a page that is there":          {`ask(link, "click", { boosted: true }); pass(1000); answer(link)`, "nothing"},
		"a page that came soon":         {`ask(link, "click", { boosted: true }); pass(200); answer(link); pass(1000)`, "nothing"},
		"a menu's action":               {`ask(item); pass(300)`, "bar"},
		"an action's button":            {`ask(action); pass(1000)`, "action Loading"},
		"a button that opens a dialog":  {`ask(link); pass(300)`, "link"},
		"the button of a form":          {`ask(form, "submit", { submitter: save }); pass(300)`, "save"},
		"a form sent by a key":          {`ask(form, "submit"); pass(300)`, "bar"},
		"a picker's plus":               {`ask(body, "click", { target: body, from: action }); pass(300)`, "action"},
		"what the page asks for":        {`ask(body, null); ask(item, "load"); ask(link, "revealed"); pass(1000)`, "nothing"},
		"two at once":                   {`ask(link, "click", { boosted: true }); ask(item); pass(1000); answer(link) + ", then " + answer(item)`, "bar Loading, then nothing"},
		"a page beside an action":       {`ask(action); ask(link, "click", { boosted: true }); pass(300) + ", then " + answer(action)`, "bar action, then bar"},
		"a remote select":               {`ask(box, "input"); pass(300)`, "nothing"},
		"a table, which dims":           {`results.setAttribute("aria-busy", "true"); ask(sort, "click", { target: results }); pass(300)`, "nothing"},
		"a page while a table dims":     {`results.setAttribute("aria-busy", "true"); ask(link, "click", { boosted: true }); pass(300)`, "bar"},
		"a filter's dialog, over it":    {`results.setAttribute("aria-busy", "true"); ask(apply, "click", { target: results }); pass(300)`, "apply"},
		"a row's action, over it":       {`results.setAttribute("aria-busy", "true"); ask(csv, "click", { target: csv }); pass(300)`, "csv"},
		"back to a page":                {`const ends = []; document.dispatchEvent(new Event("htmx:historyCacheMiss", { bubbles: true, detail: { xhr: { addEventListener: (_, f) => ends.push(f) } } })); const seen = pass(300); ends[0](); seen + ", then " + signs()`, "bar, then nothing"},
		"back, which an app has":        {`document.dispatchEvent(new Event("htmx:historyCacheMiss", { bubbles: true, defaultPrevented: true, detail: { xhr: { addEventListener: () => {} } } })); pass(300)`, "nothing"},
		"a request that an app stopped": {`action.addEventListener("htmx:beforeSend", (e) => e.preventDefault()); ask(action); pass(400)`, "nothing"},
		"a busy one that leads on":      {`ask(long, "submit", { submitter: sure }); answer(long, "HX-Redirect"); goes(); pass(400) + ", then " + pass(10_000)`, "sure, then nothing"},
		"an action that leads on":       {`ask(action); pass(400); const seen = answer(action, "HX-Redirect"); goes(); seen + ", " + pass(5000)`, "action, action Loading"},
		"one that leads on soon":        {`ask(action); pass(200); answer(action, "HX-Redirect"); goes(); pass(99) + ", then " + pass(1)`, "nothing, then action"},
		"and the page never comes":      {`ask(action); answer(action, "HX-Redirect"); goes(); pass(10_001)`, "nothing"},
		"and the person stops":          {`ask(action); answer(action, "HX-Redirect"); goes(); pass(400); left.navigateerror(); pass(0); signs()`, "nothing"},
		"and the person comes back":     {`ask(action); answer(action, "HX-Redirect"); goes(); pass(400); left.pageshow({ persisted: true }); signs()`, "nothing"},
		"after a file came":             {`ask(action); pass(400); answer(action, "HX-Redirect"); left.navigateerror(); goes(); pass(100)`, "action"},
		"an export's file":              {`ask(csv); answer(csv, "HX-Redirect", "/toys.csv"); goes("https://a.test/toys.csv"); pass(400)`, "nothing"},
		"a page after an export's file": {`ask(csv); answer(csv, "HX-Redirect", "/toys.csv"); goes("https://a.test/toys.csv"); goes(); pass(400)`, "bar"},
		"an export's file, then a link": {`ask(csv); answer(csv, "HX-Redirect", "/toys.csv"); goes("https://a.test/toys.csv"); goes("https://a.test/toys.csv"); pass(400)`, "bar"},
		"to a place here, then a page":  {`ask(action); pass(400); answer(action, "HX-Redirect", "/toys#last"); goes("", { destination: { sameDocument: true, url: "https://a.test/toys#last" } }); goes(); pass(299) + ", then " + pass(1)`, "nothing, then bar"},
		"a page that the browser loads": {`goes(); pass(300)`, "bar"},
		"that turns out to be a file":   {`goes(); pass(10_001)`, "nothing"},
		"a download":                    {`goes("https://a.test/file", { downloadRequest: "" }); pass(300)`, "nothing"},
		"a place on this page":          {`goes("", { destination: { sameDocument: true, url: "https://a.test/toys#last" } }); pass(300)`, "nothing"},
		"a mail":                        {`goes("mailto:a@a.test"); pass(300)`, "nothing"},
		"a form that the browser sends": {`post(form, save); goes(); pass(300)`, "save"},
		"one written by hand":           {`post(hand, own); goes(); pass(300)`, "bar"},
		"one with a busy button":        {`post(long, sure); goes(); pass(59_000)`, "sure Loading"},
		"another page after all":        {`post(form, save); goes(); pass(400); left.navigateerror(); goes(); pass(299) + ", then " + pass(1)`, "nothing, then bar"},
		"and after one that led on":     {`ask(action); pass(400); answer(action, "HX-Redirect"); goes(); pass(400); left.navigateerror(); goes(); pass(299) + ", then " + pass(1)`, "nothing, then bar"},
		"one by hand after a form":      {`post(form, save); pass(400); post(hand, own); goes(); pass(299) + ", then " + pass(1)`, "nothing, then bar"},
		"an action in place of a form":  {`post(form, save); pass(400); ask(action); answer(action, "HX-Redirect"); pass(400)`, "action"},
		"before the last picture":       {`post(form, save); pass(400); left.pageshow({ persisted: false }); signs()`, "save"},
	})
}

// A browser that can't say when it loads a page, or when the person stops it: ui's own
// buttons still wait, and a busy one is free again in the end.
func TestAWaitShowsWithoutNavigation(t *testing.T) {
	without := loadingPage + `; globalThis.navigation = undefined;`
	page(t, "../../theme/js/loading.js", without)(`post(form, save); pass(300)`, "save")
	page(t, "../../theme/js/loading.js", without)(`post(long, sure); pass(400) + ", then " + pass(10_000) + " " + post(long, sure)`, "sure, then nothing sent")
}

// A question isn't asked again of what was sent, and is on its way.
func TestAQuestionIsAskedOnce(t *testing.T) {
	run := page(t, "../../theme/js/confirm.js", `
		const del = el("button", { "data-ui-confirm": "Delete it?" });
		document.body.append(del);
		document.getElementById = () => null;
		let asked = 0;
		globalThis.confirm = () => (asked++, false);
		const click = () => person(del, "click").defaultPrevented;`)
	run(`click() + " " + asked`, "true 1")
	run(`del.setAttribute("data-ui-waits", ""); click() + " " + asked`, "true 1")
}
