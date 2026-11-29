# The command palette: interface (amendment A10)

> **Status: locked by epistemer on 2026-11-28 with the defaults of P4–P8,
> P10 and A10.1–A10.5.**
> The reasons are in [ADR 0015](adr/0015-command-palette.md). This follows
> neozp's decision of 2026-11-28 (H5,
> [neozp ADR 0002](https://github.com/epistemer/neozp/blob/main/docs/adr/0002-route-search-parameters.md)),
> and it builds on handlers' amendment A9
> ([epistemer/handlers#29](https://github.com/epistemer/handlers/pull/29)):
> `Param.Kind`, `Bits`, `From` and `Canon`, `Table.Link` and `Hit.Link`.
> Questions for the lock are in §7. Reviewed:
> [0027](reviews/0027-a10-draft.md).

The palette finds a page by its name and opens it. The route kind decides
what happens next:

- A route without parameters opens at once.
- An **entity route** asks for its record inline, in the palette. It is a
  route that isn't a view and has one parameter, which has a source.
- Any other route with parameters opens a form for them.

ui's root module draws the element and knows nothing of handlers. A new
nested module, `ui/palette`, reads handlers' table and answers the
element.

## 1. Modules

| Module | Requires | What |
|---|---|---|
| `github.com/epistemer/ui` (root) | unchanged: errors, i18n, models | `components.Palette`, `components.PaletteItems`, the script's `<ui-palette>` |
| `github.com/epistemer/ui/palette` (new, nested, tagged `palette/v…`; P10) | ui (the same version), handlers v0.5.0, i18n, models | `palette.New`, `Search`, `Form`, `Go` |

ui's root still never imports handlers. This is the first ui module that
does, in the direction the rule of 2026-11-16 asks for: from the UI to the
package.

## 2. components (amends visual-interface.md §7)

```go
// Palette is the search box of an app's top bar: place it in layout.AppBar.
// search answers its queries with PaletteItems.
func Palette(search ui.Link) PaletteSpec

type PaletteSpec struct{ /* unexported */ }

func (p PaletteSpec) Attrs(a templ.Attributes) PaletteSpec

// PaletteItem is one answer of the palette's search. Exactly one of Go,
// Form and Chip is set.
type PaletteItem struct {
	Label i18n.Ter
	Go    ui.Link      // opens at once
	Form  ui.Link      // a fragment holding the parameter form, shown in the palette's dialog
	Chip  *PaletteChip // keeps the route in the box, then asks for more
}

// PaletteChip is a route held in the box: a view, which Enter opens with
// the typed text as its search (View), or an entity route, whose record is
// searched at Source and opened at Go with the chosen value as Param.
type PaletteChip struct {
	View   ui.Link // a view: opened with ?q=<text>
	Source ui.Link // an entity route: ui's suggestions protocol (R5)
	Go     ui.Link // an entity route: ...?<Param>=<value>
	Param  string
}

// PaletteItems renders a search's answer: <ul data-ui-palette-items> of
// <li role="option" aria-selected="false"> with data-ui-go, data-ui-form,
// or data-ui-chip-* attributes, up to SuggestionLimit, then <li
// data-ui-more hidden> when there were more. An item with none or more
// than one of Go, Form and Chip, or a chip with both View and Source,
// panics, as ui's other misuses do.
func PaletteItems(items ...PaletteItem) templ.Component

// PaletteLinks renders an answer as a page's list of links, for a request
// without htmx: Go as itself, and Form as its fragment's address, which
// then answers a whole page. A chip can't be followed without script, so an
// item with a Chip panics. ui/palette answers views as Go and entity routes
// as Form there.
func PaletteLinks(items ...PaletteItem) templ.Component
```

What it renders: `<ui-palette class="ui-palette" data-ui-search="…"
data-ui-texts="…">` around a `<search>` element. Inside are:

- a visually hidden label;
- a chip slot;
- the text input;
- the popup with its listbox, status and live region, as `<ui-combobox>`
  has (rich-inputs-interface §3.1);
- an empty `<dialog class="ui-dialog ui-palette-dialog">` for forms.

Without script, it is a plain GET form to `search` that renders the answer
as a page of links (A10.4).

Texts, new keys:

- `ui.components.palette.label` ("Search pages")
- `.placeholder` ("Search pages; / for lists, @ for records")
- `.placeholder_view` ("Type and press Enter to search")
- `.placeholder_entity` ("Search records")
- `.remove_chip` ("Remove")
- `.empty` ("No pages found")
- `.failed` ("Search failed")

## 3. The script (amends visual-interface.md §10)

`<ui-palette>` shares the listbox keyboard and the debounced htmx search of
`<ui-combobox>`. Those parts move into a module that both elements import;
the combobox doesn't change.

| Input | What happens |
|---|---|
| `/` outside an editable element | focuses the box (P6) |
| Text starting `/` or `@`, no chip | searches with `mode=view` or `mode=entity`, without the prefix; otherwise `mode=all` |
| Choosing a `data-ui-go` item | `location.assign(href)` (A10.3) |
| Choosing a view chip item | the chip shows; Enter opens `View` with `q`, the typed text, the search ui tables read |
| Choosing an entity chip item | the chip shows; typing searches `Source` (the suggestions protocol, unchanged); choosing a suggestion opens `Go` with `Param=<value>` |
| Choosing a `data-ui-form` item | htmx GETs the form into the palette's dialog, which opens modal. The typed text found the route, so it isn't passed on (P7) |
| Backspace in an empty box with a chip | removes the chip |
| Esc | closes the popup, then the dialog |

The same answer checks as the combobox's apply (a 200 from the link's
origin and path, holding `data-ui-palette-items` or `data-ui-suggestions`).

Further rules:

- Keyboard and htmx events that start inside the palette's dialog (its
  form's own remote selects among them) are the dialog's. `<ui-palette>`
  ignores them.
- An element is editable for the `/` shortcut when it is an input, a
  textarea, a select or `[contenteditable]`.
- `View` and `Go` are opened with `q` or the parameter set through
  `URL.searchParams` on `new URL(href, location.href)`, keeping any query
  the link has. Text is never pasted into a URL.
- The form in the dialog is an htmx GET. Its 422 swaps in place, as every
  ui form's does (ADR 0009's 422 rule), and its success is `HX-Redirect`.

### 3.1 As built (A10, clarifications)

- `<ui-palette>` keeps the combobox's keyboard and answer checks in its own
  module. It doesn't import the combobox's code: ui's script tests (ADR
  0006) load one module at a time, so helpers are each module's own, as
  `repeat.js` and `upload.js` already do. The combobox is unchanged.
