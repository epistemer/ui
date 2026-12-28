package jstest

import "testing"

// One test for each way in which a form lost or changed what someone typed or
// chose in it, without a word (ADR 0025).

const uploadPage = `
const file = (name, type = "image/png") => ({ name, type, size: 2048, lastModified: 1 });
const input = el("input", { type: "file", multiple: "", id: "f", accept: "image/*", class: "ui-input ui-upload-input" });
const chosenList = el("ul", { class: "ui-upload-chosen" });
const field = el("div", { class: "ui-field ui-upload", "data-ui-texts": JSON.stringify({ remove: "Remove %s", chosen: "%s chosen" }) }, input, chosenList, el("p", { role: "status" }));
const words = el("input", { type: "text" });
const form = el("form", {}, field, words);
document.body.append(form);
const choose = (...files) => { input.files = files; person(input, "input"); person(input, "change"); return names(); };
const names = () => [...input.files].map((f) => f.name).join(" ") + "|" + chosenList.children.length;
const paste = (at, types, ...files) => Boolean(person(at, "paste", { clipboardData: { files, types, getData: () => "" } }).defaultPrevented) + " " + names();
`

// A second look for one more file replaced the first ones.
func TestASecondChoiceKeepsTheFirstFiles(t *testing.T) {
	run := page(t, "../../theme/js/upload.js", uploadPage)
	run(`choose(file("front.png"))`, "front.png|1")
	run(`choose(file("back.png"), file("side.png"))`, "front.png back.png side.png|3")
	run(`choose(file("back.png"))`, "front.png back.png side.png|3") // chosen already
	run(`chosenList.children[1].querySelector("button").dispatchEvent(new Event("click")); names()`, "front.png side.png|2")
	run(`choose(file("top.png"))`, "front.png side.png top.png|3")
}

// A file chosen before the script ran, or that the browser put back with the page,
// was sent and not listed, and the next choice dropped it.
func TestAFileThatIsThereAlreadyIsListed(t *testing.T) {
	run := page(t, "../../theme/js/upload.js", uploadPage)
	run(`input.files = [file("early.png")]; person(document.body, "window:pageshow"); names()`, "early.png|1")
	run(`person(document.body, "window:pageshow"); names()`, "early.png|1")
	run(`choose(file("late.png"))`, "early.png late.png|2")
}

// A reset that the app stopped empties nothing.
func TestAResetThatIsStoppedKeepsTheFiles(t *testing.T) {
	run := page(t, "../../theme/js/upload.js", uploadPage)
	run(`choose(file("front.png"))`, "front.png|1")
	run(`form.addEventListener("reset", (e) => e.preventDefault()); person(form, "reset"); tick(); choose(file("back.png"))`, "front.png back.png|2")
}

// The browser's dialog left by Cancel emptied the field.
func TestALeftFileDialogKeepsTheFiles(t *testing.T) {
	run := page(t, "../../theme/js/upload.js", uploadPage)
	run(`choose(file("front.png"))`, "front.png|1")
	run(`choose()`, "front.png|1")
	run(`input.removeAttribute("multiple"); choose(file("back.png"))`, "back.png|1") // one file: the new one
	run(`choose()`, "back.png|1")
	run(`input.files = []; input.dispatchEvent(new Event("change", { bubbles: true })); names()`, "|0") // the app's own
	run(`choose(file("front.png")); input.files = []; person(form, "reset"); tick(); names()`, "|0")
}

// A pasted picture went nowhere.
func TestAPastedPictureIsTaken(t *testing.T) {
	run := page(t, "../../theme/js/upload.js", uploadPage)
	run(`choose(file("front.png"))`, "front.png|1")
	run(`paste(document.body, ["Files"], file("image.png"))`, "true front.png image.png|2")
	run(`paste(words, ["text/plain", "Files"], file("word.png"))`, "false front.png image.png|2") // text with its picture
	run(`paste(words, ["Files"], file("shot.png"))`, "true front.png image.png shot.png|3")
	run(`paste(document.body, ["Files"], file("a.pdf", "application/pdf"))`, "false front.png image.png shot.png|3")
	run(`document.body.append(el("div", { class: "ui-upload" }, el("input", { type: "file" }))); paste(document.body, ["Files"], file("which.png"))`, "false front.png image.png shot.png|3")
	run(`paste(input, ["Files"], file("this.png"))`, "true front.png image.png shot.png this.png|4")
}

