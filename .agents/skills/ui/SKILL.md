---
name: ui
description: How to use ui (github.com/epistemer/ui), neozp's UI module for Go and templ. An app on it writes no HTML: pages declare tables, forms and actions. Its kernel (package ui) gives typed context values (Provider), element ids that never collide across fragments (ID, Scope, Key), and named slots for inline content (Slot, SlotOf, Slotted, Place, Filled); ui/uitest renders components with stable ids, golden HTML and id-reference checks. ui/forms declares, binds, validates and describes HTML forms (Field[T], typed rules in ui/forms/rule, conditions with When, groups, lists, Control for renderers) and ui/forms/formstest tests them. The visual packages render pages in ui's own CSS: ui/theme (tokens, the stylesheet and script, run-time accent colours, font and radius through cfgx's themeschema), ui/icons, ui/elements (Button, Badge, Alert, Card, Tooltip, value renderers, Merge), ui/inputs (Field for a forms Control), ui/components (Dialog, Confirm, Menu, Tabs, Toast, DetailList, FactsOf for a record's page, ActionTabs, Form, TableOf with Page and Rows), ui/layout (Document, App shell with drawer, colour scheme and locale menus, Auth shell, PageHeader), ui/actions (declared actions resolved against the request's gate), ui/components' Reply (toasts and the flash), ui/tables (tables over models' columns: search, filters, sort, pages, bulk actions, Serve, CSV export with Exportable, WriteCSV, ExportAs, WriteFile, CSVWriter, SafeCell), ui/remote (a remote select's source and search handler), uploads (Upload, Uploads), time fields in a zone (TimeIn), QR codes, the command palette (components.Palette, and ui/palette over handlers' route table), the side menu made of routes (ui/nav, with bookmarks and recent pages), and ui/catalog with catalogtest for stories. Use it when writing or filling a templ component with slots, wiring ids for labels/aria/htmx, providing values to a subtree, testing components, declaring a form and handling its submission, adding a rule, rendering a form, building an app's navigation, building a page with ui's elements, components or shells, declaring actions or a table, exporting a table as CSV, theming an app, or writing stories.
---

# Using ui

Written for **ui v0.17.0** (2027-01-02, up to A38), with models v0.9.0, `nav/v0.2.0`,
`palette/v0.10.1`, `theme/themeschema` v0.2.0, Go 1.27, templ v0.3.1118,
htmz/embed v0.1.0. Look at the version in the app's go.mod; if it's newer,
read the repo's CHANGELOG.md. The source is https://github.com/epistemer/ui.
docs/interface.md is the contract of the kernel and forms (locked; the
amendment table, A1–A28, is its §10), docs/visual-interface.md that of the
visual packages, docs/server-state-interface.md that of actions and tables
(A6), docs/dialog-interface.md A28 (`DialogOrPage`), docs/rich-inputs-interface.md that of the remote select, uploads and
list fields (A7), docs/confab-1-interface.md A9 (switches, every Lucide icon,
`Reply` and handlers' flash, `NavItem` and the gate),
docs/palette-interface.md A10 and A12 (the command palette and the nested
module `ui/palette`), docs/w-interface.md A11 (htmz, `ui/remote`, tables as
one form), docs/d13-interface.md A14 (toned replies, localized stories, QR) and
docs/export-interface.md A16 and A22 (CSV export), docs/pages-interface.md A17
(pages without HTML), docs/many-filter-interface.md A24 (a filter on an
array), docs/facts-interface.md A26 (a record's page),
docs/filtered-link-interface.md A29 (a link to a filtered table),
and docs/nav-interface.md A37 and A38 (the side menu, `ui/nav`); docs/brief.md,
docs/forms-design.md and docs/visual-design.md are the designs. Load the
`errors`, `i18n` and `models` skills too: forms reports errors declarations,
labels are i18n keys, choices are models' `option.SelectOption`, and tables
and remote sources take models' generated columns and `List<Type>`. Load
`handlers` for route links, the gate, the flash, `ui/palette` and `ui/nav` (which
require it), `cfgx` for `theme/themeschema` and `nav/navschema`, and `htmz` for what theme's
script loads.

Release tags this skill is written for: `v0.17.0`, `palette/v0.10.1`, `nav/v0.2.0`, `nav/navschema/v0.2.0`, `theme/themeschema/v0.2.0`.

## An app writes no HTML

neozp's rule since 2026-12-22 (A17): a page of an app says what it shows and
ui writes the markup. No `<div>`, `<form>`, `<table>`, `<h2>` or `<p>` in an
app's templ files, and no `class` or `style`. Replacing tags with ui calls
isn't the point either: a page is a **declaration**, so that the app is
nearly all business logic. (The HTML in this skill's kernel section is for
writing a component library.)

| The page has | Say |
|---|---|
| A list | a view in SQL (`…_view`), its generated columns in a `tables.Table`, and `Table.Serve` |
| A form | one `forms.Form` for binding, rules, fields and errors, and `components.Form(save.To(link), f)` |
| One record | a view of its own (`order_view`), with more facts than the list's, and `components.FactsOf` over its columns; its pages by `ActionTabs`; its actions in the `PageHeader` |
| A record's few rows | a declared table: `TableView.Rows(rows)`; `.Selectable()` inside a `Form` |
| A change | an `actions.Action`, in the row's menu, `ActionButtons` or a form's submit |
| A heading, a sentence, links | `elements.Heading(2)`, `Paragraph(t)`, `List(items...)` |
| A document somebody wrote in Markdown (an API's) | `elements.Markdown(text).Lang(code)`: `#` is an `<h2>`, and HTML in it shows as typed |
| A long text somebody wrote (terms, a message, a note) | `elements.Prose(text).Lang(code)`: `text` is data, not a key; blank lines make paragraphs, all of it is escaped, and the direction is its own language's |

```go
var suppliers = tables.New("suppliers", sv.ID,
	tables.Col(sv.Name).Searchable().Sortable().Link(func(s models.SupplierListView) ui.Link { return adminroutes.Supplier(s.ID) }),
	tables.Col(sv.State).Filter(),
	tables.Col(sv.Spent).Sortable().Amount(money).CSV(exact),
).Label(models.L10nSupplierListView).Exportable()
var suppliersView = components.TableOf(suppliers).Cell(sv.State, supplierState)

func (h *H) Suppliers(w http.ResponseWriter, r *http.Request) error {
	return suppliers.Serve(w, r, h.q.ListSupplierListView, func(status int, v tables.View[models.SupplierListView]) error {
		return h.page(w, r, status, suppliersPage(v)) // templ: @suppliersView.Page(v)
	})
}
```

Signs that a page is off the rule: a row struct copied from a query's, a
`column.Column` or an options list written by hand, a filter or a sort in Go
over loaded rows, `r.URL.Query()` in a list handler, `r.FormValue`, a cell
that decides whether to link (the table asks the gate), a `.In(zone)` before
a time is shown (`ui.Zone`). What ui can't say is a gap: file it on ui.

- **`components.FactsOf(title, cols...)`** (A26, v0.13.0;
  docs/facts-interface.md): a section of a record's page, declared once, at
  package level or in the app's constructor. Each `components.FactCol` is a
  labelled row, drawn as a table's cell: `Link` asks the gate, a time is in
  `ui.Zone`, nothing is a dash. Write no `if` for any of these. `FactColumn[R]`
  is `tables.Column[R]` under a name of its own: write `FactCol` on a record's
  page and `tables.Col` in a list.

  ```go
  var orderFacts = components.FactsOf(L10nOrderDetails,
  	components.FactCol(c.Customer).Link(func(o models.OrderView) ui.Link { return adminroutes.Customer(o.CustomerID) }),
  	components.FactCol(c.Status),
  	components.FactCol(c.Total).Amount(money),
  ).Cell(c.Status, statusBadge)
  // templ: @orderFacts.Of(order)
  ```

  `.Cell(col, f)` draws one its own way; `Of(r, components.Fact(label, value))`
  adds what the view doesn't hold. `Searchable`, `Sortable`, `Filter`,
  `Remote`, `Hidden`, `Total` and `CSV` are refused: call `orderFacts.Check()`
  in a test. Take the columns of the record's own view, never its list's.
- **`components.Section(title, parts...)`** and **`components.Facts(title,
  facts...)`** (A26): a part of a page under a heading, of anything or of
  `Fact`s that no view holds. With them a page needs no templ file.
- **`elements.With(parent, children...)`** (A26): children, said in Go:
  `elements.With(elements.Alert().Tone(elements.Warning), elements.Text(L10nLate))`.
- **`components.AllowedLink(to, text)`** (A26): the link a `Cell` or `Fact`
  words itself; its text for a viewer who may not open it.
- **`components.ActionTabs(label, items, current)`** (A26): a record's pages as
  tabs, from `actions.Resolve(ctx, viewOrder.To(…), …)`; `current` is the link
  of the page shown. A refused page has no tab, `Unless(err)` disables one.
  GET links only.
- **`components.Form(submit, f)`**: the submit is a bound action (label, tone,
  question, reason, permission); GET or POST by its link; multipart when a
  field takes files; `.Cancel(link)`; `.Before(chosen.Rows(orders).Selectable(keys...))`
  for the rows it is about, above its fields; a form that
  opens in the action dialog is answered with `components.DialogOrPage`; children in place of the fields only for a
  layout of the page's own. Not there when the gate refuses the submit.
  A form with a secret that isn't the reader's own password (a service's key, another
  person's password) takes `.Attrs(templ.Attributes{"autocomplete": "off"})`, or the
  browser fills in the reader's saved login and the save stores it (A41). A password typed
  twice with `SameAs` needs nothing; a sign-in form takes none.
- **`TableView.Rows(rows)`**: `.Key(k)` for the same table twice on a page,
  `.Label(t)`, `.Selectable(chosen...)` read back with `Table.Selected(r)`. A row action answers with the same declaration: `Replace(rows.RowID(k), rows.Row(r))`.
  `Table.Empty(t)` is what no rows at all says.
- **`ui.Zone.With(ctx, loc)`** in the middleware: every shown time, Time
  filter and export is in it.
- **`Markdown` or `Prose`** (A21, docs/markdown-interface.md): `Markdown` only
  when the writer means the markup. `Prose` keeps every line break and shows a
  star as a star; in `Markdown` a line break is a space. It covers headings,
  lists, tables, bold, italic, code, quotes, rules and links; task lists,
  footnotes, strikethrough and bare addresses show as typed. Headings have no
  ids, so a link to `#section` is plain text, and an image is a link to it.
  Write a document's links from the root (`/shop/orders`). Never render
  Markdown yourself with `templ.Raw`. It sets no length limit: a field
  strangers fill in needs `rule.MaxLen`.

## Declare names once

neozp's rule: type-safe declarations, no magic strings, so a wrong name fails
the build, not a code review. ui takes Go values almost everywhere: labels
are `i18n.Ter` (models' and handlers' generated `L10n…`), addresses are
`ui.Link` (handlers' generated route builders), choices are models' typed
enums, permissions reach ui only through `actions.Gate` (ui has no
permission strings), and ids, slots, providers, actions and tables are
package-level handles used by their Go identifier. Where ui still takes a
plain string, it is written once, at the declaration, and everything else
goes through the handle:

- **Ids.** `var OrderRow = ui.NewID("order-row")`, then `OrderRow.Key(k)` or
  `OrderRow.Get(ctx)` wherever a string id is asked for (`RowForm(id, …)`,
  `MenuSpec.ID`, `ActionMenu(…).ID(…).LabelledBy(…)`,
  `Pagination(p).Form(id)`, `MenuItem().Submit(formID)`,
  `Reply(w, r).Replace(id, c)` / `Remove(id)`). Never type `"order-row-1042"`
  into an `hx-target`.
- **Form fields.** The name appears once, in the form's constructor
  (`f.Name = f.Text("name")`); read and test through the handle
  (`f.Name.Value()`, `f.Type.Eq(models.PromotionTypeFixed)`,
  `f.Name.Control().Path()`), never `r.FormValue("name")`.
- **Tables.** `var Orders = tables.New("orders", …)` once, at package level;
  then `Orders.ID()`, `Orders.RowID(k)`, `Orders.SelectionName()`,
  `Orders.Selected(r)`, `Reply(w, r).Refresh(Orders.ID())`.
- **Addresses.** A page of the app is its route builder
  (`adminroutes.Orders()`), never `ui.URL("/admin/orders")`. `ui.URL` is for
  an address outside the route table (a static file, an outside site), and
  even then a package-level `var` written once.
- **Route keys** are plain strings in handlers (no generated key
  constants). Take them from a builder instead of typing them:
  `adminroutes.EventSearch().Route().Key` for `palette.Labels`, and
  `here, _ := handlers.From(ctx)` with
  `here.Key == adminroutes.Orders().Route().Key` for a nav item's `Current`.
- **Other strings** the API takes (theme's mount prefix, a
  `DialogClose` value, a story's name): one `const` beside the code that
  owns it, used by name in both places, e.g. `const uiAssets = "/ui/"` for
  `theme.New(uiAssets, …)` and `mux.Handle(uiAssets, th)`.

## Kernel (package ui)

Invariants: no per-request setup; everything lives in the context as
immutable values; kernel components clear children before rendering
(templ's K3 trap); nothing buffers; render errors are returned; mistakes at
declaration panic, mistakes in a render return errors (or panic from
Get/Value); lookups go by handle, never by name.

**Providers.** `var Currency = ui.NewProvider("USD")`; in templ
`@Currency.Provide("EGP") { ... }`; in Go `Currency.With(ctx, v)`; read
with `Currency.Value(ctx)` (the default where nothing was provided).

**Links.** `type Link = interface{ URL() string }` and `ui.URL(s)` (§4A):
the address type of every visual package.

**Ids.** `var EmailID = ui.NewID("email")` (lower-case words joined by
single hyphens, else panic).
- Generated, for wiring inside one render: `@ui.Scope(EmailID) { <label
  for={ EmailID.Get(ctx) }> … <input id={ EmailID.Get(ctx) }
  aria-describedby={ EmailID.Part(ctx, "hint") }> }`. `Get` outside a
  Scope panics: open the Scope around every element that uses the id.
- Keyed, stable, for what another request targets (hx-target,
  hx-swap-oob): `OrderRow.Key(strconv.FormatInt(o.ID, 10))` → `order-row-1042`
  (`Key` takes strings). Generated ids
  always contain `--`, keyed never, so they can't collide.
- Tests: ids come from `ui.Sequence("t")` via uitest; a handler may
  `ui.WithIDs(ctx, ui.Sequence("frag"))` for byte-stable output.

**Slots.** Component author:

```go
var (
	CartToggle = ui.NewSlotOf[templ.Attributes]() // passes a value to the fill
	CartBody   = ui.NewSlot()
)

func CartModal(title string) templ.Component {
	return ui.Slotted(cartModal(title), CartToggle, CartBody)
}
```

```templ
templ cartModal(title string) {
	@CartToggle.Place(templ.Attributes{"aria-haspopup": "dialog"}) {
		<button { CartToggle.Value(ctx)... }>Cart</button> // the fallback
	}
	if CartBody.Filled(ctx) { ... }
	@CartBody.Place() { <p>Your cart is empty.</p> }
}
```

Caller: `@shop.CartModal("Cart") { @shop.CartBody { … } }`; wrap a fill in
`if` to keep the fallback.

Rules: the block holds only fills and runs once (loose content is
`ErrStrayContent`); a fill always replaces its fallback, even when it renders
nothing; fills see the placement's context; slot lookups inside fill
content are lexical (a row can place its own slot inside a dropdown's
fill); `Provide`, `Scope` or `Place` written directly in a block return
`ErrInBlock` — open them around the component call. Other errors:
`ErrFilledTwice`, `ErrNotDeclared`, `ErrNoComponent`; each names the slot's
declaring line. A component with one content area should take plain
children, not a slot.

**uitest.** `html := uitest.Render(t, c, uitest.Context(f))`;
`uitest.CheckIDs(t, html, uitest.External("page"))` (unique ids, every
for/aria-*/href="#"/hx-target reference resolves; table rows and whole
pages keep their structure); `uitest.Golden(t, "name", html)` against
`testdata/name.golden.html`, regenerated with `go test -update`; a letter
outside ASCII stands there as a reference such as `&#233;`. A test
package importing uitest reads its `-update` flag instead of declaring one.
`uitest.RenderErr` returns the render error, for a test that expects one;
`CheckNames(t, html)` fails every button, link, control, image or dialog
without an accessible name; `CheckSelectors(t, html, css,
uitest.Prefix("ui-", "shop-"))` fails every class (and variant attribute) of those
prefixes that the CSS never selects. `Prefix` replaces the default `ui-`,
so name it too to keep ui's classes covered.

## Forms (ui/forms)

No templ, no web framework, no decimal; no `any` in the API. One instance
per request; not safe for concurrent use.

```go
type StoreForm struct {
	*forms.Form
	Name *forms.Field[string]
	Kind *forms.Field[models.StoreKind]
	Logo *forms.Field[*multipart.FileHeader]
}

func NewStoreForm() *StoreForm {
	f := &StoreForm{Form: forms.New()}
	f.Name = f.Text("name").Label(models.L10nStore_Name).Required().Is(rule.MinLen(3), rule.MaxLen(255))
	f.Kind = f.Enum("kind", models.AllStoreKindValues()).Label(models.L10nStore_Kind).Required()
	f.Logo = f.File("logo").Label(models.L10nStore_Logo).Is(rule.MaxSize(5 << 20))
	return f
}
```

Handler (net/http, handlers' admin shape): `if !f.Submit(ctx, r) { re-render
with 422 }`. Answer 422 whenever htmx may be involved (`hx-boost`, an htmx
form, the action dialog): ui's script swaps a 4xx only when it is 422, so a
400 or 409 re-render silently changes nothing. A refusal from the service
(`f.Fail(err)`) re-renders with 422 too, whatever `handlers.Status(err)`
says; read
`f.Name.Value()`, `f.Desc.Ptr()` for nullable columns; a service error is
`f.Fail(err)` or `f.Name.Fail(err)`, then re-render. Edit page:
`f.Name.Set(v)`, `SetPtr(p)`, then render (also set any field a condition
reads).

**Constructors.** `Text` (trimmed; `.Raw()` keeps space, Text only),
`Texts`, `Int` (`Field[int]`), `Float`, `Number[T]` (`f.Number[int32]("n")`
— rules then name the type: `rule.Min[int32](1)`), `Bool` (three states;
rendered as a three-position switch, `<ui-tristate>`, over a Yes/No/empty
select), `Checkbox` (never absent; Required = ticked; `.Hint(forms.KindToggle)`
renders it as a two-state switch; `Control.TwoState()` tells them apart), `Date`, `Time(name, layout)`
(UTC), `TimeIn(name, layout, loc)` (v0.11.0, A15: a wall time in `loc`,
parsed and shown there, and `NotBefore`/`NotAfter` attributes and messages
in `loc` too; use it for a `datetime-local` input whose people live in one
zone; a nil `loc` panics), `File`, `Files`, `Upload`/`Uploads` (below),
`Enum(name, values)` (models enums),
`Parsed[T]` (any text marshaller; wrap once: `func Decimal(f *forms.Form, name string)
*forms.Field[decimal.Decimal] { return f.Parsed[decimal.Decimal](name) }`).
Names are `[a-z][a-z0-9_]*`. A handle can't be named after a method of
`Form` (`Text`, `Date`, `Time`, `TimeIn`, `File`, `Files`, `Upload`,
`Uploads`, `Int`, `Float`, `Bool`, `Label`, `Group`, `List`, `Check`,
`Fail`, `Valid`, `Err`, `Errors`, `When`, `Control`, `Submit`, `Bind`): it hides the embedded method and `f.Text("text")`
stops compiling. Name it after what it holds (`Body`, `StartsOn`).
`Bool` is `KindToggle`: a three-state Yes/No/no-answer select, not an
on/off switch; a two-state field is `Checkbox`.

**Builders** (before Bind): `Label`, `Placeholder`, `Help`, `Required`,
`RequiredWith(err)`, `InvalidWith(err)`, `Is(rules...)`, `When(cond)`,
`Options(opts...)` (models' `All<Type>Options()` passes straight in),
`Hint(kind)`, `As(conv)` (a new stage; the old handle is dead; As after
Set panics).

**Rules** (`ui/forms/rule`): typed values, so a wrong-type rule doesn't
compile. Strings: `MinLen`, `MaxLen` (runes), `Matches` (anchored),
`Email`, `URL` (http/https with a host), `Phone` (E.164), `CountryCode`,
`CurrencyCode`, `PostCode(country)` (country trimmed, any case; an unknown
country passes everything; `rule.HasPostCode(country)` says whether it's
known; values matched in upper case). Ordered: `Min`, `Max`, `Between`;
`Cmp` types (decimal): `AtLeast`, `AtMost`; `OneOf`; time: `NotBefore`,
`NotAfter` (dates on a Date field); files: `MinSize`, `MaxSize`,
`ContentType` (sniffed; `image/*`, `*/*`); slices: `MinItems[T]`,
`MaxItems[T]`, `Each`. Defaults report `errors.forms.rule.*` (lower-case
texts); `.Err(myDecl)` overrides. Custom: `rule.New(func(ctx, v T) error)`
returning an errors declaration. A new catalogue rule: forms/rule/
CONTRIBUTING.md (it's an interface amendment).

**Conditions.** `f.Fixed = Decimal(f.Form, "fixed").When(f.Type.Eq(models.PromotionTypeFixed)).Required()`.
`Eq`, `In`, `Filled`, `All`, `Any`, `Not`. Inactive nodes are cleared at
Validate before any rule runs. Eq compares the field's text, as the
client does; a checkbox compares true/false. Cycles panic at the closing
`When`. `MarshalJSON` gives the wire format; a client evaluator must pass
`forms/testdata/cond/*.json`.

**Groups and lists.** `f.Pct = f.Group("percentage", newPct)` (posts
`percentage.value`; `f.Pct.When(...)`); `f.Rows = f.List("constraints",
newConstraint).MinItems(1)` (posts `constraints[0].type`; sparse indices
renumber; junk indices are ignored; 256 items by default; `Add()` for an
edit page; template row at `__i__` via `Control().Template()`). List items
take no `When` or `Label`.

**Errors.** One per node, the first failure. `f.Err()` joins
`*FieldError{Path, Label, Err}` (form first, then declaration order);
`errors.T(ctx, f.Name.Err())` for a widget, `errors.All(f.Err())` for a
summary. forms' own: `ErrUnreadable`, `ErrInvalid`, `ErrNotAnOption`,
`ErrRequired`, `ErrMinItems`, `ErrMaxItems`.

**Rendering.** forms renders nothing; `inputs.Field(c)` renders a
`Control` (below). A renderer of its own reads `Control`:
`Kind`, `Path` (the name attribute), `Label`, `Placeholder`, `Help`,
`Required`, `Active` (hide and disable when false), `When` (serialise for
the client), `Text` (submitted, or formatted initial; redisplays `abc`),
`Options` (`Choice{Value, Label, Selected}`), `Attrs` (maxlength, min, max,
pattern, accept, type), `Err`, `Children`, `Template`.

**formstest.** `formstest.Submit(t, ctx, f.Form, "name=Gold&type=fixed")`,
`formstest.Errors(f.Form)` → `["name: errors.forms.required", ...]`,
`formstest.AssertLabelled(t, f.Form)` (every field, group and list has a
label of its own; hidden fields are skipped).

## The visual packages

ui ships its own CSS (no CSS framework: ADR 0004) and behaviour from
native HTML, htmz (neozp's fork of htmx 2, served by theme: ADR 0016) and
one small ui script (no Alpine: ADR 0005). Rules that
hold everywhere (visual-interface.md §2):
- **Builders.** Each component is an immutable `…Spec`; every method
  returns a changed copy, so specs can be shared:
  `var cancel = elements.Button().Variant(elements.Ghost).Tone(elements.Neutral)`.
  A spec is a `templ.Component`; children are its content.
- **Variants are data attributes** (`data-variant`, `data-size`,
  `data-tone`), rendered only when they differ from the default. Tones:
  `Neutral`, `Brand`, `Danger`, `Warning`, `Success`, `Info`; the zero
  value is the component's default.
- **`Attrs`** on every spec, merged by `elements.Merge`: keys lowercased,
  `class` and the aria id lists joined, and the component's owned keys
  (documented per spec) keep its value.
- **Several content regions take slots**; triggers are
  `SlotOf[templ.Attributes]`, and their fill spreads `X.Value(ctx)` on its
  own button: `@components.DialogTrigger { @elements.Button().Attrs(components.DialogTrigger.Value(ctx)) { Edit } }`.
- **Programmer mistakes panic at render**, naming the package and the
  component: a blank label, a required slot unfilled (`TooltipTrigger`,
  `DialogBody`, `MenuItems`, `AppMain`, `AuthBody`), a link that submits.
- **Addresses are `ui.Link`** (`interface{ URL() string }`, amendment
  A5): pass a route link from handlers' builders; `ui.URL(s)` only for an
  address outside the route table, declared once as a package `var`. A bare string doesn't convert. No address (nil, empty, or
  refused by `templ.URL`, e.g. `javascript:`) leaves a Button or MenuItem
  a button, makes `Link`/`Image` render `Empty`, and shows an Avatar's
  initials; `NavItem` and `Tab` panic without one. Only the last `Crumb`
  may have none.
- Labels are `i18n.Ter`; ui's own text has keys under `ui.<package>.…`.
  Logical CSS only, so RTL comes from `<html dir>`.

**Theme (ui/theme).** Mount it and link it:

```go
const uiAssets = "/ui/"
th, err := theme.New(uiAssets, settings) // settings satisfies theme.Config; theme.Defaults{} for none
mux.Handle(uiAssets, th)
@layout.Document(title).Head(th.Head()) { … }
```

`Head()` renders ui's `<meta name="htmx-config">`, ui.css, the run-time
theme stylesheet, htmz (`github.com/epistemer/htmz/embed`, deferred) and
ui.js, in that order, all under one content hash (since the W1 build of
amendment A11, for v0.7.0), served gzipped when the client accepts it,
with an `ETag` per encoding and 304s (v0.9.0). **Don't load htmx yourself**: it would load
twice. ui's config sets `includeIndicatorStyles` and `allowEval` false,
`historyCacheSize` 0, htmz's `observe` and `boostDocumentAttributes`
(`lang`, `dir`), and a `responseHandling` that swaps 422. Add or override
keys with your own htmx-config meta after `Head()`; htmz merges by key, so
an app that sets `responseHandling` replaces the whole list and must keep
the 422 rule.

`theme.Config` is eight Theme-prefixed getters (brand and the four message
accents, two fonts, radius); `themeschema.Group()` (nested module
`github.com/epistemer/ui/theme/themeschema`) gives them as mutable cfgx
settings, validated by `CheckColor`, `CheckFont`, `CheckRadius`. Each accent
derives six tokens with contrast checked in Go. An app's CSS wins over ui's
by layer order; override `--ui-*` tokens, never `--_` ones.

**Icons and elements.** Every Lucide 1.77.0 icon, named in Pascal case
(`icons.Pencil()`, `Trash2`, `ExternalLink`, `Upload`, `Download`,
`Calendar`, `CircleX`, …; browse them at the catalogue's `/icons`). Icons
drawn towards a side also come as `…Start`/`…End` (`ArrowStart`,
`ChevronEnd`, `PanelStartClose`), which mirror in RTL; `…Left`/`…Right`
never do. Each returns an `IconSpec`: `.Size(icons.SizeS|SizeM|SizeL)`,
`.Stroke(1.5)`, `.Color(icons.ColorDanger)` (Muted, Brand, Danger, Warning,
Success, Info; default currentColor), `.Label(t)` (role="img" with a name;
default aria-hidden), `.Attrs(…)`. Decorative by default;
`icons.Labelled(icon, label)` wraps any component. A variable holding
icons and other components must be declared `templ.Component`. The set is
generated (`go generate ./icons`, ADR 0014) from vendored, checked shapes.
`icons.Named("truck")` and `icons.Names()` (A38) are for an icon that somebody
chooses at run time, and put every icon in the program: anywhere else call the
icon's own function.
`elements.Button()` (`Variant`, `Size`, `Tone`, `Href`, `Submit`,
`Disabled`, `Label` for icon-only), `Badge`, `Alert`, `Card` (slots
`CardHeader`, `CardBody`, `CardFooter`), `Avatar` (a person), `Logo(name, link)`
(a brand's picture, in `AppBrand` or on an `Auth` page; `Decorative` beside the name; next release,
A44), `Spinner`, `Tooltip`
(`TooltipTrigger`), `Separator`, `Heading(level)`, and value renderers for
tables and detail lists: `Text`, `Bool`, `Date`, `DateTime`, `Enum`, `Link`,
`Image`, `Amount`, `Code` (a code in fixed-width letters), `Empty`. An `Enum`
is text; give one that is good or bad a toned `Badge` in `Cell`.

**Space.** The page and a card space their parts, so a part has no margin and a
page no wrapper for one (ADR 0024). Parts that touch are a fault in ui: file it.

**Inputs.** `for c := range f.Controls() { @inputs.Field(c) }` renders every
kind, groups and lists included: label, help above the control, the error led by an icon and
a hidden "Error:", conditions as `data-ui-when` (the script hides and
disables), password reveal. `inputs.Field(c).Attrs(…)` reaches the control.
What is typed stays (ADR 0025), with nothing to declare: several choices (`Texts` with
`Options`) are checkboxes, with a search above a dozen; files chosen again are added; a
rule from the catalogue is also checked as its field is left, in the server's own words,
`.Err(…)`'s too; a refused `components.Form` opens with a link to each error. So
prefer a catalogue rule to `rule.New`, and don't write a list of errors on a page.

**Components.** `components.Dialog(title)` (slots `DialogTrigger`,
`DialogBody`, `DialogActions`; `components.DialogClose(ctx, value)` on a
button). `components.Confirm(ctx, question)` on any button, link or htmx
element asks first; render `ConfirmDialog()` once per page (the shells do).
`Menu(label)` with `MenuItems` of `MenuItem()` (`Href(link)`, `Disabled`,
`Danger`, `Submit(formID)`). `Tabs(label)` of `Tab(link).Current(…)`.
`QR(otpauthURI).Label(t).Secret(t, key)` (v0.10.0): a server-drawn SVG QR
code, dark on light in both schemes, with the key as text beside it; no
script, `ErrQRTooLong`. `Toast(text).Tone(…)`; `ToastSwap(toasts...)` answers an htmx request with
toasts out of band into `#ui-toasts`. A request that fails (a 4xx but 422, a 5xx,
no answer) shows a toast of ui's own (A30): answer 422 to say it in your words. `DetailList()` of `DetailRow(label)`
is what `FactsOf` writes: a page declares `FactsOf`.

**A key shown one time** (A20, docs/secret-interface.md):
`components.Secret(label, key)`: the label, the key in fixed-width text and a
copy button. Without script it is text to select. A blank label or value
panics.
- Render it in the answer to the POST that made it, with
  `w.Header().Set("Cache-Control", "no-store")`. Never redirect with the
  value, and never put it in an address, a flash, a toast or a log. Store
  only its hash.
- Make the key with a form: a `Dialog()` action whose form and answer go
  through `components.DialogOrPage`, or a page. A POST action in `ActionButtons` or a menu swaps nothing in, so its key would be lost.
- A value that can be read again is a fact (`FactsOf`); an authenticator's key is
  `QR(…).Secret(…)`. The handler to copy is the toy shop's `newStoreKey`.

**Layout.**

```templ
@layout.Document(title).Head(th.Head()).ColorScheme(layout.ColorSchemeOf(r)) {
	@layout.App() {
		@layout.AppBrand { Bricks & Co }
		@layout.AppNav {
			// here, _ := handlers.From(ctx): the request's route
			@layout.NavItem(adminroutes.Orders()).Current(here.Key == adminroutes.Orders().Route().Key) { Orders }
			@layout.NavSection(L10nCatalogue) { @layout.NavItem(adminroutes.Toys()) { Toys } }
		}
		@layout.AppBar { @layout.ColorSchemeMenu(layout.ColorSchemeOf(r)) }
		@layout.AppMain {
			@layout.PageHeader(title).Breadcrumbs(layout.Crumb{Href: adminroutes.Dashboard(), Text: L10nHome}, layout.Crumb{Text: title}) {
				@elements.Button().Href(adminroutes.OrderNew()) { New order }
			}
		}
	}
}
```

- `Document` sets `lang` and `dir` from `i18n.Code(ctx)`; `BodyAttrs` takes
  `hx-boost`. A boosted body boosts every form: a form a script of your own
  submits (a passkey's two POSTs around `navigator.credentials`), or whose
  answer leaves the site (a provider's redirect), needs `hx-boost="false"`,
  or htmz posts it too (Confab F53).
- `NavItem` renders only when `actions.Allowed(ctx, link)` admits it, and
  panics without an `actions.Gate` in the context (set the request's gate in
  the error writer too; where there is none, a gate that admits nothing,
  `func(ui.Link) bool { return false }`, never `actions.AllowAll`, which is
  only for an app with no permissions); a `NavSection` with no admitted item
  disappears. Don't wrap nav items in your own `Allowed` check. After a boosted page change (a language switch), the script
  copies `lang` and `dir` from the response's `<html>` (from ui v0.5.0).
- The shells render `ConfirmDialog` and `Toasts` outside `#ui-main`, so
  swapping `#ui-main` keeps them. The app's nav is a drawer below 60rem.
- `layout.Auth(title)` with `AuthBrand`, `AuthBody` (the form) and
  `AuthFooter` is for sign-in pages.
- Only the last crumb may have no `Href`. The actions render only when the
  children write something.

**Actions** (amendment A6, server-state-interface.md; v0.3.0). Declare once, bind per record, resolve against the request's gate:

```go
var Refund = actions.New(L10nRefund).Danger().Confirm(L10nRefundQuestion)
items := actions.Resolve(ctx,
	View.To(adminroutes.Order(o.ID)),
	Reassign.To(adminroutes.OrderReassign(o.ID)), // Dialog(): opens in the action dialog
	Refund.To(adminroutes.OrderRefund(o.ID)).Unless(shop.CanRefund(o)),
)
// middleware: ctx = actions.Gate.With(ctx, handlers.Gate(admit)) (actions.AllowAll only in an app with no permissions)
```

- Absent when the gate refuses the link, `If(false)`, no address, or a
  `Request`/`Open` item whose address isn't local. Unavailable (shown,
  inert, with its reason) with `Unless(err)`. Kind comes from the link's
  method: GET is `Navigate`, others `Request`, `Dialog()` is `Open` (on a
  non-GET link it panics). `Danger()` or `Confirm()` on a GET link panics
  unless the action is a `Dialog` (v0.9.0, neozp D10): give the change a
  POST route. A DELETE, PATCH or PUT action needs script; one that must
  work without script takes a POST route (no `_method`, neozp D11).
- Render: `components.ActionButtons(items)`,
  `components.ActionMenu(label, items).ID(keyed).LabelledBy(rowLabelID)`,
  or `components.MenuActions(items)` in the `MenuItems` of a menu with a
  trigger of its own (the account menu: Profile, Sign out).
  The shells render `ActionForm` and `ActionDialog`.
- What a `Dialog` action opens is also a page (no script, a new tab). Its
  handler, and the POST of its form when it is refused, answer with
  `components.DialogOrPage(w, r, status, title, body, page)` (A28):
  title and body alone in the dialog, else `page(status, body)`, the app's own
  page. Declare the form once, with its `Cancel`, which in the dialog closes it:
  under it a `Form` needs no `InDialog`, and a 409 that htmx asked for goes out as the 422 it shows, in the
  dialog and on a boosted page (401, 413 and 5xx stay as they are). Don't write
  `if components.InActionDialog(r)` in a handler.
- Answer: `components.Reply(w, r).Toast(t).Replace(id, c)` (or `Remove`,
  `Refresh(tableID)`, `Fail(err)`, nothing) then `.Else(link)` (303
  without htmx), or `.Go(link)`. One change; local addresses only.
  `Toast` is information; `Success(t)`, `Warning(t)` and `Error(t)` are the
  same with a tone, in place and as the flash's level across a redirect
  (v0.10.0, A14; the last call wins). `Reply(w, r).Success(saved).Go(link)` works: on any redirect (`Go`, or
  `Else`'s no-script 303) the toast, or `Fail`'s message as an error, goes
  to the request's flash; a change before `Go` is dropped. Wire the flash
  once, inside handlers' `middleware.Flash.Middleware`, next to the gate:
  `ctx = components.Flash.With(ctx, fl)` (`fl := middleware.NewFlash()`;
  `components.Flasher` is the interface it satisfies). `Toasts()` (every
  shell renders it) shows the messages the flash delivers. Without a flash,
  a redirect's toast is dropped. Never write a flash cookie by hand.
- `ButtonSpec.Unavailable(reason)`, `MenuItemSpec.Unavailable(reason)`,
  `MenuSpec.ID(id)`. Tests: `actionstest.Context(t, actionstest.Refuse(l))`,
  `Assert`, `Unavailable`.

**Tables** (A6; v0.3.0). Columns come from models'
generated `<Type>Columns` (models' `column`):

```go
var Orders = tables.New("orders", c.ID,
	tables.Col(c.Email).Searchable().Sortable(),
	tables.Col(c.Status).Filter(),
	tables.Col(c.Total).Sortable().Amount(money),
	tables.Col(c.PlacedAt).Sortable().Filter(),
).Label(L10nOrders).RowLabel(c.Email).Sort(c.PlacedAt, tables.Desc).
	Actions(orderActions).Bulk(bulkActions)
var OrdersView = components.TableOf(Orders).Cell(c.Status, statusBadge)

st := Orders.Bind(r)               // the URL: q, sort, page, size, <column>, <column>.from/.to
v := st.Rejected()                 // a filter didn't parse: 422, errors beside the fields
if st.Valid() { rows, total, _ := q.ListOrderListView(ctx, st); v = st.Page(rows, total) }
w.WriteHeader(st.Answer(w, r))     // also retargets a rejected results request
@OrdersView.Page(v)
```

- `Prefixed()` for two tables on a page. A table seals at first use;
  mistakes panic at declaration (`Check` for the rest).
- Bulk: checked keys post under `Orders.SelectionName()` ("selected");
  handlers read `Orders.Selected(r)`. A row's id is `Orders.RowID(key)`;
  answer with `components.Reply(w, r).Replace(Orders.RowID(k),
  OrdersView.Row(o))`, or `.Refresh(Orders.ID())` to reload the results.
- A page of one table is `Orders.Serve(w, r, q.ListOrderListView, page)`
  (v0.12.0, A17), which does all of the above and the export; bind by hand
  only for two tables on a page, and for a table with a `Total` column (A19):
  `Serve` has no way to run the query of the sums, so the page would panic for
  want of `Totals`.
- Other builders: `Col(c).Hidden()`, `.Link(func(R) ui.Link)` (a link to
  another record; its text alone when the gate refuses it, v0.12.0), `.Image(src, alt)`; `Table.Sizes(25, 50, 100)` (the
  first is the default), `Unpaged()`. With several tables on a page,
  `tables.Targeted(r, Orders)` says whether an htmx request is for that one,
  so the handler queries only it.
- **Rows by a record that another table links to them** (A24, v0.13.0;
  docs/many-filter-interface.md): "the orders with this product". The view
  holds the ids as an array (`ARRAY(SELECT l.product_id …)::bigint[] AS
  product_ids`), models gives it kind `column.Many` (its A12, v0.8.0),
  and the page declares one line and writes no query:
  ```go
  tables.Col(c.ProductIds).Hidden().Filter().Remote(adminroutes.ProductSearch(), h.products), // ids: Remote is required
  tables.Col(c.PaymentKinds).Hidden().Filter(),                                               // an enum's values: a select
  ```
  Such a column is always `Hidden()`, never `Sortable`, `Searchable` or
  `Amount`. One value at a time; to show the names, give the view a text of
  them.
- **A link to a table with its filters set** (A29;
  docs/filtered-link-interface.md): ask the table, from any page, and never
  write its parameters by hand:
  ```go
  Orders.Only(adminroutes.Orders(), c.State.Is(models.OrderStateWaiting), c.Total.From(1000))
  ```
  `Is` for a filter of one value, `Has` for a `column.Many`, `From` and `To` for
  a range of numbers or dates. It takes a link that has `With(url.Values)`
  (`tables.Address`, as handlers generates them) and gives its own type, so the
  gate still hides it. It panics on a column with no `Filter()` there, on a
  question that the filter can't ask and on a moment. A row's value that no filter
  can say (blank text, `infinity`) gives a link with no address, which shows as
  text, so it is safe in `Column.Link` and `FactsOf`.
- **CSV export** (v0.11.0, A16, docs/export-interface.md): mark the table
  `.Exportable()`; `TableOf` then renders `View.Export` as a "Download as
  CSV" link under the pager (`export.as=csv`, `<name>.export.as` when
  `Prefixed`). The page's own handler answers it, after the same permission
  check as the page:
  ```go
  tables.Col(c.Total).Amount(money).CSV(exactTotal), // an integer Amount needs CSV, else Check fails
  tables.Col(c.Reason).CSVContext(reasonText), // words in the reader's language (next release, A42)
  …
  st := Orders.Bind(r)
  if st.Exporting() {
  	if err := st.WriteCSV(w, q.ListOrderListView); err != tables.ErrExportRejected {
  		return err // nil once the file is written
  	}
  	// a rejected export answers as the rejected page, below
  }
  ```
  `WriteCSV` streams every row the search and filters select, in the
  sort, a thousand at a time (run it in one read-only, repeatable-read
  transaction for a file of one moment); it writes nothing and returns
  `ErrNotExportable`, `ErrExportRejected` or the first list error, and a
  failure after the first bytes is logged and aborts the response, so the
  download fails rather than ending short. Headers are the columns' labels
  in the reader's language, enums their labels, bools the reader's yes/no.
  For any other file for people, `tables.NewCSVWriter(w)` with
  `Write(cells...)` and `Flush()` (UTF-8 with BOM, CRLF, RFC 4180) and
  `tables.SafeCell(s)`, which writes a cell (or a part after `;` or a tab)
  that a spreadsheet would run as a formula with a leading apostrophe.
- **An export that is an action** (A22, docs/export-interface.md): when the
  export is recorded, has its own permission or asks first, use
  `.ExportAs(func(context.Context) actions.Bound { return export.To(adminroutes.OrdersExport()) })`
  in place of `.Exportable()` (never both). The button sits where the link
  would, and its address carries the table's search, filters and sort. The
  link must be a POST. Its handler:
  ```go
  st := orders.Bind(r)
  if err := st.WriteFile(&file, q.ListOrderListView); err == tables.ErrExportRejected {
  	return components.Reply(w, r).Fail(err).Else(adminroutes.Orders())
  } else if err != nil {
  	return err // what was written isn't the whole file: don't keep it
  }
  // record it and save it. Its address is served as an attachment, only to
  // who asked for it (the action's gate doesn't cover it), and for a while.
  return components.Reply(w, r).Go(link) // the browser saves it, the page stays
  ```
- **Totals** (A19, docs/totals-interface.md): `tables.Col(c.Total).Amount(money).Total()`,
  then `st.Page(rows, n).Totals(sum)`. `sum` is a row of the same type that
  your own query added up over everything the search and filters select; ui
  never adds. Start that query from `q := st.ListingQuery(); q.Limit, q.Offset = 0, 0`:
  a state asks for a page, and with its limit the sum would be the page's.
  Integer and Number columns only, shown, with no `Link` or `Image`; one shown
  column must have no `Total`, since it holds the word that names the row.
  Forgetting `Totals` panics at render. An action that changes a total answers
  `Refresh`, not `Replace` or `Remove`. The CSV and `TableView.Rows` have no
  totals.
- **Money people filter by** comes from the view as a `numeric` in the
  currency's own unit (100.10), for example, with two places,
  `round(o.total_cents / 100::numeric, 2) AS total`. Then `Filter()` is typed
  as the column is shown, and the CSV has the exact digits with no `CSV`
  function. A filter on an integer of minor units is typed in them: 10010. The
  filter is exact up to 15 significant digits.
- **One state form** (A11 §5, v0.7.0's W3):
  - the tools bar holds the search and its Search button, a Filters
    button with the active count, and the chips and Clear;
  - filters sit in a modal dialog inside the state form, applied with
    Apply, never live. Cancel or Esc restores what was submitted; a bool
    filter is the three-state toggle;
  - search runs on Enter or its button;
  - the pager's pages are submit buttons of the state form
    (`components.Pagination(p).Form(id)`; `TableOf` does it), so search,
    filters and size always travel together;
  - the size is a number input from 1 to the largest of `Sizes`, which
    `Bind` clamps, with a hidden `size.was` that sends a changed size to
    page 1;
  - a rejected state reopens the dialog with its errors.
- The script does the rest, with nothing to declare (A30): a breadcrumb, a
  form's Cancel and the page an answer goes to (`Reply…Go(list)`) open a page of
  tables with the filters and the page it was left with, unless the link has a
  query of its own, while a menu link opens it afresh; under 40rem a row of more
  than three columns is a card. So never carry a list's state by hand. Sign-out
  should send `Clear-Site-Data: "storage"`, which empties what the tab remembers.
- Without script it is a GET form and links, and the dialog opens by
  native invoker commands; with htmz the state form swaps the whole table
  and the clean address replaces the pushed one. theme's config sets
  `historyCacheSize: 0`. `tablestest.Bind/Query/Errors/Check`.

**Stories and tests.** A story is `catalog.Story{Name: "shop/order-row",
Variants: []catalog.Variant{{Name: "paid", Render: func(ctx) templ.Component {…}}}}`.
A variant renders in a bare context unless it has `Context: func(ctx, locale)
context.Context` (the app's translator, locale, gate, flash) and, to show it
in several languages, `Locales: []string{"en", "ar"}`: the catalogue shows a
block of frames per locale and `catalogtest` keeps a golden per locale
(`…-<variant>-<locale>.golden.html`) (v0.10.0, A14).
`catalog.New(th, stories...)` serves them (LTR/RTL, light/dark, widths,
token panel; mount with `http.StripPrefix`), and
`catalogtest.Check(t, stories, catalogtest.CSS(appCSS), catalogtest.Prefix("shop-"))`
runs goldens, `CheckIDs`, `CheckNames` and `CheckSelectors` on every
variant. `go run ./cmd/catalog` in the repo shows ui's own stories.

## Remote select, uploads and list fields (A7, v0.4.0)

The contract is docs/rich-inputs-interface.md.

```go
f.Customer = f.Number[int64]("customer_id").Label(…).Required().
	Remote(adminroutes.CustomerSearch(), customers) // ui.Link, listing.Labeler (a *remote.Source)
f.Receipt = f.Uploads("receipt", stored).        // []files.Stored the record has
	Is(rule.Files(rule.MaxSize(5<<20), rule.ContentType("image/png", "application/pdf")))
f.Lines = f.List("lines", buildLine).MinItems(1).MaxItems(20)
```

- **Remote select** (`KindRemote`): legal on Text, Parsed and integer fields. forms
  never calls the `Labeler`; `inputs` calls `LabelOf` at render (a miss
  shows the id, an error fails the render). A `Labeler` answers `false`,
  not an error, for an id that can't name a row. Whether the user may
  pick the id is the app's `Check`. Rendering needs an `actions.Gate`
  (a refused search link leaves a text input of the id). Cache lookups
  per request with `inputs.WithLabelCache(ctx)`.
- **Add a record from its picker** (A34, v0.15.0): when a page that adds
  one exists, say so on the picker, and say in the handler that saves which record it was:
  ```go
  f.Number[int64]("customer_id").Remote(adminroutes.CustomerSearch(), h.customers).Add(adminroutes.CustomerNew())

  return components.Reply(w, r).Success(saved).Choose(id, h.customers).Go(adminroutes.Customer(id))
  ```
  The plus opens that page's own title and form in a dialog; wrong values show there
  (422 with the page, as always), and the saved record is chosen with nothing else in the
  form lost. The page itself, its route and its permission don't change, and without the
  permission there is no plus. `Choose` does nothing for a request that no picker made,
  so the handler has one path. Give it the picker's own `Labeler`. Never build a second
  add form or a dialog for it by hand. A page of `layout.Auth` that the save leads to
  with `HX-Redirect`, such as one that asks for a code, stands in the dialog too (A35);
  an app that keeps the request and sends it again after the code copies `HX-Request` and
  `HX-Target` from the request that brought the code.
- **A help text that is worked out from what is typed** (next release, A43), such as how
  many days count: no script and no endpoint of JSON.
  ```go
  until := f.Date("until").Help(daysOf(saved)).
  	HelpFrom(adminroutes.HolidayDays(), from.Control(), until.Control())

  // GET, with the same form: it gets the named fields alone
  in.Bind(src)
  return inputs.Help(text).Render(ctx, w) // inputs.Help(nil) while there is nothing to say
  ```
  The GET changes nothing and has its own permission; without it the first text stays. Work
  the text out with the function that the page opens with. Never name a field that mustn't be in an address.
- **A date field needs nothing** (A35, v0.15.0): it has a calendar in the page's
  language and shows, takes and sends `2006-01-02`. In a browser test type that, and
  not the browser's order. Never write a date picker or a format hint.
- **A remote source** (`ui/remote`, A11 §3, v0.7.0) is the
  usual way: one per record type, built in the app's constructor from
  models' generated `List<Type>` and column set. It is the `Labeler` and
  the whole search handler:
  ```go
  customers := remote.New(q.ListCustomerListView, cc.ID, cc.Name). // key: an integer column (int64) or a text one (A25)
  	Search(cc.Name, cc.Email). // default: the label
  	Sort(cc.Name, false).      // default: the label; the key always ends it
  	Label(func(c Customer) string { return c.Name + " <" + c.Email + ">" }) // optional: the text shown, in place of the label column (v0.10.0)
  // No h:auth: like every route, it needs its own permission (customers.search)
  // by default, so only staff granted it can search customers.
  //h:key customers.search
  //h:method GET
  //h:path /customers/search
  func (h *H) CustomerSearch(w http.ResponseWriter, r *http.Request) error {
  	return h.customers.Serve(w, r)
  }
  f.Customer = f.Number[int64]("customer_id").Remote(adminroutes.CustomerSearch(), h.customers)
  ```
  `Serve` reads `q` and `offset` (0 to 2³¹−1), answers 20 suggestions per
  page with `components.SuggestionPage(next, …)`, and the combobox loads
  the next page as its list scrolls or Down passes the last option.
  `Scope(cols...)` filters by a parent's id from the link's own query
  (each required, else `remote.ErrScope`, 400); build that link per
  request with handlers' `Link.With(url.Values{…})`. Scope narrows, it
  doesn't authorize: which rows a user may see belongs in the list
  function. `LabelOf` answers false, not an error, for an id that doesn't
  parse. Builders panic after the first `Serve` or `LabelOf`.
- **An app's own search handler** still works: it answers
  `components.Suggestions(…)` (one page; nothing past 20) or
  `SuggestionPage(next, …)` to page. Always 200 (the combobox refuses any
  other status, and htmz's `hx-expect` refuses an answer without
  `data-ui-suggestions`, such as a sign-in page). `<ui-combobox>` searches
  through htmz, which theme loads; without script the field stays a text
  input of the id.
- **Uploads** (`ui/forms/files`: `Stored{Key, Name, Href, Image}`,
  `Upload{Kept, Added}`): the stored files are given at declaration; kept
  keys post as `<path>.keep` and must be among them. `Upload` holds one
  file (an added one empties `Kept`, the last posted wins). The handler
  deletes stored files not in `Kept` and stores `Added`. Not in a list
  (panics). `rule.Files`, `MinFiles`, `MaxFiles`. `Control.Lost()` drives
  "Choose the files again" after a failed save. A picture shows by
  itself, chosen or saved, and a click enlarges it: give each saved one its
  `Href`, and `Image: true`. `FieldSpec.Previews()` does nothing more, and
  the CSP needs no `blob:`.
- **An oversized body**: `var tooBig *http.MaxBytesError; if
  errors.As(f.Err(), &tooBig) { return f.Err() }` so handlers answers 413 and the script keeps the
  person's files; give the route `//h:body 20MiB` (handlers v0.3.0).
- **Lists**: `inputs.Field` renders `<ui-repeat>`; adding and removing need
  script. A new list shows `MinItems` blank rows. A row whose controls
  all post nothing when empty (unchecked checkboxes, an empty
  multi-select) is dropped on bind before its rules run: give such rows a
  field that always posts (`Bool`, a text, a select).
- **Tables**: `tables.Col(c).Filter().Remote(search, labeler)` on a Text or
  Integer column; the chip names the value. A Labeler failure is
  `View[R].Err`, returned by `TableOf`'s render. A labeler reads the
  database, so such a table can't be a package-level variable: build it
  in the handler's constructor at startup and return its `Check()` error
  there. Never build it lazily per request (`sync.Once`): a panic leaves it
  nil for every later request.
- `Form.List` builds its template row at declaration: a list's build
  function runs once then and mustn't read the list's own handle.

## The command palette (A10, A12; palette/v0.10.1)

The contract is docs/palette-interface.md (ADR 0015). The element is in
ui's root; `github.com/epistemer/ui/palette`, a nested module and the only
ui module that requires handlers (v0.5.0), answers it from a route table.

```go
p := palette.New(handlers.NewTable(adminroutes.Routes), guard, tr, palette.Endpoints{
	Search: adminroutes.PaletteSearch(),
	Form:   func(k string) handlers.Link { return adminroutes.PaletteForm(k) },
	Go:     func(k string) handlers.Link { return adminroutes.PaletteGo(k) },
}, palette.Labels(adminroutes.EventSearch().Route().Key, h.events), palette.Page(shell))
// Labels takes the source's route key as a string, unchecked: take it from
// the builder, never type "events.search" (a typo silently shows raw ids)
// in the shell: @layout.AppBar { @p.Element() }
// three app routes (auth session), GET /palette, /palette/{key}/form,
// /palette/{key}/go, each calling p.Search(w, r), p.Form(w, r, key), p.Go(w, r, key)
```

- **What it lists:** searchable GET pages of the HTML surface the guard
  admits (`//h:search`). `/` lists views, and `@` lists entity routes:
  routes that aren't views and whose single parameter has a source,
  `//h:param id from events.search`.
- **What picking does:**
  - A route without parameters opens.
  - A view becomes a chip. Enter opens it with `?q=`.
  - An entity route becomes a chip that searches its source (the
    suggestions protocol) and opens the chosen record.
  - Any other route opens its parameter form in the palette's dialog.
    The form is built from `Param.Kind`, `Bits` and `From`, and a view
    also gets `q`.
- **Form and Go** answer `handlers.ErrNotFound` for an unknown key, a route
  that isn't a searchable GET page, or a route the guard refuses. A bad
  value is 422 with the form. Success is `middleware.Redirect` to the link
  `Table.Link` builds.
- **Requests:** a parameter form with a remote select needs an
  `actions.Gate` in the request, as every remote field does. Without htmx,
  answers are pages (through `palette.Page`, whose shell takes the request first: `func(r *http.Request, title, body)`, A12) and chips become links.
- In the root, `components.PaletteItems` and `PaletteLinks` render answers
  for an app that answers the element itself. Both panic on a malformed
  item.


## The side menu (A37, A38; nav/v0.2.0)

The contract is docs/nav-interface.md (ADRs 0029 and 0030). `github.com/epistemer/ui/nav`, a nested
module that requires handlers (v0.10.0), draws an app's navigation from its route table, so an
app writes no `NavItem` and never works out which entry is current.

```go
var startingMenu = []nav.Entry{ // pages with //h:search and no parameter
	nav.To(adminroutes.Home()).Icon(icons.House()),
	nav.Section(l10nSales,
		nav.To(adminroutes.Orders()),
		nav.Section(l10nDelivery, nav.To(adminroutes.Returns())), // to any depth
	).Icon(icons.Receipt()),
}

h.nav = nav.New(db, table, startingMenu, settings, staffID, nav.Endpoints{
	Bookmark: adminroutes.MenuBookmark(), Visit: adminroutes.MenuVisit(),
}, nav.Labels(adminroutes.Toys(), h.toys)) // names the records of a source

// in the shell: @layout.AppNav { @h.nav.Menu(r) }
//               @layout.PageHeader(title) { @h.nav.Star(r) }
// two app routes (auth session), POST /menu/bookmark and /menu/visit, each
// calling h.nav.Bookmark(w, r) or h.nav.Visit(w, r)
```

- `db` is the app's bolt file (cfgx's `s.Store().DB()`), `settings` is `nav.Config`, which
  `navschema.Group()` gives a cfgx app (`nav.bookmarks` 20, `nav.recent` 5, 0 for none), and
  `staffID` names the viewer by an id that stays theirs, `""` for nobody.
- `New` panics on a page that is there twice, takes a parameter, isn't a GET page or has no
  `//h:search`, with its key. Construct it in a test.
- What is kept is a route's key and parameters, never a name. Without `nav.Labels` for the source
  in `//h:param id from toys.list`, and for who may not open that source, a record's page is
  "Toy: 7". One whose record is gone isn't drawn; a refused one is hidden and comes back.
- A GET writes nothing (neozp D9): ui's script posts the visit once the page is open. Set
  `actions.Gate` for the two POST routes too.
- Call `Forget(ctx, id)` where the app erases a person.

**Admins arrange it** (A38): the order, sections of their own up to 16 inside each other, icons.
Give all five or none, or `New` panics:

```go
nav.Endpoints{ // beside Bookmark and Visit
	Show: adminroutes.Menu(), Edit: adminroutes.MenuEdit(), Save: adminroutes.MenuSave(),
}, nav.Arrange(func(ctx context.Context, m saved.Menu) error { // ui/nav/saved
	return s.Update(ctx, func(u *settings.Update) error { u.SetNavMenu(m); return nil }, cfgx.By(staffID(ctx)))
}), nav.Page(h.page) // func(r, title, body) templ.Component: the app's shell

// GET /menu calls h.nav.Show(w, r), GET /menu/edit h.nav.Edit, POST /menu/edit h.nav.Save
```

- Let nothing but `Save` change `nav.menu` while the app runs: two admins at once are told of each
  other there alone.
- The permission of those routes says who arranges it. Save answers every press in the editor and
  writes only on "Save the menu", so let it through a fresh-sign-in rule only if you want that
  rule on each press. For the save alone, refuse in the func of `Arrange`: Save returns its error.
- `nav.Config` has `NavMenu() saved.Menu`, from `navschema`'s key `nav.menu`; the zero Menu is the
  app's `startingMenu`. Once one is saved, a page that you add to `startingMenu` is in "New".
- Keep route keys and the keys of sections' labels as they are: both are in the saved menu.

## v0.7.0's other parts (A11 §6)

- `elements`: `ID("1042")`; `ImageOf(src, alt).Zoom()` (a link to the full
  image, opened in a dialog by the script; without alt text it isn't
  zoomed); `Card().Href(link)` tiles (needs a CardHeader, which names the
  link, and no other link or button inside); an `Avatar` with `Src` falls
  back to its initials; `Button().Submit().Busy()`.
- `components`: `EmptyState(title).Icon(…).Hint(…).Action(…)`;
  `Page(append(items, Next(nextLink))...)` for infinite scroll, where the
  next link answers a whole page holding one `Page`; `RowForm(id,
  action)` with `.Buttons()` for inline-editable rows (controls join it by
  `form=`); `Tab(link).Disabled(why)`; `tables.Col(c).Image(src,
  alt).Zoom()`. A `DetailRow` zooms through its value, `ImageOf(…).Zoom()`
  (there is no `DetailRow.Zoom`).
- `layout`: `LocaleMenu(setRoute)` in `AppLocale` or `AuthLocale`, a POST
  form (`locale`, `back`). The app's route sets i18n's cookie and 303s to
  `back`, or to the Referer without script, after checking it is local; a
  GET never changes a locale (neozp D9). `NavSection(label).Collapsible()` opens and
  closes; the browser keeps how it was left, by the label's key (A36, v0.15.0), and the
  one with the page shown is open. Give it a label with a key, and for a menu that is all
  open at first `.Attrs(templ.Attributes{"open": true})`.
  `.Icon(icons.Receipt())` draws an icon before its name, and a section can hold sections (A37).
  `App().Counts(waiting, time.Minute)` (A31) puts how much waits on
  the navigation's entries: its route answers `NavCounts(w, r, NavCount{To: theEntrysLink,
  Waiting: n}, …)`, only of what the viewer may see. Read again only when the page
  is used, so it never keeps a session alive. The tab forgets them on a page
  without them, such as that of signing in (`layout.Auth`), so give every page
  of a signed-in viewer the same `Counts`.
- `forms`: `f.Confirm = f.Text("confirm").Hint(forms.KindPassword).SameAs(f.Password)`
  with `forms.ErrSame`, checked on the
  server and live; a list whose minimum is 0 gets Clear all.

## Working with Gemini (agy)

agy reads workspace skills from `.agents/skills/`, so this file has an
identical copy at `.agents/skills/ui/SKILL.md`, and the repository's
`GEMINI.md` tells Gemini to read it. When you brief Gemini on ui code, name
that path and ask it to read the file first; don't paste the file into the
brief.

## Keeping this skill current

This file lives in ui's repository at `.claude/skills/ui/SKILL.md`
(https://github.com/epistemer/ui), with an identical copy for agy at
`.agents/skills/ui/SKILL.md`. When the exported API changes, update this file
in the same pull request and copy it over the `.agents` copy. When you
prepare a release, bump the "Written for" line and add the new tag to the
line "Release tags this skill is written for:". CI (neozp's
`tools/agents/check`) fails when the copies differ, when the API changed but
this file didn't, and when a release or a pushed tag isn't on that line. Apps vendor
it with neozp's `tools/skills/sync`.
