# Pages without HTML — Developer Interface (amendment A17)

Proposed in [ui#79](https://github.com/epistemer/ui/issues/79) and
[ui#81](https://github.com/epistemer/ui/issues/81), and picked by epistemer
on 2026-12-22. Additive: every declaration that compiled still
does. [ADR 0020](adr/0020-pages-without-html.md) has the reasons. Two changes
of what is rendered are marked **[changed]**.

## 1. The rule

An app writes no HTML element. Its page says what it shows, and ui writes the
markup:

| The page has | It says |
|---|---|
| A list | a `tables.Table` over a models view, answered by `Table.Serve` (§5) |
| A form | a `forms.Form`, rendered by `components.Form` (§2) |
| One record | a view of its own, with more facts than its list's, declared by `components.FactsOf` and `ActionTabs` ([A26](facts-interface.md)) |
| A few rows of a record | a `tables.Table`, by `TableView.Rows` (§3) |
| A change | an `actions.Action`, by the row's menu, `ActionButtons`, or a form's submit |
| A heading, a sentence, a short list | `elements.Heading`, `Paragraph`, `List` (§4) |
| A long text somebody wrote | `elements.Prose` (§4A) |

A page that needs an element ui has no name for is a gap in ui: it is
reported here and filled here. The page shell (`layout`), Card, Alert, Tabs,
EmptyState and the rest are as they were.

## 2. A page's form (`components.Form`)

```go
func Form(submit actions.Bound, f *forms.Form) FormSpec

func (s FormSpec) Cancel(to ui.Link) FormSpec
func (s FormSpec) InDialog(in bool) FormSpec
func (s FormSpec) Before(parts ...templ.Component) FormSpec // A26
func (s FormSpec) Attrs(a templ.Attributes) FormSpec
```

```templ
@components.Form(saveSupplier.To(adminroutes.SupplierNewSubmit()), f.Form).Cancel(adminroutes.Suppliers())
```

- *(A33)* A refused form opens with an alert: how many fields are wrong, a link to each
  with its error, in the page's order, and the form's own error. The errors that no field
  shows (a hidden field's, or one of a field that the page left out) are there without a
  link. It has the focus (`tabindex="-1" autofocus`).
- It writes the `<form>`, the form's own error (`f.Control().Err()`: what `Fail`
  and `Check` give, not a field's) in a danger Alert,
  a field for each control and a row with the submit button and Cancel.
- **The submit is a declared action.** Its label, icon, `Danger` tone,
  `Confirm` question and `Unless` reason are the button's. When the gate
  refuses the address, or with `If(false)`, the whole form isn't there.
- **The method is the link's**: GET or POST. Any other panics, since a form
  without script can send no other (neozp D11), and so does a `Dialog`
  action, which opens a form.
- A form with a file field, in a group or a list's rows too, posts as
  `multipart/form-data`.
- `Cancel` isn't there when the gate refuses its page.
- `Before(parts...)` puts parts inside the form above its fields, such as a
  table's selectable rows that the submit is about (A26).
- `InDialog(components.InActionDialog(r))` makes the 422 of a refused submit
  take the form's place in the action dialog. Its Cancel closes the dialog, with
  or without `Cancel(to)`, whose address is for the page (A32). Under
  `DialogOrPage` ([dialog-interface.md](dialog-interface.md), A28) a form does
  this by itself.
- **Children take the place of the fields** when they write anything: rows to
  tick (§3), or `inputs.Field` in an order of the page's own.
- With an `Unless` reason, Enter in a field sends nothing either.
- `Attrs` can't change method, action, enctype or novalidate, nor say them
  htmx's way (`hx-post`, `hx-encoding`; in a dialog `hx-target`, `hx-swap` and `hx-sync` too).
- `Attrs(templ.Attributes{"autocomplete": "off"})` is for a form that asks for a secret which
  isn't the reader's own password, such as a service's key (A41). Without it the
  browser puts the login that it has saved for the app into the secret and the field
  before it, and the save sends both.

A button that only posts, with nothing to fill in, is still an action
(`ActionButtons`), not a form.

## 3. A table's rows alone (`TableView.Rows`)

```go
func (tv *TableView[R]) Rows(rows []R) RowsSpec[R]

func (s RowsSpec[R]) Key(k string) RowsSpec[R]
func (s RowsSpec[R]) Label(l i18n.Ter) RowsSpec[R]
func (s RowsSpec[R]) Selectable(chosen ...string) RowsSpec[R]
func (s RowsSpec[R]) Row(row R) templ.Component
func (s RowsSpec[R]) RowID(key string) string

func (t *tables.Table[R]) Rows(ctx context.Context, rows []R) tables.View[R]
func (t *tables.Table[R]) Empty(text i18n.Ter) *tables.Table[R]
```

For the few rows a record's page holds, which its handler already has: the
declared table's caption, heads, cells and row actions, and nothing around
them (no search, filters, sort links, pager or address).

- A row action answers with the same declaration:
  `Reply(w, r).Replace(rows.RowID(k), rows.Row(r))`, or `Remove`. `Refresh`
  doesn't work: there is no address to ask. `TableView.Row` is a row of the
  table's page, whose checkbox is another.
- `Key` sets apart two of the same table on one page: the table's id is
  `<name>-rows-<key>`, and its rows' ids start with it, so a record can be in
  both. Without a key, row ids are the table's.
- With no rows, the caption stays and the table says `Empty`'s text under it,
  or "Nothing here yet.". `Empty` is also what a page of the table says when
  there are no rows at all; a search that finds nothing keeps its own words.
- **`Selectable` is for a form around the rows** (`Form`): each row gets a
  checkbox named `SelectionName()`, the head one for all, and the handler
  reads `t.Selected(r)`, as for bulk actions. `chosen` are ticked at first.
  A table with no text column to name its rows panics, with rows or without.

When to use which: a list with an address of its own is `Page` with `Bulk`
actions; rows picked while filling in a form are `Rows(…).Selectable()`; a
choice among fixed options is a forms field (`Enum`, `Texts`).

## 4. Text (`elements.Paragraph`, `elements.List`)

```go
func Paragraph(text i18n.Ter) ParagraphSpec // <p class="ui-paragraph">; .Muted(), .Attrs(…)
func List(items ...templ.Component) templ.Component // <ul class="ui-bullets">
```

`Paragraph` is a sentence or two on a page. It is not a second way to say
what ui covers: a value is `Text`, a message with a tone is `Alert`, nothing
to show is `EmptyState`, help for a field is the field's `Help`. `List` is a
few links or words; records with more than one fact each are rows (§3), and
labels with values are `FactsOf` (A26). A blank text and an empty list write
nothing; an item that writes nothing gets no bullet.

## 4A. Long text (`elements.Prose`) *(A18)*

```go
func Prose(text string) ProseSpec

func (p ProseSpec) Lang(code string) ProseSpec
func (p ProseSpec) Attrs(a templ.Attributes) ProseSpec
```

```templ
@elements.Prose(terms.Body).Lang(terms.Language)
```

- For a text kept as data: terms, a message, a note. The page's own words
  stay a `Paragraph`, which takes a translation key; a value of a word or a
  line stays a `Text`. That is the whole choice: who wrote it, and how long.
- A blank line starts a paragraph, drawn as `Paragraph` draws one. A line
  break inside a paragraph stays. `\r\n`, as a browser posts a textarea, is
  one line end, and so is each other line end Unicode has, which pasted text
  holds (`U+2028`, `\v`, `U+0085`). `U+2029` and `\f` end a paragraph.
- Nothing in the text is markup: all of it is escaped.
- `Lang` is the language the record keeps for the text, which need not be
  the page's. It sets `lang`, and `dir` from the app's locale of that
  language and script (`ar-EG`'s for `ar`, not for `ar-Latn`). With no
  language, or one the app has no locale for, `dir="auto"`: the text's first
  letters decide. `ar_EG` is `ar-EG`; a code that isn't a well-formed
  language tag, such as `arabic`, sets no `lang`.
- A blank text writes nothing. `Attrs` can't change `lang` or `dir`.

## 5. A list page

```go
func (t *tables.Table[R]) Serve(w http.ResponseWriter, r *http.Request,
	list func(context.Context, listing.Source) ([]R, int64, error),
	page func(status int, v View[R]) error) error
```

`Serve` is the whole handler of a page whose list is one table. It binds the
request, answers the CSV export of an `Exportable` table, runs the generated
`List<Type>`, and gives `page` the view with the status to answer (422 for a
filter that doesn't parse). `list`'s error is returned before anything is
written; in an export of more than one batch, a later one cuts the file off,
as `WriteCSV` does. A page of two tables still binds each,
and so does a table with a `Total` column
([totals-interface.md](totals-interface.md)): its page needs the state, to ask
for the sums of what it selects, and `page` gets none.

```go
func (h *H) Orders(w http.ResponseWriter, r *http.Request) error {
	return orders.Serve(w, r, h.q.ListOrderListView, func(status int, v tables.View[models.OrderListView]) error {
		return h.page(w, r, status, ordersPage(v))
	})
}
```

**[changed]** A `Col(c).Link(f)` whose address the request's `actions.Gate`
refuses shows its text with no link. With no gate in the context, nothing is
asked, as before.

**[changed]** A table with no `Searchable` column has no search box. It used
to show one that searched nothing. It leaves the page's `q` alone, and Enter in
its page size submits it.

## 6. The zone of times (`ui.Zone`)

```go
var Zone = NewProvider[*time.Location](nil)
func InZone(ctx context.Context, t time.Time) time.Time
```

Set once per request, `ui.Zone.With(ctx, loc)`: `elements.DateTime`, a
table's Time cells, the days of its Time filters and its CSV export are in
it. With none, a time shows in its own location and a filter's day is UTC's,
as before. Dates have no zone, and a form's time field declares its own
(`forms.TimeIn`).

## 7. Tests

`catalogtest` renders the stories `components/form`, `components/rows`,
`elements/paragraph`, `elements/prose` and `elements/list`; the toy shop's
pages hold no HTML element. `ui-table`'s ticking is tested in `internal/jstest`. No two
components may give the same class a rule of its own
(`theme`, `TestNoTwoComponentsShareAClass`).
