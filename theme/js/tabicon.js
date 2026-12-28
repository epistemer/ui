// The tab's icon, for an app that declares none (ADR 0026): the picture that
// the page shows as its brand, or the first letter of the name there on the
// theme's colour, which the theme's own address draws. Nothing is guessed: a
// page that shows no brand gets no icon.

const themeAt = () => [...document.querySelectorAll('link[rel="stylesheet"]')].map((l) => l.href).find((h) => /\/theme\/[0-9a-f]+\.css$/.test(h));

// A name in letters beside the brand would be too small to read in a tab.
const square = (img) => img.naturalWidth > 0 && img.naturalWidth <= 1.5 * img.naturalHeight && img.naturalHeight <= 1.5 * img.naturalWidth;

async function tabIcon() {
	const brand = document.querySelector(".ui-app-brand, .ui-auth-brand");
	if (!brand || document.querySelector('link[rel~="icon"]')) return;
	const img = brand.querySelector("img");
	let href = "";
	if (img) {
		await img.decode().catch(() => {});
		if (square(img)) href = img.currentSrc;
	}
	const [letter] = /[\p{L}\p{N}]/u.exec(brand.textContent + (img?.alt ?? "") + (brand.querySelector("[aria-label]")?.getAttribute("aria-label") ?? "")) ?? [];
	const theme = themeAt();
	if (!href && letter && theme) href = theme.replace(/\.css$/, `/${encodeURIComponent([...letter.toLocaleUpperCase()][0])}.svg`);
	if (!href) return;
	const link = document.createElement("link");
	link.rel = "icon";
	link.href = href;
	document.head.append(link);
}
tabIcon();