- Its search is a `fetch` sent with `HX-Request: true`, so the server
  answers fragments. It isn't an htmx request, so the actions script never
  sees it. The parameter form loads through `htmx.ajax`, so the form's own
  `hx-get` and ui's 422 rule work in the dialog.
- Addresses: the palette fetches and opens only addresses of the page's
  own origin over http(s). An answer's options are rebuilt from their text
  and the `data-ui-*` attributes of §2; nothing else of the answer's markup
  reaches the page. `withParam` sets a parameter as `URLSearchParams`
  would (keys compared decoded) without the `URL` class, which ui's script
  test engine lacks.
- A parameter form with a remote select needs an `actions.Gate` in the
  request, as every remote field does (rich-inputs-interface §2.1).
- `ui/palette`'s own text: `ui.palette.title` ("Search pages"),
  `ui.palette.go` ("Open") and `ui.palette.search` ("Search for").

## 4. `ui/palette`

```go
package palette // import "github.com/epistemer/ui/palette"

// Endpoints are the app's three routes that call Search, Form and Go (P8).
type Endpoints struct {
	Search handlers.Link
	Form   func(key string) handlers.Link
	Go     func(key string) handlers.Link
}

type Option func(*options)

// Labels names the records of a source for the remote select of the
// parameters it suggests (P5). Without it, the palette passes a labeler
// that answers the value itself.
func Labels(source string, l listing.Labeler) Option

// Page wraps what Search and Form answer to a request without htmx (A10.4)
// in the app's shell, which gets the request for the current nav item and
// the colour scheme (A12, F36). Without it they answer the bare fragment.
func Page(shell func(r *http.Request, title i18n.Ter, body templ.Component) templ.Component) Option

func New(t *handlers.Table, g handlers.Guard, tr *i18n.Translator, e Endpoints, opts ...Option) *Palette

type Palette struct{ /* unexported */ }

// Element is components.Palette on e.Search.
func (p *Palette) Element() components.PaletteSpec

// Search answers the element: Table.Search over searchable routes, filtered
// by mode, as PaletteItems.
func (p *Palette) Search(w http.ResponseWriter, r *http.Request) error

// Form renders the parameter form of the route with this key, as a
// fragment for the palette's dialog, or as a page without htmx.
func (p *Palette) Form(w http.ResponseWriter, r *http.Request, key string) error

// Go reads the form, builds the link with Table.Link, and redirects with
// handlers/middleware.Redirect; a bad value answers 422 with the form.
func (p *Palette) Go(w http.ResponseWriter, r *http.Request, key string) error
```

An app wires it with three routes of its own, so that auth, recovery and
labels stay in handlers' table:

```go
//h:key palette.search
//h:method GET
//h:path /palette
//h:auth session
func (h *H) PaletteSearch(w http.ResponseWriter, r *http.Request) error {
	return h.Palette.Search(w, r)
}

// palette.form: GET /palette/{key}/form · palette.go: GET /palette/{key}/go
```

### 4.1 What `Search` answers

`q` is the text and `mode` is `all`, `view` or `entity`. Any other `mode`
is `all`, and an empty or missing `q` matches every route. Only searchable
GET routes of the HTML surface are listed.

| Route | `mode=all` | `mode=view` | `mode=entity` |
|---|---|---|---|
| No parameters | `Go: hit.Link` | (views only) `Chip{View: hit.Link}` | — |
| Entity route: not a view, one parameter, with `From` (P11) | `Chip{Source, Go: e.Go(key), Param}` | — | the same chip |
| Other parameters, views with parameters among them | `Form: e.Form(key)` | (views only) `Form` | — |

