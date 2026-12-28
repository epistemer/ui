// <ui-calendar> (rich-inputs-interface.md §12, A35): a date is typed, or chosen
// in a calendar of ui's own, in the page's language. The input stays the field:
// it holds and sends 2006-01-02, which is also how a page writes a date. Without
// the script, and where a finger is the pointer, the browser's own date input
// does it all.

import { day, langOf, monthsOf, parts, plus, plusMonths, readDate, real, says, writeDate } from "./dates.js";
import { anchors, textsOf } from "./listbox.js";

// The week's first day, 0 for Sunday: the region's, or Monday where the browser
// doesn't know.
const weekStart = (lang) => {
	try {
		const l = new Intl.Locale(lang ?? navigator.language);
		return ((l.getWeekInfo?.() ?? l.weekInfo)?.firstDay ?? 1) % 7;
	} catch {
		return 1;
	}
};
const today = () => {
	const t = new Date();
	return day(t.getFullYear(), t.getMonth() + 1, t.getDate());
};

const make = (tag, attrs, ...children) => {
	const el = document.createElement(tag);
	for (const [k, v] of Object.entries(attrs)) if (v !== undefined) el.setAttribute(k, v);
	el.append(...children);
	return el;
};

let seq = 0;

class UICalendar extends HTMLElement {
	#input;
	#button;
	#popup;
	#grid;
	#month;
	#year;
	#at = null; // the day that the arrows are at
	#lang;
	#drawing = false; // the day with the focus is about to be another
	#t = {};

	connectedCallback() {
		if (this.#input) return;
		const input = this.querySelector(':scope > input[type="date"]');
		// A finger has a better calendar in the browser's own.
		if (!input || globalThis.matchMedia?.("(pointer: coarse)").matches) return;
		this.#t = textsOf(this);
		const text = input.value || input.getAttribute("value") || "";
		input.type = "text";
		input.setAttribute("data-ui-date", "");
		input.setAttribute("dir", "ltr");
		input.setAttribute("autocomplete", input.getAttribute("autocomplete") ?? "off");
		input.setAttribute("inputmode", "numeric");
		input.setAttribute("placeholder", this.#t.format ?? "");
		input.setAttribute("role", "combobox");
		input.setAttribute("aria-haspopup", "dialog");
		input.setAttribute("aria-expanded", "false");
		input.value = text;
		input.id ||= `ui-calendar-${++seq}`;
		this.#input = input;
		this.#button = this.querySelector(":scope > button");
		this.#button.hidden = false;

		// Before anybody hears of a change: the text as a page writes it.
		this.addEventListener("change", (e) => e.target === input && this.#tidy(), true);
		input.addEventListener("click", () => this.#show());
		input.addEventListener("input", () => this.#open && this.#follow());
		this.addEventListener("keydown", (e) => this.#key(e));
		this.addEventListener("focusout", (e) => {
			// A window that loses the focus ends nothing.
			if (!this.#drawing && !this.contains(e.relatedTarget) && !(e.relatedTarget === null && this.contains(document.activeElement))) this.#hide();
		});
		// The focus stays in the input, and leaves it for a day only by the keyboard.
		this.#button.addEventListener("mousedown", (e) => e.preventDefault());
		this.#button.addEventListener("click", () => {
			if (this.#open) return this.#hide();
			input.focus();
			this.#show();
		});
	}

	disconnectedCallback() {
		if (this.#open) this.#popup.hidePopover();
	}

	get #open() {
		return Boolean(this.#popup?.matches(":popover-open"));
	}

	#off() {
		return this.#input.matches(":disabled") || this.#input.readOnly;
	}

	#read() {
		return readDate(this.#input.value, monthsOf(this));
	}

	#tidy() {
		const t = this.#read();
		if (t) this.#input.value = writeDate(t);
	}

	#limit(name) {
		const v = this.#input.getAttribute(name);
		return v ? readDate(v) : null;
	}

	#fits(t) {
		const min = this.#limit("min"), max = this.#limit("max");
		return !(min && t < min) && !(max && t > max);
	}

	#show() {
		if (this.#open || this.#off()) return;
		this.#lang = langOf(this);
		this.#build();
		this.#follow();
		this.#popup.showPopover();
		if (!anchors()) this.#place();
		this.#input.setAttribute("aria-expanded", "true");
	}

	#hide() {
		if (!this.#open) return;
		this.#popup.hidePopover();
		this.#input.setAttribute("aria-expanded", "false");
	}

	// Without anchor positioning: under the input, or over it, in the viewport.
	#place() {
		const r = this.getBoundingClientRect(), p = this.#popup, { offsetWidth: w, offsetHeight: h } = p;
		const start = getComputedStyle(this).direction === "rtl" ? r.right - w : r.left;
		const over = r.bottom + h + 4 > innerHeight && r.top - h - 4 > 0;
		Object.assign(p.style, { position: "fixed", margin: "0", inset: "auto", left: `${Math.max(4, Math.min(start, innerWidth - w - 4))}px`, top: `${over ? r.top - h - 4 : r.bottom + 4}px` });
	}

	// follow shows the typed day, or today's month.
	#follow() {
		this.#draw(this.#read() ?? this.#near(today()));
	}

	// near is the closest day to t that may be chosen.
	#near(t) {
		const min = this.#limit("min"), max = this.#limit("max");
		return min && t < min ? min : max && t > max ? max : t;
	}

