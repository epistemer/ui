// Does on the page what somebody would, and tells the test's server what went
// wrong: a file chosen, one pasted, a picture opened and closed; and a record
// added from its own picker.
const wrong = [...(window.refused ?? [])];
const want = (ok, what) => ok || wrong.push(what);
// tell gives the test what went wrong so far, or where it is.
const tell = (path, text) => fetch(path, { method: "POST", body: text });
const until = async (found, what) => {
	tell("/at", what);
	for (let i = 0; i < 200; i++) {
		const v = found();
		if (v) return v;
		await new Promise((r) => setTimeout(r, 20));
	}
	throw new Error(`never: ${what}`);
};
const near = (a, b) => Math.abs(a - b) <= 1;
const box = (el) => el.getBoundingClientRect();

const picture = async (name, w, h, color) => {
	const c = Object.assign(document.createElement("canvas"), { width: w, height: h });
	const x = c.getContext("2d");
	x.fillStyle = color;
	x.fillRect(0, 0, w, h);
	return new File([await new Promise((r) => c.toBlob(r, "image/png"))], name, { type: "image/png" });
};
const holding = (...files) => {
	const d = new DataTransfer();
	for (const f of files) d.items.add(f);
	return d;
};
const colorOf = (canvas) => [...canvas.getContext("2d").getImageData(canvas.width >> 1, canvas.height >> 1, 1, 1).data].slice(0, 3).join(" ");

const ready = (doc) => until(() => doc.documentElement.hasAttribute("data-ui-ready"), "the script is ready");
const type = (input, text) => {
	input.value = text;
	for (const type of ["input", "change"]) input.dispatchEvent(new Event(type, { bubbles: true }));
};

async function filesAct() {
	const input = document.querySelector('input[name="photos"]'), field = input.closest(".ui-upload");
	const rows = () => [...field.querySelectorAll(".ui-upload-chosen > li")];
	const choose = (...files) => {
		input.files = holding(...files).files;
		for (const type of ["input", "change"]) input.dispatchEvent(new Event(type, { bubbles: true }));
	};
	await ready(document);

	// Chosen: seen at once, in its shape, before anything is sent.
	choose(await picture("front.png", 1600, 800, "rgb(200, 30, 30)"));
	const front = await until(() => rows()[0]?.querySelector(".ui-upload-picture canvas"), "the picture that was chosen");
	want(near(box(front).height, 160) && near(box(front).width, 320), `a chosen picture of 1600 by 800 is ${box(front).width} by ${box(front).height}, want 320 by 160`);
	want(colorOf(front) === "200 30 30", `the chosen picture's colour is ${colorOf(front)}`);

	// Pasted with the focus in the field: joins it.
	const paste = new ClipboardEvent("paste", { clipboardData: holding(await picture("tiny.png", 40, 30, "rgb(20, 90, 200)")), bubbles: true, cancelable: true });
	input.dispatchEvent(paste);
	want(paste.defaultPrevented, "a pasted picture wasn't taken");
	const tiny = await until(() => rows()[1]?.querySelector(".ui-upload-picture canvas"), "the picture that was pasted");
	want(near(box(tiny).width, 40) && near(box(tiny).height, 30), `a picture of 40 by 30 is shown ${box(tiny).width} by ${box(tiny).height}`);
	want([...input.files].map((f) => f.name).join() === "front.png,tiny.png", `the field holds ${[...input.files].map((f) => f.name)}`);

	// Not a picture, whatever it says: its name.
	choose(new File(["no picture"], "odd.png", { type: "image/png" }), new File(["words"], "words.txt", { type: "text/plain" }));
	await new Promise((r) => setTimeout(r, 500));
	want(front.isConnected && tiny.isConnected, "one more file drew the pictures again");
	want(rows().length === 4 && rows().filter((li) => li.querySelector("canvas")).length === 2, `${rows().length} files and ${field.querySelectorAll("canvas").length} pictures, want 4 and 2`);

	// Enlarged by a click, and gone again.
	const open = async (from, what) => {
		from.focus();
		from.click();
		const d = await until(() => document.querySelector("dialog.ui-zoom[open]"), `${what} opens`);
		const shown = d.querySelector(".ui-zoom-image");
		if (shown.decode) await shown.decode();
		want(box(shown).height > 1.5 * box(from).height, `${what}: ${box(shown).height} px opened, from ${box(from).height}`);
		want(box(d).right <= innerWidth + 1 && box(d).bottom <= innerHeight + 1, `${what}: the dialog is larger than the window`);
		const downloads = d.querySelectorAll("a[download]").length;
		d.querySelector("button").click();
		await until(() => !document.querySelector("dialog.ui-zoom"), `${what} closes`);
		want(document.activeElement === from, `${what}: the focus doesn't come back`);
		return downloads;
	};
	want((await open(front.parentElement, "a chosen picture")) === 0, "a chosen picture has a download");

	// Saved: the same, from its address.
	const saved = [...document.querySelectorAll(".ui-upload-files > li")];
	const img = saved[0].querySelector("img");
	await img.decode();
	want(near(box(img).height, 160) && near(box(img).width, 240), `a saved picture of 1200 by 800 is ${box(img).width} by ${box(img).height}, want 240 by 160`);
	want((await open(img.parentElement, "a saved picture")) === 1, "a saved picture has no download");
	want(!saved[1].querySelector("img"), "a saved text has a picture");
	for (const li of saved) {
		const name = li.dataset.uiName, said = li.innerText.split(name).length - 1;
		want(li.querySelector("label").checkVisibility() === false, `${name}: Keep and Remove stand side by side`);
		want(said === 2, `${name} is written ${said} times, want its name and Remove's hidden one: ${li.innerText}`);
	}
	saved[0].querySelector(".ui-upload-toggle").click();
	want(!saved[0].querySelector("input").checked, "Remove keeps the file");

	// The tab's icon: the brand's letter, which the browser can draw.
	const icon = document.querySelector('link[rel="icon"]');
	want(icon?.href.endsWith("/B.svg"), `the tab's icon is ${icon?.href}`);
	const drawn = Object.assign(new Image(), { src: icon.href });
	await drawn.decode();

	want(document.documentElement.scrollWidth <= document.documentElement.clientWidth, "the page scrolls sideways");
}

