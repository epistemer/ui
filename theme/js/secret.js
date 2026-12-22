// <ui-secret> (secret-interface.md §3): copies a value shown one time. The
// value is read from the element's text at each click, and kept nowhere.

import { say, textsOf } from "./listbox.js";

const copiedFor = 2000; // ms the button says Copied

class UISecret extends HTMLElement {
	#up = false;
	#turn = 0; // the latest click's: an older one's answer is dropped
	#timer = 0;
	#saying = 0; // the status's words, on their way

	connectedCallback() {
		if (!this.#up) {
			this.#up = true;
			this.addEventListener("click", this);
		}
		this.querySelector("[data-ui-copy]").hidden = false;
	}

	disconnectedCallback() {
		this.#turn++;
		this.#rest();
	}

	handleEvent(event) {
		if (event.target.closest?.("[data-ui-copy]")) this.#copy();
	}

	async #copy() {
		const turn = ++this.#turn;
		const value = this.querySelector(".ui-secret-value");
		let copied = true;
		try {
			// No clipboard at all (a page not on https) throws here too.
			await navigator.clipboard.writeText(value.textContent);
		} catch {
			copied = false;
		}
		if (turn !== this.#turn) return;
		this.#rest();
		const texts = textsOf(this);
		const status = this.querySelector(".ui-secret-status");
		if (copied) {
			this.#word(texts.copied);
			this.#saying = say(status, texts.copied);
			this.#timer = setTimeout(() => this.#rest(), copiedFor);
			return;
		}
		// Not copied: select it, and say so in sight until the next try.
		getSelection()?.selectAllChildren(value);
		status.classList.remove("ui-visually-hidden");
		this.#saying = say(status, texts.selected);
	}

	#word(text) {
		this.querySelector("[data-ui-copy] > span").textContent = text;
	}

	// rest puts the words back as the server wrote them.
	#rest() {
		clearTimeout(this.#timer);
		clearTimeout(this.#saying);
		this.#word(textsOf(this).copy);
		const status = this.querySelector(".ui-secret-status");
		status.classList.add("ui-visually-hidden");
		status.textContent = "";
	}
}

if (!customElements.get("ui-secret")) customElements.define("ui-secret", UISecret);
