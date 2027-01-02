// Goes through the toy shop's menu as somebody would, in a frame, and tells the
// test's server what went wrong.
const wrong = [];
const want = (ok, what) => ok || wrong.push(what);
const tell = (path, text) => fetch(path, { method: "POST", body: text });
const until = async (found, what) => {
	tell("/at", what);
	for (let i = 0; i < 250; i++) {
		const v = found();
		if (v) return v;
		await new Promise((r) => setTimeout(r, 20));
	}
	throw new Error(`never: ${what}`);
};
const box = (el) => el.getBoundingClientRect();
const frame = document.querySelector("iframe");
const doc = () => frame.contentDocument;
const all = (s) => [...doc().querySelectorAll(s)];
const text = (el) => {
	const copy = el.cloneNode(true);
	for (const svg of copy.querySelectorAll("svg")) svg.remove();
	return copy.textContent.trim();
};
const section = (name) => all("nav details").find((s) => text(s.querySelector("summary")) === name);
const entries = (name) => (section(name) ? [...section(name).querySelectorAll(":scope > a")].map(text).join(", ") : "");
const star = () => doc().querySelector('button[formaction*="/menu/bookmark"]');
// told is how many visits the server has answered since the page was loaded.
const told = () => frame.contentWindow.performance.getEntriesByType("resource").filter((e) => e.name.endsWith("/menu/visit") && e.responseEnd > 0).length;

const on = (path) => until(() => doc()?.location.pathname === path && doc().documentElement?.hasAttribute("data-ui-ready") && doc().querySelector("h1"), `the page ${path}`);
// go presses an entry of the menu, and waits until the page that htmx brings is
// there and told of.
const go = async (path) => {
	const before = told();
	let settled = false;
	doc().addEventListener("htmx:afterSettle", () => (settled = true), { once: true });
	doc().querySelector(`nav a[href="${path}"]`).click();
	await until(() => settled, `htmx brings ${path}`);
	await on(path);
	await until(() => told() > before, `${path} is told of`);
};
const load = async (path) => {
	frame.contentWindow.stays = true;
	frame.contentWindow.location.assign(path);
	await until(() => !frame.contentWindow.stays, `${path} loaded anew`);
	await on(path);
	await until(() => told() > 0, `${path} is told of`);
};
const pressStar = async () => {
	const path = doc().location.pathname;
	frame.contentWindow.stays = true;
	star().click();
	await until(() => !frame.contentWindow.stays, "the star's answer leads back");
	await on(path);
};

