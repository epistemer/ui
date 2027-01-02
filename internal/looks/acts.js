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
const pause = (ms) => new Promise((r) => setTimeout(r, ms));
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

	const says = (text) => until(() => document.querySelector("#ui-toasts").textContent.includes(text) || document.querySelector("dialog[open] .ui-toasts")?.textContent.includes(text), `the page says ${text}`);
	const name = () => d.querySelector('.ui-form [name="name"]');
	const gone = (what) => until(() => !document.querySelector("dialog.ui-picker-dialog"), what);

	// A page of the app that the save leads to opens beside the forms.
	type(name(), "Elsewhere");
	save();
	const beside = await until(() => d.querySelector('.ui-alert a[href="/makers/8"]'), "the way to a page elsewhere");
	want(d.open && beside.target === "_blank" && name().value === "Elsewhere", "the add form is gone for a page elsewhere");

	// One that asks for a code first stands in the dialog, and the save goes on
	// after it.
	const proving = async (called) => {
		document.cookie = "proved=; path=/; max-age=0";
		type(name(), called);
		d.querySelector('.ui-form:has([name="name"]) [type="submit"]').click();
		const code = await until(() => d.querySelector('[name="code"]'), `${called}: a code is asked for`);
		want(d.querySelector("h2").textContent === "Confirm it's you" && !d.querySelector("h1"), `the page in between is called ${d.querySelector("h2").textContent}`);
		want(document.activeElement === code, `${called}: the code has no focus`);
		want(!name() || !name().checkVisibility(), `${called}: the add form shows behind the code`);
		want([...d.querySelectorAll('a[href="/makers"]')].filter((a) => a.checkVisibility()).every((a) => a.target === "_blank"), "a way out of the page in between leaves both forms");
		return code;
	};
	const prove = (code) => {
		type(d.querySelector('[name="code"]'), code);
		d.querySelector('.ui-form:has([name="code"]) [type="submit"]').click();
	};
	await proving("Prove it");
	d.querySelector('button[formaction="/confirm/send"]').click();
	await says("The code is on its way");
	await until(() => d.open && d.querySelector('[name="code"]'), "the code is still asked for once it is sent");
	prove("41");
	const refused = await until(() => d.querySelector(".ui-field-error"), "a wrong code says so");
	want(d.open && refused.textContent.includes("That code is wrong"), `a wrong code says ${refused.textContent}`);
	prove("42");
	await gone("the dialog closes once what was kept is saved");
	want(holds() === "7 Bear Works (7)", `the picker holds ${holds()} after a code`);
	box.querySelector(".ui-combobox-clear")?.click();

	// What was kept is refused: the add form again, with what was typed.
	d = await opened();
	await proving("Prove taken");
	prove("42");
	await until(() => name()?.checkVisibility() && d.querySelector(".ui-field-error"), "the add form says why it wasn't saved");
	want(name().value === "Prove taken" && !d.querySelector('[name="code"]') && d.querySelector("h2").textContent === "New maker", "the add form isn't back as it was");

	// Nothing was kept, as of a form with a file: the add form is sent again.
	await proving("Prove again");
	prove("42");
	await until(() => name().checkVisibility(), "the add form is back");
	want(name().value === "Prove again" && document.activeElement.type === "submit" && d.querySelector("h2").textContent === "New maker", `the add form is back with ${name().value}, at ${document.activeElement.outerHTML}`);
	document.activeElement.click();
	await gone("the dialog closes for a form that is sent again");
	want(location.pathname === "/orders/new" && document.title === title, `the page became ${document.title} at ${location.pathname}`);

	// A file goes along with the save.
	box.querySelector(".ui-combobox-clear")?.click();
	d = await opened();
	const papers = d.querySelector('[name="papers"]');
	papers.files = holding(new File(["words"], "words.txt", { type: "text/plain" })).files;
	for (const type of ["input", "change"]) papers.dispatchEvent(new Event(type, { bubbles: true }));
	want(d.querySelectorAll(".ui-upload-chosen > li").length === 1, "the add form doesn't list its file");
	type(name(), "With a paper");
	save();
	await until(() => !document.querySelector("dialog.ui-picker-dialog") || d.querySelector(".ui-field-error"), "an answer to a save with a file");
	want(!d.isConnected, `a file from the add form: ${d.querySelector(".ui-field-error")?.textContent}`);
	d.querySelector("a[data-ui-back]")?.click();
	want(holds() === "7 Bear Works (7)", `the picker holds ${holds()} after a save with a file`);
	box.querySelector(".ui-combobox-clear")?.click();

	// Saved: chosen, and the order is as it was.
	d = await opened();
	type(name(), "Bear Works");
	save();
	await gone("the add form closes once it is saved");
	want(holds() === "7 Bear Works (7)", `the picker holds ${holds()}, want the new maker as the list names it`);
	want(form.querySelector('[name="note"]').value === "Before noon", "the order lost its note");
	want(box.contains(document.activeElement), "the focus isn't at the picker");
	want(document.title === title && location.pathname === "/orders/new", `the page became ${document.title} at ${location.pathname}`);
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

