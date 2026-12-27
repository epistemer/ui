package jstest

import "testing"

// The add form that a picker opens (ADR 0026), for the answers that a page gives
// which knows nothing of pickers. The whole path runs in a browser, in
// internal/looks.
const pickerPage = `
const asked = [], failures = [];
const processed = [];
globalThis.htmx = { process: (f) => processed.push(f.getAttribute("hx-post")), ajax: (verb, path, o) => asked.push(verb + " " + path) };
globalThis.CustomEvent = Event;
Element.prototype.cloneNode = function () { return new Element("x"); };
Object.defineProperty(Element.prototype, "content", { get() { return this; } });
const listen = Element.prototype.addEventListener;
HTMLElement.prototype.showModal = function () { this.open = true; };
HTMLElement.prototype.close = function () { this.open = false; fire(this, new Event("close")); };
document.dispatchEvent = (e) => failures.push(e.type);
const chosen = [];
const combo = Object.assign(el("ui-combobox", {}, el("input", { role: "combobox" })), { choose: (id, name) => chosen.push(id + "=" + name) });
const plus = el("button", { "data-ui-picker-add": "/makers/new", "aria-label": "Add Maker", "data-ui-texts": '{"close":"Close","elsewhere":"Elsewhere","openTab":"Go"}' }, el("template", {}));
document.body.append(el("div", { class: "ui-picker" }, combo, plus));
const dialog = () => document.querySelector("dialog");
const answer = (more) => ({ getResponseHeader: (h) => more[h] ?? null });
// arrives is an answer that htmx is about to swap into the dialog, and swaps.
const arrives = (html, ...content) => {
	const body = dialog().querySelector(".ui-dialog-body");
	const e = new Event("htmx:beforeSwap", { bubbles: true, detail: { target: body, shouldSwap: true, serverResponse: html, xhr: answer({}) } });
	fire(body, e);
	const swaps = e.detail.shouldSwap, detail = { target: body };
	if (swaps) {
		body.replaceChildren(...content);
		// htmx tells each new element.
		for (const c of content) fire(c, new Event("htmx:afterSwap", { bubbles: true, detail }));
	}
	fire(body, new Event("htmx:afterRequest", { bubbles: true, detail }));
	return swaps ? "swapped" : "refused";
};
const form = () => el("form", { class: "ui-form", action: "/makers" }, el("input", { name: "name" }), el("a", { href: "/help" }, "Help"), el("a", { href: "/makers", "data-ui-back": "" }, "Cancel"));
const shell = '<main class="ui-app-main">';
`

func picker(t *testing.T) func(js, want string) {
	t.Helper()
	run := page(t, "../../theme/js/picker.js", pickerPage)
	run(`person(plus, "click"); asked.join()`, "GET /makers/new")
	return run
}

func TestAPickerOpensItsAddForm(t *testing.T) {
	run := picker(t)
	run(`person(plus, "click"); String(asked.length)`, "1") // on its way
	run(`arrives(shell, el("h1", { class: "ui-page-title" }, "New maker"), form(), form())`, "swapped")
	run(`dialog().open + " " + dialog().querySelector("h2").textContent + " " + dialog().querySelectorAll("form").length`, "true New maker 1")
	run(`processed.at(-1)`, "/makers")                                                    // a submit right away stays here
	run(`dialog().querySelectorAll("a").map((a) => a.target ?? "").join("|")`, "_blank|") // help beside it, Cancel here
	run(`person(dialog().querySelectorAll("a")[1], "click").defaultPrevented + " " + dialog()`, "true null")
	run(`plus.hasAttribute("aria-busy") + " " + chosen.length`, "false 0")
}

// A save that is answered with another page closes the dialog, and the form around
// the picker stays.
func TestAPageThatKnowsNoPicker(t *testing.T) {
	run := picker(t)
	run(`arrives(shell, form())`, "swapped")
	run(`arrives(shell); dialog() + " " + failures.length`, "null 0")
}

// An answer that leaves for another page, such as one that wants a code first:
// neither form is lost, and the way there opens beside them.
func TestAPickerThatIsLedAway(t *testing.T) {
	leads := func(from string) string {
		return `(() => { const body = dialog().querySelector(".ui-dialog-body");
			const e = fire(` + from + `, new Event("htmx:beforeOnLoad", { bubbles: true, detail: { xhr: answer({ "HX-Redirect": "/confirm" }) } }));
			fire(body, new Event("htmx:afterRequest", { bubbles: true, detail: { target: body } }));
			const a = dialog().querySelectorAll('a[href="/confirm"]');
			return [e.defaultPrevented, dialog().open, a.length, a[0].target ?? a[0].getAttribute("target"), a[0].textContent, dialog().querySelectorAll("form").length].join(" "); })()`
	}
	run := picker(t)
	run(`arrives(shell, form())`, "swapped")
	run(leads(`dialog().querySelector("form")`), "true true 1 _blank Go 1")
	run(leads(`dialog().querySelector("form")`), "true true 1 _blank Go 1") // said once

	run = picker(t)
	run(leads(`body`), "true true 1 _blank Go 0") // the add page itself
}

// Signed out meanwhile: the page of signing in isn't taken for one that saved.
func TestAPickerSignedOut(t *testing.T) {
	run := picker(t)
	run(`arrives('<main class="ui-auth-card">') + " " + dialog() + " " + failures`, "refused null ui-failed")
	run(`person(plus, "click"); arrives(shell, form())`, "swapped")
	run(`arrives('<main class="ui-auth-card">') + " " + dialog().open + " " + dialog().querySelectorAll("form").length`, "refused true 1") // what was typed stays
}

func TestAPickerChoosesWhatWasSaved(t *testing.T) {
	run := picker(t)
	run(`arrives(shell, form())`, "swapped")
	run(`const f = dialog().querySelector("form"); let heardBelow = 0; document.addEventListener("ui-action-done", () => heardBelow++);
		fire(f, new Event("ui-action-done", { bubbles: true, detail: {} })); fire(f, new Event("ui-choose", { bubbles: true, detail: { id: "7", name: "Bear Works" } })); tick();
		chosen + " " + dialog() + " " + heardBelow + " " + (document.activeElement === combo.children[0])`, "7=Bear Works null 0 true")
}
