// Fills in a holiday's dates as somebody would, and tells what the help text
// under them said each time.
const help = () => document.querySelector("[hx-get]");
const wait = async (ok) => {
	for (let i = 0; i < 50 && !ok(); i++) await new Promise((go) => setTimeout(go, 100));
};
const type = (name, value) => {
	const field = document.querySelector(`[name="${name}"]`);
	field.value = value;
	for (const kind of ["input", "change"]) field.dispatchEvent(new Event(kind, { bubbles: true }));
};
// A module runs before the page's own scripts have looked at the page.
if (document.readyState !== "complete") await new Promise((go) => addEventListener("load", go, { once: true }));
const said = [help().textContent.trim()];
type("from", "2027-03-01"); // answered slowly, and too late
await new Promise((go) => setTimeout(go, 300));
type("until", "2027-03-05");
await wait(() => help().textContent.includes("5"));
await new Promise((go) => setTimeout(go, 1500)); // the slow answer would be here by now
said.push(help().textContent.trim());
type("from", "2027-04-01"); // the session ended: a sign-in page
await new Promise((go) => setTimeout(go, 1000));
said.push(help().textContent.trim());
type("none", "a note"); // what the text isn't worked out from
await new Promise((go) => setTimeout(go, 500));
const form = help().closest("form");
form.addEventListener("reset", (e) => e.preventDefault(), { once: true }); // one that the page stops
form.reset();
await new Promise((go) => setTimeout(go, 500));
form.reset();
await wait(() => help().textContent.includes("reset"));
said.push(help().textContent.trim());
await fetch("/result", { method: "POST", body: said.join("|") });