// A date, typed and chosen.
async function dateAct() {
	await ready(document);
	const field = (name) => document.querySelector(`[name="${name}"]`);
	const made = field("made"), cal = made.closest("ui-calendar");
	const shown = (c = cal) => c.querySelector(":popover-open");
	const at = () => document.activeElement.dataset?.day ?? document.activeElement.name ?? document.activeElement.tagName;
	const key = (k, more) => document.activeElement.dispatchEvent(new KeyboardEvent("keydown", { key: k, bubbles: true, cancelable: true, ...more }));
	want(made.type === "text" && made.placeholder === "yyyy-mm-dd", `the date is a ${made.type} with ${made.placeholder}`);

	// Typed: read as the page writes it, and heard as any change.
	let heard = [];
	for (const t of ["input", "change"]) made.form.addEventListener(t, (e) => heard.push(`${t} ${e.target.name} ${e.target.value}`));
	made.focus();
	made.click();
	want(shown(), "a click on the date doesn't open its calendar");
	made.value = "27 Dec 2026";
	made.dispatchEvent(new Event("input", { bubbles: true }));
	want(shown().querySelector('[aria-selected="true"]')?.dataset.day === "2026-12-27", "the calendar doesn't follow what is typed");
	made.dispatchEvent(new Event("change", { bubbles: true }));
	want(heard.at(-1) === "change made 2026-12-27", `the form hears ${heard}`);

	// The keyboard: into the calendar, about it, and out again.
	key("ArrowDown");
	want(at() === "2026-12-27", `Down goes to ${at()}`);
	const steps = [["ArrowRight", "2026-12-28"], ["ArrowDown", "2027-01-04"], ["Home", "2027-01-03"], ["End", "2027-01-09"], ["PageUp", "2026-12-09"], ["ArrowUp", "2026-12-02"], ["ArrowLeft", "2026-12-01"], ["ArrowLeft", "2026-11-30"]];
	for (const [k, day] of steps) {
		key(k);
		want(at() === day, `${k} goes to ${at()}, want ${day}`);
	}
	key("PageDown", { shiftKey: true });
	want(at() === "2027-11-30", `a year on is ${at()}`);
	want(shown(), "the calendar closed under the arrows");
	key("Escape");
	want(!shown() && at() === "made" && made.value === "2026-12-27", `Escape leaves ${made.value} at ${at()}`);
	key("ArrowDown");
	key("ArrowRight");
	heard = [];
	key("Enter");
	want(!shown() && at() === "made" && made.value === "2026-12-28", `Enter leaves ${made.value} at ${at()}`);
	want(heard.join("|") === "input made 2026-12-28|change made 2026-12-28", `the form hears ${heard.join("|")}`);

	// The pointer: a year far away, a month, a day.
	heard = [];
	made.click();
	const [month, year] = shown().querySelectorAll("select");
	type(year, "1987");
	type(month, "2");
	want(month.selectedOptions[0].text === "February" && !heard.length, `the month is ${month.selectedOptions[0].text}, and the form hears ${heard}`);
	want([...shown().querySelectorAll("th")].map((th) => th.abbr).join().startsWith("Sunday,Monday"), "the week doesn't start as the region's");
	const grid = shown().querySelector("table"), size = box(shown());
	want(grid.getAttribute("aria-label") === "February 1987", `the calendar is called ${grid.getAttribute("aria-label")}`);
	shown().querySelector('[data-day="1987-02-28"]').click();
	want(!shown() && made.value === "1987-02-28", `a click on a day leaves ${made.value}`);
	want(size.width < 420 && size.height < 480 && size.top >= box(cal).bottom - 1, `the calendar is ${size.width} by ${size.height}, at ${size.top}`);

	// Not a day that the field doesn't take, and none left unread.
	const sold = field("sold"), other = sold.closest("ui-calendar");
	sold.focus();
	sold.click();
	want(!shown(cal) && shown(other), "both calendars are open");
	type(sold, "2026-05-10");
	const early = shown(other).querySelector('[data-day="2026-05-03"]');
	early.click();
	want(early.getAttribute("aria-disabled") === "true" && sold.value === "2026-05-10", `a day too early is chosen: ${sold.value}`);
	want(shown(other).querySelectorAll(".ui-calendar-foot button").length === 1, "a date that is needed can be cleared");
	key("Tab");
	want(!shown(other), "Tab leaves the calendar open");
	type(sold, "3/4/2026");
	field("note").focus();
	const said = await until(() => sold.closest(".ui-field").querySelector(".ui-field-error"), "a date that could be two says so");
	want(said.textContent.includes("yyyy-mm-dd"), `a date that could be two says ${said.textContent}`);

	// Another language, right to left, with nothing asked of the app.
	document.documentElement.lang = "ar-EG";
	document.documentElement.dir = "rtl";
	const far = Object.assign(document.createElement("div"), { innerHTML: `<ui-calendar class="ui-input-box" data-ui-texts="{}">${cal.innerHTML.replace(/<div class="ui-calendar-popup.*$/s, "")}</ui-calendar>` });
	const input = far.querySelector("input");
	input.setAttribute("type", "date");
	input.setAttribute("name", "far");
	input.id = "far";
	input.removeAttribute("data-ui-date");
	document.querySelector("main").append(far);
	const c = far.querySelector("ui-calendar");
	input.value = "2026-12-27";
	input.focus();
	input.click();
	want(shown(c).querySelector("select").selectedOptions[0].text === new Intl.DateTimeFormat("ar-EG", { month: "long" }).format(new Date(2026, 11, 1)), "the months aren't in the page's language");
	want(/^[0-9]+$/.test(shown(c).querySelector("td").textContent), "the days are in other digits than the page's dates");
	key("ArrowDown");
	key("ArrowLeft");
	want(at() === "2026-12-28", `right to left, Left goes to ${at()}`);
	key("Home");
	want(at() === "2026-12-26", `a week from Saturday starts at ${at()}`);
	want(near(box(shown(c)).right, box(c).right), `right to left, the calendar's edge is ${box(shown(c)).right}, and the field's ${box(c).right}`);
}

