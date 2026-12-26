# ADR 0019: a table exports as CSV from its own handler

| | |
|---|---|
| Status | Accepted by Claude under neozp D19 (additive); epistemer can overturn it |
| Date | 2026-12-11 |
| Roadmap item | neozp#28 |
| Deciders | Claude |

## Context

Staff screens need "export this list as CSV", with the screen's filters, for
whoever may read the list (neozp#28). An encoder and a route written in each
app drift apart, and one that forgets to escape formulas looks the same as one
that doesn't. The export must pass the page's permission check, write exact
decimals and dates in a documented format, guard against formula injection, and
stream.

## Options

1. **A separate route per export.** The app declares `/orders.csv` with
   its own permission. Two declarations of one permission drift apart.
2. **The page's own handler answers a parameter** (chosen). `Bind` already
   reads the state; `Exporting` says the request wants the file and
   `WriteCSV` writes it. The permission check is the page's, by
   construction.
3. **A content type by `Accept`.** A download link can't set a header.

For the parameter: a reserved word such as `export` would make an
existing filter of that name panic (a change of meaning, so epistemer's).
`export.as` can't be a filter's name, as `size.was` can't.

For streaming: generated `List<Type>` returns a slice. Paging it a
thousand rows at a time with `NoTotal` fits every generated method
without a new models API; the key ends every sort, so offsets are stable.

For the format: Excel opens a UTF-8 file without a byte-order mark as the
system's code page, which garbles Arabic, so the file carries one. Header,
enum and boolean words follow the reader's language, as the page does;
numbers, dates and times use one fixed format so a spreadsheet computes
with them. A money column over minor units has no exact decimal ui can
know (ui imports no decimal library and the currency is the app's), so it
needs `CSV`.

## Decision

An `Exportable` table answers `export.as=csv` from the page's handler
with `WriteCSV`, in the format of
[export-interface.md](../export-interface.md). `CSVWriter` and `SafeCell`
are exported for apps with lists that aren't ui tables.

## Consequences

- A failure mid-stream aborts the response (`http.ErrAbortHandler`); a
  recovery middleware must re-panic it, as net/http expects.
- Large exports cost an offset scan per thousand rows. Keyset paging
  would need models to expose the last row's sort values; not needed yet.
- Later (neozp#28): Excel or PDF, and scheduled delivery through messages.
