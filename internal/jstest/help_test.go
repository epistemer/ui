package jstest

import "testing"

// helpPage is a form with a help text that is worked out from two of its dates.
// asks() is what made htmx ask for the text again since the last time.
const helpPage = `
const help = el("p", { class: "ui-field-help", "hx-get": "/days", "hx-params": "from,until," });
const from = el("input", { name: "from" }), until = el("input", { name: "until" }), remark = el("input", { name: "note" });
const search = el("input", {}), rows = el("ui-repeat", {});
const form = el("form", {}, from, until, remark, search, rows, help);
document.body.append(form);
let asked = [];
const asks = () => { const a = asked; asked = []; return a.join(" ") || "nothing"; };
// As htmx does for "change from:closest form, ui-ask".
const trigger = (by) => {
	const e = fire(help, new Event("htmx:confirm", { bubbles: true, detail: { elt: help, verb: "get", triggeringEvent: by } }));
	if (!e.defaultPrevented) asked.push(by.type + (by.target.name ? ":" + by.target.name : ""));
};
form.addEventListener("change", trigger);
help.addEventListener("ui-ask", trigger);
const change = (e) => fire(e, new Event("change", { bubbles: true }));
`

// A help text is asked for when one of its fields changes, and for nothing else
// that changes in the form.
func TestWhatAsksForAHelpText(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", helpPage)
	run(`change(from); change(until); asks()`, "change:from change:until")
	run(`change(remark); asks()`, "nothing")
	run(`change(search); change(rows); asks()`, "nothing") // a search in a list, and a row that went
	run(`help.removeAttribute("hx-params"); change(from); asks()`, "nothing")
}

// After a reset it is asked for once, when every field has its value back.
func TestAResetAsksForAHelpTextOnce(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", helpPage)
	// A field of a script of its own, such as a record's, says that it changed.
	run(`form.addEventListener("reset", () => setTimeout(() => { asked.push("back"); change(until); }, 0)); person(form, "reset"); asks()`, "nothing")
	run(`tick(); asks()`, "back ui-ask")
	run(`change(until); asks()`, "change:until")
	run(`form.addEventListener("reset", (e) => e.preventDefault()); person(form, "reset"); tick(); asks()`, "back")
	run(`change(until); asks()`, "change:until")
}

// A form's question is asked when it is sent, and not for what is asked while it
// is filled in.
func TestWhatAFormsQuestionIsAskedFor(t *testing.T) {
	run := page(t, "../../theme/js/confirm.js", helpPage+`
let questions = [];
globalThis.window.confirm = (q) => { questions.push(q); return false; };
form.dataset.uiConfirm = "Sure?";
const sent = (elt, verb) => {
	questions = [];
	const e = fire(elt, new Event("htmx:confirm", { bubbles: true, detail: { elt, verb, issueRequest() {} } }));
	return questions.join() + "|" + Boolean(e.defaultPrevented);
};
`)
	run(`sent(help, "get")`, "|false")
	run(`sent(help, "GET")`, "|false")
	run(`sent(form, "post")`, "Sure?|true")
	run(`sent(form, "get")`, "Sure?|true")
	run(`sent(from, "post")`, "Sure?|true")
	run(`from.dataset.uiConfirm = "This one?"; sent(from, "get")`, "This one?|true")
}
