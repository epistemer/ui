package jstest

import (
	"os"
	"testing"

	"github.com/dop251/goja"
)

// TestTableSelection drives <ui-table>'s checkboxes in a fake DOM: a
// table's rows alone (A17), whose checkboxes belong to the form around
// them and carry no form attribute, and a page's table, whose checkboxes
// name its selection form.
func TestTableSelection(t *testing.T) {
	src, err := os.ReadFile("../../theme/js/table.js")
	if err != nil {
		t.Fatal(err)
	}
	vm := goja.New()
	const harness = `
	globalThis.CSS = { escape: (s) => String(s) };
	globalThis.document = { addEventListener() {}, querySelectorAll: () => [] };
	globalThis.window = globalThis;
	globalThis.addEventListener = () => {};
	let UI;
	globalThis.customElements = { get: () => undefined, define: (n, c) => { UI = c; } };
	globalThis.HTMLElement = class {
		constructor() { this.dataset = {}; }
		addEventListener() {}
		toggleAttribute(n, on) { this[n] = on; }
	};
	const byForm = 'input[type="checkbox"][form="toys-select"]';
	const inCell = 'td.ui-table-check > input[type="checkbox"]';
	const box = (checked) => ({ checked, matches: (s) => s.split(", ").includes(inCell) });
	function table(boxes, selectForm) {
		const el = new UI();
		el.id = "toys";
		el.dataset.uiSelected = "%d selected";
		el.all = { hidden: true, checked: false, indeterminate: false, matches: (s) => s.split(", ").includes("[data-ui-select-all]") };
		el.status = { textContent: "" };
		el.querySelector = (s) => ({
			"[data-ui-select-all]": el.all,
			".ui-table-status": el.status,
			"form[id$='-select']": selectForm ? { getAttribute: () => "toys-select" } : null,
		})[s] ?? null;
		el.querySelectorAll = (s) => (s === (selectForm ? byForm : inCell) ? boxes : []);
		el.connectedCallback();
		return el;
	}
	const state = (el) => [el.all.hidden, el.all.checked, el.all.indeterminate, el.status.textContent].join("|");
	function run(selectForm) {
		const boxes = [box(true), box(false)];
		const el = table(boxes, selectForm);
		const out = [state(el)];
		boxes[1].checked = true;
		el.handleEvent({ type: "change", target: boxes[1] });
		out.push(state(el));
		el.all.checked = false;
		el.handleEvent({ type: "change", target: el.all });
		out.push(state(el) + "|" + boxes.map((b) => b.checked));
		return out;
	}
	`
	if _, err := vm.RunString(harness + "\n" + exportKeyword.ReplaceAllString(string(src), "")); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"false|false|true|",              // one of two is ticked at first
		"false|true|false|2 selected",    // ticking the other ticks the head
		"false|false|false||false,false", // the head clears every row
	}
	for name, call := range map[string]string{"rows alone": "run(false)", "a page's table": "run(true)"} {
		v, err := vm.RunString(call)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for i, got := range v.Export().([]any) {
			if got != want[i] {
				t.Errorf("%s, step %d: %q, want %q", name, i, got, want[i])
			}
		}
	}
}