async function act() {
	await on("/shop/");
	await until(() => told() > 0, "the first page is told of");
	want(!section("Bookmarks") && !section("Recently visited"), "somebody new has kept pages");
	want(!section("Sales").open && !section("Shop").open, "a section without the page shown is open");

	// Two pages that htmx brings, told of with neither asked for twice.
	section("Shop").querySelector("summary").click();
	await go("/shop/toys");
	await go("/shop/stock");
	want(entries("Recently visited") === "Toys, Home", `recent pages: ${entries("Recently visited")}`);
	want(section("Recently visited").open, "the recent pages are closed");

	// The star, and the menu with it.
	want(getComputedStyle(star().querySelector("svg")).fill === "none", "the star is full before it was pressed");
	await pressStar();
	want(entries("Bookmarks") === "Stock", `bookmarks: ${entries("Bookmarks")}`);
	want(getComputedStyle(star().querySelector("svg")).fill !== "none", "the star of a bookmark isn't full");
	want(star().getAttribute("aria-label") === "Remove the bookmark", `the star is named ${star().getAttribute("aria-label")}`);
	want(box(star()).width >= 24 && box(star()).height >= 24, `the star is ${box(star()).width} by ${box(star()).height}`);
	const title = doc().querySelector("h1");
	want(box(star()).right <= doc().documentElement.clientWidth && box(star()).left > box(title).left, "the star isn't beside the title");

	// A section in a section: set in, and its icon before its name.
	await load("/shop/carriers");
	want(section("Sales").open && section("Delivery").open, "the sections around the page shown are closed");
	const places = (dir) => {
		const delivery = section("Delivery"), sales = section("Sales");
		const start = (el) => (dir === "rtl" ? -box(el).right : box(el).left);
		const [icon, chevron] = delivery.querySelectorAll(":scope > summary > svg");
		const orders = sales.querySelector(":scope > a"), carriers = delivery.querySelector('[aria-current="page"]');
		want(start(delivery) >= start(sales) + 8, `${dir}: Delivery starts at ${start(delivery)}, and Sales at ${start(sales)}`);
		want(start(carriers) >= start(orders) + 8, `${dir}: an entry of Delivery starts at ${start(carriers)}, and one of Sales at ${start(orders)}`);
		want(start(icon) < start(chevron) - 50, `${dir}: the section's icon is at ${start(icon)}, and its chevron at ${start(chevron)}`);
		want(Math.abs(box(icon).top + box(icon).height / 2 - box(chevron).top - box(chevron).height / 2) <= 1, `${dir}: the icon and the chevron aren't on one line`);
		for (const el of all("nav a, nav summary"))
			if (box(el).width) want(box(el).left >= box(doc().querySelector("nav")).left && box(el).right <= box(doc().querySelector("nav")).right, `${dir}: ${text(el)} sticks out of the menu`);
	};
	places("ltr");
	const line = doc().querySelector("nav > hr"), home = doc().querySelector('nav > a[href="/shop/"]');
	want(box(line).width > 100 && box(line).top - box(section("Recently visited")).bottom >= 8 && box(home).top - box(line).bottom >= 8, "no line between what the viewer keeps and the shop's own entries");
	doc().documentElement.dir = "rtl";
	places("rtl");
	doc().documentElement.dir = "ltr";

	// Back to a page of the history: it was opened again.
	await go("/shop/returns");
	const before = told();
	frame.contentWindow.history.back();
	await on("/shop/carriers");
	await until(() => told() > before, "a page that the history brings is told of");

	// On a phone: all of it in the drawer, and nothing wider than the screen.
	frame.width = 390;
	const toggle = doc().querySelector("[data-ui-nav-toggle]");
	await until(() => box(toggle).width > 0, "the drawer's button");
	toggle.click();
	want(doc().activeElement === section("Bookmarks").querySelector("summary") || doc().activeElement === section("Bookmarks").querySelector("a"), `the drawer opens at ${doc().activeElement.outerHTML.slice(0, 80)}`);
	places("ltr");
	want(doc().documentElement.scrollWidth <= 390, `the page is ${doc().documentElement.scrollWidth} px wide on a phone of 390`);

	frame.width = 1200;
	await arrange();

	// The bookmark taken away again.
	await load("/shop/stock");
	await pressStar();
	want(!section("Bookmarks"), `bookmarks: ${entries("Bookmarks")}`);
}

