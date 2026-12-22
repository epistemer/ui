// The listbox shared by <ui-combobox> and <ui-palette> (A11 §7): an input
// that owns a role="listbox" through aria-activedescendant, its text verbs
// and its live region.

// textsOf is an element's texts, from its data-ui-texts JSON.
export const textsOf = (el) => {
	try {
		return JSON.parse(el.dataset.uiTexts || "{}");
	} catch {
		return {};
	}
};

// fmt fills the single %s or %d verb in a single pass, so a verb inside the
// argument itself stays as it is (rich-inputs-interface.md §3.1).
export const fmt = (s, arg) => String(s ?? "").replace(/%[sd]/, () => String(arg ?? ""));

// say announces text in a live region. A change of text is what a live
// region announces; clear first so the same text twice is still heard. A
// task, not a frame: a hidden page runs no frames. It returns the task, for
// a clearTimeout by who may leave before it runs.
export const say = (status, text) => {
	if (!status) return;
	status.textContent = "";
	return setTimeout(() => (status.textContent = text), 0);
};

// anchors is the same test as the CSS that positions a popup
// (components.css).
export const anchors = () =>
	typeof CSS !== "undefined" &&
	CSS.supports("position-area: block-end") &&
	!document.documentElement.hasAttribute("data-ui-no-anchor");

export const options = (list) => [...list.querySelectorAll('[role="option"]')];

export const active = (list) => options(list).find((o) => o.getAttribute("aria-selected") === "true") ?? null;

// activate marks li as the active option (null: none) for input.
export function activate(input, list, li) {
	for (const o of options(list)) o.setAttribute("aria-selected", String(o === li));
	if (li) {
		input.setAttribute("aria-activedescendant", li.id);
		li.scrollIntoView?.({ block: "nearest" });
	} else input.removeAttribute("aria-activedescendant");
}

// move goes step options on, stopping at either end; from none, Down goes
// to the first and Up to the last.
export function move(input, list, step) {
	const opts = options(list);
	if (!opts.length) return;
	const i = opts.indexOf(active(list));
	const next = i < 0 ? (step > 0 ? 0 : opts.length - 1) : Math.min(opts.length - 1, Math.max(0, i + step));
	activate(input, list, opts[next]);
}
