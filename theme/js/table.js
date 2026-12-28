// Tables (server-state-interface.md §7): <ui-table>, the state requests,
// and Reply's refresh.

// <ui-table>: the header checkbox, the count of checked rows, the filter
// dialog (A11 §5), and the status, focus, busy state and address around a
// swap of its results.
// The id that had focus when a table's state request left, by table: a
// state form's answer replaces the whole table, element and all.
const focusBefore = new Map();

// A state request targets the table or its results; a row's or a bulk
// action's doesn't.
const isState = (table, target) => target === table || target?.matches?.(".ui-table-results");

class UITable extends HTMLElement {
	#results = null;

	connectedCallback() {
		this.addEventListener("change", this);
		this.addEventListener("htmx:beforeRequest", this);
		this.addEventListener("htmx:afterRequest", this);
		// A table swapped in whole settles like new results.
		this.#results = focusBefore.has(this.id) ? null : this.querySelector(".ui-table-results");
		this.sync();
		this.#filters();
	}

	// The filter dialog. Closed without Apply (Cancel, Esc), its controls go
	// back to what was submitted, so a later Search or page never sends a
	// cancelled filter: native controls to their defaults, then ui's own
	// elements by ui-restore. Opened at once when it holds an error.
	#filters() {
		const dialog = this.querySelector(`dialog#${CSS.escape(this.id)}-filters`);
		if (!dialog) return;
		let applied = false;
		// submit fires on the form that holds the dialog: Apply is a submitter
		// inside it.
		dialog.closest("form")?.addEventListener("submit", (e) => {
			if (dialog.contains(e.submitter)) applied = true;
		});
		// Watched through the open attribute, as actions.js watches its
		// dialog: the close event waits for rendering, which a hidden page
		// doesn't do. Apply replaces the dialog while it is open.
		new MutationObserver(() => {
			if (dialog.open) {
				applied = false; // opened again: a failed Apply no longer counts
				return;
			}
			// A dialog the script opened (an error) has no opener to return
			// focus to: it goes to the Filters button.
			const a = document.activeElement;
			if (this.isConnected && (!a || a === document.body)) document.getElementById(this.id + "-filters-open")?.focus();
			if (applied) return;
			for (const c of dialog.querySelectorAll("input, select, textarea")) {
				if (c instanceof HTMLSelectElement) for (const o of c.options) o.selected = o.defaultSelected;
				else if (c.type === "checkbox" || c.type === "radio") c.checked = c.defaultChecked;
				else if (c.type !== "hidden") c.value = c.defaultValue;
			}
			for (const el of dialog.querySelectorAll("ui-combobox, ui-tristate, .ui-choices")) el.dispatchEvent(new Event("ui-restore"));
		}).observe(dialog, { attributes: true, attributeFilter: ["open"] });
		// Focus goes to its first error once htmx has settled (settled()):
		// htmx refocuses, by id, what had focus before the swap.
		if (dialog.hasAttribute("data-ui-open") && !dialog.open) dialog.showModal();
	}

	// The selection form's id, by attribute: its checkboxes are form
	// controls of it, and a named control could shadow a form's property.
	get #select() {
		return this.querySelector("form[id$='-select']")?.getAttribute("id");
	}

	#rows() {
		const sel = this.#select;
		if (sel) return [...this.querySelectorAll(`input[type="checkbox"][form="${CSS.escape(sel)}"]`)];
		// Rows alone (A17): the checkboxes belong to the form around them.
		return [...this.querySelectorAll('td.ui-table-check > input[type="checkbox"]')];
	}

	// On a narrow screen a row is a card (A30), whose lines have the
	// column's name before the value: each cell gets the name of its column.
	// A table of few columns fits, and stays one.
	#cards() {
		const grid = this.querySelector(".ui-table-grid");
		const heads = [...(grid?.tHead?.rows[0]?.cells ?? [])].map((h) => (h.matches(".ui-table-check, .ui-table-actions") ? "" : h.textContent.trim()));
		const few = heads.filter((h) => h).length <= 3;
		this.toggleAttribute("data-ui-cards", !few);
		if (few) return;
		for (const row of grid.rows) {
			if (row.parentElement === grid.tHead || row.cells.length !== heads.length) continue; // no row of none
			heads.forEach((h, i) => h && (row.cells[i].dataset.uiLabel = h));
		}
	}

	sync() {
		this.#cards();
		const all = this.querySelector("[data-ui-select-all]");
		if (all) all.hidden = false;
		this.#update(false);
	}

	#update(say) {
		const rows = this.#rows();
		const checked = rows.filter((r) => r.checked).length;
		const all = this.querySelector("[data-ui-select-all]");
		if (all) {
			all.checked = rows.length > 0 && checked === rows.length;
			all.indeterminate = checked > 0 && checked < rows.length;
		}
		if (say) this.#say(checked ? (this.dataset.uiSelected ?? "%d").replace("%d", String(checked)) : "");
	}

	#say(text) {
		const status = this.querySelector(".ui-table-status");
		if (status) status.textContent = text;
	}

	// After a swap. An outerHTML swap settles on the old, detached
	// element, so the document hears it and each table checks whether its
	// results are new.
	settled() {
		const results = this.querySelector(".ui-table-results");
		if (results === this.#results) {
			this.sync(); // a row may have gone or been replaced
			return;
		}
		this.#results = results;
		results?.removeAttribute("aria-busy");
		this.sync();
		if (results) this.#say(results.dataset.uiStatus ?? "");
		const id = focusBefore.get(this.id);
		focusBefore.delete(this.id);
		// The pushed address is the request's, with empty parameters and
		// size.was; the clean one is the results' (A11 §5). Replaced, so the
		// push stays and Back still steps through the table's states.
		const clean = results?.dataset.uiUrl;
		if (id !== undefined && clean && clean !== location.pathname + location.search) {
			const u = new URL(clean, location.href);
			if (u.origin === location.origin && u.pathname === location.pathname) history.replaceState(history.state, "", u.pathname + u.search + location.hash);
		}
		// A rejected state reopened the filter dialog: focus its first error,
		// a control marked invalid or the first control of a group whose
		// error shows (a range's).
		const dialog = this.querySelector(`dialog#${CSS.escape(this.id)}-filters[data-ui-open]`);
		if (dialog?.open) {
			const errorOf = (el) =>
				el.getAttribute("aria-describedby")
					.split(/\s+/)
					.some((id) => id.endsWith("-error") && document.getElementById(id)?.textContent.trim());
			const described = [...dialog.querySelectorAll("[aria-describedby]")].find(errorOf);
			const target =
				dialog.querySelector('[aria-invalid="true"]') ??
				(described?.matches("input, select, textarea") ? described : described?.querySelector("input, select, textarea"));
			target?.focus();
			return;
		}
		const active = document.activeElement;
		const lost = !active || active === document.body || !!active.closest?.("dialog:not([open])");
		if (id === undefined || !lost) return;
		// The control used, by id; gone, the scroll region, else the search.
		const back = (id && document.getElementById(id)) || this.querySelector(".ui-table-scroll") || this.querySelector('input[type="search"]');
		back?.focus();
	}

	handleEvent(e) {
		switch (e.type) {
			case "change":
				if (e.target.matches?.("[data-ui-select-all]")) {
					for (const r of this.#rows()) r.checked = e.target.checked;
				}
				if (e.target.matches?.('[data-ui-select-all], td.ui-table-check > input[type="checkbox"]')) this.#update(true);
				break;
			case "htmx:beforeRequest": {
				if (!isState(this, e.detail.target)) break;
				let a = document.activeElement;
				// From inside the filter dialog (Apply), focus comes back to the
				// Filters button: the dialog is closed after the swap.
				if (a?.closest?.("dialog")) a = document.getElementById(this.id + "-filters-open") ?? a;
				focusBefore.set(this.id, a && this.contains(a) ? a.id : "");
				this.querySelector(".ui-table-results")?.setAttribute("aria-busy", "true");
				break;
			}
			case "htmx:afterRequest":
				// A failed request never settles.
				if (isState(this, e.detail.target) && !e.detail.successful) {
					this.querySelector(".ui-table-results")?.removeAttribute("aria-busy");
					focusBefore.delete(this.id);
				}
				break;
		}
	}
}