// An order for a maker who isn't there yet.
async function pickerAct() {
	await ready(document);
	const field = document.querySelector(".ui-picker").closest(".ui-field"), form = field.closest("form");
	const add = field.querySelector("[data-ui-picker-add]"), box = field.querySelector("ui-combobox");
	const holds = () => new FormData(form).get("maker") + " " + box.querySelector('[role="combobox"]').value;
	const title = document.title;
	type(form.querySelector('[name="note"]'), "Before noon");
	const c = box.getBoundingClientRect(), p = add.getBoundingClientRect();
	want(near(c.top, p.top) && near(c.bottom, p.bottom) && !near(c.width, 0), `the plus is ${p.top} to ${p.bottom}, beside a picker of ${c.top} to ${c.bottom}`);
	want(add.getAttribute("aria-label") === "Add Maker", `the plus is called ${add.getAttribute("aria-label")}`);

	const opened = async () => {
		add.click();
		return until(() => document.querySelector("dialog.ui-picker-dialog[open]"), "the add form opens");
	};
	let d = await opened();
	want(d.querySelectorAll("form").length === 1, `${d.querySelectorAll("form").length} forms in the dialog, want the add form alone`);
	want(d.querySelector("h2").textContent === "New maker" && !d.querySelector("h1"), `the dialog is called ${d.querySelector("h2").textContent}`);
	want(d.contains(document.activeElement) && document.activeElement.name === "name", "the add form's first field has no focus");
	want(document.title === title && location.pathname === "/orders/new", `the page became ${document.title} at ${location.pathname}`);

	// Its Cancel only closes it.
	d.querySelector("a[data-ui-back]").click();
	await until(() => !document.querySelector("dialog.ui-picker-dialog"), "Cancel closes the add form");
	want(location.pathname === "/orders/new", `Cancel went to ${location.pathname}`);

	// A wrong value says so in the dialog.
	d = await opened();
	const save = () => d.querySelector('button[type="submit"]').click();
	save();
	const wrongValue = await until(() => d.querySelector(".ui-field-error"), "the add form says what is wrong");
	want(d.open && wrongValue.textContent.includes("required"), `the add form says ${wrongValue.textContent}`);
	want(holds() === " ", `the picker holds ${holds()} before anything was saved`);

	// A page in between, such as one that asks for a code: both forms stay.
	type(d.querySelector('[name="name"]'), "Prove it");
	save();
	const beside = await until(() => d.querySelector('.ui-alert a[href="/confirm"]'), "the way to the page in between");
	want(d.open && beside.target === "_blank" && d.querySelector('[name="name"]').value === "Prove it", "the add form is gone for a page in between");

	// Saved: chosen, and the order is as it was.
	type(d.querySelector('[name="name"]'), "Bear Works");
	save();
	await until(() => !document.querySelector("dialog.ui-picker-dialog"), "the add form closes once it is saved");
	want(holds() === "7 Bear Works (7)", `the picker holds ${holds()}, want the new maker as the list names it`);
	want(form.querySelector('[name="note"]').value === "Before noon", "the order lost its note");
	want(box.contains(document.activeElement), "the focus isn't at the picker");
	want(document.title === title && location.pathname === "/orders/new", `the page became ${document.title} at ${location.pathname}`);
	const says = (text) => until(() => document.querySelector("#ui-toasts").textContent.includes(text), `the page says ${text}`);
	await says("Saved");

	// One that can't be chosen yet isn't, and that is said.
	d = await opened();
	type(d.querySelector('[name="name"]'), "Waiting");
	save();
	await until(() => !document.querySelector("dialog.ui-picker-dialog"), "the add form closes for one that waits");
	want(holds() === "7 Bear Works (7)", `the picker holds ${holds()} after one that waits`);
	await says("can't be chosen yet");

	// The same page by its address: a page as any other, which goes to what
	// was saved.
	const frame = Object.assign(document.createElement("iframe"), { src: "/makers/new" });
	document.body.append(frame);
	await until(() => frame.contentDocument?.querySelector('.ui-form [name="name"]'), "the add page opens by itself");
	await ready(frame.contentDocument);
	want(frame.contentDocument.querySelector("h1").textContent === "New maker", "the add page has lost its title");
	type(frame.contentDocument.querySelector('[name="name"]'), "Bear Works");
	frame.contentDocument.querySelector('.ui-form button[type="submit"]').click();
	await until(() => frame.contentWindow.location.pathname === "/makers/7", "the add page goes to what was saved");
}

// Only the page that the test opened has a result: one that it was led away to
// has none, so that is a failure too.
const act = { "/": filesAct, "/orders/new": pickerAct }[location.pathname];
if (act)
	act()
		.then(() => want(!window.refused.length, `the page's CSP refused ${window.refused}`))
		.catch((e) => wrong.push(String(e)))
		.finally(() => tell("/result", wrong.join("\n") || "ok"));
else if (window === top) tell("/at", `${location.pathname}, where the page went by itself`);