const formPage = `
const texts = { error: "Error:", required: "Is required", invalid: "Is not valid", type: "Must be an email address", min: "Must be at least 5", minlength: "Must be at least 3 characters", left: "Characters left: %d", cut: "Left out: %d", same: "Doesn't match" };
const input = el("input", { type: "number", id: "n", name: "n", "data-ui-texts": JSON.stringify(texts) });
const field = el("div", { class: "ui-field" }, input);
const form = el("form", {}, field);
document.body.append(form);
const shown = () => field.querySelectorAll(".ui-field-error").map((p) => p.textContent).join("; ") + "|" + (input.getAttribute("aria-invalid") ?? "") + "|" + (input.getAttribute("aria-describedby") ?? "");
const notes = () => field.querySelectorAll("[data-ui-note]").map((p) => p.textContent).join("; ");
`

// The wheel over a focused number box changed the number.
func TestTheWheelLeavesANumberAlone(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", formPage)
	run(`input.focus(); input.validity = { rangeUnderflow: true }; person(input, "input"); person(input, "wheel"); String(document.activeElement === input)`, "false")
	run(`tick(); String(document.activeElement === input)`, "true")
	run(`shown()`, "||") // the box was never left
	run(`input.blur(); person(input, "wheel"); tick(); String(document.activeElement === input)`, "false")
}

// Leaving a field says at once what the server would answer, in its words.
func TestLeavingAFieldSaysWhatIsWrong(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", formPage)
	run(`input.validity = { valueMissing: true }; input.blur(); shown()`, "||") // nothing typed yet
	for _, c := range [][2]string{
		{"badInput", "Is not valid"}, {"stepMismatch", "Is not valid"}, {"valueMissing", "Is required"},
		{"typeMismatch", "Must be an email address"}, {"rangeUnderflow", "Must be at least 5"},
		{"tooShort", "Must be at least 3 characters"}, {"customError", "Doesn't match"},
	} {
		run(`input.validity = { `+c[0]+`: true }; person(input, "input"); input.blur(); shown()`, "Error: "+c[1]+"|true|n-check")
	}
	run(`input.validity = {}; person(input, "input"); input.blur(); shown()`, "||")
	run(`input.validity = { rangeOverflow: true }; person(input, "input"); input.blur(); shown()`, "||") // no words for it: the server's to say
}

// A message that appears under a press moves the button away, and the click
// with it: it waits for the press to end.
func TestAMessageWaitsForAPress(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", formPage)
	run(`input.focus(); input.validity = { rangeUnderflow: true }; person(input, "input"); person(form, "pointerdown"); input.blur(); shown()`, "||")
	run(`person(form, "pointerup"); shown()`, "||") // the click comes next
	run(`tick(); shown()`, "Error: Must be at least 5|true|n-check")
}

// A press of another button may end outside the page, and no message came after it.
func TestAMenuHoldsNoMessageBack(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", formPage)
	run(`input.focus(); input.validity = { rangeUnderflow: true }; person(input, "input"); person(form, "pointerdown", { button: 2 }); input.blur(); shown()`, "Error: Must be at least 5|true|n-check")
}