	#build() {
		if (this.#popup) return;
		const id = this.#input.id, t = this.#t;
		const [start, end] = this.querySelector(":scope > template").content.children;
		const step = (label, icon, n) => {
			const b = make("button", { type: "button", class: "ui-input-button", "aria-label": label }, icon.cloneNode(true));
			b.addEventListener("click", () => this.#draw(plusMonths(this.#at, n)));
			return b;
		};
		const pick = (label) => {
			const s = make("select", { class: "ui-input", "aria-label": label });
			s.addEventListener("change", (e) => {
				e.stopPropagation(); // the field's value is as it was
				const [y, m] = parts(this.#at);
				this.#draw(plusMonths(this.#at, (+this.#year.value - y) * 12 + +this.#month.value - m));
			});
			s.addEventListener("input", (e) => e.stopPropagation());
			return s;
		};
		const name = says(this.#lang, { month: "long" });
		this.#month = pick(t.month);
		for (let m = 1; m <= 12; m++) this.#month.append(make("option", { value: m }, name(day(2024, m, 1))));
		this.#year = pick(t.year);
		const long = says(this.#lang, { weekday: "long" }), short = says(this.#lang, { weekday: "short" }), narrow = says(this.#lang, { weekday: "narrow" });
		const first = weekStart(this.#lang), heads = make("tr", {});
		for (let i = 0; i < 7; i++) {
			const d = day(2023, 1, 1 + first + i); // the first of 2023 is a Sunday
			heads.append(make("th", { scope: "col", abbr: long(d) }, short(d).length > 3 ? narrow(d) : short(d)));
		}
		this.#grid = make("table", { class: "ui-calendar-days", role: "grid" }, make("thead", {}, heads), make("tbody", {}));
		this.#grid.addEventListener("click", (e) => {
			const d = e.target.closest("td[data-day]");
			if (d) this.#choose(d);
		});
		const now = make("button", { type: "button", class: "ui-button", "data-variant": "ghost", "data-size": "s" }, t.today ?? "");
		now.addEventListener("click", () => this.#fits(today()) && this.#commit(writeDate(today())));
		const none = make("button", { type: "button", class: "ui-button", "data-variant": "ghost", "data-tone": "neutral", "data-size": "s" }, t.clear ?? "");
		none.addEventListener("click", () => this.#commit(""));
		if (!this.#fits(today())) now.disabled = true;
		const foot = make("div", { class: "ui-calendar-foot" }, now);
		if (!this.#input.required) foot.append(none);
		this.#popup = make("div", { class: "ui-calendar-popup", popover: "manual", role: "dialog", id: `${id}-calendar`, "aria-label": t.open }, make("div", { class: "ui-calendar-head" }, step(t.previous, start, -1), this.#month, this.#year, step(t.next, end, 1)), this.#grid, foot);
		// A press on what takes no focus leaves it in the input.
		this.#popup.addEventListener("mousedown", (e) => e.target.closest("select") || e.preventDefault());
		this.#input.setAttribute("aria-controls", this.#popup.id);
		this.append(this.#popup);
		if (anchors()) {
			this.style.anchorName = `--${id}`;
			this.#popup.style.positionAnchor = `--${id}`;
		}
	}

	// draw shows the month that t is in, with t as the day that the arrows are at.
	#draw(t) {
		if (!t || !real(...parts(t))) return;
		const focused = this.#grid.contains(document.activeElement);
		this.#at = t;
		const [y, m] = parts(t), chosen = this.#read(), now = today();
		this.#month.value = String(m);
		this.#years(y);
		this.#grid.setAttribute("aria-label", says(this.#lang, { month: "long", year: "numeric" })(t));
		const full = says(this.#lang, { dateStyle: "full" });
		let d = day(y, m, 1);
		d = plus(d, -((d.getUTCDay() - weekStart(this.#lang) + 7) % 7));
		const rows = [];
		// Always six weeks, so that nothing moves under the pointer.
		for (let w = 0; w < 6; w++) {
			const row = make("tr", {});
			for (let i = 0; i < 7; i++, d = plus(d, 1)) {
				const cell = make("td", { role: "gridcell", "data-day": writeDate(d), "aria-label": full(d), "aria-selected": String(+d === +(chosen ?? NaN)), tabindex: +d === +t ? "0" : "-1" }, String(parts(d)[2]));
				if (+d === +now) cell.setAttribute("aria-current", "date");
				if (parts(d)[1] !== m) cell.setAttribute("data-ui-other", "");
				if (!this.#fits(d)) cell.setAttribute("aria-disabled", "true");
				row.append(cell);
			}
			rows.push(row);
		}
		this.#drawing = true;
		this.#grid.querySelector("tbody").replaceChildren(...rows);
		if (focused) this.#enter();
		this.#drawing = false;
	}

	// years are those that may be chosen, or a hundred back and fifty on, and the
	// one shown.
	#years(y) {
		const now = parts(today())[0];
		const min = parts(this.#limit("min") ?? day(now - 100, 1, 1))[0], max = parts(this.#limit("max") ?? day(now + 50, 1, 1))[0];
		if (!this.#year.querySelector(`option[value="${y}"]`)) {
			const all = [];
			for (let n = Math.min(min, y); n <= Math.max(max, y, min); n++) all.push(make("option", { value: n }, String(n)));
			this.#year.replaceChildren(...all);
		}
		this.#year.value = String(y);
	}

	#enter() {
		this.#grid.querySelector('td[tabindex="0"]')?.focus();
	}

	#choose(cell) {
		if (cell.getAttribute("aria-disabled") !== "true") this.#commit(cell.dataset.day);
	}

	#commit(value) {
		const changed = this.#input.value !== value;
		this.#input.focus();
		this.#hide();
		if (!changed) return;
		this.#input.value = value;
		for (const type of ["input", "change"]) this.#input.dispatchEvent(new Event(type, { bubbles: true }));
	}

	#key(e) {
		if (e.key === "Escape" && this.#open) {
			// And not the dialog that the form may be in.
			e.preventDefault();
			e.stopPropagation();
			this.#input.focus();
			this.#hide();
			return;
		}
		if (e.target === this.#input) {
			if (e.key === "ArrowDown" && !e.ctrlKey && !e.metaKey) {
				e.preventDefault();
				this.#show();
				if (this.#open) this.#enter();
			} else if (e.key === "Tab" || e.key === "Enter") this.#hide(); // on to the next field, or sent
			return;
		}
		const cell = e.target.closest?.("td[data-day]");
		if (!cell || e.ctrlKey || e.metaKey || e.altKey) return;
		const back = getComputedStyle(this).direction === "rtl" ? 1 : -1, t = this.#at;
		const inWeek = (t.getUTCDay() - weekStart(this.#lang) + 7) % 7;
		const to = {
			ArrowLeft: () => plus(t, back),
			ArrowRight: () => plus(t, -back),
			ArrowUp: () => plus(t, -7),
			ArrowDown: () => plus(t, 7),
			Home: () => plus(t, -inWeek),
			End: () => plus(t, 6 - inWeek),
			PageUp: () => plusMonths(t, e.shiftKey ? -12 : -1),
			PageDown: () => plusMonths(t, e.shiftKey ? 12 : 1),
		}[e.key];
		if (to) this.#draw(to());
		else if (e.key === "Enter" || e.key === " ") this.#choose(cell);
		else return;
		e.preventDefault();
	}
}

if (globalThis.customElements && !customElements.get("ui-calendar")) customElements.define("ui-calendar", UICalendar);
