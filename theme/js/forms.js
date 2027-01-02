// What someone typed or chose in a form stays theirs: nothing is lost or
// changed without a word (ADR 0025). The server's words come with the field,
// in its data-ui-texts.

import { tidyDate, wrongDate } from "./dates.js";
import { fmt, say, textsOf } from "./listbox.js";

const fieldOf = (el) => el.closest?.(".ui-field");

const tokens = (el, name) => (el.getAttribute(name) ?? "").split(/\s+/).filter(Boolean);

function describe(control, id, on) {
	const rest = tokens(control, "aria-describedby").filter((d) => d !== id);
	if (on) rest.push(id);
	if (rest.length) control.setAttribute("aria-describedby", rest.join(" "));
	else control.removeAttribute("aria-describedby");
}

// quiet takes an error down once what it is about changes: the next submit
// decides. A group's own error is about any field in it. An upload's check
// is upload.js's.
export function quiet(control) {
	for (let el = control; el; el = el.parentElement?.closest(".ui-field, .ui-group, .ui-list")) {
		if (!el.matches(".ui-field, .ui-group, .ui-list")) continue;
		for (const err of el.querySelectorAll(":scope > .ui-field-error:not(.ui-upload-check)")) {
			for (const c of [el, ...el.querySelectorAll("[aria-describedby]")]) if (tokens(c, "aria-describedby").includes(err.id)) describe(c, err.id, false);
			err.remove();
			if (el.matches(".ui-field")) for (const c of el.querySelectorAll('[aria-invalid="true"]')) c.removeAttribute("aria-invalid");
		}
	}
}

// What the browser can tell is wrong, and the server's rule for it (the keys
// of data-ui-texts).
const wrongs = [
	["badInput", "invalid"],
	["valueMissing", "required"],
	["typeMismatch", "type"],
	["patternMismatch", "pattern"],
	["tooShort", "minlength"],
	["tooLong", "maxlength"],
	["rangeUnderflow", "min"],
	["rangeOverflow", "max"],
	["stepMismatch", "invalid"],
	["customError", "same"],
];

// The server reads a text without the spaces around it, and a pattern is of
// what it reads.
function fitsTrimmed(control) {
	try {
		return new RegExp(`^(?:${control.pattern})$`, "u").test(control.value.trim());
	} catch {
		return false;
	}
}

// wrongWith is what the server would say of a control's value, or "".
export function wrongWith(control) {
	const v = control.validity;
	const t = textsOf(control);
	const date = wrongDate(control);
	for (const [state, key] of wrongs) if ((v?.[state] && !(state === "patternMismatch" && fitsTrimmed(control))) || state === date) return t[key] ?? "";
	return "";
}

const cross =
	'<svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/></svg>';

// check shows what is wrong with a control, as the server would.
export function check(control) {
	const field = fieldOf(control);
	const text = wrongWith(control);
	if (!field || !text) return false;
	quiet(control);
	const p = document.createElement("p");
	p.className = "ui-field-error";
	p.id = `${control.id}-check`;
	p.innerHTML = cross; // as the server's (icons.CircleX)
	const word = document.createElement("span");
	word.className = "ui-visually-hidden";
	word.textContent = (textsOf(control).error ?? "") + " ";
	p.append(word, text);
	field.append(p);
	control.setAttribute("aria-invalid", "true");
	describe(control, p.id, true);
	return true;
}

// note is the line under a field that isn't an error: how much still fits.
function note(control, kind, text) {
	const field = fieldOf(control);
	if (!field) return;
	let p = field.querySelector(`:scope > [data-ui-note="${kind}"]`);
	if (!text) return void p?.remove();
	if (!p) {
		p = document.createElement("p");
		p.className = "ui-field-help";
		p.setAttribute("data-ui-note", kind);
		if (kind === "cut") p.setAttribute("role", "status");
		field.append(p);
	}
	if (kind === "cut") say(p, text);
	else p.textContent = text;
}

