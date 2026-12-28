// Uploads (rich-inputs-interface.md §6, rich-inputs-design.md §4.3–§4.5):
// keep cards, chosen files with remove and a look at each picture, size and
// type checks before sending, upload progress, and 413 handling.

import { enlarge } from "./zoom.js";

const textsOf = (el) => {
	try {
		return JSON.parse(el.dataset.uiTexts || "{}");
	} catch {
		return {};
	}
};

// fmt fills the single %s or %d verb in a single pass, so a verb inside a
// file name stays as it is (rich-inputs-interface.md §3.1).
export function fmt(s, arg) {
	return String(s ?? "").replace(/%[sd]/, () => String(arg ?? ""));
}

export function size(n) {
	return n >= 1 << 20 ? `${(n / (1 << 20)).toFixed(1)} MB` : n >= 1024 ? `${Math.round(n / 1024)} KB` : `${n} B`;
}

// fitsAccept reports whether a file with name and MIME type matches an
// input's comma-separated accept attribute. MIME parameters are stripped,
// and an untyped file defers to the server unless every accept entry is an
// extension.
export function fitsAccept(name, type, acceptAttr) {
	const accept = (acceptAttr || "")
		.split(",")
		.map((s) => s.split(";")[0].trim().toLowerCase())
		.filter(Boolean);
	if (!accept.length) return true;
	const t = (type || "").split(";")[0].trim().toLowerCase();
	if (!t && !accept.every((a) => a.startsWith("."))) return true;
	const n = (name || "").toLowerCase();
	return accept.some((a) =>
		a.endsWith("/*") ? t.startsWith(a.slice(0, -1)) : a.startsWith(".") ? n.endsWith(a) : t === a,
	);
}

const say = (status, text) => {
	if (!status) return;
	status.textContent = "";
	setTimeout(() => (status.textContent = text), 0);
};

// worded gives a button a short word to see, and to a screen reader the whole
// of it: the file's name stands beside the button.
function worded(b, short, full) {
	const seen = document.createElement("span");
	seen.setAttribute("aria-hidden", "true");
	seen.textContent = short;
	const heard = document.createElement("span");
	heard.className = "ui-visually-hidden";
	heard.textContent = full;
	b.replaceChildren(seen, heard);
}

const TALL = 160; // px: as theme/css shows it

// drawn paints a chosen picture on a canvas, no larger than width by height.
// An <img> would need a blob: address, which an app's CSP refuses unless it was
// told to allow it. It throws for a file that the browser can't read.
async function drawn(file, width, height) {
	const bitmap = await createImageBitmap(file);
	const scale = Math.min(1, width / bitmap.width, height / bitmap.height);
	const c = document.createElement("canvas");
	c.width = Math.max(1, Math.round(bitmap.width * scale));
	c.height = Math.max(1, Math.round(bitmap.height * scale));
	c.getContext("2d").drawImage(bitmap, 0, 0, c.width, c.height);
	bitmap.close();
	c.setAttribute("role", "img");
	c.setAttribute("aria-label", file.name);
	return c;
}

