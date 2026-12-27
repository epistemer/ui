// enlarge shows a picture (an img or a canvas) as large as the window allows,
// in a dialog that goes when it closes. href, if there is one, is downloaded.
export function enlarge(picture, alt, texts, href) {
	const make = (tag, className, text) => Object.assign(document.createElement(tag), { className, textContent: text ?? "" });
	const d = make("dialog", "ui-dialog ui-zoom");
	d.setAttribute("aria-label", alt);
	picture.className = "ui-zoom-image";
	const actions = make("div", "ui-dialog-actions");
	if (href) {
		const a = make("a", "ui-button", texts.download);
		a.href = href;
		a.setAttribute("download", "");
		actions.append(a);
	}
	const close = make("button", "ui-button", texts.close);
	close.type = "button";
	close.dataset.variant = "ghost";
	close.dataset.tone = "neutral";
	close.addEventListener("click", () => d.close());
	actions.append(close);
	d.append(picture, actions);
	new MutationObserver(() => d.open || d.remove()).observe(d, { attributes: true, attributeFilter: ["open"] });
	document.body.append(d);
	d.showModal();
	close.focus();
}
