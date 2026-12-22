# A filter on an array — Developer Interface (amendment A24)

Additive: ui's call under neozp D19, taken by Claude on 2026-12-22; epistemer
can overturn any of it. It needs models' amendment A12 (`column.Many`,
`listing.Has`), which is after models v0.7.0.

## 1. What it is for

A list often filters by a record that another table links to its rows: the
orders with this product, the staff of this shop. Until now such a filter was
a query of the page's own. With A24 the view holds those records' ids as an
array, and the page declares the filter as it does any other:

```sql
CREATE VIEW order_list_view AS
  SELECT o.id, o.email, o.status,
    ARRAY(SELECT l.product_id FROM order_line l WHERE l.order_id = o.id)::bigint[] AS product_ids
  FROM "order" o;
```

```go
tables.Col(c.ProductIds).Hidden().Filter().Remote(adminroutes.ProductSearch(), h.products),
```

An array of an enum's values needs no search, since it has its options:

```go
tables.Col(c.PaymentKinds).Hidden().Filter(),
```

## 2. What a column of many values does

models gives an array of text, integers or an enum the kind `column.Many`, and
says in `Elem` what its values are.

| `Elem` | Filter | Query |
|---|---|---|
| Integer, Text | one record, picked in the remote select of `Remote(search, labeler)` | `listing.Has` its id |
| Enum | a select of the column's options, as an Enum column's | `listing.Has` the option's `Value()` |

- The parameter is the column's name, as for any filter, and the chip names
  the value: `labeler`'s text, or the option's label.
- A value that isn't of `Elem`'s kind, or an option not offered, is rejected
  with the same errors as on a column of one value.
- A row whose array is empty or null is in no filter's results.
- One value at a time, as an Enum column's filter picks one.
- The column is hidden, so a page, `Rows` and the CSV file are as without it.

## 3. Mistakes

`Check` reports a column of many values that is shown, `Sortable`, or a
`Filter()` over text or integers without `Remote`: nobody types an id. `New`
panics on `Searchable` and `Amount`, as it does on any column not of their
kind.

## 4. Choices

| | Choice | Taken | Alternative |
|---|---|---|---|
| M1 | How it is declared | With what a column of one value has: `Hidden().Filter().Remote(…)` | A method of its own |
| M2 | A shown column | Refused, so that nobody reads ids in a cell. A page that wants the names has them in the view as one text | A cell of several values |
| M3 | Text and integers without `Remote` | Refused | A text box for one exact value |
| M4 | Several values picked at once | Not here: no filter of a table does that yet | "Any of" these, for every kind together |

## 5. Tests

`tables/many_test.go` covers the query, the chips, what is rejected and what
is refused. The toy shop's orders filter by a product of their lines. models
tests `listing.Has` on PostgreSQL.
