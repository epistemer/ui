# Amendment A16: a table as a CSV file

neozp#28. Additive, so ui's call under neozp D19; epistemer can overturn
any part. Design: [ADR 0019](adr/0019-csv-export.md). Built 2026-12-11.

## What an app writes

```go
var Orders = tables.New("orders", c.ID,
	tables.Col(c.Email).Searchable(),
	tables.Col(c.Total).Amount(money).CSV(exactTotal), // an integer Amount needs CSV to export
	…
).Label(L10nOrders).Exportable()

func (a *App) orders(w http.ResponseWriter, r *http.Request) error {
	st := Orders.Bind(r)
	if st.Exporting() { // after the page's own permission check: it is the page's handler
		if err := st.WriteCSV(w, a.q.ListOrderListView); err != tables.ErrExportRejected {
			return err
		}
	}
	… the page as before; a rejected export answers as a rejected page
}
```

## New identifiers

```go
package tables

func (t *Table[R]) Exportable() *Table[R]            // offer the table as a CSV file
func (c Column[R]) CSV(f func(R) string) Column[R]   // the cell's text in the file, in place of its value

func (st *State[R]) Exporting() bool                 // export.as=csv on an Exportable table
func (st *State[R]) WriteCSV(w http.ResponseWriter,
	list func(context.Context, listing.Source) ([]R, int64, error)) error

var ErrNotExportable, ErrExportRejected error        // errors.tables.not_exportable, .export_rejected

// View gains:
Export templ.SafeURL // the file of every page of these rows; "" unless Exportable and the page has rows

// The file format, for anything that writes a CSV for people:
type CSVWriter struct{ /* unexported */ }
func NewCSVWriter(w io.Writer) *CSVWriter
func (c *CSVWriter) Write(cells ...string) error
func (c *CSVWriter) Flush() error
func SafeCell(s string) string
```

`components.TableOf` renders `Export` as a link under the pager
(`<table>-export`, key `ui.components.table.export`, "Download as CSV",
class `ui-table-export`). It sits in the results, so a new sort or filter
gives it the new address.

## Behaviour

- **The parameter** is `export.as=csv` (`<name>.export.as` when
  `Prefixed`). A filter can't be named with a dot, so no declaration
  changes meaning. It is one of the table's own parameters (`View.Own`),
  and no link or state form carries it on.
- **Which rows**: every row the state's search and filters select, in its
  sort with the key last, ignoring page and size. `WriteCSV` asks `list`
  for them a thousand at a time with `NoTotal`, so they are never all in
  memory. One read-only, repeatable-read transaction gives a file of one
  moment.
- **Which columns**: the ones the page shows, in order; `Hidden` ones are
  left out.
- **Refusals**: not `Exportable`, a state that isn't valid, or a first
  `list` call that fails: nothing is written and the error is returned. A
  failure after the first bytes is logged with `slog` (level error, the
  table's name, the rows written and the error; net/http logs nothing for
  an abort) and then panics with `http.ErrAbortHandler`, so the download
  fails rather than ending short.
- **Response**: `200`, `text/csv; charset=utf-8`,
  `Content-Disposition: attachment; filename="<name>.csv"`,
  `Cache-Control: no-store`, `X-Content-Type-Options: nosniff`.
- **`Check`** fails an `Exportable` table with a shown `Amount` column over
  an integer and no `CSV`: its exact decimal is the app's.

## The file

| Part | Written as |
|---|---|
| Encoding | UTF-8 with a byte-order mark, so Excel reads Arabic |
| Lines | CRLF (RFC 4180), quoting as RFC 4180 |
| Header | each column's label, in the reader's language |
| Text | as it is |
| Integer | decimal digits, `-` when negative |
| Number | a numeric's exact digits; a float's shortest exact form, never an exponent |
| Amount over an integer | what `CSV` returns |
| Bool | the reader's word for yes or no (`ui.elements.bool.yes`/`.no`) |
| Enum | the option's label, in the reader's language |
| Date | `2006-01-02`; `infinity` or `-infinity` |
| Time | RFC 3339 with fractions as needed, in the time's own location, as the page shows it |
| Null | an empty cell |
| A cell starting `=`, `+`, `-`, `@`, tab, CR or LF | an apostrophe before it, unless it is a plain number such as `-12.50` |
| A part after a `;` or a tab inside a cell, starting `=`, `+`, `-`, `@`, CR or LF | an apostrophe before that part (`a;=1` is written `a;'=1`), unless it is a plain number: a spreadsheet whose separator is `;`, or tab-separated text, reads it as a new cell |
