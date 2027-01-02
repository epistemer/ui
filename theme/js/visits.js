// Tells the app which page was opened, for the recent ones of its menu (ui/nav, A37).
// A GET writes nothing (neozp D9), so this is a POST of its own once the page is there.
const opened = () => {
	const page = document.querySelector("[data-ui-nav-visit]")?.dataset;
	if (page) fetch(page.uiNavVisit, { method: "POST", body: new URLSearchParams({ at: page.uiNavAt }), redirect: "manual", keepalive: true }).catch(() => {});
};
addEventListener("pageshow", opened); // also one from the back-forward cache
document.addEventListener("htmx:afterSettle", (e) => e.detail?.boosted && opened());
document.addEventListener("htmx:historyRestore", opened);