// The last tenth of what fits, and never less than ten characters of it.
export const nearlyFull = (length, max) => max - length <= Math.max(10, Math.ceil(max / 10));

function room(control) {
	const max = control.maxLength;
	const t = textsOf(control);
	if (!(max > 0) || !t.left) return;
	const n = control.value.length;
	note(control, "left", n && nearlyFull(n, max) ? fmt(t.left, max - n) : "");
}

// cutBy is how many characters of an inserted text a control won't take: the
// browser drops them and says nothing.
export function cutBy(control, text) {
	const max = control.maxLength;
	if (!(max > 0) || !text) return 0;
	const chosen = (control.selectionEnd ?? 0) - (control.selectionStart ?? 0);
	return Math.max(0, text.replace(/\r\n/g, "\n").length - (max - control.value.length + chosen));
}

const typed = new WeakSet();
let wheeling = false;

const changed = (c) => {
	// Looking for a choice changes none.
	if (!(c instanceof Element) || c.matches("[data-ui-choices-search]")) return false;
	quiet(c);
	// A confirmation that didn't match may match now.
	for (const o of c.form && c.name ? c.form.querySelectorAll("[data-ui-same]") : []) if (o.dataset.uiSame === c.name) quiet(o);
	return true;
};
document.addEventListener("input", (e) => {
	const c = e.target;
	// A row that was added (repeat.js) tells the conditions, and nobody typed.
	if (e.detail === "ui-added" || !changed(c)) return;
	typed.add(c);
	note(c, "cut", "");
	room(c);
});
// A chosen file, and a row taken out of a list, change with no input event.
document.addEventListener("change", (e) => changed(e.target));

// Leaving a field that was changed. Left by a press on something else, it
// waits for the press to end: the message would move the button away from
// under the pointer, and the click would be lost.
let pressed = false;
let left = null;
const leave = (c) => c.isConnected && c !== document.activeElement && !c.matches(":disabled") && check(c);
document.addEventListener("focusout", (e) => {
	if (wheeling || !typed.has(e.target)) return;
	if (pressed) left = e.target;
	else leave(e.target);
});
// Another button than the first opens a menu, and may never be let go here.
document.addEventListener("pointerdown", (e) => (pressed = !e.button), true);

// A press anywhere on a date that the browser serves opens its calendar, and not
// on the small icon alone. One on a date that has the focus is for a part of it,
// to type over.
let entered = null;
document.addEventListener("pointerdown", (e) => (entered = e.target === document.activeElement ? null : e.target), true);
document.addEventListener("click", (e) => {
	const c = e.target;
	if (c !== entered || !(c instanceof HTMLInputElement) || !["date", "datetime-local", "time"].includes(c.type) || c.disabled || c.readOnly) return;
	try {
		c.showPicker();
	} catch {
		// A click that nobody made, or a frame of another site.
	}
});
for (const type of ["pointerup", "pointercancel"]) {
	document.addEventListener(
		type,
		() => {
			pressed = false;
			const c = left;
			left = null;
			if (c) setTimeout(() => leave(c), 0); // after the click
		},
		true,
	);
}

function inserted(e, data) {
	const c = e.target;
	const n = c instanceof Element && data ? cutBy(c, data.getData("text")) : 0;
	const cut = textsOf(c).cut;
	// After the input event, which clears the line.
	if (n && cut) setTimeout(() => note(c, "cut", fmt(cut, n)), 0);
}
document.addEventListener("paste", (e) => inserted(e, e.clipboardData));
document.addEventListener("drop", (e) => inserted(e, e.dataTransfer));