// The server reads a text without the spaces around it.
func TestSpacesAroundATextBreakNoPattern(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", formPage+`
input.setAttribute("data-ui-texts", '{"error":"Error:","pattern":"Must be two letters"}');
input.pattern = "[a-z]{2}"; input.validity = { patternMismatch: true };
const wrong = (v) => { input.value = v; return wrongWith(input); };
`)
	run(`wrong(" ab ") + "|" + wrong("a b") + "|" + wrong("abc")`, "|Must be two letters|Must be two letters")
}

// A row that is added tells the form's conditions, and nobody typed in it.
func TestAnAddedRowIsNotTyped(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", formPage)
	run(`input.validity = { valueMissing: true }; person(input, "input", { detail: "ui-added" }); input.blur(); shown()`, "||")
	run(`person(input, "input"); input.blur(); shown()`, "Error: Is required|true|n-check")
	run(`person(input, "input", { detail: "ui-added" }); shown()`, "Error: Is required|true|n-check") // nor does it quiet one
}

// A reset puts the values back, and what was said of the others stayed.
func TestAResetTakesTheMessagesDown(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", formPage)
	run(`input.validity = { valueMissing: true }; person(input, "input"); input.blur(); shown()`, "Error: Is required|true|n-check")
	run(`person(form, "reset"); tick(); shown()`, "||")
	run(`input.blur(); shown()`, "||") // nothing typed since
}

// The server's error stayed, and red, under a value that had changed.
func TestAChangeQuietsItsError(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", formPage+`
input.setAttribute("aria-invalid", "true");
input.setAttribute("aria-describedby", "help n-error");
field.append(el("p", { class: "ui-field-error", id: "n-error" }, "Is required"));
const other = el("div", { class: "ui-field" }, el("p", { class: "ui-field-error" }, "Is required"));
const group = el("fieldset", { class: "ui-group" });
document.body.append(form);
form.append(group);
group.append(field, other, el("p", { class: "ui-field-error", id: "g-error" }, "Must end after it starts"));
group.setAttribute("aria-describedby", "g-error");
`)
	run(`shown()`, "Is required|true|help n-error")
	run(`person(input, "input"); shown()`, "||help")
	run(`group.querySelectorAll(".ui-field-error").length + " " + group.hasAttribute("aria-describedby")`, "1 false") // the other field's stays
}

// A number or a date that the browser can't read is sent as nothing.
func TestASubmitWaitsForWhatTheBrowserCantRead(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", formPage)
	run(`input.validity = { badInput: true }; const e = person(form, "submit"); e.defaultPrevented + " " + e.stopped + " " + (document.activeElement === input) + " " + shown()`, "true true true Error: Is not valid|true|n-check")
	run(`input.disabled = true; String(person(form, "submit").defaultPrevented)`, "undefined")
	run(`input.disabled = false; input.validity = { rangeUnderflow: true }; String(person(form, "submit").defaultPrevented)`, "undefined") // the server answers
}

// Text past a field's longest length was cut when pasted, with no word.
func TestAPasteThatIsCutSaysSo(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", formPage+`
input.type = "text"; input.maxLength = 100;
const write = (n) => { input.value = "x".repeat(n); person(input, "input"); return notes(); };
const paste = (n) => { person(input, "paste", { clipboardData: { getData: () => "x".repeat(n) } }); write(Math.min(100, input.value.length + n)); tick(); return notes(); };
`)
	run(`write(80)`, "")
	run(`write(90)`, "Characters left: 10")
	run(`paste(25)`, "Characters left: 0; Left out: 15")
	run(`write(99)`, "Characters left: 1")
	run(`write(0)`, "")
	run(`input.selectionStart = 0; input.selectionEnd = 0; paste(100)`, "Characters left: 0")
	run(`input.selectionEnd = 100; paste(100)`, "Characters left: 0") // over what is selected
	run(`cutBy({ maxLength: 3, value: "" }, "a\r\nb")`, "0")          // a new line is one
}

// A plain click in a select of several forgot the other choices: now each has
// a checkbox, and those out of sight stay chosen and are counted.
func TestLookingForAChoiceForgetsNone(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", `
const choice = (name) => el("label", { class: "ui-choice" }, el("input", { type: "checkbox", name: "c" }), el("span", {}, name));
const box = el("input", { type: "search", "data-ui-choices-search": "" });
const field = el("fieldset", { class: "ui-field ui-choices", "data-ui-texts": JSON.stringify({ chosen: "%s of 3 chosen", none: "No matches" }) },
	box, el("p", { class: "ui-choices-count" }), choice("Bear"), choice("Caf\u00e9 set"), choice("Train"), el("p", { class: "ui-field-error", id: "c-error" }, "Choose at least 1"));
document.body.append(el("form", {}, field));
const look = (s) => { box.value = s; person(box, "input"); return state(); };
const state = () => field.querySelectorAll(".ui-choice").filter((c) => !c.hidden).map((c) => c.textContent).join(", ") + "|" + field.querySelector(".ui-choices-count").textContent;
const tickBox = (i) => { const c = field.querySelectorAll(".ui-choice > input")[i]; c.checked = !c.checked; person(c, "input"); return state(); };
`)
	run(`look("cafe")`, "Caf\u00e9 set|0 of 3 chosen")
	run(`String(field.querySelector(".ui-field-error") !== null)`, "true") // looking changes nothing
	run(`tickBox(1)`, "Caf\u00e9 set|1 of 3 chosen")
	run(`String(field.querySelector(".ui-field-error") !== null)`, "false")
	run(`String(person(box, "keydown", { key: "Enter" }).defaultPrevented)`, "true") // it looks, and sends no form
	run(`look("TR")`, "Train|1 of 3 chosen")
	run(`look("zebra")`, "|No matches. 1 of 3 chosen")
	run(`box.value = ""; field.dispatchEvent(new Event("ui-restore")); state()`, "Bear, Caf\u00e9 set, Train|1 of 3 chosen")
}

// Only the small icon opened a date's calendar.
func TestAPressOnADateOpensIt(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", formPage+`
input.type = "date"; let opened = 0; input.showPicker = () => { opened++; };
const press = (el) => { person(el, "pointerdown"); el.focus(); person(el, "click"); return String(opened); };
`)
	run(`press(input)`, "1")
	run(`press(input)`, "1") // it has the focus: a part of it, to type over
	run(`press(field); press(input)`, "2")
	run(`press(field); input.readOnly = true; press(input)`, "2")
	run(`input.readOnly = false; input.type = "text"; press(field); press(input)`, "2")
	run(`input.type = "date"; input.showPicker = () => { throw new Error("nobody pressed it"); }; press(field); press(input)`, "2")
}
