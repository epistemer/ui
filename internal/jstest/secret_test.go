package jstest

import "testing"

// secretPage is a fake DOM holding one <ui-secret> as the server writes it,
// a clipboard that answers when the test says so, and timers the test runs.
const secretPage = `
const timers = new Map();
let timerSeq = 0;
globalThis.setTimeout = (fn, ms) => { timers.set(++timerSeq, { fn, ms }); return timerSeq; };
globalThis.clearTimeout = (id) => { timers.delete(id); };
// tick runs the timers due within ms, once.
function tick(ms) { for (const [id, t] of [...timers]) if (t.ms <= ms) { timers.delete(id); t.fn(); } }

globalThis.HTMLElement = class {
	constructor() { this.dataset = {}; this.listeners = []; }
	addEventListener(type, l) { this.listeners.push(l); }
	click(target) { for (const l of this.listeners) l.handleEvent({ type: "click", target }); }
};
let UI;
globalThis.customElements = { get: () => undefined, define: (name, c) => { UI = c; } };

let selected = null;
globalThis.getSelection = () => ({ selectAllChildren: (el) => { selected = el; } });

const asked = []; // what was given to the clipboard, with its answers
const clipboard = { writeText: (text) => new Promise((ok, no) => asked.push({ text, ok, no })) };
globalThis.navigator = { clipboard };

const VALUE = " toy-<9Qm> & 4tV\n b7X  ";
let el, value, button, word, status, hiddenClass;
function page() {
	value = { textContent: VALUE };
	word = { textContent: "Copy" };
	button = { hidden: true, closest: (s) => (s === "[data-ui-copy]" ? button : null) };
	hiddenClass = true;
	status = { textContent: "", classList: { add: () => { hiddenClass = true; }, remove: () => { hiddenClass = false; } } };
	el = new UI();
	el.dataset.uiTexts = JSON.stringify({ copy: "Copy", copied: "Copied", selected: "Not copied" });
	el.querySelector = (s) => ({
		".ui-secret-value": value,
		".ui-secret-status": status,
		"[data-ui-copy]": button,
		"[data-ui-copy] > span": word,
	})[s];
}
const state = () => [word.textContent, status.textContent, hiddenClass ? "unseen" : "seen", selected === value ? "selected" : ""].join("|");
`

func secret(t *testing.T) (run func(js, want string)) {
	t.Helper()
	vm := loadWith(t, "../../theme/js/secret.js", secretPage)
	return func(js, want string) {
		t.Helper()
		v, err := vm.RunString(js)
		if err != nil {
			t.Fatalf("%s: %v", js, err)
		}
		if want != "" && v.String() != want {
			t.Errorf("%s: %q, want %q", js, v, want)
		}
	}
}

func TestSecretCopies(t *testing.T) {
	run := secret(t)
	run(`page(); button.hidden`, "true") // as served: no button
	run(`el.connectedCallback(); button.hidden`, "false")
	run(`el.click({ closest: () => null }); asked.length`, "0") // a click beside the button

	run(`el.click(button); asked.length`, "1")
	run(`asked[0].text === VALUE`, "true") // as it is, white space too
	run(`tick(0); state()`, "Copy||unseen|")
	run(`asked[0].ok()`, "")
	run(`state()`, "Copied||unseen|") // the live region is cleared, then says it
	run(`tick(0); state()`, "Copied|Copied|unseen|")
	run(`tick(5000); state()`, "Copy||unseen|")
	run(`timers.size`, "0")
}

func TestSecretRefused(t *testing.T) {
	run := secret(t)
	run(`page(); el.connectedCallback(); el.click(button); asked[0].no(new Error("denied"))`, "")
	run(`tick(0); state()`, "Copy|Not copied|seen|selected")
	run(`tick(5000); state()`, "Copy|Not copied|seen|selected") // it stays

	// A later try that works takes the line away.
	run(`el.click(button); asked[1].ok()`, "")
	run(`tick(0); state()`, "Copied|Copied|unseen|selected")
}

func TestSecretWithoutClipboard(t *testing.T) {
	run := secret(t)
	run(`delete navigator.clipboard; page(); el.connectedCallback(); el.click(button)`, "")
	run(`tick(0); state()`, "Copy|Not copied|seen|selected")
}

func TestSecretTurns(t *testing.T) {
	run := secret(t)
	// Clicked twice: the latest answers, and the earlier one says nothing.
	run(`page(); el.connectedCallback(); el.click(button); el.click(button); asked[1].no(); asked[0].ok()`, "")
	run(`tick(0); state()`, "Copy|Not copied|seen|selected")

	// Copied twice: the first one's timer doesn't cut the second short.
	run(`selected = null; page(); el.connectedCallback(); el.click(button); asked[2].ok()`, "")
	run(`el.click(button); asked[3].ok()`, "")
	run(`state() + timers.size`, "Copied||unseen|2") // one reset, one word

	// Taken out (a dialog emptied) and put back: as it was, one listener.
	run(`tick(0); el.disconnectedCallback(); state() + timers.size`, "Copy||unseen|0")
	// Taken out before its word is said: it isn't said later.
	run(`page(); el.connectedCallback(); el.click(button); asked[4].ok()`, "")
	run(`el.disconnectedCallback(); tick(0); state() + timers.size`, "Copy||unseen|0")
	run(`el.connectedCallback(); el.click(button); asked.length`, "6")
	// Taken out while the browser asks: the answer changes nothing.
	run(`el.disconnectedCallback(); asked[5].ok()`, "")
	run(`state() + timers.size`, "Copy||unseen|0")
}