if (!customElements.get("ui-table")) customElements.define("ui-table", UITable);

document.addEventListener("htmx:afterSettle", () => {
	for (const t of document.querySelectorAll("ui-table")) t.settled?.();
});

// A GET from a table's state controls (the requests that target the table
// or its results) takes the table's own parameters from the control and
// every other one from the live address, which another table may have
// changed since this one rendered. Empty parameters are dropped.
document.addEventListener("htmx:configRequest", (e) => {
	const table = e.detail.elt.closest?.("ui-table");
	if (e.detail.verb !== "get" || !table) return;
	if (!isState(table, e.detail.target)) return;
	const own = new Set((table.dataset.uiOwn ?? "").split(" ").filter(Boolean));
	const url = new URL(e.detail.path, location.href);
	for (const k of [...url.searchParams.keys()]) {
		if (!own.has(k) || url.searchParams.getAll(k).every((v) => v === "")) url.searchParams.delete(k);
	}
	for (const [k, v] of new URLSearchParams(location.search)) {
		if (!own.has(k)) url.searchParams.append(k, v);
	}
	const p = e.detail.parameters;
	for (const k of [...p.keys()]) {
		if (!own.has(k) || p.getAll(k).every((v) => v === "")) p.delete(k);
	}
	e.detail.path = url.pathname + url.search;
});

// Reply's refresh: the table's results reload at their current address.
document.addEventListener("ui-table-refresh", (e) => {
	const id = e.detail?.id;
	const results = id && document.getElementById(id + "-results");
	if (!results?.dataset.uiUrl) return;
	htmx.ajax("GET", results.dataset.uiUrl, { target: "#" + results.id, select: "#" + results.id, swap: "outerHTML" });
});

// A changed page size submits the state form at once (A11 §5): no
// submitter, so it goes to page 1, as size.was also tells the server.
// Enter submits the same way, and its change doesn't submit again: left to
// the browser it would press the form's first button, which is Search only
// on a table that searches.
const sized = (el) => el instanceof HTMLInputElement && el.classList.contains("ui-pagination-size-input");
let entered = null;
document.addEventListener("keydown", (e) => {
	if (e.key !== "Enter" || !sized(e.target)) return;
	e.preventDefault();
	entered = e.target; // a change it causes follows in this task
	setTimeout(() => (entered = null), 0);
	e.target.form?.requestSubmit();
});
document.addEventListener("change", (e) => {
	if (!sized(e.target)) return;
	if (entered === e.target) {
		entered = null;
		return;
	}
	e.target.form?.requestSubmit();
});
