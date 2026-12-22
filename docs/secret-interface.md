# A secret shown one time — Developer Interface (amendment A20)

Approved by epistemer on 2026-12-22. Additive: every declaration that
compiled still does.

## 1. The declaration

```go
func Secret(label i18n.Ter, value string) SecretSpec

func (s SecretSpec) Attrs(a templ.Attributes) SecretSpec
```

```templ
@components.Secret(L10nStoreKey, key)
```

For a key or a password that was just made and won't be shown again: its
label, the value in fixed-width text, and a button that copies it. A value
that can be read again is a `DetailRow`; the key of an authenticator app goes
beside its picture, `QR(…).Secret(…)`.

## 2. What it renders

- `<ui-secret class="ui-secret">` with the label, the value and the button.
- **The value is there once,** as escaped text in `<code dir="ltr"
  translate="no">`. It is never in an attribute, an id or a script.
- One click on the value selects all of it. A long one wraps. Its spaces and
  line ends are kept, but a browser reads `\r\n` in a page as `\n`.
- **The button is `hidden` until the script shows it.** Without script the
  value is text to select, and there is no dead button.
- The button's name says what it copies: "Copy New store key".
- ui's words are `ui.components.secret.copy`, `.copy_label` (one `%s`, the
  label), `.copied` and `.selected`.
- `Attrs` reaches the `<ui-secret>`, merged as elsewhere. It can't change
  `data-ui-texts`.
- A blank label or a blank value panics at render. No panic or error of ui
  holds the value, and a spec printed in a log shows an address in its place.

## 3. What the script does

`<ui-secret>` is a custom element, so it works in a page, in a swap and in
the action dialog.

- A click gives the clipboard the element's exact text.
- Once the browser has copied, the button says "Copied" for two seconds, and
  a `role="status"` element says it to a screen reader.
- **It never says "Copied" when nothing was copied.** Where the browser has no
  clipboard for the page (one not on https), or refuses, the value is selected
  and a line under it says so: "Couldn't copy. The text is selected, ready for
  you to copy." The line stays until the next try.

## 4. What the page does itself

ui draws the value. Keeping it secret is the handler's:

- **Show it in the answer to the POST that made it.** Don't redirect: the
  value would have to travel in an address, a flash message or a session.
- **Send `Cache-Control: no-store`** with that answer.
- **Never put the value in an address, a flash message or a toast.**
- **Never log it.**
- **Store only its hash.** For a password people choose, use a password hash.

```go
if f.Submit(r.Context(), r) {
	w.Header().Set("Cache-Control", "no-store")
	body = storeKeyMade(till.Value(), a.Store.NewKey(till.Value()))
}
```

Two things to know:

- **Make it with a form,** a `Dialog` action that opens one, or a page. A
  button of `ActionButtons` that posts directly swaps nothing in, so the key
  in its answer would never be seen.
- Loading the answer's page again posts again, after the browser asks, and
  makes a second key.

The toy shop's "New store key" (`internal/toyshop`) does all of this, in the
action dialog and on a page without script.

## 5. Tests

`catalogtest` renders the story `components/secret`. The script is tested in
`internal/jstest`: the exact text, a refusal, no clipboard, two clicks, and
the element taken out while the browser asks.
