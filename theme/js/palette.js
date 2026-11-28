// <ui-palette> (palette-interface.md §2–§3, ADR 0015): the command palette.
// It finds a page by its name: a route without parameters opens, a view or
// an entity route stays in the box as a chip, and any other route opens its
// parameter form in the palette's dialog. It keeps the combobox's keyboard
// (rich-inputs-design.md §3.4) and its answer checks. Like every ui module
// it is loaded on its own (ADR 0006's tests run one file), so its helpers
// are its own.

const textsOf = (el) => {
	try {
		return JSON.parse(el.dataset.uiTexts || "{}");
	} catch {
		return {};
	}
};

// fmt fills the single %s or %d verb in a single pass.
const fmt = (s, arg) => String(s ?? "").replace(/%[sd]/, () => String(arg ?? ""));

// parseQuery reads what was typed without a chip: "/" asks for views, "@"
// for entity routes, anything else for every page (P6).
export function parseQuery(raw) {
	const s = String(raw ?? "");
	if (s.startsWith("/")) return { mode: "view", text: s.slice(1).trim() };
	if (s.startsWith("@")) return { mode: "entity", text: s.slice(1).trim() };
	return { mode: "all", text: s.trim() };
}

// withParam returns href with name set to value in its query, replacing any
// value it had, keeping the rest of the query and a fragment. Text is
// encoded, never pasted into the address.
export function withParam(href, name, value) {
	const s = String(href ?? "");
	const hash = s.indexOf("#");
	const frag = hash < 0 ? "" : s.slice(hash);
	const rest = hash < 0 ? s : s.slice(0, hash);
	const qi = rest.indexOf("?");
	const path = qi < 0 ? rest : rest.slice(0, qi);
	const query = qi < 0 ? "" : rest.slice(qi + 1);
	// Keys compare decoded, as URLSearchParams reads them ("+" is a space).
	const decode = (k) => {
		try {
			return decodeURIComponent(k.replace(/\+/g, " "));
		} catch {
			return k;
		}
	};
	const kept = query.split("&").filter((p) => p !== "" && decode(p.split("=")[0]) !== name);
	kept.push(`${encodeURIComponent(name)}=${encodeURIComponent(value ?? "")}`);
	return `${path}?${kept.join("&")}${frag}`;
}

const say = (status, text) => {
	if (!status) return;
	status.textContent = "";
	setTimeout(() => (status.textContent = text), 0);
};

const anchors = () =>
	typeof CSS !== "undefined" &&
	CSS.supports("position-area: block-end") &&
	!document.documentElement.hasAttribute("data-ui-no-anchor");

const editable = (el) =>
	el instanceof Element &&
	(el.matches("input, textarea, select") ||
		el.isContentEditable ||
		el.closest('[contenteditable]:not([contenteditable="false"])') !== null);

// local is href as a URL of this page's origin over http(s), or null: the
// palette fetches and opens nothing else (no javascript:, no other site).
const local = (href) => {
	try {
		const u = new URL(href, location.href);
		return u.origin === location.origin && (u.protocol === "http:" || u.protocol === "https:") ? u : null;
	} catch {
		return null;
	}
};

const go = (href) => {
	const u = local(href);
	if (u) location.assign(u.href);
};

// The data attributes an option may carry from an answer; nothing else of
// the answer's markup reaches the page.
const optionData = ["uiGo", "uiForm", "uiChipView", "uiChipSource", "uiChipGo", "uiChipParam", "value"];