// The navigation's sections, on one page after another.
async function menuAct() {
	const frame = document.querySelector("iframe");
	const doc = () => frame.contentDocument;
	const section = (name) => [...doc().querySelectorAll("nav details")].find((s) => s.querySelector("summary").textContent.trim().startsWith(name));
	const states = () => ["Sales", "Stock", "Money"].map((name) => `${name} ${section(name).open ? "open" : "closed"}`).join(", ");
	const press = (name) => section(name).querySelector("summary").click();
	const on = (page) => until(() => doc()?.querySelector(`nav [aria-current="page"][href="/menu/${page}"]`) && doc().documentElement.hasAttribute("data-ui-ready"), `the page of ${page}`);
	const go = async (page) => {
		let settled = false; // until then htmx knows nothing of the new page's links
		doc().addEventListener("htmx:afterSettle", () => (settled = true), { once: true });
		doc().querySelector(`nav [href="/menu/${page}"]`).click();
		await on(page);
		await until(() => settled, `htmx brings the page of ${page}`);
	};
	const is = (now, when) => want(states() === now, `${when}: ${states()}, want ${now}`);
	const turned = (name) => doc().defaultView.getComputedStyle(section(name).querySelector(".ui-icon")).rotate;

	await on("orders");
	is("Sales open, Stock closed, Money open", "a first visit");
	want(turned("Stock") === "-90deg" && turned("Money") === "none", `the chevrons are turned ${turned("Stock")} and ${turned("Money")}`);
	doc().documentElement.dir = "rtl";
	await until(() => turned("Stock") === "90deg", "right to left, the chevron of a closed section points to the left");
	doc().documentElement.dir = "ltr";

	// A closed section says that something in it waits, and an open one leaves it to its entries.
	const mark = await until(() => section("Stock").querySelector("summary .ui-nav-count"), "a section with something that waits");
	want(box(mark).width > 4 && mark.textContent.includes("(something in it waits)"), `a closed section's mark is ${box(mark).width} px wide and says ${mark.textContent}`);
	want(!section("Money").querySelector(".ui-nav-count"), "a section where nothing waits has a mark");
	press("Stock");
	want(section("Stock").open && box(mark).width === 0, "an open section still has its mark");
	press("Money");
	is("Sales open, Stock open, Money closed", "two sections pressed");

	// Another page, which htmx brings: the script stays, and so do the sections.
	const same = doc().defaultView;
	same.stays = true;
	same.seen.clear();
	await go("bills");
	is("Sales closed, Stock open, Money open", "a page in the closed section");
	want(!same.seen.has("Stock closed"), "a section closed and opened again on the way to another page");
	await go("refunds");
	is("Sales open, Stock open, Money closed", "a page elsewhere");
	frame.contentWindow.history.back();
	await on("bills");
	await until(() => states() === "Sales closed, Stock open, Money open", "back to the page before, with its sections");

	// A page that the browser loads: drawn once, as it stays.
	frame.contentWindow.location.assign("/menu/orders");
	await until(() => !frame.contentWindow.stays, "a page loaded anew");
	await on("orders");
	is("Sales open, Stock open, Money closed", "a page loaded anew");
	want([...frame.contentWindow.seen].sort().join(", ") === "Money closed, Sales open, Stock open", `while the page came: ${[...frame.contentWindow.seen].sort()}`);

	// The section of the page itself can be closed, and a part that htmx brings leaves it.
	press("Sales");
	doc().dispatchEvent(new CustomEvent("htmx:afterSettle", { detail: {} }));
	is("Sales closed, Stock open, Money closed", "the page's own section pressed");

	// On a phone: the drawer opens at a section's name, though its entries can't be seen.
	frame.width = 480;
	const toggle = doc().querySelector("[data-ui-nav-toggle]");
	await until(() => box(toggle).width > 0, "the drawer's button");
	toggle.click();
	want(doc().activeElement === section("Sales").querySelector("summary"), `the drawer opens at ${doc().activeElement.outerHTML.slice(0, 80)}`);
	press("Money");
	want(section("Money").open && toggle.getAttribute("aria-expanded") === "true", "a press on a section closes the drawer");
	const name = box(section("Money").querySelector("summary"));
	want(name.height >= 24 && name.width > 200, `a section's name is ${name.width} by ${name.height} to a finger`);
}

