// Lays the page out in frames, wide and narrow, left to right and right to
// left, and writes what is wrong into #result.
"use strict";
const GAP = 24, INNER = 16, CONTROL = 40, LABEL = 4;

const seen = (el) => el.checkVisibility() && el.getBoundingClientRect().height > 0;
const near = (a, b) => Math.abs(a - b) <= 1;
const name = (el) => el.tagName.toLowerCase() + [...el.classList].map((c) => "." + c).join("");
const round = (n) => Math.round(n * 10) / 10;

// textBox is where el's first letters are, whatever the box around them.
function textBox(el) {
	const doc = el.ownerDocument, walk = doc.createTreeWalker(el, NodeFilter.SHOW_TEXT);
	for (let n = walk.nextNode(); n; n = walk.nextNode()) {
		if (!n.data.trim()) continue;
		const r = doc.createRange();
		r.selectNodeContents(n);
		return r.getBoundingClientRect(); // right to left, a space after a word is a box before it
	}
	return null;
}

function measure(doc, rtl, wide) {
	const faults = new Map(); // what: [times, where first]
	const fault = (what, where) => { const f = faults.get(what); if (f) f[0]++; else faults.set(what, [1, where]); };
	const start = (r) => (rtl ? doc.documentElement.clientWidth - r.right : r.left);
	const all = (s, in_ = doc) => [...in_.querySelectorAll(s)].filter(seen);
	const main = doc.querySelector(".ui-app-main");

	if (!all(".ui-list-fields").length || !all(".ui-form > .ui-alert").length) fault("no refused form with a list's rows to measure", "");

	const apart = (box, want) => {
		const kids = [...box.children].filter((el) => seen(el) && getComputedStyle(el).position !== "absolute");
		for (let i = 1; i < kids.length; i++) {
			const gap = kids[i].getBoundingClientRect().top - kids[i - 1].getBoundingClientRect().bottom;
			if (!near(gap, want)) fault(`${name(kids[i - 1])} then ${name(kids[i])} in ${name(box)}: ${round(gap)} px apart, want ${want}`, "");
		}
		return kids;
	};
	const kids = apart(main, GAP);
	for (const body of all(".ui-card-body", main)) apart(body, INNER);
	const edges = new Set(kids.map((el) => Math.round(start(el.getBoundingClientRect()))));
	if (edges.size > 1) fault(`the parts start at ${[...edges].join(", ")} px, want one edge`, "");

	// A control of the ordinary size is 40 px tall, whatever its text's size.
	for (const el of all(".ui-button:not([data-size]), .ui-input-box, .ui-app-nav-toggle, .ui-avatar:not([data-size]), .ui-field > .ui-input:not(textarea, [multiple], [size], [type=checkbox], [type=file])")) {
		const h = el.getBoundingClientRect().height;
		if (!near(h, CONTROL)) fault(`${name(el)} is ${round(h)} px tall, want ${CONTROL}`, "");
	}

	// Short fields stand in twos where the form is wide enough, with their
	// labels level and their inputs too, and everything else has the row.
	const level = new Set();
	let found = 0, groups = 0;
	const mark = (el) => (el.matches("[type=checkbox]") ? el.parentElement : el.closest(".ui-input-box, ui-combobox, ui-tristate") ?? el);
	for (const form of all(".ui-form, .ui-form .ui-group:not(.ui-list-item > *)")) {
		const css = getComputedStyle(form);
		const inner = form.clientWidth - parseFloat(css.paddingLeft) - parseFloat(css.paddingRight);
		const kids = [...form.children].filter((el) => seen(el) && el.localName !== "legend");
		const short = kids.filter((el) => el.matches(".ui-field:not(.ui-field-wide)"));
		const two = inner >= 2 * 336 + INNER;
		for (const el of kids) {
			const w = el.getBoundingClientRect().width, want = two && short.includes(el) ? (inner - INNER) / 2 : inner;
			if (!near(w, want)) fault(`${name(el)} is ${round(w)} px of a ${name(form)} of ${round(inner)}, want ${round(want)}`, "");
		}
		let pairs = 0;
		for (let i = 1; i < kids.length; i++) {
			const [a, b] = [kids[i - 1], kids[i]];
			if (!short.includes(a) || !short.includes(b) || !near(a.getBoundingClientRect().top, b.getBoundingClientRect().top)) continue;
			pairs++;
			if (b.querySelector(".ui-field-help") || a.querySelector(".ui-field-help")) level.add(a).add(b);
			const [x, y] = [a, b].map((el) => mark(el.querySelector("input:not([type=hidden]), select")).getBoundingClientRect());
			if (!near(x.top + x.height / 2, y.top + y.height / 2)) fault(`${name(a)} and ${name(b)} side by side: their inputs' middles are ${round(x.top + x.height / 2 - y.top - y.height / 2)} px apart`, "");
			const over = Math.max(a.getBoundingClientRect().left, b.getBoundingClientRect().left) - Math.min(a.getBoundingClientRect().right, b.getBoundingClientRect().right);
			if (!near(over, INNER)) fault(`${name(a)} and ${name(b)} side by side: ${round(over)} px between them, want ${INNER}`, "");
			i++;
		}
		if (two && short.length > 1 && !pairs) fault(`${name(form)} of ${round(inner)} px has ${short.length} short fields and no two side by side`, "");
		if (form.matches(".ui-group")) groups++;
		found += pairs;
	}
	if (wide && (!found || !groups || !level.size)) fault(`${found} pairs, ${groups} groups and ${level.size} fields beside a help text to measure`, "");

	// A label, a fieldset's legend too, is as far above what it names, and in
	// line with it.
	for (const label of all(":is(.ui-field, .ui-list) > :is(.ui-field-label, legend)")) {
		if (getComputedStyle(label).position === "absolute") continue; // for a screen reader
		let next = label.nextElementSibling;
		while (next && (!seen(next) || getComputedStyle(next).position === "absolute")) next = next.nextElementSibling;
		if (!next) continue;
		const l = label.getBoundingClientRect(), n = next.getBoundingClientRect(), what = `${name(label)} of ${name(label.parentElement)}`;
		// Beside a field with a help text, an input is lower, to stand level.
		if (!level.has(label.parentElement) && !near(n.top - l.bottom, LABEL)) fault(`${what}: ${round(n.top - l.bottom)} px above ${name(next)}, want ${LABEL}`, "");
		if (!near(start(textBox(label)), start(n))) fault(`${what}: starts at ${round(start(textBox(label)))} px, and ${name(next)} at ${round(start(n))}`, "");
	}

	// A control is no wider than its field, where it would lie over the next one.
	// A browser's own width for an input follows its font: a wide one stands in
	// for any.
	for (const el of all(".ui-field > input.ui-input:not([type=checkbox], [type=file])")) {
		el.size = 60;
		const c = el.getBoundingClientRect(), f = el.parentElement.getBoundingClientRect();
		if (c.left < f.left - 1 || c.right > f.right + 1) fault(`${name(el)} is ${round(c.width)} px wide in a field of ${round(f.width)}`, "");
	}

	// What belongs to an input is inside the box that looks like it, and the
	// text starts after it.
	for (const box of all(".ui-input-box, .ui-palette-form, .ui-table-search, .ui-field:has([data-ui-reveal]) :has(> [data-ui-reveal])")) {
		const input = box.querySelector(":scope > .ui-input"), b = box.getBoundingClientRect(), i = input.getBoundingClientRect();
		const edge = getComputedStyle(box).borderTopWidth !== "0px" ? 1 : 0;
		if (!edge || getComputedStyle(input).borderTopWidth !== "0px") fault(`${name(box)}: the input draws the edge, and not the box around it and its icon`, "");
		for (const el of all(":scope > :is(.ui-icon, button)", box)) {
			const r = el.getBoundingClientRect();
			if (r.left < b.left - 1 || r.right > b.right + 1 || r.top < b.top - 1 || r.bottom > b.bottom + 1) fault(`${name(el)} stands out of ${name(box)}`, "");
			const text = getComputedStyle(input).color !== "rgba(0, 0, 0, 0)"; // the page search is its icon alone on a phone
			if (text && r.right > i.left + 1 && r.left < i.right - 1) fault(`${name(el)} lies over the text of ${name(box)}`, "");
		}
	}

	// A card's title, a table's name and its first column start in one line.
	const texts = new Set(all(".ui-card-header > :is(h2, h3), .ui-table-grid caption, .ui-table-grid th:first-child", main).map(textBox).filter((r) => r && r.width > 1).map((r) => Math.round(start(r))));
	if (texts.size && Math.max(...texts) - Math.min(...texts) > 2) fault(`titles, captions and first columns start at ${[...texts].join(", ")} px, want one line`, "");

	const root = doc.documentElement;
	if (root.scrollWidth > root.clientWidth) fault(`the page is ${root.scrollWidth} px wide in ${root.clientWidth}`, "");
	const shell = doc.querySelector(".ui-app-bar"), bar = shell.getBoundingClientRect();
	if (bar.top !== 0 || bar.width !== root.clientWidth) fault(`the bar is ${round(bar.width)} of ${root.clientWidth} px, ${bar.top} from the top: want the page's edges`, "");
	if (wide) {
		const p = doc.querySelector(".ui-palette-form").getBoundingClientRect();
		if (p.width < bar.width / 2) fault(`the page search is ${round(p.width)} px of a bar of ${round(bar.width)}`, "");
	}

	// What stands in the bar stands apart, all of it, and icons are as tall as they are wide.
	const held = [...shell.children].flatMap((el) => (el.matches(".ui-app-bar-end") ? [...el.children] : [el])).filter(seen);
	for (const [n, el] of held.entries()) {
		const r = el.getBoundingClientRect();
		if (r.left < bar.left - 1 || r.right > bar.right + 1) fault(`${name(el)} stands out of the bar`, "");
		for (const other of held.slice(n + 1)) {
			const o = other.getBoundingClientRect();
			if (r.right > o.left + 1 && r.left < o.right - 1) fault(`${name(el)} lies over ${name(other)} in the bar`, "");
		}
		for (const icon of all(".ui-icon", el)) {
			const i = icon.getBoundingClientRect();
			if (i.width < INNER || !near(i.width, i.height)) fault(`an icon of ${name(el)} is ${round(i.width)} by ${round(i.height)} px`, "");
		}
		// What a button holds stands in it, and the button of a menu says which.
		for (const button of [el, ...all(".ui-button", el)].filter((b) => b.matches(".ui-button"))) {
			if (button.scrollWidth > button.clientWidth + 1) fault(`${name(button)} of ${name(el)} holds ${button.scrollWidth} px in ${button.clientWidth}`, "");
		}
		if (el.matches(".ui-menu") && el.textContent.includes("Go") && textBox(el).width < INNER) fault("a menu in the bar doesn't say what it opens", "");
		// What is in the bar fits there.
		for (const form of all(".ui-palette-form", el)) if (form.getBoundingClientRect().width > r.width + 1) fault(`the page search is ${round(form.getBoundingClientRect().width)} px in ${round(r.width)}`, "");
	}

	// Closed on a narrow screen, the page search is its icon, with its input all over it. The
	// fields that its dialog gets are as any other dialog's.
	const search = doc.querySelector(".ui-palette-form"), typed = search.querySelector(":scope > .ui-input");
	if (getComputedStyle(typed).color === "rgba(0, 0, 0, 0)") {
		const s = search.getBoundingClientRect(), i = typed.getBoundingClientRect();
		if (s.width > CONTROL + 1 || i.width < s.width - 3 || i.height < s.height - 3) fault(`the closed page search is ${round(s.width)} px wide, and its input ${round(i.width)} by ${round(i.height)}`, "");
	}
	const asked = doc.querySelector(".ui-palette-dialog"), field = doc.createElement("input");
	field.className = "ui-input";
	asked.querySelector(".ui-palette-dialog-body").append(field);
	asked.showModal();
	field.blur();
	const look = getComputedStyle(field);
	if (look.position !== "static" || look.color === "rgba(0, 0, 0, 0)") fault(`a field in the page search's dialog is ${look.position}, and its text ${look.color}`, "");
	asked.close();
	field.remove();

	// Actions leave the page's title its room.
	const title = doc.querySelector(".ui-page-heading").getBoundingClientRect().width;
	if (title < 240) fault(`the page's title has ${round(title)} px, want 240`, "");

	// A dialog holds its fields: opened, it doesn't scroll sideways.
	const dialog = doc.querySelector(".ui-table-dialog");
	dialog.showModal();
	for (const el of [dialog, ...all("*", dialog)]) {
		if (el.scrollWidth > el.clientWidth + 1 && /auto|scroll/.test(getComputedStyle(el).overflowX)) fault(`${name(el)} scrolls sideways: ${el.scrollWidth} in ${el.clientWidth}`, "");
	}
	dialog.close();
	return faults;
}

const page = JSON.parse(document.getElementById("page").textContent);
const frames = [];
for (const width of [1440, 900, 768, 390]) for (const dir of ["ltr", "rtl"]) frames.push({ width, dir });
Promise.all(frames.map(({ width, dir }) => new Promise((done) => {
	const f = document.createElement("iframe");
	f.style = `inline-size: ${width}px; block-size: 900px; border: 0`;
	f.srcdoc = page.replace("<html ", `<html dir="${dir}" `);
	f.onload = () => {
		const lines = [];
		try {
			for (const [what, [times]] of measure.call(f.contentWindow, f.contentDocument, dir === "rtl", width > 1000)) lines.push(`${width} ${dir}: ${what}${times > 1 ? ` (${times} times)` : ""}`);
		} catch (e) {
			lines.push(`${width} ${dir}: ${e}`);
		}
		// Kept with #show, for a person to look at.
		if (location.hash !== "#show") f.remove();
		done(lines);
	};
	document.body.append(f);
}))).then((all) => {
	const lines = all.flat(), most = 60; // one missing rule fails every pair
	if (lines.length > most) lines.splice(most, lines.length, `and ${lines.length - most} more`);
	document.getElementById("result").textContent = lines.join("\n") || "ok";
});
