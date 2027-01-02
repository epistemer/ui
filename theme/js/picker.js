// Adding a record from its picker (Field.Add, A34): the plus beside a remote
// select loads the page that adds one, takes its form into a dialog, and
// chooses the record that was saved (Reply.Choose). The form around the picker
// stays as it was filled in.
//
// A dialog of its own, and one for each picker in use: the picker may stand in
// the action dialog, or in a form that another picker opened.

import { textsOf } from "./listbox.js";

// The page's title and its first form.
const wanted = ".ui-app-main .ui-page-title, .ui-app-main .ui-form";
const isPage = (html) => /class="ui-app-main\b/.test(html);
// A page of its own with no app around it (layout.Auth), such as one that asks
// for a code: its title, all that it says, and the messages it brings.
const wantedStep = ".ui-auth-title, .ui-auth-body, .ui-auth > ui-toast";
const isStep = (html) => /class="ui-auth-body\b/.test(html); // the class, and not a text that says it
const selected = wanted + ", " + wantedStep;

let count = 0;

function open(button, box, event) {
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
		"hx-select": selected,
		"hx-swap": "innerHTML show:none ignoreTitle:true",
		"hx-push-url": "false",
	});
	// A page in between, such as one that asks for a code first, stands here
	// while the add form waits as it was left (A35).
	const step = make("div", {
		class: "ui-dialog-body",
		id: `ui-picker-step-${n}`, // Reply knows this one too
		"hx-target": "this",
		"hx-select": selected,
		"hx-swap": "innerHTML show:none ignoreTitle:true",
		"hx-push-url": "false",
		hidden: "",
	});
	const dialog = make("dialog", { class: "ui-dialog ui-picker-dialog", "aria-labelledby": title.id }, make("div", { class: "ui-dialog-header" }, title, x), body, step);
	document.body.append(dialog);

	const close = () => (dialog.open ? dialog.close() : gone());
	const gone = () => {
		button.removeAttribute("aria-busy");
		dialog.remove();
	};
	dialog.addEventListener("close", gone);
	x.addEventListener("click", close);

	const load = (path, into, event) => htmx.ajax("GET", path, { event, source: into, target: into, swap: "innerHTML show:none ignoreTitle:true", select: selected });
	// show puts the add form or the page in between before the person.
	const names = new Map([[body, title.textContent]]);
	const show = (part) => {
		const heading = part.querySelector(".ui-page-title, .ui-auth-title"), text = heading?.textContent.trim();
		if (text) names.set(part, text);
		heading?.remove();
		body.hidden = part !== body;
		step.hidden = part !== step;
		title.textContent = names.get(part);
		if (part === body) step.replaceChildren();
		if (!dialog.open) dialog.showModal();
	};
	const first = (part) => part.querySelector("[autofocus], input:not([type=hidden], :disabled), select:not(:disabled), textarea:not(:disabled)")?.focus();
	// send has the forms of a part answer here. At once: htmx gets to a new one a
	// moment later, and a submit before that would leave the page.
	const send = (part, path) => {
		for (const form of part.querySelectorAll("form")) {
			form.setAttribute("hx-post", form.getAttribute("action") || path);
			form.setAttribute("hx-sync", "this:drop"); // two presses are one save
			form.setAttribute("hx-disinherit", "hx-sync");
		}
		htmx.process(part);
	};
	// Any other way out opens beside the forms, and loses none.
	const beside = (part) => {
		for (const a of part.querySelectorAll('a[href]:not([href^="#"]):not([data-ui-back])')) {
			a.target = "_blank";
			a.setAttribute("hx-boost", "false");
		}
	};
	const ours = (target) => target === body || target === step;
	// The address that is being asked for, the step's own, how often it was led
	// on with nothing shown, and whether an answer came from the save.
	let next = "", at = "", leads = 0, saved = false;

	dialog.addEventListener("htmx:beforeSwap", (e) => {
		const d = e.detail, html = d.serverResponse ?? "";
		if (!ours(d.target) || !d.shouldSwap) return;
		// An answer with no page in it, for the toast that it carries.
		if (d.xhr?.getResponseHeader("HX-Reswap") === "none") return;
		if (isStep(html)) {
			d.target = step;
			at = d.requestConfig?.path;
		}
		// What another page than a step holds is for the person to see there.
		else if (next) d.shouldSwap = false;
		else if (isPage(html)) d.target = body; // a step's too: the save went on, and was refused
		else {
			d.shouldSwap = false;
			if (dialog.open) document.dispatchEvent(new CustomEvent("ui-failed"));
		}
	});
	dialog.addEventListener("htmx:afterSwap", (e) => {
		if (e.detail.target === step) {
			next = "";
			leads = 0;
			show(step);
			beside(step);
			send(step, at);
			first(step);
			return;
		}
		const [form, ...others] = e.detail.target === body ? body.querySelectorAll(".ui-form") : [];
		if (!form) return;
		for (const o of others) o.remove();
		beside(form);
		send(body, button.dataset.uiPickerAdd);
		show(body);
		first(form);
	});
	// An answer with no form in it: another page, from a save that doesn't say
	// what was saved, or no add form at all.
	dialog.addEventListener("htmx:afterRequest", (e) => {
		if (!ours(e.detail.target)) return;
		const asked = e.detail.requestConfig;
		if (next && asked?.verb === "get" && asked.path === next) return elsewhere(next);
		if (next || step.querySelector(".ui-auth-body") || body.querySelector(".ui-form, .ui-alert")) return;
		if (!dialog.open) document.dispatchEvent(new CustomEvent("ui-failed"));
		close();
	});

	// An answer that leaves for another page would take both forms with it. A
	// page in between opens here instead, and its answers lead on: to the next
	// one, to what was kept being saved, or back to where it all began, where the
	// add form is sent again. Any other page opens beside the forms.
	const elsewhere = (to) => {
		next = "";
		leads = 0;
		const words = textsOf(button), said = make("p", {}), link = make("a", { class: "ui-link", href: to, target: "_blank", rel: "noopener", "hx-boost": "false" });
		said.textContent = words.elsewhere;
		link.textContent = words.openTab;
		body.querySelector(".ui-alert")?.remove();
		body.prepend(make("div", { class: "ui-alert", role: "alert", "data-tone": "warning" }, make("div", { class: "ui-alert-content" }, said, link)));
		show(body);
		link.focus();
	};
	const same = (a, b) => a.origin === b.origin && a.pathname === b.pathname && a.search === b.search;
	dialog.addEventListener("htmx:beforeOnLoad", (e) => {
		const said = e.detail.xhr?.getResponseHeader("HX-Redirect");
		if (!said) return;
		e.preventDefault();
		const to = new URL(said, location.href), add = new URL(button.dataset.uiPickerAdd, location.href);
		if (to.origin !== location.origin || ++leads > 9) return elsewhere(said);
		if (!step.hidden && (same(to, new URL(location.href)) || same(to, add))) {
			const form = body.querySelector(".ui-form");
			if (!form) return load(button.dataset.uiPickerAdd, body);
			show(body);
			form.querySelector('[type="submit"]')?.focus();
			return;
		}
		next = said;
		load(said, step);
	});
	dialog.addEventListener("ui-choose", (e) => {
		const { id, name } = e.detail;
		saved = true;
		if (id !== undefined) box.choose(id, name);
	});
	dialog.addEventListener("ui-action-done", (e) => {
		e.stopPropagation(); // the action dialog under this one stays
		setTimeout(() => {
			if (!step.hidden && !saved) return; // what a step did, such as sending a code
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

	load(button.dataset.uiPickerAdd, body, event);
}

document.addEventListener("click", (e) => {
	const button = e.target instanceof Element ? e.target.closest("button[data-ui-picker-add]") : null;
	const box = button?.parentElement.querySelector(":scope > ui-combobox");
	if (box && globalThis.htmx) open(button, box, e);
});
