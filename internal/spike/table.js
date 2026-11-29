// <spike-table> (W0.2, w-interface.md §5): the filter dialog and the
// pager as buttons of the state form.
if (typeof HTMLElement !== "undefined") {
	class SpikeTable extends HTMLElement {
		connectedCallback() {
			const dialog = this.querySelector("dialog");
			if (!dialog) return;
			// Cancel and Esc undo: the dialog's controls go back to what was
			// submitted, so a later Search or page never sends them.
			let applied = false;
			// submit fires on the form, which holds the dialog: tell Apply
			// by its submitter.
			this.querySelector("form")?.addEventListener("submit", (e) => {
				if (!dialog.contains(e.submitter)) return;
				applied = true;
				sessionStorage.setItem("spike-refocus", this.id);
			});
			dialog.addEventListener("close", () => {
				if (applied) return;
				for (const c of dialog.querySelectorAll("input, select, textarea")) {
					if (c instanceof HTMLSelectElement) for (const o of c.options) o.selected = o.defaultSelected;
					else if (c.type === "checkbox" || c.type === "radio") c.checked = c.defaultChecked;
					else c.value = c.defaultValue;
				}
			});
			// A rejected state opens the dialog with its errors.
			if (dialog.hasAttribute("data-ui-open") && !dialog.open) dialog.showModal();
			// A changed size submits at once.
			const size = this.querySelector('input[name="size"]');
			size?.addEventListener("change", () => size.form?.requestSubmit());
			// After Apply, the swapped table puts focus back on Filters.
			if (sessionStorage.getItem("spike-refocus") === this.id) {
				sessionStorage.removeItem("spike-refocus");
				// Not now: removing the open modal dialog moves focus to the
				// body after this runs. After htmx settles, as <ui-table> does.
				document.addEventListener(
					"htmx:afterSettle",
					() => !dialog.open && document.getElementById(this.id + "-filters-open")?.focus(),
					{ once: true },
				);
			}
		}
	}
	if (!customElements.get("spike-table")) customElements.define("spike-table", SpikeTable);
}
