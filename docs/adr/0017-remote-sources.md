# ADR 0017: a remote source per record type, served by a one-line handler

| | |
|---|---|
| Status | Accepted by epistemer on 2026-11-29, with the lock of A11 ([w-interface.md](../w-interface.md) §3, §4) |
| Date | 2026-11-28 |
| Roadmap item | W0.1 |
| Deciders | epistemer named the problem (a search handler and a Labeler per field) and chose a one-line handler per record type (2026-11-28); the names were locked with A11 on 2026-11-29. Claude proposed |

## Context

A remote select needs two things from the app (ADR 0011):
- a search route whose handler lists rows and renders `Suggestions`;
- a `listing.Labeler` that names the chosen id.

Both are written by hand for each record type. The toy shop has two of
each. zp had 13 record searches, so an app of zp's size writes 13 handlers
and 13 labelers that differ only in a view, a key, a label and the columns
searched. They also drift apart: one trims, one sorts, one forgets the key
as a tie-break. Every column a handler needs is already in models'
generated column set and List method.

epistemer's answer: a route for each record type stays, but its body is
one call.

## Options

1. **A source per record type, behind one route each** (chosen by
   epistemer). The source is built from the List method and columns. It is
   the Labeler, and its `Serve` is the handler.
2. **One mounted route for every source** (`/suggest/{source}`). It
   needs its own permission or a per-source guard, which declares a
   permission a second time.
3. **The search rides on the target's table route.** It covers only
   targets with a table page, and zp's searches included records nested
   under a parent.

## Decision

Option 1, `ui/remote`: `remote.New(list, key, label)` with `Search`,
`Sort` and `Scope`; `LabelOf` and `Serve` (w-interface.md §3).

- **The route is the app's**, declared as any route is, so handlers'
  permission and ui's gate (`actions.Allowed` of the search link) apply
  unchanged.
- **`Serve` pages** with `offset` and renders `components.Next`, which
  reverses R6 as epistemer asked.
- **The key is a 64-bit integer** (epistemer, W4): a text key panics for
  now, so `LabelOf` refuses text that doesn't parse as an int64 without
  asking the database. Other key types come later, additively. Keys are
  `bigint`, because an `int4` key past 2³¹ would still reach the database.

## Consequences

**Becomes easier:**
- A remote field costs a source and a one-line method.
- Labels, search and order are the same for every record type.
- The palette's entity chips can use the same source.

**Costs:**
- A source holds a List function, so it is built where the queries are
  (the app's constructor), not at package level (F11's pattern).
- `ui/remote` is one more generic API. Its type parameter is inferred
  from the List method, so a call site never names it.

**Changes elsewhere:**
- The toy shop's handlers and Labelers go.
- Apps' own search handlers keep working.
