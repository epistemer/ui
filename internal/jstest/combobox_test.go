package jstest

import "testing"

// A combobox opened only once something was typed, with nothing to say what
// there is to choose; and one with a choice looked for that choice alone.
func TestAComboboxOpensOnAClick(t *testing.T) {
	run := page(t, "../../theme/js/combobox.js", `
globalThis.location = { href: "https://toys.example/orders" };
globalThis.URL = class { constructor(p) { this.pathname = p.split("?")[0]; this.search = ""; this.searchParams = { delete() {} }; } };
globalThis.IntersectionObserver = class { observe() {} unobserve() {} disconnect() {} };
globalThis.CSS = { supports: () => true, escape: String };
document.documentElement.hasAttribute = () => false;
Element.prototype.scrollIntoView = () => {};
globalThis.AbortController = class { abort() {} };
globalThis.CustomEvent = Event;
let UI;
globalThis.customElements = { get: () => undefined, define: (n, c) => { UI = c; } };
HTMLElement.prototype.showPopover = function () { this.up = true; };
HTMLElement.prototype.hidePopover = function () { this.up = false; };
const matches = Element.prototype.matches;
Element.prototype.matches = function (s) { return s === ":popover-open" ? Boolean(this.up) : matches.call(this, s); };
// A listener may be the element itself.
const listen = Element.prototype.addEventListener;
Element.prototype.addEventListener = function (t, f) { listen.call(this, t, typeof f === "function" ? f : (e) => f.handleEvent(e)); };
let searches = 0;
const make = (value, name) => {
	const input = el("input", { class: "ui-input", name: "toy", id: "toy" });
	input.value = input.defaultValue = value;
	const box = Object.assign(new UI(), { tag: "ui-combobox" });
	Object.assign(box.attrs, { "data-ui-search": "/toys/suggest", "data-ui-texts": "{}" });
	box.append(input, el("span", { class: "ui-combobox-chosen" }, name));
	document.body.append(el("form", {}, box));
	box.addEventListener("ui-search", () => searches++);
	box.connectedCallback();
	return box;
};
const asks = (box) => { const e = new Event("htmx:configRequest", { detail: { path: "/toys/suggest", parameters: {} } }); fire(box, e); return JSON.stringify(e.detail.parameters.q); };
`)
	run(`const empty = make("", ""), chosen = make("7", "Bear"); searches`, "0")
	run(`person(empty.querySelector(".ui-input"), "click"); searches + " " + asks(empty)`, `1 ""`)
	run(`person(empty.querySelector(".ui-input"), "click"); String(searches)`, "1") // asked already
	run(`person(chosen.querySelector(".ui-input"), "click"); searches + " " + asks(chosen)`, `2 ""`)
	run(`const typed = chosen.querySelector(".ui-input"); typed.value = "tr"; person(typed, "input"); asks(chosen)`, `"tr"`)
	// A reset puts the page's record back, unless the page stops it.
	run(`const form = chosen.closest("form"), sent = chosen.querySelector('[name="toy"]'); let stop = true;
		form.addEventListener("reset", (e) => stop && e.preventDefault()); sent.value = "9"; person(form, "reset"); tick(); sent.value`, "9")
	run(`stop = false; person(form, "reset"); tick(); sent.value`, "7")
}