`Source` is `t.Link(from, nil)`. An entity route whose source the guard
doesn't admit is a `Form` item in `mode=all`. Its field is then its kind's
(§4.2), and the route is left out of `mode=entity`. Without htmx, `Search`
answers `PaletteLinks` through `Page`. A view there is `Go: hit.Link`, and
an entity route is `Form: e.Form(key)`, so no chip is needed.

### 4.2 The form

`Form` and `Go` first check the target route. Each of these is
`handlers.ErrNotFound`, so the palette never says that a route exists to
someone it would refuse:

- an unknown key (`Table.ByKey`);
- a route that isn't a searchable GET route of the HTML surface;
- a route the guard refuses.

Each parameter becomes one field, named as the parameter and labelled with
its `Label`. It is required, except for a `KindBool`:

| `Param` | Field |
|---|---|
| `KindBool` | `Checkbox(name)`; unchecked is `false` |
| `KindInt` with `Bits` ≤ 32, or `KindUint` with `Bits` < 32 | `Int(name)` with `rule.Between` of the bits' range, which fits a 32-bit `int` |
| `KindInt` with `Bits` = 64, or `KindUint` with `Bits` ≥ 32 (P4) | `Text(name)` with `inputmode="numeric"` and a rule that parses with `strconv.ParseInt` or `ParseUint` at `Bits`. A number input holds a float64 and would round ids above 2⁵³, and `int` may be 32 bits |
| `KindText` | `Text(name)` with a rule that calls `Canon` |
| `KindString`, or `Rest` | `Text(name)` |

When `From` is set and the guard admits the source, the field is instead
`Text(name).Remote(t.Link(From, nil), labeler)`, whatever the kind. People
type a record's name into it, so it has no `inputmode`. It carries the
kind's check as a rule on the chosen value: `strconv.ParseInt` or
`ParseUint` at `Bits`, or `Canon`. A `KindBool` with a source stays a
checkbox.

A view with parameters also gets an optional, empty `Text("q")`, the
search ui tables read (P7). A view that has a parameter named `q` gets no
such field.

The form is an htmx GET form to `e.Go(key)`. `Go` binds and validates the
form. It then builds the values for `t.Link(key, values)` from the bound
fields, a `KindBool` as `true` or `false`, and never passes the raw query
on. A view's `q`, when set, is added with `Link.With`. A field rule
failing, or `Table.Link`'s `ErrBadParam` as an error of the whole form,
answers 422 with the form. Without htmx (no script, or the entity chip's
`location.assign`), that answer is a page through `Page`.

Texts: `ui.palette.go` ("Open"), `ui.palette.search` ("Search for").

## 5. Tests

- uitest golden HTML of `Palette` and `PaletteItems`.
- goja script tests (ADR 0006): each mode, each item kind, the chip,
  Backspace, Enter on a view, the `/` shortcut ignored while typing, and a
  refused answer.
- `ui/palette`, tested with `handlerstest` and `authtest`:
  - the mapping of each kind, through `formstest`;
  - a refused route: no item, and `Form` and `Go` answer 404;
  - a bad value: 422 with the error on its field;
  - a good one: redirects to the builder's URL;
  - an entity flow end to end.
- A catalogue story of the palette in `layout.App`'s bar.

## 6. What breaks

Nothing in the root module. The palette is new, and `<ui-combobox>` keeps
its behaviour while its shared parts move to a module.

## 7. Questions of the lock

Each question has a default.

| # | Question | Default |
|---|---|---|
| P4 | An integer a 32-bit `int` can't hold, or a float64 can't hold exactly | A numeric text field, with a rule that parses it at its bits |
| P5 | The labeler a remote select needs | `palette.Labels(source, l)`; without one, a labeler that answers the value itself |
| P6 | Prefixes and shortcut | `/` for views, `@` for entities, `/` to focus |
| P7 | A view with parameters | Its form gets an optional, empty `q` field. The typed text found the route, so it isn't a search |
| P8 | The palette's endpoints | Three app routes that call `Search`, `Form` and `Go`; no mounted mux |
| P10 | Module | `github.com/epistemer/ui/palette`, tagged `palette/vX.Y.Z` with ui's versions |
| A10.1 | Names: `Palette`, `PaletteSpec`, `PaletteItem`, `PaletteChip`, `PaletteItems`, `PaletteLinks`, `<ui-palette>`, `Endpoints`, `Labels`, `Page`, `Element` | Yes |
| A10.2 | A refused or unknown route in `Form` and `Go`, or one that isn't a searchable GET page, is 404, not 403 | 404 |
| A10.3 | Opening a page is a full load (`location.assign`), as `Reply.Go` and `HX-Redirect` are, not an htmx swap of the body | Full load |
| A10.4 | Without script, the palette is a GET form whose answer is a page of links, and forms open as pages | Yes |
| A10.5 | `layout.App` doesn't change: the app places `Element()` in `AppBar` | Yes |
| A12 | `Page`'s shell takes the request first: `func(r *http.Request, title i18n.Ter, body templ.Component) templ.Component`. A breaking change to A10, decided by epistemer on 2026-11-29 (F36) | Yes |
