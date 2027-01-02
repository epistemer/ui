// What somebody pressed is on its way: it shows after a moment (A40), and a second
// press isn't one more request (A39). Nothing to declare.
//
// One wait has one sign: a ring on the button that was pressed, or else the bar
// along the top of the page, which CSS draws for <html data-ui-loading>. A table and
// a remote select have signs of their own.

const root = document.documentElement;
const after = 300, aloud = 1_000, most = 10_000, longest = 60_000; // ms

const waits = new Set();

function draw() {
	const shown = [...waits].filter((w) => w.shown);
	root.toggleAttribute("data-ui-loading", shown.some((w) => !w.button));
	const buttons = new Set(shown.map((w) => w.button));
	for (const b of document.querySelectorAll("[data-ui-waits]")) if (!buttons.has(b)) mark(b, false);
	for (const b of buttons) if (b) mark(b, true);
}
function mark(button, on) {
	button.toggleAttribute("data-ui-waits", on);
	if (on) button.setAttribute("aria-busy", "true");
	else button.removeAttribute("aria-busy");
}
// say tells a screen reader, which moves on by itself when a page or a dialog comes.
function say(on) {
	const at = document.getElementById("ui-loading");
	if (at) at.textContent = on ? at.dataset.uiText : "";
}

// wait begins one, by a button or by none, and returns what ends it. One that goes on
// from another began when that did.
function wait(button, since = performance.now()) {
	const w = { button, shown: false };
	const show = () => {
		w.shown = true;
		draw();
	};
	const left = (ms) => since + ms - performance.now();
	waits.add(w);
	const timers = [setTimeout(say, left(aloud), true)];
	if (left(after) > 0) timers.push(setTimeout(show, left(after)));
	else show();
	return () => {
		for (const t of timers) clearTimeout(t);
		if (!waits.delete(w)) return;
		draw();
		if (!waits.size) say(false);
	};
}

const busy = "[data-ui-busy]";
const ours = `${busy}, .ui-form [type="submit"]`; // not one by hand, whose form may answer with a file

// A second press of ui's own is dropped by hx-sync while htmx waits for the answer. This
// has the rest. held are the elements that lead to another page, by an answer or a form
// that the browser sends itself, each until when a press of it is one too many.
const held = new Map();
const hold = (el, ms) => held.set(el, performance.now() + ms);
const asking = new WeakSet(); // a Busy button's, until htmx has the answer, whatever page comes

// The page that the browser is loading, of which there is one at a time: what begins
// another ends this. Only the browser knows when an answer turns out to be a file and the
// page stays, so this ends by itself. It takes longer where the app said that a page
// comes (Busy), and the browser says when the person stops it.
let page = null;
let coming = false; // a submit or an answer leads there, and not a press on something else
function leave(button, since = performance.now(), ms = most) {
	page = { end: wait(button, since), timer: setTimeout(stay, ms) };
}
function stay() {
	clearTimeout(page?.timer);
	page?.end();
	page = null;
}
// The page stays, or something else begins: all that waited for the next one is free.
function back() {
	held.clear();
	coming = false;
	stay();
}

// On the window, the last to hear it, so that whoever takes the submit has: htmx, a
// question asked first, or an app's own script, which may send the form again at once.
// The attributes are read, since a control named "method" hides a form's property.
window.addEventListener("submit", (e) => {
	const form = e.target, button = e.submitter;
	const of = (name) => (button?.getAttribute("form" + name) ?? form.getAttribute(name))?.toLowerCase();
	if (e.defaultPrevented || of("method") === "dialog" || (of("target") || "_self") !== "_self") return;
	if (performance.now() < held.get(form)) return e.preventDefault();
	// At once: a browser may have the next press ready before any timer. Another listener
	// of the window may take this one yet, and then none of it is so.
	const ms = window.navigation && button?.matches(busy) ? longest : most;
	back();
	if (of("method") === "post" || button?.matches(busy)) hold(form, ms);
	coming = true;
	if (button?.matches(ours)) leave(button, undefined, ms);
	setTimeout(() => e.defaultPrevented && back(), 0);
});

// A request of htmx's that somebody made: what the page asks for by itself (a list that
// loads on, a poll) has no such event.
const pressed = new Set(["click", "submit", "change", "input", "keydown", "keyup"]);
const sent = new WeakMap(); // by its xhr: the button, and since when

document.addEventListener("htmx:beforeSend", (e) => {
	const { elt, target, xhr, boosted, requestConfig } = e.detail;
	const event = requestConfig.triggeringEvent;
	if (e.defaultPrevented || !pressed.has(event?.type) || elt.closest("ui-combobox")) return;
	const by = event.submitter ?? event.target?.closest?.(".ui-button") ?? elt; // a picker's plus asks for its dialog
	// The link to a page isn't an action, also when it looks like a button.
	const button = by.matches(".ui-button") && !(boosted && by.matches("a")) ? by : undefined;
	// Behind an open dialog nobody sees the table dim.
	if (target.matches("ui-table, .ui-table-results") && !button?.closest("dialog")) return;
	if (button?.matches(busy)) asking.add(elt);
	sent.set(xhr, { button, since: performance.now() });
	const end = wait(button);
	xhr.addEventListener("loadend", () => {
		asking.delete(elt);
		end();
	});
});
// Back and forward, which htmx has no target for.
document.addEventListener("htmx:historyCacheMiss", (e) => e.defaultPrevented || e.detail.xhr.addEventListener("loadend", wait()));

// An answer that leads to another page: the wait goes on until that page is there. An
// export leads to its file, and the page stays. Where an answer stays in a picker's
// dialog, the picker has stopped the event.
let file = "";
document.addEventListener("htmx:beforeOnLoad", (e) => {
	const { elt, xhr } = e.detail;
	const to = xhr.getResponseHeader("HX-Redirect");
	if (e.defaultPrevented || !(to || xhr.getResponseHeader("HX-Refresh") === "true")) return;
	if (to && elt.closest(".ui-table-export")) {
		file = new URL(to, location.href).href;
		return;
	}
	const { button, since } = sent.get(xhr) ?? {};
	back();
	hold(elt, most);
	coming = true;
	leave(button, since);
});

// htmx asks this before it looks whether an element still waits. Nobody else hears of
// a request that isn't one.
document.addEventListener(
	"htmx:confirm",
	(e) => {
		const { elt } = e.detail;
		if (!asking.has(elt) && !(performance.now() < held.get(elt))) return;
		e.preventDefault();
		e.stopImmediatePropagation();
	},
	true,
);

// A page that the browser loads, whoever asked for it. Where the browser can't tell, its
// own sign is the only one.
let stopped;
window.navigation?.addEventListener("navigate", (e) => {
	const { sameDocument, url } = e.destination;
	const another = !sameDocument && e.downloadRequest === null && /^https?:/.test(url) && url !== file;
	file = "";
	if (sameDocument || another) clearTimeout(stopped);
	// Another page than the one that was coming, or none after all.
	if (another !== coming) back();
	if (!another) return;
	if (!page) leave();
	coming = false;
});
// Stopped by the person. The browser says it also of a page that another one takes the
// place of, which it then tells at once, and of one that turned out to be a file long ago.
window.navigation?.addEventListener("navigateerror", () => (stopped = setTimeout(back, 0)));
window.addEventListener("pageshow", (e) => e.persisted && back()); // from the back-forward cache, and not its first, which waits for the last picture
