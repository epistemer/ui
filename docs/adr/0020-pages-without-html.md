# ADR 0020: Pages without HTML

| | |
|---|---|
| Status | Accepted |
| Date | 2026-12-22 |
| Roadmap item | Amendment A17 (ui#79) |
| Deciders | epistemer picked the proposal of ui#79; the names by Claude under neozp D19 |

## Context

An app built on ui was found with over a thousand hand-written HTML elements
in its pages. A third of them had a ui component the page ignored. The rest
had none: ui rendered a form's fields but not the form, a listing's table but
not a record's few rows, and had no plain paragraph. ui's own toy shop wrote
`<form>` and `<h2>` by hand, so an app that copied it did the same.

epistemer's bar is not fewer tags but a page that reads as a declaration, so
that an app is nearly all business logic.

## Options

1. **A rule and a check only.** It would refuse what ui can't yet say.
2. **Generic wrappers** (`elements.Form`, `elements.TableRow`): markup under
   another name. The page still lays out rows, labels and buttons by hand.
3. **Render what is already declared** (chosen). `forms.Form`,
   `tables.Table` and `actions.Action` hold everything the markup needs, so
   ui renders the whole of each: a form with its submit, a table's rows.

For the submit button: a label parameter would leave the permission, the
question and the reason to the page. An action has them, and the page already
declares actions.

For the rows alone: a flag on `Page` would need an address and a query it
doesn't have, so `Rows` is its own renderer over the same cells.

For `Serve`: every list handler had the same fourteen lines, and leaving out
one (the rejected export, the 422) is a bug nobody sees.

## Decision

`components.Form`, `TableView.Rows`, `Table.Serve` and `Empty`,
`elements.Paragraph` and `List`, and `ui.Zone`, as
[pages-interface.md](../pages-interface.md) says. No record's page made from
its list's columns: epistemer turned it down (ui#81), since a record's page
is expected to hold more details than the columns of a table. No preformatted-text
element: the one use found shows settings that belong in a `DetailList`.

## Consequences

- An app can refuse HTML elements in CI, and point at the table in §1.
- A cell's link is asked of the gate, so apps drop their own "link or text"
  cells.
- A page that wants a layout ui doesn't have asks for it here.
- `examples/shop`, which shows the kernel and forms without the visual
  packages, still writes its own markup, as its own component library.
