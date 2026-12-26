// How much waits behind each entry of the navigation (A31). The app names an
// address and how often (AppSpec.Counts), which NavCounts answers with a number and
// its words for each entry; this draws them.
//
// The tab keeps the numbers in its session storage, so another page shows them at once
// and asks nothing until they are old. They are read again only once somebody has used
// the page since the last time: a request counts as use of the session, so a page left
// open would never be signed out. A read that fails takes the numbers off, as nobody
// knows whether they still hold, and says nothing.

const store = "ui-counts";

const nav = () => document.querySelector("[data-ui-counts]");
const now = () => Date.now();

// kept are the numbers of this address, in the page's language.
function kept(from) {
	try {
		const k = JSON.parse(sessionStorage.getItem(store));
		if (k?.from === from && k.lang === document.documentElement.lang && Array.isArray(k.counts)) return k;
	} catch {} // no storage, or not ours
	return memory?.from === from && memory.lang === document.documentElement.lang ? memory : null;
}

let memory = null; // for a tab without storage

function keep(from, counts) {
	memory = { from, lang: document.documentElement.lang, at: now(), counts };
	try {
		sessionStorage.setItem(store, JSON.stringify(memory));
	} catch {} // full, or off
}

function draw() {
	const at = nav();
	if (!at) return;
	const counts = kept(at.dataset.uiCounts)?.counts ?? [];
	for (const item of at.querySelectorAll("a.ui-nav-item")) {
		for (const old of item.querySelectorAll(".ui-nav-count")) old.remove();
		const c = counts.find((c) => c.to === item.getAttribute("href"));
		if (!c) continue;
		const badge = document.createElement("span");
		badge.className = "ui-nav-count";
		const seen = document.createElement("span");
		seen.setAttribute("aria-hidden", "true");
		seen.textContent = c.number;
		const said = document.createElement("span");
		said.className = "ui-visually-hidden";
		said.textContent = c.says;
		badge.append(seen, said);
		item.append(" ", badge);
	}
}

let used = true; // opening a page is use
let asking = false;

async function look() {
	const at = nav();
	if (!at || !used || asking || document.hidden) return;
	const from = at.dataset.uiCounts;
	const age = now() - (kept(from)?.at ?? 0);
	if (age >= 0 && age < Number(at.dataset.uiCountsEvery)) return; // a clock set back asks again
	asking = true;
	used = false;
	let counts = [];
	try {
		const answer = await fetch(from, { headers: { Accept: "application/json" }, credentials: "same-origin", cache: "no-store", redirect: "error" });
		if (answer.ok) counts = (await answer.json()).counts;
		if (!Array.isArray(counts)) counts = [];
	} catch {
		counts = [];
	}
	asking = false;
	keep(from, counts);
	draw();
}

for (const use of ["pointermove", "pointerdown", "keydown", "scroll", "visibilitychange"]) {
	document.addEventListener(use, () => {
		used = true;
		look();
	}, { passive: true, capture: true });
}

function opened() {
	draw();
	used = true;
	look();
}

document.addEventListener("htmx:afterSettle", (e) => {
	if (e.detail?.boosted) opened(); // another page
});
window.addEventListener("pageshow", (e) => {
	if (e.persisted) opened(); // from the back-forward cache
});
if (document.readyState === "loading") {
	document.addEventListener("DOMContentLoaded", opened);
} else {
	opened();
}
