package jstest

import "testing"

// oncePage is a page with a form, an action and an export, and a clock that the
// test moves on. post submits the form and says whether the browser sends it; ask
// is a press on an action, and says whether htmx sends it.
const oncePage = `
let clock = 0;
globalThis.performance = { now: () => clock };
const left = {};
globalThis.navigation = { addEventListener: (type, f) => (left[type] = f) };
globalThis.addEventListener = (type, f) => (left[type] = f);
const form = el("form", { method: "post", action: "/toys" }), action = el("button", {}), file = el("button", {});
document.body.append(form, action, el("div", { class: "ui-table-export" }, file));
const press = (more = {}) => { const e = new Event("submit", { bubbles: true, ...more }); form.dispatchEvent(e); left.submit(e); return e.defaultPrevented ? "no" : "sent"; };
const post = (more) => { const was = press(more); tick(); return was; };
let told = 0;
document.addEventListener("htmx:beforeRequest", () => told++);
const ask = (elt) => { const e = new Event("htmx:beforeRequest", { bubbles: true, detail: { elt } }); return elt.dispatchEvent(e) ? "sent" : "no"; };
const answer = (elt, header, stays, says = "/toys") => { const e = new Event("htmx:beforeOnLoad", { bubbles: true, detail: { elt, xhr: { getResponseHeader: (n) => (n === header ? says : null) } } }); if (stays) elt.addEventListener("htmx:beforeOnLoad", (e) => e.preventDefault()); elt.dispatchEvent(e); };
`

func TestWhatIsSentIsSentOnce(t *testing.T) {
	for name, tc := range map[string]struct{ run, want string }{
		"a form":                          {`post() + " " + post()`, "sent no"},
		"a form, at once":                 {`press() + " " + press()`, "sent no"},
		"a form for this tab":             {`form.setAttribute("target", "_SELF"); post() + " " + post()`, "sent no"},
		"a button for this tab":           {`form.setAttribute("target", "_blank"); const submitter = el("button", { formtarget: "" }); post({ submitter }) + " " + post({ submitter })`, "sent no"},
		"a form, when the page stayed":    {`post(); clock = 10_001; post()`, "sent"},
		"a form, and the person stops":    {`post(); left.navigateerror(); tick(); post()`, "sent"},
		"a form after a file came":        {`globalThis.clearTimeout = (id) => (later[id - 1] = () => {}); post(); left.navigateerror(); left.navigate(); tick(); post()`, "no"},
		"a form, and back to the page":    {`post(); left.pageshow({ persisted: true }); post()`, "sent"},
		"a form before the last picture":  {`post(); left.pageshow({ persisted: false }); post()`, "no"},
		"a search":                        {`form.setAttribute("method", "get"); post() + " " + post()`, "sent sent"},
		"a button with a method":          {`form.setAttribute("method", "get"); const submitter = el("button", { formmethod: "post" }); post({ submitter }) + " " + post({ submitter })`, "sent no"},
		"a form for another tab":          {`form.setAttribute("target", "_blank"); post() + " " + post()`, "sent sent"},
		"a form that an app's script has": {`document.addEventListener("submit", (e) => { if (!globalThis.proved) e.preventDefault(); }); const first = post(); globalThis.proved = true; first + " " + post()`, "no sent"},
		"and that it sends at once":       {`let sent = ""; document.addEventListener("submit", (e) => { if (e.again) return; e.preventDefault(); sent = press({ again: true }); }); post() + " " + sent`, "no sent"},
		"and that another listener has":   {`const ui = left.submit; left.submit = (e) => { ui(e); if (!globalThis.proved) e.preventDefault(); }; const first = post(); globalThis.proved = true; first + " " + post()`, "no sent"},
		"an action":                       {`answer(action, ""); ask(action)`, "sent"},
		"an action that leads on":         {`answer(action, "HX-Redirect"); ask(action) + " " + told`, "no 0"},
		"an action that loads the page":   {`answer(action, "HX-Refresh", false, "true"); ask(action)`, "no"},
		"an action that doesn't":          {`answer(action, "HX-Refresh", false, "false"); ask(action)`, "sent"},
		"another action than that":        {`answer(action, "HX-Redirect"); ask(form)`, "sent"},
		"an export, whose page stays":     {`answer(file, "HX-Redirect"); ask(file)`, "sent"},
		"a picker, whose dialog stays":    {`answer(action, "HX-Redirect", true); ask(action)`, "sent"},
	} {
		t.Run(name, func(t *testing.T) {
			page(t, "../../theme/js/once.js", oncePage)(tc.run, tc.want)
		})
	}
}
