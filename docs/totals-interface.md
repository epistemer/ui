# A table's totals: Developer Interface (amendment A19)

Approved by epistemer on 2026-12-22. Additive: every declaration that
compiled still does, and a table with no `Total` renders as before.
[ADR 0021](adr/0021-totals.md) has the reasons.

## 1. Declare it, then give it

```go
func (c tables.Column[R]) Total() tables.Column[R]
func (v tables.View[R]) Totals(sum R) tables.View[R]
```

```go
tables.Col(c.Fees).Amount(money).Total()      // this column has a total

view := st.Page(rows, n).Totals(sum)          // sum is a row of the same type
```

- **The app's own query adds up**, over every row the search and filters
  select, on every page. ui never adds: a page holds only its own rows.
- `sum` is a row of the table's type with its Total columns set. The rest of
  it is never read, except by a function of the column's own (`Amount`,
  `Cell`), which gets the whole row.
- `Totals` returns a changed copy.

A state asks for a page, so the query of the sums has to drop its limit and
offset first. With them it would add up the page:

```go
q := st.ListingQuery()
q.Limit, q.Offset = 0, 0
```

Run it in the same read-only transaction as the list, so the two agree.

`Table.Serve` (A17) has no place for this query, so a table with a `Total`
binds by hand: `st := orders.Bind(r)`, the list, the sums, then
`st.Page(rows, n).Totals(sum)`.

## 2. What is shown

A `<tfoot>` of one row, a cell for each of the head's:

| Under | The foot has |
|---|---|
| A column with `Total` | `sum`'s value, drawn as the column's cells are: its `Amount`, number or `TableView.Cell`. A null is `Empty`, and `Amount` isn't asked about it; a `TableView.Cell` gets it, as in any row |
| The first shown column without one | "Total" (`ui.components.table.total`), a `<th scope="row">`. A total before it says "Total" itself, out of sight, since the `<th>` heads only what follows |
| Any other column, the checkboxes, the actions | nothing |

- The foot is in the results element, so a sort, a page or a filter swaps it
  with the rows.
- A rejected or empty page has no foot, whether `Totals` was called or not.
- The CSV export has no total line, which a spreadsheet would count twice.
- `TableView.Rows` (A17) shows no totals and needs none.
- **An action that changes a total answers with `Refresh`.** `Replace` and
  `Remove` change one row and leave the foot as it was. An action that
  changes a value the table searches or filters by changes a total too: the
  row may no longer be among those summed.

## 3. Mistakes

| Mistake | Found |
|---|---|
| `Total` on a column that isn't an Integer or a Number, on a `Hidden` one, or on one with `Link` or `Image` | `New` panics |
| Every shown column has a `Total`, so no cell is left for the row's name | `Check`, and the first use |
| `Totals` on a table with no `Total` column, or on a view of rows alone | `Totals` panics |
| A page with rows, of a table with a `Total`, rendered without `Totals` | `TableView.Page` panics as it renders, naming the table and the column |

The last is a panic since a forgotten total would look like a table that has
none.

## 4. For an app that renders the view itself

```go
type Foot[R any] struct {
	Sum   R      // the row Totals was given
	Cells []Cell // one per shown column, as a Row's; Blank under a column with no Total
}
```

`View.Foot` is a `*Foot[R]`, nil when there are no totals. `Cell.Blank` marks
a cell to leave empty. `Head.Total` says the page owes the column a total.

## 5. Tests

The toy shop's orders show it, with `Store.SumOrderListView` as the query, and
so does the story `components/table`, variant `totals`.