if (typeof HTMLElement !== "undefined") {
	let seq = 0;

	class UIPalette extends HTMLElement {
		#up = false;
		#t = {};
		#input;
		#chipEl;
		#popup;
		#list;
		#status;
		#live;
		#dialog;
		#body;
		#chip = null; // {kind: "view", label, view} | {kind: "entity", label, source, go, param}
		#timer = 0;
		#ask = 0; // the number of the newest search; older answers are dropped
		#onSlash = null;

		connectedCallback() {
			if (this.#up) {
				if (this.#onSlash) document.addEventListener("keydown", this.#onSlash);
				return;
			}
			if (!this.dataset.uiSearch) return;
			const input = this.querySelector(".ui-palette-input");
			if (!input) return;
			this.#up = true;
			this.#t = textsOf(this);
			this.#input = input;
			this.#chipEl = this.querySelector(".ui-palette-chip");
			this.#popup = this.querySelector(".ui-palette-popup");
			this.#list = this.querySelector(".ui-palette-options");
			this.#status = this.querySelector(".ui-palette-status");
			this.#live = this.querySelector('form > [role="status"]');
			this.#dialog = this.querySelector(".ui-palette-dialog");
			this.#body = this.querySelector(".ui-palette-dialog-body");

			const id = input.id || `ui-palette-${++seq}`;
			input.id = id;
			input.setAttribute("role", "combobox");
			input.setAttribute("aria-autocomplete", "list");
			input.setAttribute("aria-expanded", "false");
			input.setAttribute("aria-controls", this.#list.id);
			if (anchors()) {
				input.style.anchorName = `--${id}`;
				this.#popup.style.positionAnchor = `--${id}`;
			}

			input.addEventListener("input", this);
			input.addEventListener("keydown", this);
			this.addEventListener("focusout", this);
			input.form?.addEventListener("submit", this);
			this.#popup.addEventListener("pointerdown", (e) => e.preventDefault());
			this.#popup.addEventListener("click", (e) => {
				const li = e.target.closest?.('[role="option"]');
				if (li) this.#choose(li);
			});
			this.#onSlash = (e) => {
				if (e.key !== "/" || e.ctrlKey || e.metaKey || e.altKey || e.defaultPrevented) return;
				// Typing anywhere, the palette's own dialog included, keeps its slash.
				if (editable(e.target) || this.#dialog?.open) return;
				e.preventDefault();
				input.focus();
			};
			document.addEventListener("keydown", this.#onSlash);
		}

		disconnectedCallback() {
			if (this.#onSlash) document.removeEventListener("keydown", this.#onSlash);
			clearTimeout(this.#timer);
			if (this.#popup?.matches(":popover-open")) this.#popup.hidePopover();
		}

		get #open() {
			return this.#popup.matches(":popover-open");
		}

		#show() {
			if (this.#open) return;
			this.#popup.showPopover();
			if (!anchors()) {
				const r = this.#input.getBoundingClientRect();
				Object.assign(this.#popup.style, {
					position: "fixed",
					margin: "0",
					inset: "auto",
					left: `${r.left}px`,
					top: `${r.bottom + 4}px`,
					width: `${r.width}px`,
				});
			}
			this.#input.setAttribute("aria-expanded", "true");
		}

		#hide() {
			if (this.#open) this.#popup.hidePopover();
			this.#input.setAttribute("aria-expanded", "false");
			this.#activate(null);
		}

		#options() {
			return [...this.#list.querySelectorAll('[role="option"]')];
		}

		#activate(li) {
			for (const o of this.#options()) o.setAttribute("aria-selected", String(o === li));
			if (li) {
				this.#input.setAttribute("aria-activedescendant", li.id);
				li.scrollIntoView?.({ block: "nearest" });
			} else this.#input.removeAttribute("aria-activedescendant");
		}

		#active() {
			return this.#options().find((o) => o.getAttribute("aria-selected") === "true") ?? null;
		}

		#move(step) {
			const opts = this.#options();
			if (!opts.length) return;
			const i = opts.indexOf(this.#active());
			const next = i < 0 ? (step > 0 ? 0 : opts.length - 1) : Math.min(opts.length - 1, Math.max(0, i + step));
			this.#activate(opts[next]);
		}

		#schedule() {
			clearTimeout(this.#timer);
			this.#timer = setTimeout(() => {
				this.#timer = 0;
				this.#search();
			}, 250);
		}

		// search asks the palette's route, or an entity chip's source, and
		// shows the answer's items. The answer must be a 200 from the link's
		// origin and path holding the expected list, as the combobox checks.
		async #search() {
			clearTimeout(this.#timer);
			this.#timer = 0;
			const chip = this.#chip;
			if (chip?.kind === "view") return this.#hide();
			let href;
			let marker;
			if (chip?.kind === "entity") {
				href = withParam(chip.source, "q", this.#input.value.trim());
				marker = "[data-ui-suggestions]";
			} else {
				const { mode, text } = parseQuery(this.#input.value);
				href = withParam(withParam(this.dataset.uiSearch, "q", text), "mode", mode);
				marker = "[data-ui-palette-items]";
			}
			const ask = ++this.#ask;
			const want = local(href);
			if (!want) return this.#fail();
			let html;
			try {
				const res = await fetch(want, { headers: { "HX-Request": "true" }, credentials: "same-origin" });
				const got = new URL(res.url || want.href, location.href);
				if (res.status !== 200 || got.origin !== want.origin || got.pathname !== want.pathname) throw new Error();
				html = await res.text();
			} catch {
				if (ask === this.#ask) this.#fail();
				return;
			}
			if (ask !== this.#ask) return;
			const doc = new DOMParser().parseFromString(html, "text/html");
			const list = doc.querySelector(marker);
			if (!list) return this.#fail();
			const more = list.querySelector(":scope > li[data-ui-more]");
			const items = [...list.querySelectorAll(':scope > li[role="option"]')];
			this.#activate(null);
			this.#list.replaceChildren(
				...items.map((src, i) => {
					const li = document.createElement("li");
					li.setAttribute("role", "option");
					li.setAttribute("aria-selected", "false");
					li.id = `${this.#input.id}-opt-${i}`;
					li.textContent = src.textContent.trim();
					for (const k of optionData) if (src.dataset[k] !== undefined) li.dataset[k] = src.dataset[k];
					return li;
				}),
			);
			let text = items.length ? fmt(this.#t.results ?? "%d", items.length) : (this.#t.none ?? "");
			if (more && this.#t.more) text += ` ${this.#t.more}`;
			this.#status.textContent = text;
			this.#list.hidden = items.length === 0;
			if (document.activeElement !== this.#input) return;
			this.#show();
			say(this.#live, text);
		}

		#fail() {
			this.#activate(null);
			this.#list.replaceChildren();
			this.#list.hidden = true;
			this.#status.textContent = this.#t.failed ?? "";
			if (document.activeElement !== this.#input) return;
			this.#show();
			say(this.#live, this.#status.textContent);
		}

		#setChip(chip) {
			clearTimeout(this.#timer);
			this.#timer = 0;
			this.#chip = chip;
			this.#ask++;
			this.#list.replaceChildren();
			this.#hide();
			this.#input.value = "";
			if (!chip) {
				this.#chipEl.hidden = true;
				this.#chipEl.replaceChildren();
				this.#input.placeholder = this.#t.placeholder ?? this.#input.placeholder;
				return;
			}
			const label = document.createElement("span");
			label.textContent = chip.label;
			const remove = document.createElement("button");
			remove.type = "button";
			remove.textContent = "×";
			remove.setAttribute("aria-label", `${this.#t.removeChip ?? "Remove"} ${chip.label}`);
			remove.addEventListener("click", () => {
				this.#setChip(null);
				this.#input.focus();
			});
			this.#chipEl.replaceChildren(label, remove);
			this.#chipEl.hidden = false;
			this.#input.placeholder =
				(chip.kind === "view" ? this.#t.placeholderView : this.#t.placeholderEntity) ?? this.#input.placeholder;
			this.#input.focus();
		}

		#choose(li) {
			const label = li.textContent.trim();
			const d = li.dataset;
			if (this.#chip?.kind === "entity" && d.value !== undefined) {
				return go(withParam(this.#chip.go, this.#chip.param, d.value));
			}
			if (d.uiGo) return go(d.uiGo);
			if (d.uiForm) return this.#openForm(d.uiForm);
			if (d.uiChipView) return this.#setChip({ kind: "view", label, view: d.uiChipView });
			if (d.uiChipSource) {
				return this.#setChip({ kind: "entity", label, source: d.uiChipSource, go: d.uiChipGo, param: d.uiChipParam });
			}
		}

		// openForm loads a route's parameter form into the dialog through
		// htmx, so its own hx-* (the GET to Go, a 422 that swaps) work there.
		// Without htmx the form's address answers a whole page.
		#openForm(href) {
			clearTimeout(this.#timer);
			this.#timer = 0;
			this.#ask++;
			this.#hide();
			const u = local(href);
			if (!u) return;
			if (!globalThis.htmx || !this.#dialog || !this.#body) return location.assign(u.href);
			globalThis.htmx.ajax("GET", u.pathname + u.search, { target: this.#body, swap: "innerHTML" }).then(() => {
				if (!this.#dialog.open) this.#dialog.showModal();
				this.#body.querySelector("input, select, textarea, button")?.focus();
			});
		}

		handleEvent(e) {
			switch (e.type) {
				case "input":
					this.#activate(null);
					this.#schedule();
					break;
				case "focusout":
					// The dialog's own focus moves are the dialog's.
					if (this.#dialog?.contains(e.target)) return;
					if (this.contains(e.relatedTarget) && !this.#dialog?.contains(e.relatedTarget)) return;
					clearTimeout(this.#timer);
					this.#ask++;
					this.#hide();
					break;
				case "submit":
					// With script the box never submits: Enter chooses.
					e.preventDefault();
					break;
				case "keydown":
					this.#key(e);
					break;
			}
		}

		#key(e) {
			const stop = () => {
				e.preventDefault();
				e.stopPropagation();
			};
			switch (e.key) {
				case "ArrowDown":
					stop();
					if (!this.#open) {
						if (this.#timer || !this.#options().length) return void this.#search();
						this.#show();
					}
					this.#move(1);
					break;
				case "ArrowUp":
					stop();
					if (!this.#open) {
						if (this.#timer || !this.#options().length) return void this.#search();
						this.#show();
					}
					this.#move(-1);
					break;
				case "Enter": {
					stop();
					const li = this.#open ? this.#active() : null;
					if (li) return this.#choose(li);
					if (this.#chip?.kind === "view") {
						go(withParam(this.#chip.view, "q", this.#input.value.trim()));
					}
					break;
				}
				case "Backspace":
					if (this.#input.value === "" && this.#chip) {
						stop();
						this.#setChip(null);
					}
					break;
				case "Escape":
					if (this.#open) {
						stop();
						this.#hide();
					} else if (this.#dialog?.open) {
						stop();
						this.#dialog.close();
					}
					break;
			}
		}
	}

	if (!customElements.get("ui-palette")) customElements.define("ui-palette", UIPalette);
}
