// How much waits behind each entry of the navigation (A31). The app names an
// address and how often (AppSpec.Counts), which NavCounts answers with a number and
// its words for each entry; this draws them.
//
// The tab keeps the numbers in its session storage, so another page shows them at once
// and asks nothing until they are old. They are read again only when somebody uses the
// page: a request counts as use of the session, so a page left open would never be
// signed out. A read that fails takes the numbers off, as nobody knows whether they
// still hold, and says nothing.
//
// They are of who looks, so a page whose navigation has none, as the one of signing in,
// has the tab forget them, and an answer that is still on its way with them.

const store = "ui-counts";

const nav = () => document.querySelector("[data-ui-counts]");
const now = () => Date.now();
const lang = () => document.documentElement.lang;

let memory = null; // for a tab without storage, and for no other

// kept are the numbers of this address, in the page's language.
function kept(from) {
	let k = null;
	try {
		k = JSON.parse(sessionStorage.getItem(store));
	} catch (e) {
		if (!(e instanceof SyntaxError)) k = memory; // no storage, and not "not ours"
	}
	return k?.from === from && k.lang === lang() && Array.isArray(k.counts) ? k : null;
}

function keep(counts) {
	memory = { ...asked, at: now(), counts };
	try {
		sessionStorage.setItem(store, JSON.stringify(memory));
	} catch {} // full, or off
}

function forget() {
	memory = asked = null;
	try {
		sessionStorage.removeItem(store);
	} catch {} // off
}

function badge(...inside) {
	const out = document.createElement("span");
	out.className = "ui-nav-count";
	out.append(" ", ...inside); // the space parts it from the entry's name
	return out;
}

function said(text) {
	const out = document.createElement("span");
	out.className = "ui-visually-hidden";
	out.textContent = text;
	return out;
}

function draw() {
	const at = nav();
	if (!at) return;
	const counts = kept(at.dataset.uiCounts)?.counts ?? [];
	for (const old of at.querySelectorAll(".ui-nav-count")) old.remove();
	for (const item of at.querySelectorAll("a.ui-nav-item")) {
		const c = counts.find((c) => c?.to === item.getAttribute("href"));
		if (!c) continue;
		const seen = document.createElement("span");
		seen.setAttribute("aria-hidden", "true");
		seen.textContent = c.number;
		item.append(badge(seen, said(c.says)));
	}
	// A section says that something in it waits. CSS shows it while it is closed.
	for (const name of at.querySelectorAll("details:has(.ui-nav-count) > summary")) {
		const some = badge(said(at.dataset.uiCountsInside));
		some.dataset.inside = "";
		name.append(some);
	}
}

let asked = null; // whose answer is on its way: its address and language
let quiet = [0, 0]; // from when until when the numbers are young, so use of the page asks nothing

async function look() {
	const at = nav();
	if (!at || asked || document.hidden) return;
	const from = at.dataset.uiCounts;
	const read = kept(from)?.at ?? 0;
	quiet = [read, read + Number(at.dataset.uiCountsEvery)];
	if (young()) return;
	const mine = (asked = { from, lang: lang() });
	let counts = [];
	try {
		const answer = await fetch(from, { headers: { Accept: "application/json" }, credentials: "same-origin", cache: "no-store", redirect: "error" });
		if (answer.ok) counts = (await answer.json()).counts;
		if (!Array.isArray(counts)) counts = [];
	} catch {
		counts = [];
	}
	if (asked !== mine) return; // forgotten, or another page's by now
	keep(counts);
	asked = null;
	draw();
}

const young = () => now() >= quiet[0] && now() < quiet[1]; // a clock set back asks again

for (const use of ["pointermove", "pointerdown", "keydown", "scroll", "visibilitychange"]) {
	document.addEventListener(use, () => young() || look(), { passive: true, capture: true });
}

function opened() {
	const at = nav();
	if (!at) return forget();
	if (asked?.from !== at.dataset.uiCounts || asked.lang !== lang()) asked = null;
	draw();
	look();
}

document.addEventListener("htmx:afterSettle", (e) => {
	if (e.detail?.boosted) opened(); // another page
});
document.addEventListener("htmx:historyRestore", opened);
window.addEventListener("pageshow", (e) => {
	if (e.persisted) opened(); // from the back-forward cache
});
if (document.readyState === "loading") {
	document.addEventListener("DOMContentLoaded", opened);
} else {
	opened();
}
