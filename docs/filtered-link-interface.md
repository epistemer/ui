# A link to a table with its filters set: Developer Interface (amendment A29)

Additive, for v0.14.0. Taken by Claude under the ownership terms. It needs
models' amendment A14 (`column.Only`), which is in models v0.9.0.

## 1. What it is for

A page often leads to a list that is already narrowed: "12 orders wait", which
opens the orders with that state picked. The link wrote the table's parameters
as text:

```go
adminroutes.Orders().With(url.Values{c.State.Name: {"waiting"}})
```

A column with no filter on that page, another view's column, a value that the
filter doesn't take, a range written as one parameter, a table that became
`Prefixed`: each compiled, and the page listed every row or answered with an
error on the filter.

## 2. The contract

```go
package tables

// Address is a link that takes a query and stays what it is, as the ones that
// handlers generates do.
type Address[L any] interface {
	ui.Link
	With(url.Values) L
}

// Only is the link to, which leads to the page of this table, with the
// table's filters set.
func (t *Table[R]) Only[L Address[L]](to L, only ...column.Only[R]) L
```

```go
c := models.OrderListViewColumns
Orders.Only(adminroutes.Orders(), c.State.Is(models.OrderStateWaiting), c.PlacedAt.From(monday)) // PlacedAt a date
```

- The filters show as set, and the person can take them off. What `to` has in
  its query stays, but for the parameters that the filters write and the table's
  page.
- The link keeps its route, so the gate still hides it from somebody who may not
  open the page.
- `Is` is a filter of one value; `Has` one on a `column.Many`; `From`, `To` and
  `Is` a range of numbers or dates.

It panics, as a declaration does, where the page would show something else than
the link says:

- a column that has no `Filter` on this table;
- a question that the filter can't ask: `Not` and `Before` on any, `From` and
  `To` on a filter of one value;
- a column of moments: its filter has whole days in the person's zone, and a
  moment isn't one;
- two answers to one parameter, a link with no address or with a query that can't be
  read, or a table that `Check` refuses.

**A value that no filter can say** gives a link with no address, `L`'s zero value,
which every component shows as text. A link is often made for each row
(`Column.Link`, a record's `FactsOf`), from what the database holds, and one such row
must not end the page for the others. These are: blank text, which is no filter, and
text with space around it, which the field trims; a number or a date that isn't
finite; a date outside the years 0 to 9999; a number of more digits than a `float64`
has, which is what the filter's field holds.

## 3. Choices

| | Choice | Taken | Alternative |
|---|---|---|---|
| L1 | Where it lives | On the table, which knows its filters and its prefix | A function of a link and columns, which would know neither |
| L2 | What it answers | The link's own type | `ui.URL`, which has no route: the gate then shows a link that leads to a refusal |
| L3 | A filter that the page can't show | Panics, and a value that it can't gives no address | Left out, so that the page lists every row under a link that says otherwise |
| L4 | A search or a sort in the link | Not here; `to` may have them in its query | More parameters of `Only` |
