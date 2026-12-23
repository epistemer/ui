# ADR 0023: An export that is an action

| | |
|---|---|
| Status | Accepted |
| Date | 2026-12-22 |
| Roadmap item | Amendment A22 |
| Deciders | epistemer: an export is an action, and its file is saved first (2026-12-22); a table has one kind of export, and the action posts (2026-12-23); the rest by Claude under neozp D19 |

## Context

A table's CSV is a GET link ([ADR 0019](0019-csv-export.md)). Some exports are
recorded, or need a permission that seeing the page doesn't give, or a
question first. A GET changes nothing, so a link can do none of these.

## Options

1. **The action saves the file and leads to it** (chosen). The answer is
   `Reply.Go`, which works with script and without. The record and its file are
   one thing, and the file can be opened again. Each export takes storage.
2. **The action answers with the file.** Nothing is stored. htmx reads the
   answer to its request as a page's part, so ui would need a second kind of
   action that posts without it, whose errors have no toast.
3. **A page of its own for each export.** It needs nothing new, and a click
   more.

For the address: the handler must select what the page showed. Posting the
filters as fields would need a second way to bind a table, so they travel in
the query, as the page's own do.

## Decision

`Table.ExportAs`, `View.ExportItem` and `State.WriteFile`, as
[export-interface.md](../export-interface.md) says. The action has to post,
and a table can't have both this and `Exportable`.

## Consequences

- An app guards the saved file's address, which the action's gate doesn't
  cover, and deletes files after a while. ui keeps none.
- `WriteFile` returns a failure after the first bytes, where `WriteCSV` aborts
  the response: nobody has been sent anything yet.
- The table adds its parameters to whatever link the action has, so an app's
  generated link stays as it is.
