// A11 §6: avatar fallback, Busy, SameAs, dirty rows, zoom, locale back.

import { textsOf } from "./listbox.js";

// A failed avatar picture goes (error doesn't bubble: capture); one that
// failed before this ran is found at start and after each swap.
const dropAvatar = (img) => img.matches?.("img[data-ui-avatar]") && img.remove();
document.addEventListener("error", (e) => dropAvatar(e.target), true);
const failed = (root) => {
	for (const img of root.querySelectorAll?.("img[data-ui-avatar]") ?? []) if (img.complete) img.decode().catch(() => img.remove());
};
failed(document);
document.addEventListener("htmx:load", (e) => failed(e.target));

// Busy: disabled a task later (its value is sent), unless htmz took the
// submit (hx-disabled-elt); bfcache's pageshow enables it again.
document.addEventListener("submit", (e) => {
	const b = e.submitter;
	if (e.defaultPrevented || !b?.hasAttribute("data-ui-busy")) return;
	setTimeout(() => {
		if (e.defaultPrevented) return;
		b.disabled = true;
		b.setAttribute("aria-busy", "true");
	}, 0);
});
addEventListener("pageshow", () => {
	for (const b of document.querySelectorAll('[data-ui-busy][aria-busy="true"]')) {
		b.disabled = false;
		b.removeAttribute("aria-busy");
	}
});

// SameAs: equal to the field data-ui-same names, checked as either changes.
const otherOf = (el) => el.form?.elements.namedItem(el.dataset.uiSame);
const checkSame = (el) => {
	const other = otherOf(el);
	if (!other) return;
	el.setCustomValidity(el.value === other.value ? "" : textsOf(el).same || "×");
};
document.addEventListener("input", (e) => {
	const el = e.target;
	if (!(el instanceof HTMLElement)) return;
	if (el.dataset?.uiSame) checkSame(el);
	const form = el.form;
	if (!form || !el.name) return;
	for (const c of form.querySelectorAll("[data-ui-same]")) if (c.dataset.uiSame === el.name) checkSame(c);
	for (const c of document.querySelectorAll(`[data-ui-same][form="${CSS.escape(form.id)}"]`)) if (c.dataset.uiSame === el.name) checkSame(c);
});
document.addEventListener("reset", (e) => setTimeout(() => e.target.querySelectorAll?.("[data-ui-same]").forEach(checkSame), 0));

// RowForm: Save and Undo show while a control differs from its default;
// marked ready here, so without script they always show.
const changedIn = (form) =>
	// Looking for a choice changes none.
	[...form.elements].filter((c) => !c.matches("[data-ui-choices-search]")).some((c) =>
		c instanceof HTMLSelectElement
			? [...c.options].some((o) => o.selected !== o.defaultSelected)
			: c.type === "checkbox" || c.type === "radio"
				? c.checked !== c.defaultChecked
				: "defaultValue" in c && c.type !== "hidden" && c.value !== c.defaultValue,
	);
const markDirty = (form) => {
	const changed = changedIn(form);
	for (const el of [form, ...document.querySelectorAll(`[data-ui-row-form="${CSS.escape(form.id)}"]`)]) {
		el.setAttribute("data-ui-dirty", "ready");
		el.toggleAttribute("data-ui-changed", changed);
		if (!changed && el.contains(document.activeElement) && el !== form) [...form.elements].find((c) => c.type !== "hidden" && !c.disabled && !c.closest("[data-ui-row-form]"))?.focus();
	}
};
const rowForms = (root) => {
	for (const f of root.querySelectorAll?.("form[data-ui-dirty]") ?? []) markDirty(f);
	for (const b of [root, ...(root.querySelectorAll?.("[data-ui-row-form]") ?? [])]) {
		const f = b.dataset?.uiRowForm && document.getElementById(b.dataset.uiRowForm);
		if (f) markDirty(f);
	}
};
rowForms(document);
document.addEventListener("htmx:load", (e) => rowForms(e.target));
for (const t of ["input", "change", "reset"]) {
	document.addEventListener(t, (e) => {
		const form = e.target.form ?? (e.target instanceof HTMLFormElement ? e.target : null);
		if (form?.hasAttribute("data-ui-dirty")) setTimeout(() => markDirty(form), 0);
	});
}

// Zoom: the full image in a dialog with a download link; a modified click
// is the browser's.
document.addEventListener("click", (e) => {
	const a = e.target.closest?.("a[data-ui-zoom]");
	if (!a || e.button || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
	e.preventDefault();
	const t = textsOf(a);
	const alt = a.querySelector("img")?.alt ?? "";
	const d = document.createElement("dialog");
	d.className = "ui-dialog ui-zoom";
	d.setAttribute("aria-label", alt);
	d.innerHTML = '<img class="ui-zoom-image"><div class="ui-dialog-actions"><a class="ui-button" download></a><button type="button" class="ui-button" data-variant="ghost" data-tone="neutral"></button></div>';
	const [img, dl, close] = d.querySelectorAll("img, a, button");
	img.src = dl.href = a.href;
	img.alt = alt;
	dl.textContent = t.download ?? "";
	close.textContent = t.close ?? "";
	close.onclick = () => d.close();
	new MutationObserver(() => d.open || d.remove()).observe(d, { attributes: true, attributeFilter: ["open"] });
	document.body.append(d);
	d.showModal();
	close.focus();
});

// The locale menu goes back to the live address (a table may have moved it).
document.addEventListener("submit", (e) => {
	const f = e.target;
	if (!(f instanceof HTMLFormElement) || !f.hasAttribute("data-ui-locale-menu")) return;
	const back = f.elements.namedItem("back");
	if (back) back.value = location.pathname + location.search;
}, true); // capture: before htmz reads the form

// The box around an input and its icon (.ui-input-box) looks like the input:
// a press on the icon or the edge goes to it. The input keeps its focus.
document.addEventListener("pointerdown", (event) => {
	if (!(event.target instanceof Element) || !event.target.matches(".ui-input-box")) return;
	const input = event.target.querySelector(":scope > .ui-input");
	if (!input || input.disabled) return;
	event.preventDefault();
	input.focus();
});
