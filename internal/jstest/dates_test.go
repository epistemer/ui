package jstest

import "testing"

// What a person types is read as one day or none: never as a guess.
func TestReadDate(t *testing.T) {
	vm := loadWith(t, "../../theme/js/dates.js", `
const names = "january february march april may june july august september october november december".split(" ").map((n) => [n, n.slice(0, 3)]);
const french = "janvier f\u00e9vrier mars avril mai juin juillet ao\u00fbt septembre octobre novembre d\u00e9cembre".split(" ").map((n) => [n]);
const day_ = (text, months = names) => { const t = readDate(text, months); return t ? writeDate(t) : "none"; };
`)
	for text, want := range map[string]string{
		"2026-12-27":        "2026-12-27", // as a page writes it
		" 2026/3/4 ":        "2026-03-04",
		"2026 3 4":          "2026-03-04",
		"20261227":          "2026-12-27",
		"27/12/2026":        "2026-12-27", // the day can only be the first
		"12.27.2026":        "2026-12-27", // or the second
		"4-4-2026":          "2026-04-04",
		"3/4/2026":          "none", // April or March: people differ
		"27/12/26":          "none", // a year of two digits
		"27 Dec 2026":       "2026-12-27",
		"december 27 2026":  "2026-12-27",
		"2026 dec 27":       "2026-12-27",
		"27 ju 2026":        "none",
		"27 de 2026":        "none",
		"27th Dec 2026":     "2026-12-27",
		"27 de dec de 2026": "2026-12-27",
		"May 15 (not 2026)": "none", // what else it says, nobody read
		"sun 27 dec 2026":   "none",
		"27 dec":            "none",
		"2026-02-30":        "none", // no such day
		"2024-02-29":        "2024-02-29",
		"2026-13-01":        "none",
		"0007-01-02":        "0007-01-02",
		"12026-01-01":       "none",
		"2026-01-01 10:00":  "none",
		"tomorrow":          "none",
		"":                  "none",
		// Other digits, written as escapes: full width, and Thai.
		`\uff12\uff10\uff12\uff16-\uff11\uff12-\uff12\uff17`: "2026-12-27",
		`\u0e52\u0e50\u0e52\u0e56-\u0e51-\u0e59`:             "2026-01-09",
		// The marks that a right-to-left page puts around it.
		`\u200f2026-12-27\u200e`: "2026-12-27",
	} {
		expect(t, vm, `day_("`+text+`")`, want)
	}
	expect(t, vm, `day_("3 fev 2026", french) + " " + day_("3 F\u00c9V. 2026", french) + " " + day_("3 jui 2026", french) + " " + day_("3 juil 2026", french)`, "2026-02-03 2026-02-03 none 2026-07-03")
	// A month on or back keeps the day, or takes the month's last.
	expect(t, vm, `[1, -1, 12, -11, 13].map((n) => writeDate(plusMonths(readDate("2024-01-31"), n))).join(" ")`, "2024-02-29 2023-12-31 2025-01-31 2023-02-28 2025-02-28")
}

// The checks of a form know a date that a calendar serves, which is text to the
// browser: unreadable, and outside what the field takes.
func TestTheCheckOfATypedDate(t *testing.T) {
	run := page(t, "../../theme/js/forms.js", `
globalThis.Intl = { DateTimeFormat: class { constructor(lang, o = {}) { this.o = o; } format(t) { return "M" + t.getUTCMonth(); } } };
const from = el("input", { type: "text", id: "from", name: "from", min: "2026-05-04", max: "2026-06-01", "data-ui-date": "", "data-ui-texts": '{"invalid":"Not a date","min":"Too early","max":"Too late","required":"Needed"}' });
const f = el("form", {}, el("div", { class: "ui-field" }, from));
document.body.append(f);
const wrong = (v) => { from.value = v; return wrongWith(from); };
const sends = (v) => { from.value = v; return !fire(f, new Event("submit", { bubbles: true })).defaultPrevented; };
`)
	run(`["2026-05-04", "2026-06-01", "", "20 / 5 / 2026"].map(wrong).join("|")`, "|||")
	run(`["2026-05-03", "2026-06-02", "3/4/2026", "soon"].map(wrong).join("|")`, "Too early|Too late|Not a date|Not a date")
	run(`sends("soon") + " " + f.querySelectorAll(".ui-field-error").length + " " + (document.activeElement === from)`, "false 1 true")
	run(`sends("2026-05-04") + " " + sends("")`, "true true")
	// Enter sends it before anything says that it changed.
	run(`sends("20 / 5 / 2026") + " " + from.value`, "true 2026-05-20")
}
