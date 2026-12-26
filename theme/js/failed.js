// A request of the script's that failed (A30): an answer that htmx doesn't
// swap, or none at all. The page stays as it was, so without a word a
// button that was refused looks like one that did nothing. The words are
// the page's own, in #ui-failed, which Toasts renders.
//
// Imported last: a part that says what failed beside its own control has
// said so by now (e.detail.uiSaid), or stopped the event.

function failed(e) {
	if (e.detail?.uiSaid) return;
	const words = document.getElementById("ui-failed");
	if (!words) return;
	for (const said of document.querySelectorAll("ui-toast[data-ui-failed]")) said.remove(); // one is enough
	document.body.append(words.content.cloneNode(true));
}

for (const event of ["htmx:responseError", "htmx:sendError", "htmx:timeout"]) document.addEventListener(event, failed);
