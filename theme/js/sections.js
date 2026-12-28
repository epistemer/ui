// Which sections of the navigation are open (NavSection.Collapsible, A36), as
// whoever uses this browser left them.
//
// A classic script of its own, which Head loads before the page, and no part of
// ui.js, which runs once the page has been drawn: a section that closed then would
// move all that is under it. This one hears of each section while the page is still
// being read, so it is drawn once, as it stays.
//
// A press on a section's name is kept under the name's key, so it holds in every
// language and on every page. A section that nobody pressed is as the app rendered
// it, and the one that holds the page shown (data-ui-current) is open when the page
// comes, whatever was kept.
(() => {
	const store = "ui-sections";
	let kept = {}; // also for a browser without storage, while the script stays

	const read = () => {
		try {
			kept = { ...JSON.parse(localStorage.getItem(store)) };
		} catch {} // off, or not ours
	};

	const all = () => {
		read();
		for (const section of document.querySelectorAll("details[data-ui-collapsible]:not([data-ui-current])")) {
			const open = kept[section.dataset.uiCollapsible];
			if (typeof open === "boolean") section.open = open;
		}
	};

	document.addEventListener("click", (event) => {
		const section = event.target instanceof Element && event.target.closest("details[data-ui-collapsible] > summary")?.parentElement;
		if (!section || event.defaultPrevented) return;
		read(); // another tab may have kept others since
		kept[section.dataset.uiCollapsible] = !section.open; // the browser turns it after this
		try {
			localStorage.setItem(store, JSON.stringify(kept));
		} catch {} // full, or off
	});

	// While the page is read, and then once for each that htmx or the browser brings.
	const reading = new MutationObserver(all);
	reading.observe(document, { childList: true, subtree: true });
	document.addEventListener("DOMContentLoaded", () => {
		all();
		reading.disconnect();
	});
	for (const brought of ["htmx:afterSwap", "htmx:afterSettle", "htmx:historyRestore"]) document.addEventListener(brought, all);
	window.addEventListener("pageshow", (event) => event.persisted && all());
})();
