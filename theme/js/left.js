// A page of tables as it was left (A30). What a table was searched,
// filtered and sorted by is in the page's address, which the links back to
// the page don't have: a breadcrumb, a form's Cancel, the page that an
// action's answer goes to. The tab remembers each such address by its path,
// and those ways back open it. Any other link, one of the menu for
// instance, opens the page afresh.
//
// It is kept in the tab's session storage, which ends with the tab.

// A table here is one with controls of its own. A form's rows, which have no
// controls, are what was chosen in the form, and the form's answer says them.

const store = "ui-left";
const most = 50; // pages
const tables = "ui-table[data-ui-own]";

const read = () => {
	try {
		const left = JSON.parse(sessionStorage.getItem(store));
		if (Array.isArray(left?.pages)) return { ...left, pages: left.pages.filter(Array.isArray) };
	} catch {} // no storage, or not ours
	return { pages: [], sent: false };
};

const write = (left) => {
	try {
		sessionStorage.setItem(store, JSON.stringify(left));
	} catch {} // full, or off: the ways back open the page afresh
};

const searchOf = (left, path) => left.pages.find(([p]) => p === path)?.[1] ?? "";

// keep remembers the address of a page that has a table.
function keep(left) {
	if (!document.querySelector(tables)) return;
	left.pages = left.pages.filter(([p]) => p !== location.pathname);
	if (location.search) left.pages.push([location.pathname, location.search]);
	left.pages = left.pages.slice(-most);
	write(left);
}

const address = (href) => {
	try {
		return new URL(href, location.href);
	} catch {
		return null;
	}
};

// link points the ways back at the pages as they were left. A link with a
// query of its own says how it opens the page.
function link(left) {
	for (const a of document.querySelectorAll("a[data-ui-back]")) {
		if (!a.dataset.uiBack) {
			const to = address(a.getAttribute("href") ?? "");
			if (!to || to.origin !== location.origin || to.search || to.hash) continue;
			a.dataset.uiBack = to.pathname;
		}
		a.setAttribute("href", a.dataset.uiBack + searchOf(left, a.dataset.uiBack));
	}
}

// restore gives the page's tables what they were left with, after an
// answer that went to the page's plain address. The page isn't loaded
// again, so what the answer says (a toast) stays.
function restore(search) {
	history.replaceState(history.state, "", location.pathname + search + location.hash);
	for (const table of document.querySelectorAll(tables)) {
		const target = "#" + CSS.escape(table.id);
		htmx.ajax("GET", location.pathname + search, { target, select: target, swap: "outerHTML" });
	}
}

function opened() {
	const left = read();
	const sent = left.sent;
	if (sent) {
		left.sent = false;
		write(left);
	}
	link(left);
	const search = searchOf(left, location.pathname);
	if (sent && search && !location.search && document.querySelector(tables)) return restore(search);
	keep(left);
}

const say = (sent) => {
	const left = read();
	if (left.sent !== sent) write({ ...left, sent });
};

// What sends something, and may answer with another page. The attributes are
// read, since a control named "method" hides a form's property.
document.addEventListener("submit", (e) => {
	const method = e.submitter?.getAttribute("formmethod") ?? e.target.getAttribute("method");
	if (!e.defaultPrevented && method?.toLowerCase() === "post") say(true);
});
const sends = (e) => (e.detail.requestConfig?.verb ?? "get").toLowerCase() !== "get";
document.addEventListener("htmx:beforeRequest", (e) => {
	if (sends(e)) say(true);
});
document.addEventListener("htmx:afterRequest", (e) => {
	const { boosted, successful, xhr } = e.detail;
	// Another page comes next: a boosted answer when it settles, or the one it
	// names. A request with no answer has no successful at all.
	const leads = (boosted && successful) || xhr?.getResponseHeader("HX-Redirect");
	if (sends(e) && !leads) say(false);
});

document.addEventListener("htmx:afterSettle", (e) => {
	if (e.detail?.boosted) return opened(); // another page
	const left = read();
	link(left);
	keep(left);
});
window.addEventListener("pageshow", (e) => {
	if (e.persisted) opened(); // from the back-forward cache
});
if (document.readyState === "loading") {
	document.addEventListener("DOMContentLoaded", opened);
} else {
	opened();
}
