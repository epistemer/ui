package jstest

import "testing"

// The add form that a picker opens (ADR 0026), for the answers that a page gives
// which knows nothing of pickers. The whole path runs in a browser, in
// internal/looks.
const pickerPage = `
const asked = [], failures = [];
const processed = [];
globalThis.htmx = { process: (f) => processed.push(f.querySelector("form").getAttribute("hx-post")), ajax: (verb, path, o) => asked.push(verb + " " + path) };
globalThis.CustomEvent = Event;
globalThis.location = { href: "https://a.test/orders/new", origin: "https://a.test" };
globalThis.URL = class {
	constructor(to, base) {
		const u = /^(https?:\/\/[^/]+)?([^?]*)(.*)$/.exec(to);
		Object.assign(this, { origin: u[1] ?? new URL(base).origin, pathname: u[2], search: u[3] });
	}
};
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
const [BODY, STEP] = [0, 1];
const part = (n) => dialog().querySelectorAll(".ui-dialog-body")[n];
// arrives is an answer that htmx is about to swap into the dialog, and swaps;
// comes is one to a request of the page in between, or for it.
const arrives = (html, ...content) => comes(BODY, { verb: "post", path: "/makers" }, html, ...content);
const comes = (n, requestConfig, html, ...content) => {
	const e = new Event("htmx:beforeSwap", { bubbles: true, detail: { target: part(n), shouldSwap: true, serverResponse: html, xhr: answer({}), requestConfig } });
	fire(part(n), e);
	const swaps = e.detail.shouldSwap, body = e.detail.target, detail = { target: body, requestConfig };
	if (swaps) {
		body.replaceChildren(...content);
		// htmx tells each new element.
		for (const c of content) fire(c, new Event("htmx:afterSwap", { bubbles: true, detail }));
	}
	fire(body, new Event("htmx:afterRequest", { bubbles: true, detail }));
	return swaps ? "swapped" : "refused";
};
const form = () => el("form", { class: "ui-form", action: "/makers" }, el("input", { name: "name" }), el("a", { href: "/help" }, "Help"), el("a", { href: "/makers", "data-ui-back": "" }, "Cancel"));
const shell = '<main class="ui-app-main">', card = '<main><div class="ui-auth-body">';
// leads is an answer that leaves for another page.
const leads = (n, to, path = "/makers") => {
	const e = fire(part(n), new Event("htmx:beforeOnLoad", { bubbles: true, detail: { xhr: answer({ "HX-Redirect": to }) } }));
	fire(part(n), new Event("htmx:afterRequest", { bubbles: true, detail: { target: part(n), requestConfig: { verb: "post", path } } }));
	return e.defaultPrevented + " " + asked.at(-1);
};
const code = () => [el("h1", { class: "ui-auth-title" }, "Who is it?"), el("div", { class: "ui-auth-body" }, el("form", { action: "/confirm" }, el("input", { name: "code" })), el("a", { href: "/out" }, "Out"))];
const shows = () => [dialog().open, dialog().querySelector("h2").textContent, ...[BODY, STEP].map((n) => (part(n).hidden ? "" : n + ":" + part(n).querySelectorAll("form").length))].filter(Boolean).join(" ");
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

	// A page that only says the name of a class is what it was.
	run = picker(t)
	run(`arrives(shell + "ui-auth-body", form()) + " " + shows()`, "swapped true Add Maker 0:1")
}

// An answer that leaves for a page that asks something first, such as a code: it
// stands in the dialog, and the add form waits as it was left.
func TestAPageInBetween(t *testing.T) {
	const get = `{ verb: "get", path: "/confirm" }`
	asked := func(run func(js, want string)) {
		run(`arrives(shell, el("h1", { class: "ui-page-title" }, "New maker"), form())`, "swapped")
		run(`leads(BODY, "/confirm")`, "true GET /confirm")
		run(`shows()`, "true New maker 0:1")
		run(`comes(STEP, `+get+`, card, ...code())`, "swapped")
		run(`shows()`, "true Who is it? 1:1")
		run(`processed.at(-1) + " " + part(STEP).querySelector("a").target`, "/confirm _blank")
	}
	run := picker(t)
	asked(run)
	run(`comes(STEP, { verb: "post", path: "/confirm" }, card, ...code()) + " " + shows()`, "swapped true Who is it? 1:1") // a wrong code
	run(`leads(STEP, "/confirm", "/confirm")`, "true GET /confirm")                                                        // a new one was sent, to the same address
	run(`comes(STEP, `+get+`, card, ...code()) + " " + shows()`, "swapped true Who is it? 1:1")
	run(`fire(part(STEP), new Event("ui-action-done", { bubbles: true, detail: {} })); tick(); shows()`, "true Who is it? 1:1") // of its own
	run(`fire(part(STEP), new Event("ui-action-done", { bubbles: true, detail: {} })); fire(part(STEP), new Event("ui-choose", { bubbles: true, detail: { id: "7", name: "Bear Works" } })); tick(); chosen + " " + dialog()`, "7=Bear Works null")

	// Saved, and not to be chosen.
	run = picker(t)
	asked(run)
	run(`fire(part(STEP), new Event("ui-action-done", { bubbles: true, detail: {} })); fire(part(STEP), new Event("ui-choose", { bubbles: true, detail: {} })); tick(); chosen.length + " " + dialog()`, "0 null")

	// What was kept is refused: the add form that says so is the one to go on with.
	run = picker(t)
	asked(run)
	run(`comes(STEP, { verb: "post", path: "/confirm" }, shell, form()) + " " + shows() + " " + processed.at(-1)`, "swapped true New maker 0:1 /makers")

	// Nothing was kept: back to where it all began, or to the add page.
	for _, to := range []string{"/orders/new", "/makers/new", "https://a.test/orders/new"} {
		run = picker(t)
		asked(run)
		run(`leads(STEP, "`+to+`", "/confirm") + " " + shows()`, "true GET /confirm true New maker 0:1")
	}
	// Asked before the add form came: it comes now.
	run = picker(t)
	run(`leads(BODY, "/confirm", "/makers/new")`, "true GET /confirm")
	run(`comes(STEP, `+get+`, card, ...code()) + " " + shows()`, "swapped true Who is it? 1:1")
	run(`leads(STEP, "/makers/new", "/confirm")`, "true GET /makers/new")
	run(`arrives(shell, form()) + " " + shows()`, "swapped true Add Maker 0:1")
}

// Any other page opens beside the two forms, and neither is lost.
func TestAPickerThatIsLedAway(t *testing.T) {
	const beside = `(() => { const a = dialog().querySelectorAll('.ui-alert a'); return [a.length, a[0].getAttribute("href"), a[0].target ?? a[0].getAttribute("target"), a[0].textContent, shows()].join(" "); })()`
	run := picker(t)
	run(`arrives(shell, form())`, "swapped")
	for range 2 { // said once
		run(`leads(BODY, "/makers/8")`, "true GET /makers/8")
		run(`comes(STEP, { verb: "get", path: "/makers/8" }, shell, form())`, "refused")
		run(beside, "1 /makers/8 _blank Go true Add Maker 0:1")
	}
	run(`leads(BODY, "https://b.test/in") + " " + `+beside, "true GET /makers/8 1 https://b.test/in _blank Go true Add Maker 0:1") // another site's isn't asked for

	run = picker(t)
	run(`leads(BODY, "/makers/8", "/makers/new"); comes(STEP, { verb: "get", path: "/makers/8" }, shell)`, "refused") // for the add page itself
	run(beside, "1 /makers/8 _blank Go true Add Maker 0:0")

	run = picker(t) // round and round
	run(`arrives(shell, form())`, "swapped")
	run(`leads(BODY, "/a"); for (let i = 0; i < 9; i++) leads(STEP, "/a"); asked.length + " " + `+beside, "10 1 /a _blank Go true Add Maker 0:1")
}

// Signed out meanwhile: signing in stands in the dialog too.
func TestAPickerSignedOut(t *testing.T) {
	run := picker(t)
	run(`arrives(shell, form())`, "swapped")
	run(`arrives(card, ...code()) + " " + shows()`, "swapped true Who is it? 1:1")
	run = picker(t)
	run(`arrives('<main class="else">') + " " + dialog() + " " + failures`, "refused null ui-failed") // no page that it knows
}

func TestAPickerChoosesWhatWasSaved(t *testing.T) {
	run := picker(t)
	run(`arrives(shell, form())`, "swapped")
	run(`const f = dialog().querySelector("form"); let heardBelow = 0; document.addEventListener("ui-action-done", () => heardBelow++);
		fire(f, new Event("ui-action-done", { bubbles: true, detail: {} })); fire(f, new Event("ui-choose", { bubbles: true, detail: { id: "7", name: "Bear Works" } })); tick();
		chosen + " " + dialog() + " " + heardBelow + " " + (document.activeElement === combo.children[0])`, "7=Bear Works null 0 true")
}
