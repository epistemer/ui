# The command palette: interface (amendment A10, **draft**)

> **Status: drafted 2026-11-28, waiting on epistemer's lock (API design).**
> The reasons are in [ADR 0015](adr/0015-command-palette.md). This follows
> neozp's decision of 2026-11-28 (H5,
> [neozp ADR 0002](https://github.com/epistemer/neozp/blob/main/docs/adr/0002-route-search-parameters.md)),
> and it builds on handlers' amendment A9
> ([epistemer/handlers#29](https://github.com/epistemer/handlers/pull/29)):
> `Param.Kind`, `Bits`, `From` and `Canon`, `Table.Link` and `Hit.Link`.
> Questions for the lock are in §7.

The palette finds a page by its name and opens it. The route kind decides
what happens next:

- A route without parameters opens at once.
- An **entity route** (one parameter with a source) asks for its record
  inline, in the palette.
- Any other route with parameters opens a form for them.

ui's root module draws the element and knows nothing of handlers. A new
nested module, `ui/palette`, reads handlers' table and answers the
element.

## 1. Modules

| Module | Requires | What |
|---|---|---|
| `github.com/epistemer/ui` (root) | unchanged: errors, i18n, models | `components.Palette`, `components.PaletteItems`, the script's `<ui-palette>` |
| `github.com/epistemer/ui/palette` (new, nested; P10) | ui (the same version), handlers v0.5.0, i18n, models | `palette.New`, `Search`, `Form`, `Go` |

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
// data-ui-more hidden> when there were more.
func PaletteItems(items ...PaletteItem) templ.Component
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
| Choosing a `data-ui-form` item | htmx GETs the form, adding `q` (the typed text, without its prefix), into the palette's dialog, which opens modal |
| Backspace in an empty box with a chip | removes the chip |
| Esc | closes the popup, then the dialog |

The same answer checks as the combobox's apply (a 200 from the link's
origin and path, holding `data-ui-palette-items` or `data-ui-suggestions`).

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
// parameters it suggests (P5). Without it, a chosen value shows as itself.
func Labels(source string, l listing.Labeler) Option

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

`q` is the text and `mode` is `all`, `view` or `entity`. Routes are always
`Searchable`.

| Route | `mode=all` | `mode=view` | `mode=entity` |
|---|---|---|---|
| No parameters | `Go: hit.Link` | (views only) `Chip{View: hit.Link}` | — |
| Entity route: one parameter, with `From` (P11) | `Chip{Source, Go: e.Go(key), Param}` | — | the same chip |
| Other parameters | `Form: e.Form(key)` | (views only) `Form` | — |

`Source` is `t.Link(from, nil)`. An entity route whose source the guard
doesn't admit is shown as a `Form` item, with a text input.

### 4.2 The form

`Form` and `Go` first ask the guard about the target route. A route the
guard refuses, or an unknown key, is `handlers.ErrNotFound`, so the
palette never says that a route exists to someone it would refuse.

Each parameter becomes one required field, named as the parameter and
labelled with its `Label`:

| `Param` | Field |
|---|---|
| `From` set, and the guard admits the source | `Text(name).Remote(t.Link(From), labeler)` |
| `Bool` | `Checkbox(name)` |
| `Int`, `Bits` ≤ `strconv.IntSize` | `Int(name)` with `rule.Between` of the bits' range |
| `Uint`, the range fits `int` | `Int(name)` with `rule.Between(0, max)` |
| `Uint` beyond `int` (P4) | `Text(name)` with a rule that parses with `strconv.ParseUint` |
| `Text` | `Text(name)` with a rule that calls `Canon` |
| `String`, or `Rest` | `Text(name)` |

A view with parameters also gets an optional `Text("q")`, filled from the
typed text (P7).

The form is a GET form to `e.Go(key)`. `Go` binds the query, validates,
then calls `t.Link(key, values)`. A view's `q`, when set, is added with
`Link.With`. A field rule failing, or `Table.Link`'s `ErrBadParam`, answers
422 with the form, which the dialog swaps in place.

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
| P4 | A value beyond `int` | A text field, with a rule that parses it |
| P5 | The labeler a remote select needs | `palette.Labels(source, l)`; without one, the raw value |
| P6 | Prefixes and shortcut | `/` for views, `@` for entities, `/` to focus |
| P7 | A view with parameters | Its form gets an optional `q` field, filled from the typed text |
| P8 | The palette's endpoints | Three app routes that call `Search`, `Form` and `Go`; no mounted mux |
| P10 | Module | `github.com/epistemer/ui/palette`, versioned with ui |
| A10.1 | Names: `Palette`, `PaletteSpec`, `PaletteItem`, `PaletteChip`, `PaletteItems`, `<ui-palette>`, `Endpoints`, `Labels`, `Element` | Yes |
| A10.2 | A refused or unknown route in `Form` and `Go` is 404, not 403 | 404 |
| A10.3 | Opening a page is a full load (`location.assign`), as `Reply.Go` and `HX-Redirect` are, not an htmx swap of the body | Full load |
| A10.4 | Without script, the palette is a GET form whose answer is a page of links, and forms open as pages | Yes |
| A10.5 | `layout.App` doesn't change: the app places `Element()` in `AppBar` | Yes |
