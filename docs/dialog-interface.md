# What a dialog action opens, in the dialog or on its page — Developer Interface (amendment A28)

Additive. Taken by Claude on 2026-12-25 under the ownership terms; the name and
E1 to E4 are Claude's picks, which epistemer can overturn.

## 1. What it is for

A `Dialog` action opens a form in the action dialog. The same address is also a
page: without script, in a new tab, or after a reload. So every handler of such a
form asked where it was, and answered twice:

```go
form := components.Form(saveReassign.To(to), f.Form)
if components.InActionDialog(r) {
	return render(w, r, status, templ.Join(components.ActionTitle(title), form.InDialog(true)))
}
return h.page(w, r, status, title, form.Cancel(back))
```

In one app five pages held that `if`. Each had to remember the title, `InDialog`,
leaving Cancel out, and that a dialog shows no refusal but 422; one of the five
turned its 409 into a 422 by hand, and the others didn't need to yet.

## 2. `components.DialogOrPage`

```go
func DialogOrPage(w http.ResponseWriter, r *http.Request, status int, title i18n.Ter,
	body templ.Component, page func(status int, body templ.Component) error) error
```

```go
form := components.Form(saveReassign.To(to), f.Form).Cancel(back)
return components.DialogOrPage(w, r, status, title, form, func(status int, body templ.Component) error {
	return h.page(w, r, status, title, body)
})
```

- **In the action dialog** (`InActionDialog(r)`) it writes `ActionTitle(title)` and
  `body`. **Anywhere else** it calls `page` with the status and the body, and the
  app puts them in its own page, with the title as its heading.
- **A `Form` in the body, at any depth, answers where it is shown** (E1): in the
  dialog as with `InDialog(true)`, where its Cancel closes the dialog (A32); on the
  page as any form. So
  the form is declared once, Cancel included. `InDialog` stays for a handler that
  writes the answer itself.
- **A status of 400 or more reaches the dialog as 422** (E2), the one refusal
  that ui's `responseHandling` swaps in: a 409 there would show nothing. `page`
  gets the status as it is.
- **The answer has `Vary: HX-Request, HX-Target`** (E3) in both cases, since one
  address has two bodies.
- **The body may be anything** (E4), not only a form: the answer to the POST that
  made a key shows a `Secret` in the same place.
- A body that fails to render in the dialog returns its error with nothing
  written, so the app's error page can answer.
- A nil title, body or page panics.

The answer after the submit went through is `Reply`'s, as before.

The example to copy is `action` in the toy shop (`internal/toyshop`).
