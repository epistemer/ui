// Two presses are one request (A39). While htmx waits for an answer, hx-sync on the
// action drops a second press. This is for what comes after it or without it: an
// answer that leads to another page, and a form that the browser sends itself. Until
// the next page is there, the button still is, and it would send again.

// held are what was sent, each until when a press of it is one too many: only the
// browser knows when an answer turns out to be a file and the page stays.
const held = new Map();
const most = 10_000; // ms

const hold = (el) => held.set(el, performance.now() + most);
const waits = (el) => performance.now() < held.get(el); // never, for one that isn't held

// On the window, the last to hear it, so that whoever takes the submit has: htmx, a
// question asked first, or an app's own script, which may send the form again at once. The attributes are read, since a control named "method" hides a
// form's property.
window.addEventListener("submit", (e) => {
	const form = e.target;
	const of = (name) => (e.submitter?.getAttribute("form" + name) ?? form.getAttribute(name))?.toLowerCase();
	if (e.defaultPrevented || of("method") !== "post" || (of("target") || "_self") !== "_self") return;
	if (waits(form)) return e.preventDefault();
	// At once: a browser may have the next press ready before any timer. Another listener
	// of the window may take this one yet, and then it isn't held.
	hold(form);
	setTimeout(() => e.defaultPrevented && held.delete(form), 0);
});

// An export's answer leads to its file, and the page stays. Where an answer stays in
// a picker's dialog, the picker has stopped the event.
document.addEventListener("htmx:beforeOnLoad", (e) => {
	const { elt, xhr } = e.detail;
	const leads = xhr.getResponseHeader("HX-Redirect") || xhr.getResponseHeader("HX-Refresh") === "true";
	if (leads && !e.defaultPrevented && !elt.closest(".ui-table-export")) hold(elt);
});

// Before anybody else hears of the request, since there is none.
document.addEventListener(
	"htmx:beforeRequest",
	(e) => {
		if (!waits(e.detail.elt)) return;
		e.preventDefault();
		e.stopImmediatePropagation();
	},
	true,
);

// The page stays, or is back: stopped by the person, or from the back-forward cache.
// The browser says the first also of a page that another one takes the place of, which
// it then tells at once, and of one that turned out to be a file long ago.
let stopped;
window.navigation?.addEventListener("navigateerror", () => (stopped = setTimeout(() => held.clear(), 0)));
window.navigation?.addEventListener("navigate", () => clearTimeout(stopped));
window.addEventListener("pageshow", (e) => e.persisted && held.clear()); // not its first, which waits for the last picture
