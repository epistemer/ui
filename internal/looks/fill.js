// Says which fields the browser filled in by itself, and goes on to the next
// page. It fills them in after the page has loaded and says nothing of it, so
// the page waits as long as no person would.
const filled = () => [...document.querySelectorAll("input:autofill")].map((e) => e.name).join(" ");
for (let i = 0; i < 20 && !filled(); i++) await new Promise((go) => setTimeout(go, 100));
await fetch("/filled" + location.pathname, { method: "POST", body: filled() });
const next = document.querySelector("[data-next]")?.dataset.next;
if (next) location.assign(next);
