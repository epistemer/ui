package jstest

import "testing"

// A chosen picture is seen before it is sent, and a saved one without its name
// three times over (ADR 0026).

const picturePage = `
globalThis.innerWidth = 1000; globalThis.innerHeight = 500; globalThis.devicePixelRatio = 1;
const asked = [];
globalThis.createImageBitmap = async (f) => {
	asked.push(f.name);
	if (f.broken) throw new Error("not a picture");
	return { width: f.w, height: f.h, close() { asked.push("closed"); } };
};
globalThis.MutationObserver = class { constructor(f) { this.f = f; } observe(el) { el.onshut = this.f; } };
HTMLElement.prototype.getContext = () => ({ drawImage() {} });
HTMLElement.prototype.showModal = function () { this.open = true; };
HTMLElement.prototype.close = function () { this.open = false; this.onshut(); };
const texts = { remove: "Remove %s", removeShort: "Remove", undo: "Undo", undoName: "Undo removing %s", zoom: "Enlarge %s", close: "Close", download: "Download" };
const box = el("input", { type: "checkbox", id: "k" }); box.checked = true; box.classList = { add() {} };
const saved = el("li", { class: "ui-upload-file", "data-ui-name": "old.png" }, box);
const input = el("input", { type: "file", multiple: "", id: "f", class: "ui-input" });
const chosenList = el("ul", { class: "ui-upload-chosen" });
document.body.append(el("div", { class: "ui-field ui-upload", "data-ui-texts": JSON.stringify(texts) }, el("ul", { class: "ui-upload-files" }, saved), input, chosenList));
const file = (name, w, h, more) => ({ name, type: "image/png", size: 2048, lastModified: 1, w, h, ...more });
const choose = (...files) => { input.files = files; person(input, "input"); person(input, "change"); };
const rows = () => chosenList.children.map((li) => li.children.map((c) => c.tag + ":" + (c.getAttribute("aria-label") ?? c.textContent)).join(", ")).join("; ");
const canvas = () => { const c = document.querySelector("canvas"); return c.width + "x" + c.height; };
const words = (b) => b.children.map((c) => (c.getAttribute("aria-hidden") ? "seen " : "heard ") + c.textContent).join(", ");
`

func TestAChosenPictureIsShown(t *testing.T) {
	run := page(t, "../../theme/js/upload.js", picturePage)
	run(`choose(file("front.png", 1600, 800)); ""`, "")
	run(`rows()`, "button:Enlarge front.png, span:front.png (2 KB), button:RemoveRemove front.png")
	run(`canvas()`, "320x160")
	run(`asked.join(" ")`, "front.png closed") // its memory is given back
	run(`words(chosenList.children[0].children[2])`, "seen Remove, heard Remove front.png")
}

// One more file leaves the pictures that are there.
func TestAnotherFileRedrawsNoPicture(t *testing.T) {
	run := page(t, "../../theme/js/upload.js", picturePage)
	run(`const front = file("front.png", 1600, 800); choose(front); ""`, "")
	run(`globalThis.first = document.querySelector("canvas"); choose(file("back.png", 800, 800)); ""`, "")
	run(`rows()`, "button:Enlarge front.png, span:front.png (2 KB), button:RemoveRemove front.png; button:Enlarge back.png, span:back.png (2 KB), button:RemoveRemove back.png")
	run(`(document.querySelector("canvas") === first) + " " + asked.join(" ")`, "true front.png closed back.png closed")
}

// Never larger than it is, and a wide one no wider than four times the height.
func TestAPictureKeepsItsShape(t *testing.T) {
	run := page(t, "../../theme/js/upload.js", picturePage)
	run(`choose(file("small.png", 40, 30)); ""`, "")
	run(`canvas()`, "40x30")
	run(`input.removeAttribute("multiple"); choose(file("wide.png", 6400, 100)); ""`, "")
	run(`canvas()`, "640x10")
}

func TestWhatIsNoPictureStaysAName(t *testing.T) {
	run := page(t, "../../theme/js/upload.js", picturePage)
	run(`choose(file("a.pdf", 1, 1, { type: "application/pdf" }), file("odd.heic", 1, 1, { type: "image/heic", broken: true })); ""`, "")
	run(`rows()`, "span:a.pdf (2 KB), button:RemoveRemove a.pdf; span:odd.heic (2 KB), button:RemoveRemove odd.heic")
	run(`asked.join(" ")`, "odd.heic")
}

// A click shows it as large as the window allows; closing takes the dialog away.
func TestAChosenPictureEnlarges(t *testing.T) {
	run := page(t, "../../theme/js/upload.js", picturePage)
	run(`choose(file("front.png", 1600, 800)); ""`, "")
	run(`person(chosenList.children[0].children[0], "click"); ""`, "")
	run(`const d = document.querySelector("dialog"); d.open + " " + d.getAttribute("aria-label") + " " + d.children[0].width + "x" + d.children[0].height + " " + d.children[1].textContent`, "true front.png 1000x500 Close")
	run(`person(d.children[1].children[0], "click"); String(document.querySelector("dialog"))`, "null")
}

func TestASavedFileIsNamedOnce(t *testing.T) {
	run := page(t, "../../theme/js/upload.js", picturePage)
	run(`const b = saved.querySelector(".ui-upload-toggle"); words(b)`, "seen Remove, heard Remove old.png")
	run(`person(b, "click"); box.checked + " " + saved.hasAttribute("data-ui-removed") + " " + words(b)`, "false true seen Undo, heard Undo removing old.png")
}