// TestTableAfterAnAction: a row gone after a row action leaves the head
// checkbox true to the rows that are left (A17: rows alone have no results to
// be swapped).
func TestTableAfterAnAction(t *testing.T) {
	src, err := os.ReadFile("../../theme/js/table.js")
	if err != nil {
		t.Fatal(err)
	}
	vm := goja.New()
	const harness = `
	const heard = {};
	globalThis.CSS = { escape: (s) => String(s) };
	let tables = [];
	globalThis.document = { addEventListener: (n, f) => (heard[n] ??= []).push(f), querySelectorAll: () => tables };
	globalThis.window = globalThis;
	globalThis.addEventListener = () => {};
	globalThis.setTimeout = (f) => { later = f; };
	let later, UI;
	globalThis.customElements = { get: () => undefined, define: (n, c) => { UI = c; } };
	globalThis.HTMLElement = class { constructor() { this.dataset = {}; } addEventListener() {} toggleAttribute() {} };
	globalThis.HTMLInputElement = class {};
	const fire = (n, e) => { for (const f of heard[n] ?? []) f(e); };
	`
	const run = `
	const el = new UI();
	el.id = "toys"; el.dataset.uiSelected = "%d selected";
	const all = { hidden: false, checked: false, indeterminate: false, matches: () => false };
	let boxes = [{ checked: true }, { checked: false }];
	el.querySelector = (s) => ({ "[data-ui-select-all]": all, ".ui-table-status": { textContent: "" } })[s] ?? null;
	el.querySelectorAll = () => boxes;
	el.connectedCallback();
	tables = [el];
	const before = all.indeterminate;
	boxes = [boxes[0]];
	fire("htmx:afterSettle", {});

	// Enter in the page size submits the form itself, once, with no button.
	let sent = 0, stopped = false;
	const size = Object.assign(new HTMLInputElement(), {
		classList: { contains: (c) => c === "ui-pagination-size-input" },
		form: { requestSubmit: (b) => { sent += b === undefined ? 1 : 100; } },
	});
	fire("keydown", { key: "Enter", target: size, preventDefault: () => { stopped = true; } });
	fire("change", { target: size });
	const once = sent;
	later();
	fire("change", { target: size });
	[before, all.indeterminate, all.checked, stopped, once, sent].join("|");
	`
	v, err := vm.RunString(harness + "\n" + exportKeyword.ReplaceAllString(string(src), "") + "\n" + run)
	if err != nil {
		t.Fatal(err)
	}
	if got := v.String(); got != "true|false|true|true|1|2" {
		t.Errorf("before, after, ticked, stopped, sent on Enter, sent on a change: %s", got)
	}
}

// Each cell gets the name of its column, which a narrow screen shows before
// its value, and the names of what a column is for the reader's hands
// aren't given. A row of none, whose one cell spans the table, gets none,
// and a table of three columns stays a table.
func TestTheRowsOfATableAsCards(t *testing.T) {
	src, err := os.ReadFile("../../theme/js/table.js")
	if err != nil {
		t.Fatal(err)
	}
	const harness = `
	globalThis.document = { addEventListener() {}, querySelectorAll: () => [] };
	globalThis.window = globalThis;
	globalThis.addEventListener = () => {};
	let UI;
	globalThis.customElements = { get: () => undefined, define: (n, c) => { UI = c; } };
	globalThis.HTMLElement = class { constructor() { this.dataset = {}; } addEventListener() {} toggleAttribute(n, on) { this[n] = on; } };
	function cards(...names) {
		const tHead = {}, tBody = {}, tFoot = {};
		const row = (parentElement, n) => ({ parentElement, cells: Array.from({ length: n }, () => ({ dataset: {} })) });
		const heads = names.map((n) => ({ textContent: " " + n + "\n", matches: () => n === "select" || n === "menu" }));
		tHead.rows = [{ cells: heads, parentElement: tHead }];
		const rows = [row(tBody, names.length), row(tBody, 1), row(tFoot, names.length)];
		const el = new UI();
		el.querySelector = (s) => (s === ".ui-table-grid" ? { tHead, rows: [tHead.rows[0], ...rows] } : null);
		el.querySelectorAll = () => [];
		el.sync();
		return el["data-ui-cards"] + " " + rows.map((r) => r.cells.map((c) => c.dataset.uiLabel ?? "-").join(",")).join(" ");
	}
	`
	vm := goja.New()
	if _, err := vm.RunString(harness + exportKeyword.ReplaceAllString(string(src), "")); err != nil {
		t.Fatal(err)
	}
	for call, want := range map[string]string{
		`cards("select", "No", "Toy", "Price", "Paid", "menu")`: "true -,No,Toy,Price,Paid,- - -,No,Toy,Price,Paid,-",
		`cards("select", "No", "Toy", "Price", "menu")`:         "false -,-,-,-,- - -,-,-,-,-",
	} {
		v, err := vm.RunString(call)
		if err != nil {
			t.Fatal(err)
		}
		if got := v.String(); got != want {
			t.Errorf("%s: %q, want %q", call, got, want)
		}
	}
}
