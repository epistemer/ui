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
func (c Column[R]) CSVContext(f func(context.Context, R) string) Column[R] // A42: the same in the reader's language; the last of the two wins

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
| A cell starting `=`, `+`, `-`, `@`, tab, CR or LF, after spaces and what isn't seen too (A42) | an apostrophe before it, unless it is a plain number such as `-12.50` |
| A part after a `;` or a tab inside a cell, starting `=`, `+`, `-`, `@`, CR or LF, after the same | an apostrophe before that part (`a;=1` is written `a;'=1`), unless it is a plain number: a spreadsheet whose separator is `;`, or tab-separated text, reads it as a new cell |

# Amendment A22: an export that is an action

Approved by epistemer on 2026-12-22: the file is saved first, and the browser
is led to it. Decided by epistemer on 2026-12-23: a table has this or
`Exportable`, never both, and the action posts, so no form opens before it. Reasons: [ADR 0023](adr/0023-export-actions.md). Additive;
`Exportable` and `WriteCSV` stay as they are.

`Exportable`'s file is a GET link. An export that is recorded, needs a
permission of its own or asks a question first can't be one, since a GET
changes nothing.

## What an app writes

```go
var export = actions.New(L10nExport).Icon(icons.Download())

var orders = tables.New("orders", c.ID, …).Label(L10nOrders).
	ExportAs(func(context.Context) actions.Bound { return export.To(adminroutes.OrdersExport()) })

func (a *App) ordersExport(w http.ResponseWriter, r *http.Request) error {
	st := orders.Bind(r)  // the action's address carries the page's search, filters and sort
	var file bytes.Buffer // or a file being saved
	switch err := st.WriteFile(&file, q.ListOrderListView); {
	case err == tables.ErrExportRejected:
		return components.Reply(w, r).Fail(err).Else(adminroutes.Orders())
	case err != nil:
		return err
	}
	link, err := a.keep(r.Context(), file.Bytes()) // record it, and save it for who asked
	if err != nil {
		return err
	}
	return components.Reply(w, r).Go(link) // the browser saves it, and the page stays
}
```

## New identifiers

```go
package tables

func (t *Table[R]) ExportAs(f func(context.Context) actions.Bound) *Table[R]

func (st *State[R]) WriteFile(w io.Writer,
	list func(context.Context, listing.Source) ([]R, int64, error)) error

// View gains:
ExportItem *actions.Item // nil without ExportAs, when the gate refuses it, or with no rows
```

`components.TableOf` renders `ExportItem` as a button where `Exportable`'s
link would be, with the same id (`<table>-export`). The label, icon,
`Confirm` question and `Unless` reason are the action's.

## Behaviour

- **The address** is the action's own link, with the table's search, filters
  and sort added to its query. The page, its size and the page's other
  parameters aren't: the file has every page.
- **The gate** hides the action when it refuses the action's link, which the
  handler's own guard refuses too.
- **`WriteFile`** writes the bytes `WriteCSV` writes, and sets no header. It
  returns every error, a late one too: what was written is the whole file only
  when it returns nil, so save it after that.
- **The file's own address is the app's to guard.** The action's permission
  covers the POST alone. The address ends up in logs and in the browser's
  history, so a name nobody can guess isn't enough: its handler checks that
  the export is the asker's, and that they may still export, and the file is
  deleted after a while. The toy shop's is there for 15 minutes, for who asked.
- **The file is sent with** `Content-Disposition: attachment`, or the
  browser leaves the page to show it.
- **The button must not be disabled while it waits** (`hx-disabled-elt` in the
  action's `Attrs`): htmx leaves it disabled after a redirect, since it takes
  the page to be going away, and here the page stays.

## Mistakes

| Mistake | Found |
|---|---|
| `ExportAs` and `Exportable` on one table: the link would get round what the action records | `Check`, and the first use |
| A shown `Amount` column over an integer with no `CSV` | `Check`, and the first use |
| The action is bound to a link that isn't a POST, or is a `Dialog` | the page panics |
| `WriteCSV` on a table with `ExportAs` | `ErrNotExportable` |