// The wheel over a focused number box would change the number while the page
// is what someone scrolls: the box lets go for the event, and has the focus
// back right after.
document.addEventListener(
	"wheel",
	(e) => {
		const c = e.target;
		if (!(c instanceof HTMLInputElement) || c.type !== "number" || c !== document.activeElement) return;
		wheeling = true;
		c.blur();
		setTimeout(() => {
			if (document.activeElement === document.body) c.focus({ preventScroll: true });
			wheeling = false;
		}, 0);
	},
	{ passive: true },
);

// A number or a date the browser can't read is sent as nothing, so what is on
// the screen would be gone from the answer: the submit waits, before htmx or
// the browser sends it.
document.addEventListener(
	"submit",
	(e) => {
		if (!(e.target instanceof HTMLFormElement)) return;
		// Enter sends a form from inside a date, which no browser has to say was changed.
		[...e.target.elements].forEach(tidyDate);
		const bad = [...e.target.elements].filter((c) => (c.validity?.badInput || wrongDate(c) === "badInput") && !c.matches(":disabled"));
		if (!bad.length) return;
		e.preventDefault();
		e.stopImmediatePropagation();
		bad.forEach(check);
		bad[0].focus();
	},
	true,
);

// Several choices, with a search box above them (inputs' choicesField).
const plain = (s) => s.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase().trim();

export function narrow(field) {
	const box = field.querySelector("[data-ui-choices-search]");
	if (!box) return;
	const t = textsOf(field);
	const want = plain(box.value);
	let shown = 0;
	let chosen = 0;
	for (const li of field.querySelectorAll(".ui-choice")) {
		li.hidden = !plain(li.textContent).includes(want);
		if (!li.hidden) shown++;
		if (li.querySelector("input").checked) chosen++;
	}
	const count = field.querySelector(".ui-choices-count");
	const text = (shown ? "" : `${t.none}. `) + fmt(t.chosen, chosen);
	if (count && count.textContent !== text) count.textContent = text;
}

for (const type of ["input", "ui-restore"]) {
	// Capture: ui-restore, of a filter dialog left without Apply, doesn't bubble.
	document.addEventListener(type, (e) => {
		const field = e.target.closest?.(".ui-choices");
		if (field) narrow(field);
	}, true);
}
// Enter in the box looks, and doesn't send the form.
document.addEventListener("keydown", (e) => {
	if (e.key === "Enter" && e.target.matches?.("[data-ui-choices-search]")) e.preventDefault();
});
const narrowAll = (root) => root.querySelectorAll?.(".ui-choices").forEach(narrow);
window.addEventListener("pageshow", () => narrowAll(document));
let resetting = null; // the form whose fields get their values back

document.addEventListener("reset", (e) => {
	resetting = e.target;
	setTimeout(() => {
		// Once the other scripts are done with it too, what is worked out from the
		// fields is asked for, once.
		setTimeout(() => {
			resetting = null;
			if (e.defaultPrevented) return;
			for (const help of e.target.querySelectorAll(".ui-field-help[hx-get]")) help.dispatchEvent(new Event("ui-ask"));
		}, 0);
		if (e.defaultPrevented) return;
		narrowAll(e.target);
		// What this script said was of values that are gone. The server's words are
		// of the ones that the form was sent with, and those are back.
		for (const c of e.target.elements ?? []) {
			typed.delete(c);
			for (const kind of ["cut", "left"]) note(c, kind, "");
			if (fieldOf(c)?.querySelector(`:scope > [id="${c.id}-check"]:not(.ui-upload-check)`)) quiet(c);
		}
	}, 0);
});

// A help text that is worked out from some of a form's fields (HelpFrom) is asked
// for again when one of them changes, and not when another does, nor what has no
// name: a search in a list, or a list that lost a row.
document.addEventListener("htmx:confirm", (event) => {
	const { elt, triggeringEvent: by } = event.detail;
	if (by?.type !== "change" || !elt.matches(".ui-field-help")) return;
	const { name, form } = by.target;
	if (!name || form === resetting || !elt.getAttribute("hx-params")?.split(",").includes(name)) event.preventDefault();
});
