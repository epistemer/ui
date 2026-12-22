# ADR 0021: A table's totals

| | |
|---|---|
| Status | Accepted |
| Date | 2026-12-22 |
| Roadmap item | Amendment A19 |
| Deciders | epistemer approved `Total` and `Totals`; the view's shape by Claude under neozp D19 |

## Context

A listing of money often ends in a line of totals. A table had no place for
one, so a page put the figures somewhere else, in its own words and format.
What the reader wants is the total of everything the search and filters
select. A table's view holds one page of that.

## Options

1. **A row of sums from the app** (chosen). The column says it has a total,
   and the page gives a row of the same type, added up by its own query. The
   column's own format applies, since the sum is a value of that column. The
   app writes one more query.
2. **ui adds up the page's rows.** Nothing to write, and wrong from the second
   page on: the figure changes as the reader pages. ui also imports no
   decimal library, so it can't add an exact number.
3. **A `DetailList` above the table.** It needs nothing new. The page formats
   each figure again, the figures don't sit under their columns, and they are
   outside the results, so a sort or a filter that swaps those leaves them
   behind.

For a total that was declared and not given: showing nothing would look like
a table with no totals, and a blank or a zero like a wrong one. It panics.

For the view: custom cells are functions of a row, so the cells of the foot
aren't enough to draw it. `Foot` holds the row of sums beside them, as `Row`
holds its row.

## Decision

`Column.Total`, `View.Totals` and `View.Foot`, as
[totals-interface.md](../totals-interface.md) says. The CSV has no total
line.

## Consequences

- One more query for a page with totals. models generates none, so the app
  writes it from the state's `ListingQuery`, without its limit and offset.
- An action that changes a total answers with `Refresh`. The toy shop's
  delete did `Remove` and now does that.
- The foot scrolls with the table. It doesn't stick to the bottom as the head
  does to the top: with collapsed borders its line would scroll away from it.
