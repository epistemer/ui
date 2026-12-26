# ADR 0015: the command palette, and a nested module that reads handlers

| | |
|---|---|
| Status | Locked by epistemer on 2026-11-28 with the defaults of P4–P8, P10 and A10.1–A10.5. Amendment A10 ([palette-interface.md](../palette-interface.md)). Reviewed: [0027](../reviews/0027-a10-draft.md) |
| Date | 2026-11-28 |
| Roadmap item | ui-inventory's "command palette for global search"; neozp H5 and [neozp ADR 0002](https://github.com/epistemer/neozp/blob/main/docs/adr/0002-route-search-parameters.md); Confab's F13 |
| Deciders | epistemer decided the split on 2026-11-28; the names and P4–P8, P10 and A10.1–A10.5 wait for the lock. Claude proposes |

## Context

A large app needs a global search in its top bar that finds a page by name.
Three modes cover it:

- every searchable route;
- `/` for views, which holds the view in a chip and opens it with the
  typed text as its search;
- `@` for entities, which holds an entity's search route in a chip and
  opens the chosen record.

These modes alone reach a route with parameters only through an entity.

neozp decided on 2026-11-28 that a route with parameters opens a form for
them. The answers were:

1. `//h:search` stays opt-in.
2. A parameter names its source with `//h:param <name> from <key>`.
3. The glue is a nested ui module that requires handlers.

handlers' A9 gives each parameter a `Kind`, `Bits`, `From` and, for text
types, a generated `Canon`. It also gives `Table.Link`, which builds a link
from values, and `Hit.Link`.

## Decision

- **The element is in ui's root,** and handlers' facts are read in
  `ui/palette`.
  - `components.Palette` and `PaletteItems` speak in ui's own terms:
    links, labels, chips.
  - Only `ui/palette` maps a `handlers.Hit` or `handlers.Param` to them.
  - This keeps the root free of handlers, as `ui.Link` and the flash
    interface did. The dependency points from the UI to handlers, which the
    rule of 2026-11-16 asks for.
- **One description, two presentations.** An entity route (not a view, one
  parameter, with a source) asks for its record inline, in the palette, in the
  `@` mode. Every other route with parameters opens the same fields as a form
  in a dialog. Both come from `Param`, and the entity flow is a form with one
  remote field.
- **Widgets follow kinds; good widgets follow sources.**
  - A kind gives a text input, a checkbox or a number input with the range
    of its bits.
  - A parameter with a source gets the remote select (ADR 0011). For the
    parameters people use most, records and locales, the source matters
    more than the type.
- **Two checks, one truth.** Field rules come from the kind, so errors land
  on their field, including `Canon` for text types. `Table.Link` then parses
  as the binder will, so the palette can't build a link the route would
  refuse.
- **No new protocol for records.** An entity's chip searches its source
  through ui's suggestions protocol (R5), the remote select's. One route
  serves both.
- **The app owns the routes** (P8). `Search`, `Form` and `Go` are methods
  that three app routes call. Auth, recovery, labels and the route table
  stay handlers', and the palette's own routes appear in it like any other.
- **The guard decides what shows.** Search filters through it.
  - `Form` and `Go` ask it again about the target, and answer 404 for a
    refused route (A10.2).
  - A source the guard refuses leaves the field its kind's input, not a
    broken remote select.

## Alternatives

- **The bridge in handlers** (`handlers/palette`, as `authguard` bridges
  auth). This was turned down by epistemer's answer 3. It would also put
  templ and ui's markup in handlers' repository.
- **The app writes the glue.** Every app would repeat the mapping from kind
  to field, and the entity flow.
- **The element in `ui/palette` too.** Then the catalogue and every ui
  test would need handlers. Splitting keeps the element testable with
  uitest alone.

## Consequences

- ui `v0.6.0` with `palette/v0.6.0` (the nested module's tag), which requires handlers `v0.5.0`.
  Nothing in the root breaks.
- The combobox's keyboard and search move into a shared script module.
- Confab places `Element()` in its bar, deletes its `/search` page and
  gives its locales and events sources.