// An admin arranges the menu: a press changes the list and nothing else, the focus
// stays with what was pressed, and the page where it is.
async function arrange() {
	await load("/shop/menu/edit");
	const form = () => doc().getElementById("ui-nav-editor");
	const button = (what) => form().querySelector(`button[value="${what}"]`);
	const focus = () => doc().activeElement.value ?? doc().activeElement.tagName;
	const press = async (what) => {
		const old = form();
		let settled = false;
		doc().addEventListener("htmx:afterSettle", () => (settled = true), { once: true });
		button(what).click();
		await until(() => form() && form() !== old && settled, `an answer to ${what}`);
	};
	const names = () => [...form().querySelectorAll(":scope > .ui-nav-edit > li > .ui-nav-edit-line .ui-nav-edit-name")].map(text).join(", ");
	want(names() === "Home, Sales, Shop", `the editor lists ${names()}`);
	frame.contentWindow.stays = true;

	frame.height = 300; // so that the page is longer than the screen
	button("down:toys.list").scrollIntoView({ block: "center" });
	const at = box(button("down:toys.list")).top;
	await press("down:toys.list");
	await until(() => focus() === "down:toys.list", "the focus on the button that was pressed");
	const now = box(button("down:toys.list")).top;
	want(now > 0 && now < 300 && Math.abs(now - at) < 100, `the page jumps: a button that was pressed at ${at} is at ${now}`);
	frame.height = 1000;

	await press("down:home");
	want(names() === "Sales, Home, Shop", `after one press: ${names()}`);
	await press("up:home");
	await press("open:home");
	want(button("open:home").getAttribute("aria-expanded") === "true" && form().querySelector(".ui-nav-edit-panel"), "the line's panel isn't open");

	// Enter in the field looks for an icon, and doesn't press the first button of the form.
	const find = form().querySelector('[name="find"]'), old = form();
	find.value = "truck";
	const seen = [];
	for (const n of ["submit", "htmx:confirm", "htmx:validation:failed", "htmx:beforeRequest", "htmx:afterRequest", "htmx:beforeSwap", "htmx:afterSettle", "htmx:responseError", "htmx:sendError", "htmx:targetError"]) doc().addEventListener(n, (e) => seen.push(n + " " + (e.detail?.xhr?.status ?? "") + " " + (e.submitter?.value ?? "") + " " + e.defaultPrevented), true);
	form().requestSubmit(form().querySelector("button[type=submit]"));
	await new Promise((r) => setTimeout(r, 1500));
	wrong.push("DEBUG " + seen.join(" | ") + " same=" + (form() === old) + " url=" + doc().location + " icon=" + !!button("icon:truck") + " n=" + form().querySelectorAll('[value^="icon:"]').length + " find=" + form().querySelector('[name="find"]')?.value);
	await until(() => form() !== old && button("icon:truck"), "the icons named truck");
	want(names() === "Home, Sales, Shop", `Enter moved a line: ${names()}`);
	want(doc().activeElement.name === "find", `after Enter the focus is at ${focus()}`);
	await press("icon:truck");
	want(button("icon:truck").getAttribute("aria-pressed") === "true", "the icon that was taken isn't marked");

	for (const dir of ["ltr", "rtl"]) {
		doc().documentElement.dir = dir;
		const start = (el) => (dir === "rtl" ? -box(el).right : box(el).left);
		const [home, sales] = form().querySelectorAll(":scope > .ui-nav-edit > li");
		const orders = sales.querySelector(".ui-nav-edit li");
		want(start(orders) >= start(sales) + 16, `${dir}: what Sales holds starts at ${start(orders)}, and Sales at ${start(sales)}`);
		want(start(button("open:home")) > start(home) + 200, `${dir}: the buttons of a line aren't at its end`);
	}
	doc().documentElement.dir = "ltr";

	// A section of one's own, on a phone.
	frame.width = 390;
	await press("section");
	want(doc().activeElement.name === "name_en", `a new section's focus is at ${focus()}`);
	want(doc().documentElement.scrollWidth <= 390, `the editor is ${doc().documentElement.scrollWidth} px wide on a phone of 390`);
	for (const b of form().querySelectorAll(".ui-nav-edit-panel button")) want(box(b).right <= box(form()).right, `${text(b)} goes past the editor's edge`);
	doc().activeElement.value = "Every day";
	frame.width = 1200;
	await press("open:orders.list");
	form().querySelector('[name="into"]').value = "own-1";
	await press("into:orders.list");
	want(names() === "Home, Sales, Shop, Every day", `with a section: ${names()}`);
	want(frame.contentWindow.stays, "a press loads the page anew");
	want(!section("Every day"), "it changed before it was saved");

	button("save").click();
	await until(() => !frame.contentWindow.stays, "the page after a save");
	await on("/shop/menu");
	want(entries("Every day") === "Orders", `the new section holds ${entries("Every day")}`);
	want([...doc().querySelectorAll(".ui-toast")].some((t) => t.textContent.includes("was saved")), "nothing says that it was saved");
}

if (location.pathname === "/acts")
	act()
		.catch((e) => wrong.push(String(e)))
		.finally(() => tell("/result", wrong.join("\n") || "ok"));
else if (location.pathname === "/phone") until(() => doc()?.documentElement?.hasAttribute("data-ui-ready") && doc().querySelector("[data-ui-nav-toggle]"), "a phone").then((toggle) => toggle.click());
