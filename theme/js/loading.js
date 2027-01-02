// What somebody pressed is on its way: it shows after a moment (A40), and a second
// press isn't one more request (A39). Nothing to declare.
//
// One wait has one sign: a ring on the button that was pressed, or else the bar
// along the top of the page, which CSS draws for <html data-ui-loading>. A table and
// a remote select have signs of their own.

const root = document.documentElement;
const after = 300, aloud = 1_000, most = 10_000; // ms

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

// held are the elements that sent something, each until when a press of it is one too
// many. hx-sync drops a second press of ui's own while htmx waits for the answer; this
// has the rest: a Busy button's form, an answer that leads to another page, and a
// form that the browser sends itself.
const held = new Map();
const hold = (el, ms) => held.set(el, performance.now() + ms);

// The page that the browser is loading. Only the browser knows when an answer turns
// out to be a file and the page stays, so this ends by itself: but not behind a Busy
// button, where the app said that a page comes.
let page = null;
function leave(button = page?.button, since = page?.since ?? performance.now()) {
	const before = page;
	page = { button, since, end: wait(button, since), timer: button?.matches(busy) ? 0 : setTimeout(stay, most) };
	over(before);
}
function over(p) {
	clearTimeout(p?.timer);
	p?.end();
}
function stay() {
	over(page);
	page = null;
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
	// of the window may take this one yet, and then it isn't held.
	if (button?.matches(busy)) hold(form, Infinity);
	else if (of("method") === "post") hold(form, most);
	setTimeout(() => {
		if (e.defaultPrevented) held.delete(form);
		else if (button?.matches(ours)) leave(button);
	}, 0);
});

// A request of htmx's that somebody made: what the page asks for by itself (a list that
// loads on, a poll) has no such event.
const pressed = new Set(["click", "submit", "change", "input", "keydown", "keyup"]);
const sent = new WeakMap(); // by its xhr: the button, and since when

document.addEventListener("htmx:beforeSend", (e) => {
	const { elt, target, xhr, boosted, requestConfig } = e.detail;
	const event = requestConfig.triggeringEvent;
	if (!pressed.has(event?.type) || elt.closest("ui-combobox")) return;
	const by = event.submitter ?? event.target?.closest?.(".ui-button") ?? elt; // a picker's plus asks for its dialog
	// The link to a page isn't an action, also when it looks like a button.
	const button = by.matches(".ui-button") && !(boosted && by.matches("a")) ? by : undefined;
	// Behind an open dialog nobody sees the table dim.
	if (target.closest("ui-table")?.querySelector('.ui-table-results[aria-busy="true"]') && !button?.closest("dialog")) return;
	if (button?.matches(busy)) hold(elt, Infinity);
	sent.set(xhr, { button, since: performance.now() });
	const end = wait(button);
	xhr.addEventListener("loadend", () => {
		if (held.get(elt) === Infinity) held.delete(elt);
		end();
	});
});
// Back and forward, which htmx has no target for.
document.addEventListener("htmx:historyCacheMiss", (e) => e.detail.xhr.addEventListener("loadend", wait()));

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
	hold(elt, most);
	leave(button, since);
});

// htmx asks this before it looks whether an element still waits. Nobody else hears of
// a request that isn't one.
document.addEventListener(
	"htmx:confirm",
	(e) => {
		if (!(performance.now() < held.get(e.detail.elt))) return;
		e.preventDefault();
		e.stopImmediatePropagation();
	},
	true,
);

// A page that the browser loads, whoever asked for it. Where the browser can't tell, its
// own sign is the only one.
let stopped;
window.navigation?.addEventListener("navigate", (e) => {
	clearTimeout(stopped);
	const { sameDocument, url } = e.destination;
	if (!sameDocument && e.downloadRequest === null && /^https?:/.test(url) && url !== file) leave();
});
// The page stays, or is back: stopped by the person, or from the back-forward cache.
// The browser says the first also of a page that another one takes the place of, which
// it then tells at once, and of one that turned out to be a file long ago.
const back = () => {
	held.clear();
	stay();
};
window.navigation?.addEventListener("navigateerror", () => (stopped = setTimeout(back, 0)));
window.addEventListener("pageshow", back);
