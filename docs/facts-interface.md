# A record's page, declared — Developer Interface (amendment A26)

Additive. Decided by epistemer on 2026-12-23: a fact is a table's column,
"Reused but aliased" (F1). The alias's names and F2 to F5 are Claude's picks,
which he can overturn.

## 1. What it is for

A page of one record laid itself out: a Card, its header and heading, a
`DetailList`, and for each fact a `DetailRow` with the renderer of its kind
and, for a link, an `if` that asked the gate. With A26 the page declares
those facts over the generated columns of the record's own view, as a list
declares its table:

```go
var orderFacts = components.FactsOf(L10nOrderDetails,
	components.FactCol(c.Customer).Link(func(o models.OrderView) ui.Link { return adminroutes.Customer(o.CustomerID) }),
	components.FactCol(c.Status),
	components.FactCol(c.Total).Amount(money),
	components.FactCol(c.PlacedAt),
	components.FactCol(c.Note),
).
	Cell(c.Status, statusBadge).
	Cell(c.Note, func(o models.OrderView) templ.Component { return elements.Prose(o.Note).Lang(o.NoteLang) })
```

```templ
@orderFacts.Of(order)
```

**This isn't the record's page made from its list's columns**, which
epistemer turned down on 2026-12-22 (`TableView.Details`,
[ui#81](https://github.com/epistemer/ui/issues/81)), since "the detail page is
assumed to contain more *details* than the table columns". It still is:
`FactsOf` takes no table. A record has a view of its own (`order_view` beside
`order_list_view`), with more facts than the list's, and only the way to say
how a column is drawn is shared, under a name of its own. An app can pass it a list view's columns;
the skill says not to.

## 2. The section (`components.FactsOf`)

```go
type FactColumn[R any] = tables.Column[R]

func FactCol[R any](c column.Column[R]) FactColumn[R]

func FactsOf[R any](title i18n.Ter, cols ...FactColumn[R]) *FactsView[R]

func (v *FactsView[R]) Cell(c column.Column[R], f func(R) templ.Component) *FactsView[R]
func (v *FactsView[R]) Check() error
func (v *FactsView[R]) Of(r R, more ...templ.Component) templ.Component

func Fact(label i18n.Ter, value templ.Component) templ.Component
```

- Declared once, at package level or in the app's constructor. A page with
  several sections declares one of each.
- **A fact is `FactCol(c)`**, with `Link`, `Amount`, `Image` and `Zoom` as a
  list's column has them. `FactColumn` is an alias, so the compiler takes a
  `tables.Col` for one too: the name is for whoever reads the page, and `Check`
  refuses what only a list has.
- `Of` writes a Card, its header with a level 2 heading of the title, and a
  `DetailList`: a row for each column, in order, then `more`.
- **A value is the table's cell of that column**, by the same code: a link the
  gate refuses is its text, a time is `elements.DateTime` in `ui.Zone`, an
  enum a badge, a bool a tick, an `Image` can `Zoom`, a null or a blank text
  is `elements.Empty`.
- `Cell` draws one column its own way, as `TableView.Cell` does, and a nil
  component is `elements.Empty`. It panics after the first `Of`: every request
  shares the declaration.
- `Fact` is a value the view doesn't hold, for `more`.
- What a `Cell` or a `Fact` gives that writes nothing, as `Prose` does for a
  blank text, is `elements.Empty`, so the page needs no `if`.
- The record's actions go in the `PageHeader`, as `ActionButtons`.

## 3. Mistakes

`Check` reports the first one, and `Of` panics on it: no title, no columns, a
column twice, a `Cell` for a column that isn't there, a column of many values,
without a label or without a `Get`, what `tables.New` refuses of `Link`, `Amount`, `Image` and
`Zoom`, and what only a list has: `Searchable`, `Sortable`, `Filter`,
`Remote`, `Hidden`, `Total`, `CSV`. An app's test calls `Check`.

## 4. The hook in tables (`Column.Fact`)

```go
func (c tables.Column[R]) Fact() (tables.Head, func(context.Context, R) tables.Cell, error)
```

What `FactsOf` reads of a column. Go gives a package's own fields to no other
package of the module, so it is exported. An app has no need of it.

## 5. A record's tabs (`components.ActionTabs`)

```go
func ActionTabs(label i18n.Ter, items []actions.Item, current ui.Link) templ.Component
```

```templ
@components.ActionTabs(L10nOrder, actions.Resolve(ctx,
	viewOrder.To(adminroutes.Order(o.ID)),
	viewPayments.To(adminroutes.OrderPayments(o.ID)).Unless(shop.HasPayments(o)),
), adminroutes.Order(o.ID))
```

- The tabs are pages, as `Tabs`' are. One the viewer may not open isn't
  there, and one with an `Unless` reason is `Tab(…).Disabled` with it.
- The tab whose address is `current`'s is the page shown. It stays current
  when its action has a reason: the viewer is already on that page.
- An action that isn't a plain GET link panics. No items render nothing.

## 5A. A link worded by the page (`components.AllowedLink`)

```go
func AllowedLink(to ui.Link, text i18n.Ter) templ.Component
```

A `Link` column asks the gate itself. A `Cell` or a `Fact` that words its own
link uses `AllowedLink`: the link for a viewer who may open it, else its text.
It asks nobody when there is no address, and a blank text is `elements.Empty`.

## 5B. A section of anything (`components.Section`, `components.Facts`)

```go
func Section(title i18n.Ter, parts ...templ.Component) templ.Component
func Facts(title i18n.Ter, facts ...templ.Component) templ.Component
```

A page is written in Go, without a templ file, when what stands around its
parts is a call too.

- `Section` is the Card and the level 2 heading that `Of` writes, around
  parts one after another: a table's `Rows`, a `Form`, a `Paragraph`.
- `Facts` is a section of `Fact`s alone, for a record that no view holds, such
  as another service's answer. With none, it is `elements.Empty`.
- A nil part or fact is left out.
- `components.Form(…).Before(parts...)` puts parts inside a form above its
  fields ([pages-interface.md](pages-interface.md) §2).

## 5C. Children, said in Go (`elements.With`)

```go
func With(parent templ.Component, children ...templ.Component) templ.Component
```

`elements.With(elements.Alert().Tone(elements.Warning), elements.Text(L10nLate))`
is `@elements.Alert()…{ … }` for a page written in Go: an `Alert`'s body, a
`Badge`'s words. It takes any component of ui's that has children.

## 6. Choices

| | Choice | Taken | Alternative |
|---|---|---|---|
| F1 | What declares a fact | `FactCol`, an alias of `tables.Col`, which a page knows from its lists (epistemer, 2026-12-23: "Reused but aliased") | `tables.Col` itself; a column type of its own, with `Link`, `Amount` and `Image` again |
| F2 | What only a list has | Refused, so that a copied list declaration is seen | Ignored |
| F3 | A fact with no value | Its row stays, with `elements.Empty` | The row left out, so that two records differ in shape |
| F4 | The record's actions | In the page's header | A footer of the section, one more method |
| F5 | What `Section` has | A title and parts | Actions and a description in its header, which nobody has asked for |

## 7. Tests

`components/facts_test.go` draws a column of every kind both ways, and
compares the fact with the table's cell. `catalogtest` renders the stories
`components/facts` and `components/tabs`, and the toy shop's order page is
the example to copy.
