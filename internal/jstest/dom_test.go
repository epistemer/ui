package jstest

import (
	"testing"

	"github.com/dop251/goja"
)

// dom is a small document for the scripts that listen on it: elements in a
// tree, simple selectors (a compound of a tag, classes, attributes, :scope >,
// :not() and :disabled, in lists and with > and descendant combinators),
// events that reach the document (capture first, then the bubble), files, and
// timers that run on tick().
const dom = `
globalThis.window = globalThis;
const later = [];
globalThis.setTimeout = (f) => later.push(f);
globalThis.clearTimeout = () => {};
const tick = () => { while (later.length) later.shift()(); };
const camel = (s) => s.replace(/-(.)/g, (_, c) => c.toUpperCase());
const dashed = (s) => "data-" + s.replace(/[A-Z]/g, (c) => "-" + c.toLowerCase());
const splitTop = (s, sep) => { const out = [""]; let depth = 0; for (const c of s) { if ("([".includes(c)) depth++; if (")]".includes(c)) depth--; if (c === sep && !depth) out.push(""); else out[out.length - 1] += c; } return out.map((x) => x.trim()).filter(Boolean); };
class Element {
	constructor(tag) {
		this.tag = tag; this.attrs = {}; this.children = []; this.parentElement = null; this.text = "";
		this.dataset = new Proxy({}, {
			get: (_, k) => (dashed(k) in this.attrs ? this.attrs[dashed(k)] : undefined),
			set: (_, k, v) => { this.attrs[dashed(k)] = String(v); return true; },
			deleteProperty: (_, k) => delete this.attrs[dashed(k)],
			has: (_, k) => dashed(k) in this.attrs,
		});
		this.style = {};
	}
	get isConnected() { return document.contains(this); }
	get id() { return this.attrs.id ?? ""; } set id(v) { this.attrs.id = v; }
	get className() { return this.attrs.class ?? ""; } set className(v) { this.attrs.class = v; }
	get hidden() { return "hidden" in this.attrs; } set hidden(v) { if (v) this.attrs.hidden = ""; else delete this.attrs.hidden; }
	get textContent() { return this.text + this.children.map((c) => c.textContent).join(""); }
	set textContent(v) { this.children = []; this.text = String(v); }
	set innerHTML(v) { this.html = v; }
	getAttribute(n) { return this.attrs[n] ?? null; }
	setAttribute(n, v) { this.attrs[n] = String(v); }
	removeAttribute(n) { delete this.attrs[n]; }
	hasAttribute(n) { return n in this.attrs; }
	toggleAttribute(n, on) { if (on) this.attrs[n] = ""; else delete this.attrs[n]; }
	append(...xs) { for (const x of xs) { if (typeof x === "string") { const t = new Element("#text"); t.text = x; t.parentElement = this; this.children.push(t); } else { x.remove(); x.parentElement = this; this.children.push(x); } } return this; }
	prepend(x) { x.remove(); x.parentElement = this; this.children.unshift(x); }
	after(x) { x.parentElement = this.parentElement; this.parentElement.children.splice(this.parentElement.children.indexOf(this) + 1, 0, x); }
	replaceChildren(...xs) { this.children = []; this.text = ""; this.append(...xs); }
	remove() { const p = this.parentElement; if (p) p.children = p.children.filter((c) => c !== this); this.parentElement = null; }
	contains(x) { for (; x; x = x.parentElement) if (x === this) return true; return false; }
	compound(s, scope) {
		const parts = s.match(/:not\([^)]*\)|:scope|:disabled|\[[^\]]*\]|\.[\w-]+|^[\w-]+/g) ?? [];
		return parts.length > 0 && parts.every((p) => {
			if (p.startsWith(":not(")) return !splitTop(p.slice(5, -1), ",").some((q) => this.compound(q, scope));
			if (p === ":scope") return this === scope;
			if (p === ":disabled") return Boolean(this.disabled);
			if (p[0] === ".") return this.className.split(/\s+/).includes(p.slice(1));
			if (p[0] === "[") { const m = /^\[([\w-]+)(?:([~^]?)=['"]?([^'"\]]*)['"]?)?\]$/.exec(p); if (!(m[1] in this.attrs)) return false; const v = this.attrs[m[1]]; return m[3] === undefined || (m[2] === "~" ? v.split(" ").includes(m[3]) : m[2] ? v.startsWith(m[3]) : v === m[3]); }
			return this.tag === p;
		});
	}
	fits(s, scope) {
		const steps = s.replace(/\s*>\s*/g, " > ").split(/\s+/);
		const go = (el, i) => {
			if (!el || !el.compound(steps[i], scope)) return false;
			if (i === 0) return true;
			if (steps[i - 1] === ">") return go(el.parentElement, i - 2);
			for (let p = el.parentElement; p; p = p.parentElement) if (go(p, i - 1)) return true;
			return false;
		};
		return go(this, steps.length - 1);
	}
	matches(s) { return splitTop(s, ",").some((q) => this.fits(q, this)); }
	closest(s) { for (let el = this; el; el = el.parentElement) if (el.matches(s)) return el; return null; }
	querySelectorAll(s) { const out = []; const walk = (el) => { for (const c of el.children) { if (splitTop(s, ",").some((q) => c.fits(q, this))) out.push(c); walk(c); } }; walk(this); return out; }
	querySelector(s) { return this.querySelectorAll(s)[0] ?? null; }
	addEventListener(type, f) { ((this.heard ??= {})[type] ??= []).push(f); }
	dispatchEvent(e) { fire(this, e); return !e.defaultPrevented; }
	focus() { document.activeElement = this; }
	blur() { document.activeElement = document.body; fire(this, new Event("focusout", { bubbles: true })); }
}
class HTMLElement extends Element {}
class HTMLInputElement extends HTMLElement {
	constructor() { super("input"); this.value = ""; this.files = []; this.validity = {}; this.maxLength = -1; this.checked = false; this.disabled = false; }
	get type() { return this.attrs.type ?? "text"; } set type(v) { this.attrs.type = v; }
	get name() { return this.attrs.name ?? ""; } set name(v) { this.attrs.name = v; } get accept() { return this.attrs.accept ?? ""; }
	get multiple() { return "multiple" in this.attrs; }
	setCustomValidity(s) { this.validity = { customError: Boolean(s) }; this.said = s; }
	get form() { return this.closest("form"); }
}
class HTMLFormElement extends HTMLElement { constructor() { super("form"); } get elements() { return this.querySelectorAll("input"); } }
Object.assign(globalThis, { Element, HTMLElement, HTMLInputElement, HTMLFormElement, HTMLSelectElement: class {}, HTMLTextAreaElement: class {} });
globalThis.Event = class { constructor(type, o = {}) { Object.assign(this, { type, isTrusted: false }, o); } preventDefault() { this.defaultPrevented = true; } stopImmediatePropagation() { this.stopped = true; } stopPropagation() { this.stopped = true; } };
globalThis.DataTransfer = class { constructor() { this.files = []; this.items = { add: (f) => this.files.push(f) }; } };
const heard = [];
globalThis.document = new Element("#document");
document.body = new HTMLElement("body");
document.append(document.body);
document.activeElement = document.body;
document.documentElement = new Element("html");
document.createElement = (t) => (t === "input" ? new HTMLInputElement() : new HTMLElement(t));
document.addEventListener = (type, f, o) => heard.push({ type, f, capture: o === true || Boolean(o?.capture) });
// The window's own events are heard as "window:" and their name.
globalThis.addEventListener = (type, f) => heard.push({ type: "window:" + type, f, capture: false });
function fire(el, e) {
	e.target ??= el;
	const run = (f) => { if (!e.stopped) f(e); };
	for (const h of heard) if (h.capture && h.type === e.type) run(h.f);
	for (let p = el; p && p !== document && !e.stopped; p = e.bubbles ? p.parentElement : null) for (const f of p.heard?.[e.type] ?? []) run(f);
	if (e.bubbles) for (const h of heard) if (!h.capture && h.type === e.type) run(h.f);
	return e;
}
// person is an event of someone at the page.
const person = (el, type, more) => fire(el, new Event(type, Object.assign({ bubbles: true, isTrusted: true }, more)));
// el makes an element from its tag, attributes and children.
const el = (tag, attrs, ...children) => {
	const e = tag === "input" ? new HTMLInputElement() : tag === "form" ? new HTMLFormElement() : new HTMLElement(tag);
	Object.assign(e.attrs, attrs);
	return e.append(...children);
};
`

// page loads a script into dom with a page of setup's elements, and returns
// what runs a line of script and compares its result with want.
func page(t *testing.T, path, setup string) func(js, want string) {
	t.Helper()
	vm := loadWith(t, path, dom+setup)
	return func(js, want string) {
		t.Helper()
		expect(t, vm, js, want)
	}
}

func expect(t *testing.T, vm *goja.Runtime, js, want string) {
	t.Helper()
	v, err := vm.RunString(js)
	if err != nil {
		t.Fatalf("%s: %v", js, err)
	}
	if want != "" && v.String() != want {
		t.Errorf("%s:\n got %q\nwant %q", js, v, want)
	}
}
