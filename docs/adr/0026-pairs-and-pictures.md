# ADR 0026: Forms in twos, pictures that are seen, and a record added from its picker

| | |
|---|---|
| Status | Accepted |
| Date | 2026-12-27 |
| Roadmap item | None: amendment A34 |
| Deciders | epistemer: forms in twos, which inputs have a row of their own, and `Add` and `Choose`. Claude, under the ownership terms, the rest |

## Context

A form was one column on any screen, so a record of twelve short values was a page to
scroll beside an empty half. A file field showed names, where somebody chooses between
photographs, and a saved file's name stood there three times. A browser's tab had no
icon unless the app wrote a tag for one.

An order for a customer who isn't there yet meant leaving a half filled form, adding the
customer on another page, and filling the form again (R12).

## Options

Which fields share a row:

1. **The app says**, with a method on the field or a layout of its own. Each form would be
   laid out by hand, and a form is a declaration.
2. **By the length of the value** (`maxlength`). A long name and a short code would swap
   places with a rule that has nothing to do with the page.
3. **By the kind of the control.** ui knows it for each field.

How a chosen picture gets onto the page:

1. An `<img>` with a `blob:` address, as `Previews()` did. An app's CSP has to allow
   `img-src blob:`, so it was opt-in, and no app opted in.
2. A `data:` address. The same, with `data:`.
3. **Painted on a `<canvas>`** from the file itself. No address, so no CSP is asked.

Where the tab's icon comes from:

1. A new method for the app's icon. It could be added later, for an app whose icon isn't
   on its pages.
2. **What the page shows as its brand**, `AppBrand` or `AuthBrand`: its picture, or the
   first letter of its name on the theme's colour.

How a record is added from its picker:

1. The app declares the fields again, beside the picker. Two forms for one record, and
   the second lacks what the first one checks.
2. The add form answers with an event that the app writes. Each app would write its own
   script for it.
3. **The picker names the page that adds one, and that page's own form is shown.** The
   handler says which record it saved.

## Decision

Option 3 for the row, 3 for the picture, 2 for the icon, 3 for adding.

- `wide` in `inputs` has every kind of control in one of two lists, and panics for one that
  is in neither. A short, single input shares a row: text, password, number, date,
  checkbox, toggle, select, remote select. What holds several or grows has the row:
  text area, several choices, group, list, files. A group pairs up the short fields in it.
- The width of the form decides, not the screen's: two columns from 688 px at the usual
  size of text, so a form in a dialog or on a phone is one column. It is CSS alone.
- Two fields side by side share their lines (`subgrid`): label, help, input, error, notes.
  A help text on one side moves both inputs.
- A picture, chosen or saved, is up to 160 px tall, in its shape and never larger than it is.
  A click opens it as large as the window. What the browser can't draw stays a name.
- `<prefix>/theme/<hash>/<letter>.svg` is the icon. The script adds the tag, and only where
  the page has no `<link rel="icon">`.

- `Field.Add(link)` and `Reply.Choose(id, names)`. Only the app knows the page, and the
  id that a record got. The name comes from the picker's own `Labeler`, so the new record
  reads as it will in the list.
- The dialog is one of its own, not the action dialog, which the form around the picker
  may stand in. The form in it is sent with htmx whatever the page around does, since a plain
  submit would lose the form underneath.

## Consequences

- Two exported names are new, `Field.Add` and `Reply.Choose`. `FieldSpec.Previews` stays and does nothing more, and
  an app may take `img-src blob:` out of its CSP.
- An odd short field leaves the other half of its row empty. Filling it would make the next
  form's last field jump.
- Two fields that belong together, such as a start and an end, are side by side only when
  they are declared one after the other. That order is the app's already.
- A saved picture shows when the app's `files.Stored` has `Href` and `Image`, as before.
- The icon needs the script. Without it the tab is as it was.
- A handler that doesn't say `Choose` still saves: the dialog closes, and nothing is chosen.
- A record that waits for an approval may not be in the picker's list yet. It is saved, not
  chosen, and a toast says so.
- `TestActs` opens a page in CI's browser from a server of its own, chooses, pastes and
  enlarges pictures that it makes itself, and adds a record from its picker: a wrong value,
  a right one, and the rest of the form as it was.
