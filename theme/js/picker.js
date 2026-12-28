// Adding a record from its picker (Field.Add, A34): the plus beside a remote
// select loads the page that adds one, takes its form into a dialog, and
// chooses the record that was saved (Reply.Choose). The form around the picker
// stays as it was filled in.
//
// A dialog of its own, and one for each picker in use: the picker may stand in
// the action dialog, or in a form that another picker opened.

import { textsOf } from "./listbox.js";

// The page's title and its first form. A page without the app's shell, such as
// that of signing in again, has neither.
const wanted = ".ui-app-main .ui-page-title, .ui-app-main .ui-form";
const isPage = (html) => html.includes("ui-app-main");

let count = 0;

function open(button, box) {
	if (button.getAttribute("aria-busy") === "true") return;
	button.setAttribute("aria-busy", "true");
	const n = ++count;
	const make = (tag, attrs, ...children) => {
		const el = document.createElement(tag);
		for (const [k, v] of Object.entries(attrs)) el.setAttribute(k, v);
		el.append(...children);
		return el;
	};
	const title = make("h2", { class: "ui-dialog-title", id: `ui-picker-title-${n}` });
	title.textContent = button.getAttribute("aria-label") ?? "";
	const x = make("button", { type: "button", class: "ui-button", "data-variant": "ghost", "data-tone": "neutral", "data-size": "s", "aria-label": textsOf(button).close ?? "" });
	x.append(button.querySelector("template").content.cloneNode(true));
	// What the form in it does, a boosted page's too: it answers here.
	const body = make("div", {
		class: "ui-dialog-body",
		id: `ui-picker-body-${n}`, // Reply knows a picker by it
		"hx-target": "this",
		"hx-select": wanted,
		"hx-swap": "innerHTML show:none ignoreTitle:true",
		"hx-push-url": "false",
	});
	const dialog = make("dialog", { class: "ui-dialog ui-picker-dialog", "aria-labelledby": title.id }, make("div", { class: "ui-dialog-header" }, title, x), body);
	document.body.append(dialog);

	const close = () => (dialog.open ? dialog.close() : gone());
	const gone = () => {
		button.removeAttribute("aria-busy");
		dialog.remove();
	};
	dialog.addEventListener("close", gone);
	x.addEventListener("click", close);

	dialog.addEventListener("htmx:beforeSwap", (e) => {
		if (e.detail.target !== body || !e.detail.shouldSwap || isPage(e.detail.serverResponse ?? "")) return;
		// An answer with no page in it, for the toast that it carries.
		if (e.detail.xhr?.getResponseHeader("HX-Reswap") === "none") return;
		e.detail.shouldSwap = false;
		if (dialog.open) document.dispatchEvent(new CustomEvent("ui-failed"));
	});
	dialog.addEventListener("htmx:afterSwap", (e) => {
		const [form, ...others] = e.detail.target === body ? body.querySelectorAll(".ui-form") : [];
		if (!form) return;
		for (const o of others) o.remove();
		const heading = body.querySelector(".ui-page-title");
		if (heading?.textContent.trim()) title.textContent = heading.textContent.trim();
		heading?.remove();
		// Any other way out opens beside the two forms, and loses neither.
		for (const a of form.querySelectorAll('a[href]:not([href^="#"]):not([data-ui-back])')) {
			a.target = "_blank";
			a.setAttribute("hx-boost", "false");
		}
		// At once: htmx gets to a new form a moment later, and a submit before
		// that would leave the page.
		form.setAttribute("hx-post", form.getAttribute("action") || button.dataset.uiPickerAdd);
		htmx.process(form);
		if (!dialog.open) dialog.showModal();
		form.querySelector("[autofocus], input:not([type=hidden], :disabled), select:not(:disabled), textarea:not(:disabled)")?.focus();
	});
	// An answer with no form in it: another page, from a save that doesn't say
	// what was saved, or no add form at all.
	dialog.addEventListener("htmx:afterRequest", (e) => {
		if (e.detail.target !== body || body.querySelector(".ui-form, .ui-alert")) return;
		if (!dialog.open) document.dispatchEvent(new CustomEvent("ui-failed"));
		close();
	});

	// An answer that leaves for another page, such as one that asks who is there,
	// would take both forms with it: they stay, and that page opens beside them.
	dialog.addEventListener("htmx:beforeOnLoad", (e) => {
		const to = e.detail.xhr?.getResponseHeader("HX-Redirect");
		if (!to) return;
		e.preventDefault();
		const words = textsOf(button), said = make("p", {}), link = make("a", { class: "ui-link", href: to, target: "_blank", rel: "noopener", "hx-boost": "false" });
		said.textContent = words.elsewhere;
		link.textContent = words.openTab;
		body.querySelector(".ui-alert")?.remove();
		body.prepend(make("div", { class: "ui-alert", role: "alert", "data-tone": "warning" }, make("div", { class: "ui-alert-content" }, said, link)));
		if (!dialog.open) dialog.showModal();
		link.focus();
	});
	dialog.addEventListener("ui-choose", (e) => {
		const { id, name } = e.detail;
		if (id !== undefined) box.choose(id, name);
	});
	dialog.addEventListener("ui-action-done", (e) => {
		e.stopPropagation(); // the action dialog under this one stays
		setTimeout(() => {
			close();
			box.querySelector('[role="combobox"]')?.focus();
		}, 0);
	});
	// The form's Cancel is a link to the page it would leave for.
	dialog.addEventListener("click", (e) => {
		const back = e.target.closest?.("a[data-ui-back]");
		if (!back || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
		e.preventDefault();
		e.stopPropagation();
		close();
	});

	htmx.ajax("GET", button.dataset.uiPickerAdd, { source: body, target: body, swap: "innerHTML show:none ignoreTitle:true", select: wanted });
}

document.addEventListener("click", (e) => {
	const button = e.target instanceof Element ? e.target.closest("button[data-ui-picker-add]") : null;
	const box = button?.parentElement.querySelector(":scope > ui-combobox");
	if (box && globalThis.htmx) open(button, box);
});
