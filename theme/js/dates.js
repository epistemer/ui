// Dates as text (A35): what a person typed, read as a day, and a day written as
// a page writes it, 2006-01-02. For <ui-calendar> and the checks of a form.

// A day is midnight UTC, so that no clock change moves it.
export const day = (y, m, d) => {
	const t = new Date(Date.UTC(2000, m - 1, d));
	t.setUTCFullYear(y, m - 1, d); // Date.UTC takes the year 7 for 1907
	return t;
};
export const parts = (t) => [t.getUTCFullYear(), t.getUTCMonth() + 1, t.getUTCDate()];
export const real = (y, m, d) => {
	const t = day(y, m, d);
	return y >= 1 && y <= 9999 && parts(t).join() === [y, m, d].join() ? t : null;
};
const two = (n) => String(n).padStart(2, "0");
export const writeDate = (t) => {
	const [y, m, d] = parts(t);
	return `${String(y).padStart(4, "0")}-${two(m)}-${two(d)}`;
};
const DAY = 864e5;
export const plus = (t, days) => new Date(t.getTime() + days * DAY);
// plusMonths keeps the day where the month has it, and takes its last day where
// it doesn't.
export const plusMonths = (t, n) => {
	const [y, m, d] = parts(t), first = day(y, m + n, 1), [fy, fm] = parts(first);
	return day(fy, fm, Math.min(d, parts(day(fy, fm + 1, 0))[2]));
};

// Any numbering's digits, as 0 to 9: each has its ten in a row.
const latin = (s) =>
	s.replace(/\p{Nd}/gu, (c) => {
		let zero = c.codePointAt(0);
		for (let i = 0; i < 9 && /\p{Nd}/u.test(String.fromCodePoint(zero - 1)); i++) zero--;
		return /[0-9]/.test(c) ? c : String(c.codePointAt(0) - zero);
	});
const bare = (s) => s.normalize("NFKD").replace(/\p{M}/gu, "").toLowerCase();

// monthOf is the month that a word names, whole or by a start of three letters
// and more that no other month has, or 0.
const monthOf = (word, months) => {
	const has = (fits) => months.flatMap((names, i) => (names.some((name) => fits(bare(name))) ? [i + 1] : []));
	const whole = has((name) => name === word), begun = word.length > 2 ? has((name) => name.startsWith(word)) : [];
	return whole[0] ?? (begun.length === 1 ? begun[0] : 0);
};

// readDate is the day that a text says, or null. The year is written whole, first or
// last. Two numbers that could each be the month say no day, unless they are the
// same: which comes first differs between people, and a wrong guess would look
// right. months are the page's names of them, which a text may have instead.
export function readDate(text, months = []) {
	const s = latin(text.normalize("NFKC")).replace(/\p{Cf}/gu, "").trim();
	// Beside the month's name a word of one or two letters says nothing: 27th, de.
	const n = s.match(/\d+/g) ?? [], words = (s.match(/\p{L}[\p{L}\p{M}]*/gu) ?? []).map(bare);
	const long = words.filter((w) => w.length > 2), word = long[0] ?? words[0];
	if (long.length > 1) return null;
	const num = n.map(Number), whole = (i) => n[i]?.length === 4;
	if (word) {
		const m = monthOf(word, months);
		if (!m || n.length !== 2 || whole(0) === whole(1)) return null;
		return whole(0) ? real(num[0], m, num[1]) : real(num[1], m, num[0]);
	}
	if (/^\d{8}$/.test(s)) return real(+s.slice(0, 4), +s.slice(4, 6), +s.slice(6));
	if (n.length !== 3 || whole(0) === whole(2)) return null;
	if (whole(0)) return real(...num);
	const [a, b, y] = num;
	if (a > 12 || a === b) return real(y, b, a);
	return b > 12 ? real(y, a, b) : null;
}

// wrongDate is what is wrong with the text of an input that a calendar serves,
// by the name that the browser's own check has for it, or "".
export function wrongDate(input) {
	const s = input.hasAttribute?.("data-ui-date") ? input.value.trim() : "";
	if (!s) return "";
	const t = readDate(s, monthsOf(input));
	if (!t) return "badInput";
	const min = input.getAttribute("min"), max = input.getAttribute("max"), v = writeDate(t);
	return min && v < min ? "rangeUnderflow" : max && v > max ? "rangeOverflow" : "";
}

// tidyDate writes a date that was typed as a page writes it.
export function tidyDate(input) {
	const t = input.hasAttribute?.("data-ui-date") && readDate(input.value, monthsOf(input));
	if (t) input.value = writeDate(t);
}

// The page's language, or the browser's where Intl has none of that name.
export const langOf = (el) => {
	const lang = el.closest("[lang]")?.getAttribute("lang") || undefined;
	try {
		new Intl.DateTimeFormat(lang);
		return lang;
	} catch {
		return undefined;
	}
};
export const says = (lang, o) => {
	const f = new Intl.DateTimeFormat(lang, { calendar: "gregory", numberingSystem: "latn", timeZone: "UTC", ...o });
	return (t) => f.format(t);
};
const known = new Map();
export function monthsOf(el) {
	const lang = langOf(el);
	if (!known.has(lang)) {
		const forms = ["long", "short"].flatMap((month) => [says(lang, { month }), (t) => says(lang, { month, day: "numeric" })(t).replace(/[\d\s.,]+/g, " ").trim()]);
		known.set(lang, Array.from({ length: 12 }, (_, i) => forms.map((f) => f(day(2024, i + 1, 1)))));
	}
	return known.get(lang);
}
