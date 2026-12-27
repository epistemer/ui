package jstest

import "testing"

// boxPage is enough of a document for extras.js to start, and an input in its box.
const boxPage = `
const heard = {};
const on = (n, f) => (heard[n] ??= []).push(f);
globalThis.window = globalThis;
globalThis.addEventListener = on;
globalThis.Element = class { constructor(cls) { this.cls = cls; } matches(s) { return s.split(", ").includes("." + this.cls); } closest(s) { return this.matches(s) ? this : null; } };
globalThis.HTMLElement = class extends Element { addEventListener() {} };
globalThis.HTMLInputElement = globalThis.HTMLButtonElement = globalThis.HTMLElement;
globalThis.HTMLDialogElement = class {};
globalThis.MutationObserver = class { observe() {} };
globalThis.customElements = { get: () => true, define() {} };
globalThis.CSS = { supports: () => true, escape: String };
globalThis.document = {
	readyState: "complete", documentElement: { dataset: {} }, body: null,
	addEventListener: on, querySelector: () => null, querySelectorAll: () => [], getElementById: () => null,
};
let focused = 0, kept = 0;
const input = Object.assign(new Element("ui-input"), { disabled: false, focus: () => { focused++; } });
const box = new Element("ui-input-box");
box.querySelector = () => input;
const press = (target) => { for (const f of heard.pointerdown ?? []) f({ target, preventDefault: () => { kept++; } }); return focused + " " + kept; };
`

// A press on the icon or the edge of an input's box goes to the input, as it
// looks like the input; one on the input or a button in it is theirs.
func TestThePressOnAnInputsBox(t *testing.T) {
	vm := loadWith(t, "../../theme/js/extras.js", boxPage)
	for _, c := range []struct{ js, want string }{
		{`press(input)`, "0 0"},
		{`press(new Element("ui-input-button"))`, "0 0"},
		{`press(box)`, "1 1"},
		{`input.disabled = true; press(box)`, "1 1"},
	} {
		v, err := vm.RunString(c.js)
		if err != nil {
			t.Fatalf("%s: %v", c.js, err)
		}
		if v.String() != c.want {
			t.Errorf("%s: %s, want %s", c.js, v, c.want)
		}
	}
}