// Two presses are one request, until the answer is there.
async function sentAct() {
	const frame = document.querySelector("iframe");
	const doc = () => frame.contentDocument;
	const find = (s) => doc().querySelector(s);
	const count = async (of) => Number(await (await fetch(`/sent/count?of=${encodeURIComponent(of)}`, { cache: "no-store" })).text());
	const on = (path) => until(() => frame.contentWindow.location.pathname === path && doc().readyState === "complete" && doc().documentElement.hasAttribute("data-ui-ready"), `the page ${path}`);
	const fresh = async () => {
		frame.contentWindow.stays = true;
		frame.contentWindow.location.assign("/sent/page");
		await until(() => !frame.contentWindow.stays, "the page anew");
		await on("/sent/page");
	};
	// twice presses el, and again while the answer is on its way. It waits for as
	// long as a second request would take after the first.
	const twice = async (el) => {
		el.click();
		await pause(100);
		el.click();
		await pause(900);
	};
	await on("/sent/page");
	const ship = find('[formaction="/sent/ship"]'), broken = find('[formaction="/sent/break"]');

	await twice(ship);
	want((await count("POST /sent/ship")) === 1, `two presses on an action sent ${await count("POST /sent/ship")} requests`);
	ship.click();
	await pause(600);
	want((await count("POST /sent/ship")) === 2, `a press after the answer: ${await count("POST /sent/ship")} requests in all, want 2`);

	// Refused or aborted, it can be pressed again.
	await twice(broken);
	want((await count("POST /sent/break")) === 1, `two presses on an action that fails sent ${await count("POST /sent/break")} requests`);
	broken.click();
	await pause(600);
	want((await count("POST /sent/break")) === 2, `a press after a failure: ${await count("POST /sent/break")} requests in all, want 2`);
	ship.click();
	await pause(100);
	frame.contentWindow.htmx.trigger(ship, "htmx:abort");
	await pause(50);
	ship.click();
	await pause(600);
	want((await count("POST /sent/ship")) === 4, `a press after an abort: ${await count("POST /sent/ship")} requests in all, want 4`);

	// A dialog's form is asked for once, so what is typed in it stays.
	const open = find('a[href="/sent/reassign"]');
	open.click();
	await pause(100);
	open.click();
	const note = await until(() => find('#ui-action-dialog[open] [name="note"]'), "the dialog opens");
	type(note, "Before noon");
	await pause(800);
	want((await count("GET /sent/reassign")) === 1, `two presses on a dialog's action asked ${await count("GET /sent/reassign")} times`);
	want(find('#ui-action-dialog [name="note"]')?.value === "Before noon", "a second answer took away what was typed in the dialog");
	await twice(find('#ui-action-dialog .ui-form [type="submit"]'));
	want((await count("POST /sent/reassign")) === 1, `two presses on a dialog's form sent ${await count("POST /sent/reassign")} requests`);
	want(!find("#ui-action-dialog").open, "the dialog stays open after its answer");

	// So is the form that a picker opens.
	find("[data-ui-picker-add]").click();
	const add = await until(() => find('.ui-picker-dialog[open] .ui-form [type="submit"]'), "the picker's add form opens");
	await pause(100); // htmx settles what it put in, and would forget a request until then
	type(find('.ui-picker-dialog [name="note"]'), "Break");
	await twice(add);
	want((await count("POST /sent/maker")) === 1, `two presses on a picker's add form that fails sent ${await count("POST /sent/maker")} requests`);
	type(find('.ui-picker-dialog [name="note"]'), "Bear Works");
	await twice(add);
	want((await count("POST /sent/maker")) === 2, `two more on one that is saved: ${await count("POST /sent/maker")} requests in all, want 2`);
	want(!find(".ui-picker-dialog"), "the picker's dialog stays open after its answer");

	// An action that leads to another page: the second press comes while that one
	// is on its way. A file came before: for the browser its page is still to come, and
	// it says that it failed once there is another.
	await fresh();
	find('a[href="/sent/file"]').click();
	while (!(await count("GET /sent/file"))) await pause(20);
	await pause(600);
	const leave = find('[formaction="/sent/leave"]');
	leave.click();
	while (!(await count("GET /sent/after"))) await pause(20);
	leave.click();
	await on("/sent/after");
	await pause(600);
	want((await count("POST /sent/leave")) === 1, `an action that leads to another page was sent ${await count("POST /sent/leave")} times`);

	// A form that the browser sends itself.
	await fresh();
	const save = find('.ui-form [type="submit"]');
	save.click();
	await pause(100);
	save.click();
	await on("/sent/after");
	want((await count("POST /sent/save")) === 1, `a page's form was sent ${await count("POST /sent/save")} times`);

	// One that htmx sends, as on a boosted page, and that fails: the page stays.
	frame.contentWindow.location.assign("/sent/boosted");
	await on("/sent/boosted");
	const refuse = find('.ui-form [type="submit"]');
	await twice(refuse);
	want((await count("POST /sent/refuse")) === 1, `a boosted page's form that fails was sent ${await count("POST /sent/refuse")} times`);
	refuse.click();
	await pause(600);
	want((await count("POST /sent/refuse")) === 2, `a press after that: ${await count("POST /sent/refuse")} requests in all, want 2`);

	// The page opened anew: its form can be sent again.
	await fresh();
	find('.ui-form [type="submit"]').click();
	await on("/sent/after");
	want((await count("POST /sent/save")) === 2, `a page's form, sent again: ${await count("POST /sent/save")} in all, want 2`);
}