// look puts a chosen picture before its name; a click shows it large. What the
// browser can't draw stays a name.
async function look(li, file, t) {
	if (!/^image\//i.test(file.type)) return;
	const px = globalThis.devicePixelRatio || 1;
	try {
		const small = await drawn(file, 4 * TALL * px, TALL * px);
		const b = document.createElement("button");
		b.type = "button";
		b.className = "ui-upload-picture";
		b.setAttribute("aria-label", fmt(t.zoom, file.name));
		b.append(small);
		b.addEventListener("click", async () => enlarge(await drawn(file, innerWidth * px, innerHeight * px), file.name, t));
		li.prepend(b);
	} catch {
		// Not a picture after all, or of a kind that this browser doesn't know.
	}
}

const fileOf = new WeakMap(); // a chosen file's row: the file
const keepSync = new WeakMap();

// found lists the files that an input has and that nobody told of: chosen before
// the script ran, or put back by the browser with a page that was open before.
export function found(input, had = held.get(input) ?? []) {
	const now = [...input.files];
	if (now.length === had.length && now.every((f, i) => sameFile(f)(had[i]))) return false;
	held.set(input, now);
	chosen(input);
	return true;
}

function setUpUpload(field) {
	const input = field.querySelector('input[type="file"]');
	if (input) found(input);
	if (field.dataset.uiUp !== undefined) return;
	field.dataset.uiUp = "";
	const t = textsOf(field);
	for (const li of field.querySelectorAll(".ui-upload-file")) {
		const box = li.querySelector('input[type="checkbox"]');
		if (!box) continue;
		const name =
			li.dataset.uiName ??
			li.querySelector("a")?.textContent.trim() ??
			li.querySelector("label")?.textContent.trim() ??
			"";
		const b = document.createElement("button");
		b.type = "button";
		b.className = "ui-button ui-upload-toggle";
		b.dataset.variant = "ghost";
		const sync = () => {
			li.toggleAttribute("data-ui-removed", !box.checked);
			if (box.checked) worded(b, t.removeShort, fmt(t.remove, name));
			else worded(b, t.undo, fmt(t.undoName, name));
		};
		keepSync.set(box, sync);
		box.addEventListener("change", sync);
		b.addEventListener("click", () => {
			box.checked = !box.checked;
			box.dispatchEvent(new Event("change", { bubbles: true }));
			b.focus();
		});
		box.classList.add("ui-visually-hidden");
		box.tabIndex = -1;
		li.append(b);
		sync();
	}
}

function removeCheckError(field, input, err) {
	const tokens = (input.getAttribute("aria-describedby") ?? "").split(/\s+/).filter(Boolean);
	const rest = tokens.filter((d) => d !== err.id);
	if (rest.length) input.setAttribute("aria-describedby", rest.join(" "));
	else input.removeAttribute("aria-describedby");
	err.remove();
	// The server's own error, if any, still stands.
	if (!field.querySelector(".ui-field-error")) input.removeAttribute("aria-invalid");
}

function uploadInputs(form) {
	if (!form) return [];
	const inputs =
		form instanceof HTMLFormElement
			? [...form.elements].filter((el) => el instanceof HTMLInputElement && el.type === "file")
			: [...(form.querySelectorAll?.('input[type="file"]') ?? [])];
	return inputs.filter((input) => input.closest(".ui-upload"));
}

function clearBodyTooLarge(form) {
	for (const input of uploadInputs(form)) {
		const field = input.closest(".ui-upload");
		const err = field?.querySelector(".ui-upload-check[data-ui-body-too-large]");
		if (err) removeCheckError(field, input, err);
	}
}

// The files a field holds, by its input. Choosing again replaces an input's
// files, so a second look for one more would lose the first ones.
const held = new WeakMap();
const sameFile = (a) => (b) => a.name === b.name && a.size === b.size && a.lastModified === b.lastModified;

// together is what a field holds after a choice: the files it had, then the
// new ones. A field for one file takes the new one, and nothing chosen (the
// browser's dialog left by Cancel) changes nothing.
export function together(had, picked, multiple) {
	if (!picked.length) return had;
	return multiple ? [...had, ...picked.filter((f) => !had.some(sameFile(f)))] : picked;
}

function hold(input, files) {
	const dt = new DataTransfer();
	for (const f of files) dt.items.add(f);
	input.files = dt.files;
	held.set(input, files);
}

// put gives input its files as if they were chosen: conditions and the list
// hear it.
function put(input, files) {
	hold(input, files);
	input.dispatchEvent(new Event("input", { bubbles: true }));
	input.dispatchEvent(new Event("change", { bubbles: true }));
}

function chosen(input) {
	// Only an upload field: it carries the texts its checks need.
	const field = input.closest(".ui-upload");
	if (!field) return;
	const list = field.querySelector(".ui-upload-chosen");
	const t = textsOf(field);
	const max = Number(input.dataset.uiMaxSize || 0);
	let problem = "";
	for (const f of input.files) {
		if (max && f.size > max) problem ||= fmt(t.tooLarge, f.name);
		if (input.accept && !fitsAccept(f.name, f.type, input.accept)) problem ||= fmt(t.wrongType, f.name);
	}
	input.setCustomValidity(problem);
	let err = field.querySelector(".ui-upload-check");
	const tokens = () => (input.getAttribute("aria-describedby") ?? "").split(/\s+/).filter(Boolean);
	if (problem) {
		if (!err) {
			err = document.createElement("p");
			err.className = "ui-field-error ui-upload-check";
			err.id = `${input.id}-check`;
			(input.closest(".ui-upload-zone") ?? input).after(err);
		}
		delete err.dataset.uiBodyTooLarge;
		const cur = tokens();
		if (!cur.includes(err.id)) input.setAttribute("aria-describedby", [...cur, err.id].join(" "));
		err.textContent = problem;
		input.setAttribute("aria-invalid", "true");
	} else if (err) {
		removeCheckError(field, input, err);
	}
	if (!list) return;
	// One more file redraws the list, and not the pictures that are there.
	const before = [...list.children];
	const drawnFor = (f) => before.find((li) => sameFile(f)(fileOf.get(li)))?.querySelector(":scope > .ui-upload-picture");
	list.replaceChildren(
		...[...input.files].map((f, i) => {
			const li = document.createElement("li");
			li.className = "ui-upload-file";
			const name = document.createElement("span");
			name.className = "ui-upload-name";
			name.textContent = `${f.name} (${size(f.size)})`;
			fileOf.set(li, f);
			const there = drawnFor(f);
			if (there) li.append(there);
			else look(li, f, t);
			const b = document.createElement("button");
			b.type = "button";
			b.className = "ui-button";
			b.dataset.variant = "ghost";
			worded(b, t.removeShort, fmt(t.remove, f.name));
			b.addEventListener("click", () => {
				put(input, [...input.files].filter((g, j) => j !== i));
				input.focus();
			});
			li.append(name, b);
			return li;
		}),
	);
	const names = [...input.files].map((f) => f.name).join(", ");
	if (names) say(field.querySelector(":scope > [role='status']"), fmt(t.chosen, names));
}

const requester = (e) => e.detail?.requestConfig?.elt ?? e.detail?.elt;
const isCombobox = (e) => Boolean(requester(e)?.matches?.("ui-combobox"));
const isGet = (e) => e.detail?.requestConfig?.verb?.toUpperCase() === "GET";
const formOf = (e) => e.detail?.elt?.form ?? e.detail?.elt?.closest?.("form") ?? e.detail?.elt;

// A body past the route's limit is a 413, which htmx doesn't swap: the
// form stays as it is, chosen files included, and its upload fields say
// why (§4.5).
function bodyTooLarge(e) {
	const form = formOf(e);
	const inputs = uploadInputs(form).filter((input) => !input.matches(":disabled") && input.files.length);
	for (const input of inputs) {
		const field = input.closest(".ui-upload");
		const t = textsOf(field);
		let err = field.querySelector(".ui-upload-check");
		if (!err) {
			err = document.createElement("p");
			err.className = "ui-field-error ui-upload-check";
			err.id = `${input.id}-check`;
			(input.closest(".ui-upload-zone") ?? input).after(err);
		}
		const cur = (input.getAttribute("aria-describedby") ?? "").split(/\s+/).filter(Boolean);
		if (!cur.includes(err.id)) input.setAttribute("aria-describedby", [...cur, err.id].join(" "));
		e.detail.uiSaid = true;
		err.dataset.uiBodyTooLarge = "";
		err.textContent = t.bodyTooLarge ?? "";
		input.setAttribute("aria-invalid", "true");
	}
	inputs[0]?.focus();
}

if (typeof document !== "undefined") {
	// First, so that whoever hears the choice finds all of the files.
	for (const type of ["input", "change"]) {
		document.addEventListener(
			type,
			(e) => {
				const input = e.target;
				if (!(input instanceof HTMLInputElement) || input.type !== "file" || !input.closest(".ui-upload")) return;
				const had = held.get(input) ?? [];
				const now = [...input.files];
				// Ours already: put, or this choice's other event.
				if (now.length === had.length && now.every((f, i) => sameFile(f)(had[i]))) return;
				// Emptied by the app's own script, not by a person.
				if (!now.length && !e.isTrusted) return void held.delete(input);
				const files = together(had, now, input.multiple);
				if (files.length === now.length) held.set(input, now);
				else hold(input, files);
			},
			true,
		);
	}

	document.addEventListener("change", (e) => {
		if (e.target instanceof HTMLInputElement && e.target.type === "file") {
			if (e.target.form) clearBodyTooLarge(e.target.form);
			chosen(e.target);
		}
	});

	// A pasted picture goes to the upload field around the focus, else to the
	// only one in sight that takes it. Text pasted into a text box is text,
	// also when a picture of it comes along.
	document.addEventListener("paste", (e) => {
		const data = e.clipboardData;
		const files = [...(data?.files ?? [])];
		if (!files.length || !(e.target instanceof Element)) return;
		const own = e.target.closest(".ui-upload");
		if (!own && e.target.closest("input, textarea, [contenteditable]") && data.types.includes("text/plain")) return;
		const takes = (input) => !input.matches(":disabled") && !input.closest("[hidden]") && files.every((f) => fitsAccept(f.name, f.type, input.accept));
		const around = [...document.querySelectorAll("dialog:modal")].at(-1) ?? document;
		const inputs = own ? [own.querySelector('input[type="file"]')] : [...around.querySelectorAll('.ui-upload input[type="file"]')].filter(takes);
		if (inputs.length !== 1 || inputs[0].matches(":disabled")) return;
		e.preventDefault();
		const input = inputs[0];
		put(input, together([...input.files], input.multiple ? files : files.slice(0, 1), input.multiple));
	});

	document.addEventListener("reset", (e) => {
		const form = e.target;
		if (!(form instanceof HTMLFormElement)) return;
		setTimeout(() => {
			if (e.defaultPrevented) return;
			for (const el of form.elements) {
				keepSync.get(el)?.();
				if (held.delete(el)) chosen(el);
			}
		}, 0);
	});

	// ui's forms are novalidate, so a custom validity blocks nothing by
	// itself: an upload that failed its check refuses the submit here, before
	// htmx or the browser sends it, and takes focus.
	document.addEventListener(
		"submit",
		(e) => {
			const form = e.target;
			if (!(form instanceof HTMLFormElement)) return;
			const bad = [...form.elements].find(
				(el) =>
					el instanceof HTMLInputElement &&
					el.type === "file" &&
					el.closest(".ui-upload") &&
					!el.matches(":disabled") &&
					el.validity.customError,
			);
			if (!bad) return;
			e.preventDefault();
			e.stopImmediatePropagation();
			bad.focus();
		},
		true,
	);

	for (const ev of ["dragenter", "dragover"]) {
		document.addEventListener(ev, (e) => {
			const input = e.target instanceof Element ? e.target.closest(".ui-upload-input") : null;
			if (input && !input.matches(":disabled")) input.closest(".ui-upload")?.setAttribute("data-ui-dragging", "");
		});
	}
	document.addEventListener("dragleave", (e) => {
		const input = e.target instanceof Element ? e.target.closest(".ui-upload-input") : null;
		// Crossing into a child isn't leaving.
		if (input && !input.contains(e.relatedTarget)) input.closest(".ui-upload")?.removeAttribute("data-ui-dragging");
	});
	document.addEventListener("drop", (e) => {
		const input = e.target instanceof Element ? e.target.closest(".ui-upload-input") : null;
		input?.closest(".ui-upload")?.removeAttribute("data-ui-dragging");
	});

	// Progress (R19): htmx:xhr:progress names the upload and the download
	// alike, so the bar listens to the request's own upload, which
	// htmx:beforeSend hands over before the body is sent.
	document.addEventListener("htmx:beforeSend", (e) => {
		if (isCombobox(e) || isGet(e)) return;
		const form = formOf(e);
		clearBodyTooLarge(form);
		const bars = uploadInputs(form)
			.filter((input) => !input.matches(":disabled") && input.files.length)
			.map((input) => input.closest(".ui-upload")?.querySelector(".ui-upload-progress"))
			.filter(Boolean);
		if (!bars.length || !e.detail.xhr?.upload) return;
		e.detail.xhr.upload.addEventListener("progress", (p) => {
			if (!p.lengthComputable || !p.total) return;
			for (const b of bars) {
				b.hidden = false;
				b.value = Math.round((100 * p.loaded) / p.total);
			}
		});
	});

	// Only a 413: a send error is as likely a network gone (review 0021).
	document.addEventListener("htmx:responseError", (e) => {
		if (!isCombobox(e) && e.detail.xhr?.status === 413) bodyTooLarge(e);
	});

	document.addEventListener("htmx:afterRequest", (e) => {
		if (isCombobox(e) || isGet(e)) return;
		const form = formOf(e);
		const bars = new Set([
			...(form?.querySelectorAll?.(".ui-upload-progress") ?? []),
			...uploadInputs(form)
				.map((input) => input.closest(".ui-upload")?.querySelector(".ui-upload-progress"))
				.filter(Boolean),
		]);
		for (const bar of bars) bar.hidden = true;
	});

	const setUp = (root) => {
		if (root?.matches?.(".ui-upload")) setUpUpload(root);
		root?.querySelectorAll?.(".ui-upload").forEach(setUpUpload);
	};
	setUp(document);
	document.addEventListener("htmx:afterSwap", (e) => setUp(e.target));
	window.addEventListener("pageshow", () => setUp(document));
}