// What somebody presses is on its way: after a moment it shows, in one place, until
// the answer is there.
async function waitAct() {
	const frame = document.querySelector("iframe");
	const doc = () => frame.contentDocument, root = () => doc().documentElement;
	const find = (s) => doc().querySelector(s);
	const count = async (of) => Number(await (await fetch(`/wait/count?of=${encodeURIComponent(of)}`, { cache: "no-store" })).text());
	const on = (path) => until(() => frame.contentWindow.location.pathname === path && doc().readyState === "complete" && root().hasAttribute("data-ui-ready"), `the page ${path}`);
	const bar = () => frame.contentWindow.getComputedStyle(root(), "::before");
	const ringed = (b) => frame.contentWindow.getComputedStyle(b, "::after").animationName === "ui-spin";
	const signs = () => [root().hasAttribute("data-ui-loading") && "bar", ...[...doc().querySelectorAll(".ui-button")].filter(ringed).map((b) => b.textContent.trim() || b.getAttribute("aria-label"))].filter(Boolean).join(", ");
	// shows presses, and wants nothing at first and then this one sign.
	const shows = async (what, sign, press) => {
		const before = performance.now();
		press();
		await pause(100);
		const soon = signs();
		want(!soon || performance.now() - before > 290, `${what}: ${soon} at once`);
		await until(signs, `${what} shows`);
		want(signs() === sign, `${what} shows ${signs()}, want ${sign}`);
	};
	const gone = (what) => until(() => !signs(), `${what}: its sign goes`);
	// reaches waits until the server has been asked n times for of.
	const reaches = async (of, n) => {
		for (let i = 0; i < 200; i++) {
			if ((await count(of)) >= n) return;
			await pause(20);
		}
		throw new Error(`${of}: ${await count(of)} requests, want ${n}; the page is ${frame.contentWindow.location}, shows ${signs() || "nothing"}, and says ${find("#ui-toasts")?.textContent}`);
	};
	await on("/wait/page");

	// A page that htmx brings, and back from it.
	await shows("a page", "bar", () => find('a[href="/wait/after"]').click());
	await pause(300);
	want(Number(bar().opacity) > 0.9 && parseFloat(bar().blockSize) > 1 && bar().animationName === "ui-loading", `the bar is ${bar().blockSize} high, with an opacity of ${bar().opacity} and ${bar().animationName}`);
	const from = (dir) => {
		root().dir = dir;
		return parseFloat(bar().transformOrigin);
	};
	want(from("rtl") > 1000 && from("ltr") === 0, `the bar grows from ${from("rtl")} right to left, and from ${from("ltr")}`);
	await until(() => find("#ui-loading").textContent === "Loading", "the page says that it is loading");
	await on("/wait/after");
	await gone("a page");
	want(find("#ui-loading").textContent === "", "a page that is there still says that it is loading");
	await shows("back", "bar", () => frame.contentWindow.history.back());
	await on("/wait/page");
	await gone("back");

	// A dialog, from a button that keeps the focus and from a menu, and its form.
	const open = find('.ui-action-buttons a[href="/wait/reassign"]');
	open.focus();
	await shows("a dialog's button", "Reassign", () => open.click());
	want(doc().activeElement === open && open.getAttribute("aria-busy") === "true", "the button that waits has lost the focus, or isn't busy");
	const move = await until(() => find('#ui-action-dialog[open] .ui-form [type="submit"]'), "the dialog opens");
	await gone("a dialog's button");
	want(!open.hasAttribute("aria-busy"), "the button is still busy");
	await pause(100); // htmx settles what it put in, and would leave the form to the browser until then
	await shows("a dialog's form", "Move", () => move.click());
	await until(() => !find("#ui-action-dialog").open, "the dialog closes");
	await gone("a dialog's form");
	await shows("a menu's dialog", "bar", () => find('ui-menu a[href="/wait/reassign"]').click());
	await until(() => find("#ui-action-dialog[open] .ui-form"), "the menu's dialog opens");
	await gone("a menu's dialog");
	find("#ui-action-dialog").close();

	// A picker's plus, whose page leads to another one before its dialog is there.
	const plus = find("[data-ui-picker-add]");
	await shows("a picker's plus", "Add Maker", () => plus.click());
	await reaches("GET /wait/code", 1);
	plus.click(); // free for a moment, were it not for the picker
	await pause(500);
	want(signs() === "Add Maker", `a picker's plus on its way to another page shows ${signs() || "nothing"}`);
	await until(() => find(".ui-picker-dialog[open]"), "the picker's dialog opens");
	await gone("a picker's plus");
	await pause(300);
	want((await count("GET /wait/maker")) === 1 && doc().querySelectorAll(".ui-picker-dialog").length === 1, `two presses on a picker's plus opened ${doc().querySelectorAll(".ui-picker-dialog").length} dialogs with ${await count("GET /wait/maker")} requests`);
	find(".ui-picker-dialog").close();

	// An action, and one that fails.
	await shows("an action", "Ship", () => find('[formaction="/wait/ship"]').click());
	await gone("an action");
	await shows("an action that fails", "Break", () => find('[formaction="/wait/break"]').click());
	await gone("an action that fails");
	await until(() => find("ui-toast[data-ui-failed]"), "the page says that it failed");

	// A table dims, and has no second sign.
	const seen = new Set();
	const results = () => find(".ui-table-results").getAttribute("aria-busy");
	find(".ui-table-results th a").click();
	want(results() === "true", "a table that loads doesn't dim");
	while (results()) {
		seen.add(signs());
		await pause(20);
	}
	want([...seen].join() === "", `a table that loads shows ${[...seen]}`);

	// An export's answer is a file, and the page stays.
	await pause(100); // settled, as above
	await shows("an export", "Export", () => find(".ui-table-export .ui-button").click());
	await reaches("POST /wait/export", 1);
	await reaches("GET /wait/file", 1);
	await pause(500);
	want(!signs(), `the page shows ${signs()} for an export's file`);

	// An action that leads to another page waits until that one is there.
	await shows("an action that leads on", "Leave", () => find('[formaction="/wait/leave"]').click());
	await reaches("GET /wait/after", 2);
	await pause(200);
	want(signs() === "Leave", `while the next page is on its way: ${signs() || "nothing"}, want Leave`);
	await on("/wait/after");
	want(!signs(), `the next page shows ${signs()}`);

	// Pages that the browser loads itself.
	const load = async () => {
		frame.contentWindow.location.assign("/wait/plain");
		await on("/wait/plain");
	};
	await load();
	await shows("a page that the browser loads", "bar", () => find('a[href="/wait/after"]').click());
	await on("/wait/after");
	await load();
	await shows("a page's form", "Save", () => find('.ui-app-main .ui-form [type="submit"]').click());
	await on("/wait/after");
	want(!frame.contentWindow.refused.length, `the CSP refused ${frame.contentWindow.refused}`);
}

// Only the page that the test opened has a result: one that it was led away to
// has none, so that is a failure too.
const act = { "/": filesAct, "/orders/new": pickerAct, "/dates": dateAct, "/menu": menuAct, "/sent": sentAct, "/wait": waitAct }[location.pathname];
if (act)
	act()
		.then(() => want(!window.refused.length, `the page's CSP refused ${window.refused}`))
		.catch((e) => wrong.push(String(e)))
		.finally(() => tell("/result", wrong.join("\n") || "ok"));
else if (window === top) tell("/at", `${location.pathname}, where the page went by itself`);
