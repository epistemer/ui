# v0.7.0: interface (amendment A11)

> **Status: locked by epistemer on 2026-11-29** as amendment A11: W1,
> W4, W7, W8, W13 and W15 answered on 2026-11-28, the rest on their
> defaults (§9), with the spike's findings (§10) and review
> [0030](reviews/0030-a11-argon.md). It follows neozp's D8
> of 2026-11-28 (htmx v2 forked as [htmz](https://github.com/epistemer/htmz),
> whose Z1 interface was locked the same day) and D9 (a GET never changes
> state). The reasons are in [ADR 0016](adr/0016-htmz.md) (ui serves and
> assumes htmz) and [ADR 0017](adr/0017-remote-sources.md) (remote
> sources). The roadmap items W1–W5 build it. A change that alters what
> an app writes or gets back is an amendment.

It amends four locked contracts:

| Contract | Sections | What changes |
|---|---|---|
| [visual-interface.md](visual-interface.md) | §3 (theme), §4–§8 (elements, components, layout), §10 (the script) | theme serves htmz; new elements and options; the script assumes htmz |
| [server-state-interface.md](server-state-interface.md) | §3.3, §3.4, §4.1, §6, §7; T10, T11 | filters in a dialog, search on submit, the pager as buttons of the state form; T11's config moves to ui |
| [rich-inputs-interface.md](rich-inputs-interface.md) | §3.1, §6, §7; R6 | the combobox loads more as it scrolls; the script on htmz; the `more` key goes |
| [interface.md](interface.md) | forms, §5 | `Field[T].SameAs` (W12) |

## 1. Modules

| Module | Requires | What changes |
|---|---|---|
| `github.com/epistemer/ui` (root) | adds `github.com/epistemer/htmz/embed` (ADR 0016) | `theme` serves htmz; the new package `ui/remote`; the rest of §2–§7 |
| `theme/themeschema`, `palette` | unchanged | retagged only if their requirement of ui must move |

`ui/remote` joins the root module. It imports models' `listing` and
`column`, `components` and the standard library; never handlers.

## 2. theme serves htmz (amends visual-interface.md §3; closes F6)

`Theme.Head()` keeps its signature. What it renders becomes, in this
order:

```html
<meta name="htmx-config" content='{…ui's config…}'>
<link rel="stylesheet" href="/<prefix>/<hash>/ui.css">
<link rel="stylesheet" href="/<prefix>/theme/<hash>.css">
<script src="/<prefix>/<hash>/htmz.min.js" defer></script>
<script type="module" src="/<prefix>/<hash>/ui.js"></script>
```

- **One hash covers it.** htmz's bytes join the hash of the stylesheet and
  the script, so a release changes every address at once.
- **Order.** htmz is a classic `defer` script and ui.js is a module. Both
  run after parsing, in document order, so htmz is there when ui's script
  runs. htmz processes the page on `DOMContentLoaded`, after both, so
  ui's custom elements and listeners are in place first. This is the
  order F6 asked for, and the theme now owns it.
- **No SRI.** The scripts are same-origin and content-hashed, as ui.css
  and ui.js are, so none of them carries `integrity`.
- **ui's config** (the meta's JSON):

  | Key | Value | Why |
  |---|---|---|
  | `includeIndicatorStyles` | `false` | `style-src 'self'` (ADR 0005); `ui.base` styles `.htmx-indicator` |
  | `allowEval` | `false` | `script-src 'self'`; ui emits no `hx-on` and no `js:` |
  | `historyCacheSize` | `0` | T11's reason: a restored snapshot reopens dialogs and stale selections |
  | `observe` | `true` | htmz Z1: nodes other scripts insert are processed |
  | `boostDocumentAttributes` | `["lang","dir"]` | htmz Z1: a boosted locale change updates `<html>` (F24) |
  | `responseHandling` | 204 no swap; 2xx and 3xx swap; **422 swaps**; other 4xx and 5xx are errors | replaces actions.js's forced swap; the rule of F17 stays (422 only) |

  An app adds or overrides keys with its own `<meta name="htmx-config">`
  after `Head()`. htmz merges every such meta in document order, the later
  winning (htmz Z1). The merge is by key, so an app that sets
  `responseHandling` replaces ui's whole array and must keep the 422 rule.
  The docs and the `ui` skill say so (W14). This replaces T11's "the
  app's config, ui loads no htmx".
- **No opt-out.** ui's script assumes htmz (ADR 0016). An app that also
  loads htmx itself loads it twice; the docs say not to.
- **The catalogue** loses its own copy, `catalog/assets/htmx.min.js`, and
  uses the theme's.

## 3. `ui/remote`: a source per record type (new; ADR 0017)

A source is declared once per record type. It is that type's
`listing.Labeler`, and it answers the type's search, so the search
handler is one line and the app writes no Labeler.

```go
package remote

// New declares a source over a listing: key is the value a field holds,
// an integer column read as an int64 (W4) or a text column (A25), and label names a row. list is a generated List<Type> method (models'
// views), or anything with its signature.
func New[R any](list func(context.Context, listing.Source) ([]R, int64, error),
	key, label column.Column[R]) *Source[R]

type Source[R any] struct{ /* unexported */ }

// Search names the columns the typed text is looked for in; default: the
// label column.
func (s *Source[R]) Search(c ...column.Column[R]) *Source[R]

// Sort is the suggestions' order; default: the label. The key always ends
// it, so pages never skip or repeat a row.
func (s *Source[R]) Sort(c column.Column[R], desc bool) *Source[R]

// Scope makes the search link's own query filter the rows with Eq on these
// columns (a parent's id). Each is required: a search without it answers
// 400. W5.
func (s *Source[R]) Scope(c ...column.Column[R]) *Source[R]

// LabelOf implements listing.Labeler: one listing with Eq on the key and a
// limit of 1.
func (s *Source[R]) LabelOf(ctx context.Context, id string) (string, bool, error)

// Serve answers a search: it reads q, offset and the Scope columns from
// the request's query, lists components.SuggestionLimit+1 rows and writes
// components.SuggestionPage, with the next page's link when there are more.
// An error is returned before anything is written, so the app's error
// page or handlers' ErrorPage answers it. A bad Scope value or a missing
// one is ErrScope, an errors.Invalid (400).
func (s *Source[R]) Serve(w http.ResponseWriter, r *http.Request) error
```

An app writes it like this (the toy shop does, W2):

```go
customers := remote.New(q.ListCustomerListView, cc.ID, cc.Name).Search(cc.Name, cc.Email)

//h:route GET /customers/search
func (h *H) CustomerSearch(w http.ResponseWriter, r *http.Request) error {
	return h.customers.Serve(w, r)
}

forms.Int("customer").Remote(adminroutes.CustomerSearch(), h.customers)
tables.Col(oc.CustomerID).Filter().Remote(adminroutes.CustomerSearch(), h.customers)
```

- **Declaration panics**, as tables' do: a key that isn't an integer column
  (W4) or a text one (A25); a label, search, sort or scope column whose kind isn't text,
  an integer or an enum; a builder called after the first `Serve` or
  `LabelOf` (sealed atomically, as `tables` is). A source is built where
  the queries are, in the app's constructor (F11's pattern, A8).
- **The gate** is the search route's own permission, through handlers as
  for every route. `inputs` already asks `actions.Allowed` of the search
  link (rich-inputs §3.2), so nothing changes there.
- **A scoped link** is built per request: forms are declared per request,
  and handlers' `Link.With(url.Values)` adds the parent's id, as in
  `adminroutes.ContactSearch().With(url.Values{"account_id": {id}})`. A
  table is built once, at start, so a table filter's link and its scope
  are fixed then.
- **Scope narrows; it doesn't authorize.** The search route's permission
  says who may search the type at all. A `Scope` value is the client's,
  and a crafted one can name any parent, as a crafted form value can
  (rich-inputs R9). Which rows a user may see belongs in the `list`
  function, from the request's context. The same holds for `LabelOf`,
  which takes no scope. The docs and the skill say so.
- **`Serve` reads**:
  - `q`, the typed text, trimmed; empty lists the first page;
  - `offset`, a whole number from 0 to 2³¹−1, else 0, so the next
    offset can't overflow;
  - the source's `Scope` columns from the query, each one an `Eq`
    filter, each required. A value that doesn't parse for its column's
    kind, or a missing one, is `ErrScope` (400), and so is text that no
    row can hold (not UTF-8, or with a zero byte); as `q`, it finds nothing. Any other parameter is
    ignored.
- **`Serve` answers** 200 and `text/html`, with `SuggestionPage` and,
  when a row past the page was found, the next page's link (§4). The labels are `i18n.Static`,
  since a row's name is data.
- **The next page's link** is local: the request's path, escaped as it came, with
  its leading slashes collapsed to one, as `tables.Bind` builds addresses. Its query holds
  only `q`, the next `offset` and the `Scope` values.
- **`LabelOf`** answers `(name, true, nil)` for a row found;
  `("", false, nil)` for an id that can't name a row (text that doesn't parse as an
  int64; for a text key, nothing or bytes no text holds) or one that names no row;
  and the listing's error otherwise. This is the contract the
  `listing.Labeler` doc asks of every app (rich-inputs §2.1).
- **The palette** can use a source for an entity chip's search and label
  (`palette.Labels`, P5), with no change to `ui/palette`.

## 4. The remote select (amends rich-inputs-interface.md §3.1, §6, §7)

**R6 is reversed** (epistemer, 2026-11-28): no cap and no "keep
typing". The list loads its next page as it scrolls.

```go
// Suggestions is unchanged in signature. Given more than SuggestionLimit,
// it still renders the first SuggestionLimit, but no data-ui-more item.
func Suggestions(s ...Suggestion) templ.Component

// SuggestionPage is Suggestions for a handler that pages: when next isn't
// nil, its <ul data-ui-suggestions> ends with a hidden item, <li hidden
// data-ui-next="<link>">, which the combobox reads and removes (W0.2).
// With a nil next it is Suggestions. W17.
func SuggestionPage(next ui.Link, s ...Suggestion) templ.Component
```

- `SuggestionLimit` stays 20, now a page size.
- An app's own search handler (without `ui/remote`) works as before. It
  simply never shows more than one page unless it answers
  `SuggestionPage`.
- **The combobox's markup** changes only in its htmz attributes on
  `<ui-combobox>`:
  ```html
  hx-get="…" hx-trigger="ui-search, input delay:250ms from:find input[role=combobox]"
  hx-params="none" hx-target="find .ui-combobox-options"
  hx-select="[data-ui-suggestions] > li" hx-swap="innerHTML"
  hx-sync="this:replace" hx-expect="[data-ui-suggestions]"
  hx-push-url="false"
  ```
  - The `delay:` replaces the script's own debounce. There is no
    `changed`: a restore or a choice sets the text without an input
    event, so htmx's remembered value would go stale and drop the next
    search that types the same text (W1's review). An `input` event
    always means the text changed.
  - A search answers 200. The script refuses any other status, even one
    whose body holds suggestions.
  - **The script still aborts.** On a commit, a restore, leaving, Esc,
    and just before `ui-search` (Down, Alt+Down), it dispatches
    `htmx:abort` on itself. With htmz that also clears the pending
    `delay:` timer (htmz Z1), so a choice is never reopened by a late
    search, and Down never races a typed one.
  - `hx-expect` replaces the script's check of `responseURL` and the
    body. It is tested against the whole response, before `hx-select`
    (htmz Z1). A sign-in page arriving through a redirect holds no
    `data-ui-suggestions`, so it isn't swapped, and
    `htmx:unexpectedResponse` makes the combobox say it couldn't search.
- **A next page** (spiked in W0.2; §10 says what changed):
  - **The answer** ends its `<ul data-ui-suggestions>` with `<li hidden
    data-ui-next="<link>">` when there are more. A hidden item is outside
    the accessibility tree, so the listbox exposes options only, and it
    passes the combobox's own `hx-select` like the options.
  - **The sentinel** is the combobox's, not the server's: an empty
    `<div class="ui-combobox-more" aria-hidden="true">` after the listbox
    in the popup, shown only while a next link is known. An
    `IntersectionObserver` rooted at the popup sees it.
  - **Loading** is `htmx.ajax("GET", next, {source: the combobox, target:
    the listbox, swap: "beforeend", select: "[data-ui-suggestions] >
    li"})`. Its source is the combobox, so it shares the combobox's
    `hx-sync="this:replace"` queue and its `hx-expect`: a newer search
    aborts a page in flight, and a page that isn't suggestions is
    refused. Typing marks a page in flight as replaced at once, so the
    new search gets its `q`.
  - The combobox's `htmx:configRequest` adds `q` only to its own
    searches. A next link carries its own `q` and `offset`. Anything that
    starts one of its own searches (an input, a `ui-search` from Down,
    Alt+Down or a restore) marks a page in flight as replaced before the
    search goes, so the new search always gets its `q` (review 0030, 11).
  - New options are numbered on (`<input id>-opt-<n>`). The status says
    the new count, and the live region announces "Loading more", then the
    count. A page that fails keeps what is shown; the next scroll
    retries.
  - Down on the last option, while a next link is known, loads the next
    page and moves on to its first option when it arrives. That page's
    count updates the status without an announcement, so the newly
    active option is what a screen reader says.
- **Keys**: `ui.inputs.combobox.more` ("Keep typing to narrow these
  down") is deleted, and its text leaves `data-ui-texts`. A new key,
  `ui.inputs.combobox.loading` ("Loading more"), is announced while a
  next page loads.
- **Out of scope**, as D8 left them: several values, and creating a
  record from the list.

## 5. Tables as one submitted form (amends server-state-interface.md §3.3, §3.4, §4.1, §6, §7)

epistemer, 2026-11-28: filters are a form in a dialog, submitted, not
applied live. A boolean filter is the three-state toggle. The pager's
controls are buttons of the same form.

**The tools bar** holds:
- the search box and its Search button;
- a Filters button (`type="button"`), which opens the filter dialog and
  counts the active filters (`aria-label` "Filters, 2 active");
- the chips of the active filters, each a link that removes one, then
  Clear.

**The state form** (`<form id="<table>-state" method="get" novalidate>`)
is still the one form of the table's state. Every control below belongs to
it, either by `form=` or by sitting inside it.

- **Search** submits it, on Enter or with its button. The box loses its
  `hx-trigger` (`input changed delay:300ms, search`). A submission goes
  back to page 1, as today.
- **The filter dialog**:
  - It is a `<dialog id="<table>-filters" aria-labelledby>`, named
    "Filters of <table>". It holds the filters, rendered by
    `inputs.Field` as today, with Apply (submit) and Cancel
    (`type="button"`, `command="close"`).
  - The Filters button opens it through invoker commands (`commandfor`,
    `command="show-modal"`), with the ui script's fallback where the
    browser lacks them.
  - **Cancel and Esc undo**: closing without Apply puts every native
    control in the dialog back to its `defaultValue`, `defaultChecked` or
    `defaultSelected`, which is the submitted state. Then `<ui-table>`
    dispatches `ui-restore` on each ui element in the dialog
    (`<ui-combobox>`, `<ui-tristate>`), which puts back its own state:
    the combobox its server-rendered id (the hidden input's
    `defaultValue`) and chosen label, the toggle its position. It runs when
    the dialog loses its `open` attribute, watched by a MutationObserver as
    actions.js watches its dialog: the `close` event waits for rendering,
    which a hidden page never does (W3). Apply is
    told apart by the form's `submit` event and its submitter inside the
    dialog. Pressing Search or a page later never sends a
    filter that was cancelled. This is `<ui-table>`'s.
  - **Apply**: with htmz the answer replaces the whole table, dialog
    included, so the dialog closes. Removing an open modal dialog moves
    focus to the body after the new table connects, so `<ui-table>` puts
    focus back on the Filters button at `htmx:afterSettle`, as it already
    restores focus by id (W0.2), unless the new dialog is open. Without
    script the page reloads.
- **A bool filter** is the three-state toggle, `<ui-tristate>` (any,
  yes, no). It already is: `tables` declares it with `Bool`, which
  `inputs` renders as a three-state toggle. Inside the dialog, "Any" posts
  nothing, as before.
- **The pager**:
  - First, previous, the window of pages, next and last are `<button
    type="submit" form="<table>-state" name="<page param>" value="N">`,
    with the same names as today ("Page 3", `aria-current="page"`). A
    disabled end is a disabled button.
  - The size is a number input, `name="<size param>"`, from 1 to the
    table's largest `Sizes`, a member of the state form. It replaces the
    hidden size input of server-state §4.1; the sort's stays.
  - A hidden `<size param>.was` holds the size the page was rendered with.
    `Bind` goes back to page 1 when the two differ, so a changed size
    keeps §3.3's rule whichever button submits it. With script, a change
    of the size submits at once. `size.was` is the table's own
    parameter: it is in `data-ui-own`, `Bind` reads it, and no link or
    address it builds carries it.
  - The Search button is the state form's first submit button in tree
    order, so Enter in any of its controls (the size included) submits
    as Search, to page 1.
  - `Bind` takes any size from 1 to the largest of `Sizes` (W8), and
    clamps a size outside that range silently, as it already falls back
    on a bad one. The form is `novalidate`, so a bad number never blocks
    Search, Apply or a page.
  - With `Prefixed()`, the names are `<name>.page` and `<name>.size`.
    `Pager` gains the two parameter names (`PageParam`, `SizeParam`) for
    `Pagination` to render. A paged table's `Pager.Sizes` always holds its
    sizes, and a size bound between them joins the list, in order, as
    the `Current` one, so the size input knows its value (W3).
  - An empty or rejected page has no pager: the size travels on as a
    hidden input of the state form instead.
  - `TableOf` renders `Pagination(p).Form("<table>-state")`. Without
    `Form`, `Pagination` renders links as today (W9).
- **The pushed address** is the request's, so it carries empty
  parameters and `size.was` (W0.2). Once the answer settles, `<ui-table>`
  replaces it in the history entry with the normalised address `Bind`
  already builds (the results' `data-ui-url`), so the bar shows
  `?kind=plush` and not `?q=&kind=plush&stock=&…&size.was=10`. Not an
  `HX-Replace-Url` header, as drafted: htmx lets that header turn the
  request's push into a replace, so Back would skip the table's states
  (W3).
- **Sort** stays a set of links in the heads, carrying the state's own
  parameters, as now.
- **With htmz**, nothing changes in the targets: the state form targets
  the whole table, as server-state §4.1 says, so the tools bar, the
  chips, the dialog and the results all come back together. Its pager
  buttons are its own submitters. The chips and Clear now target the
  whole table too, since they and the dialog sit outside the results
  (review 0030, 2): a removed filter leaves neither a stale chip nor a
  stale dialog value for the next Search to send again. The sort links
  target the results, as today. T10, the live-address merge, stays as it
  is.
- **Without script**: the same form is a GET submission of the page. The
  filter dialog opens by invoker commands, which every browser ui targets
  has natively. A browser without them and without script can't open
  it; the chips still show and remove what is active (W15).
- **A rejected state** (`State.Rejected`, a filter that didn't parse)
  renders the chips with their errors in the tools bar, and the filter
  dialog with the errors inside. The script opens it at once
  (`showModal`) when it holds an error. Once htmx has settled (it
  refocuses what had focus before the swap, by id), focus goes to the
  first error: a control marked `aria-invalid`, or the first control of a
  group whose error shows, as a range's does (W3).
- **Unchanged**: `tables`' Go API but `Pager`'s two new fields, the
  parameter names (`q`, `sort`, `page`, `size`, filters), `State`, `View`.
  A pager outside `TableOf` takes the form it submits with `Form` (W9).

## 6. The other gaps (amends visual-interface.md §5, §7, §8)

From the inventory's addendum ([ui-inventory.md](ui-inventory.md),
2026-11-28).

### 6.1 Shell and navigation

```go
// LocaleMenu lists the request's locales (i18n.Codes) by native name, as
// one POST form to set, the app's route that sets i18n's cookie and
// redirects back with a 303. Each locale is a submit button, name
// "locale", value its code; a hidden "back" holds the page's local path
// and query, which the handler must check is local (handlers'
// middleware.Redirect does). The script sets "back" from the live address
// as the form submits, since a table may have changed it. Without script
// it is empty and the handler goes back to the Referer, checked local the
// same way: ui has no request to read the address from at render (W4).
// With two locales it is a single button for the other. A GET never
// changes a locale (W13, epistemer: "GET must never alter any state"). In
// a boosted page htmz's boostDocumentAttributes carries the new lang and
// dir (§2); otherwise, and without script, it is a plain form post and a
// new page.
func LocaleMenu(set ui.Link) LocaleMenuSpec

// App and Auth take it in a slot of their bars.
var AppLocale, AuthLocale = ui.NewSlot(), ui.NewSlot()

// Collapsible makes a section a disclosure (<details>) that is open when
// one of its items is Current. The browser keeps how it was left (A36).
func (n NavSectionSpec) Collapsible() NavSectionSpec

// Disabled shows the tab without a link (aria-disabled), with why as its
// tooltip.
func (t TabSpec) Disabled(why i18n.Ter) TabSpec
```

The account menu is a story, `Menu` with `Avatar` in `AppBar`. It is not
a component.

### 6.2 Display

```go
// EmptyState is a block for nothing to show: an icon, a title, a hint and
// an optional action. TableOf's empty states (none, no match, past the
// end) render it.
func EmptyState(title i18n.Ter) EmptyStateSpec
func (e EmptyStateSpec) Icon(c templ.Component) EmptyStateSpec
func (e EmptyStateSpec) Hint(t i18n.Ter) EmptyStateSpec
func (e EmptyStateSpec) Action(c templ.Component) EmptyStateSpec

// Href makes the whole card one link (a tile): its heading holds the
// link, stretched over the card by CSS, and the rest of the card is its
// description. It must hold no other link or button: a templ.Component
// can't be inspected, so this is documented, and the catalogue's a11y
// check flags it in stories.
func (c CardSpec) Href(to ui.Link) CardSpec

// ImageOf is Image with options; Image(src, alt) stays as it is.
func ImageOf(src ui.Link, alt i18n.Ter) ImageSpec
// Zoom wraps the thumbnail in a link to the full image, which works
// without script; the script opens it in a dialog instead, with a
// download link.
func (i ImageSpec) Zoom() ImageSpec

// ID is a short "#id" badge beside a label.
func ID(id string) templ.Component
```

- An `Avatar` with `Src` shows its initials when the image fails to load.
  The initials are rendered with the image and hidden by CSS while it is
  there, so a transparent image doesn't show them. ui.js removes an
  `<img data-ui-avatar>` that fails: it hears `error` on the document in
  the capture phase (the event doesn't bubble), and at start and on
  `htmx:load` it removes images that failed before it ran (`complete`
  with no `naturalWidth`).
- `Column.Image` takes `.Zoom()` (W10): `tables.Col(c).Image(src,
  alt).Zoom()`. A `DetailRow` zooms through its value,
  `elements.ImageOf(src, alt).Zoom()`; there is no `DetailRow.Zoom` (W20,
  epistemer, 2026-11-29).
- An avatar with `Src` renders `<span class="ui-avatar" role="img"
  aria-label>` holding the picture (`<img data-ui-avatar alt="">`) and its
  initials, so `Attrs` land on the `<span>` (W4).

### 6.3 Form behaviour

```go
// forms: SameAs requires the value to equal other's (a confirmation),
// with the declared error errors.forms.same. forms checks it on the
// server. Its Attrs give data-ui-same, other's name (Control.Path), which
// the script finds in the same form (<ui-repeat> rewrites it with the
// names of a cloned item). inputs adds the error's text, translated, to
// data-ui-texts, as Attrs has no context. The script checks it through
// setCustomValidity whenever either field changes. It panics on a nil
// other, on f itself, on another form's field and after Bind, as other
// declarations do.
func (f *Field[T]) SameAs(other *Field[T]) *Field[T]

// elements: Busy says that what its form answers is a page, and not a file:
// while it is on its way the button shows a ring, and a second press sends
// nothing. It isn't disabled, so it keeps the focus. For a form written by
// hand: ui's own buttons have both by themselves (A40).
func (b ButtonSpec) Busy() ButtonSpec
```

- **Inline-editable rows**: a form per row. A `data-ui-dirty` attribute on
  the form shows its Save and Undo only while a control differs from its
  default value. The script marks the form `data-ui-dirty="ready"` when
  it sets up, and keeps `data-ui-changed`; the CSS hides them only on
  `[data-ui-dirty="ready"]:not([data-ui-changed])`, so without script
  they always show. Undo is `type="reset"`. Save answers with `Reply` and
  the row's new markup. The shape is a story and a helper, W11:
  ```go
  // RowForm renders a row's own <form id> (outside the table, as a row
  // can't hold a form); the row's controls join it by form=. Buttons
  // renders its Save and Undo.
  func RowForm(id string, action ui.Link) RowFormSpec
  func (r RowFormSpec) Buttons() templ.Component
  ```
- **Clear all** on a list field: `inputs.Field` renders it for a list
  whose minimum is 0. `<ui-repeat>` removes every item and announces it.

### 6.4 More for any list

```go
// Next is the infinite scroll of a plain list: a "More" link to the next
// page, with its htmz attributes rendered by the server (observe doesn't
// see attributes a script adds).
func Next(next ui.Link) templ.Component

// Page wraps a page's items and its Next, <div data-ui-page>.
func Page(items ...templ.Component) templ.Component
```

`Next` is the last item of its `Page` (`Page(items..., Next(link))`), so
the next page's `Next` sits in the same container (W4: outside it, the
select dropped it and page 3 never loaded). It renders `<a href="<next>"
hx-get="<next>" hx-trigger="intersect once, click"` (the viewport, or the
nearest scrolling container), `hx-target="this"`, `hx-select="[data-ui-page]
> *"`, `hx-swap="outerHTML ignoreTitle:true"` (the answer is a whole page,
whose title isn't this one's) and `hx-expect="[data-ui-page]"`. The next
page's items and its own `Next` take the link's place; a sign-in page or
an error is refused, and the link stays. The next link's address answers a whole page, its items in
`Page` inside the app's shell, so the same route serves the link
without script (a new page) and htmz (which selects the items). Tables
keep their pager.

## 7. The script (amends visual-interface.md §10, server-state §7, rich-inputs §6)

| Part | Change |
|---|---|
| everything | assumes `globalThis.htmx`; no `globalThis.htmx?` guards |
| `<ui-combobox>` | drops the htmx watcher (A8's late upgrade), its own debounce timer and the `beforeSwap` answer check; keeps the `htmx:abort` dispatch (now also clearing htmz's `delay:`), the APG keyboard, the commit and the live region; loads the next page (§4). Expected at about half its size |
| `<ui-palette>` | shares the combobox's keyboard and listbox module (`listbox.js`) |
| `<ui-repeat>` | drops `htmx.process` (htmz's `observe`); gains Clear all |
| `layout.js` | drops the `<html lang dir>` and history code (htmz's `boostDocumentAttributes`) |
| `actions.js` | drops the forced 422 swap (ui's `responseHandling`) |
| `<ui-table>` | opens the filter dialog when it holds an error; restores the dialog's controls on Cancel and Esc, with `ui-restore` for ui's own elements; puts focus back on the Filters button after Apply; submits the state form when the size changes |
| new, stateless | the avatar fallback; `data-ui-same`; `data-ui-dirty`; a Busy submit button (`loading.js` since A40); a zoomed image's dialog |

The script's budget (12 kB gzip) is measured without htmz, which gets a
line of its own in the size test.

**Keys** (new; keys are permanent):

| Key | Text |
|---|---|
| `ui.inputs.combobox.loading` | Loading more |
| `ui.components.table.filters` | Filters |
| `ui.components.table.filters_n` | Filters, %d active |
| `ui.components.table.filters_of` | Filters of %s |
| `ui.components.table.cancel` | Cancel |
| `ui.components.next.more` | More |
| `ui.components.row.save` | Save |
| `ui.components.row.undo` | Undo |
| `ui.elements.image.zoom` | Enlarge %s |
| `ui.elements.image.download` | Download |
| `ui.inputs.list.clear` | Clear all |
| `ui.inputs.list.cleared` | All items removed |
| `ui.layout.locale.label` | Language |

Apply and Clear keep `ui.components.table.apply` and `clear`; the zoom
dialog's close is `ui.components.dialog.close`. Deleted:
`ui.inputs.combobox.more`.

## 8. What breaks

- An app that loads htmx itself must stop. Confab deletes its vendored
  copy and its `htmx-config` meta (F6).
- An app whose handler answers `Suggestions` with more than 20 items no
  longer gets "keep typing" text: the 21st item and on are dropped. It
  can answer `SuggestionPage`, or move to `ui/remote`.
- A table's search no longer runs as you type, and its filters move into
  the dialog. Code doesn't change; tests that read the markup do.
- `Pagination`'s output is buttons, not links. Goldens change; an app
  that rendered `Pagination` outside `TableOf` needs the state form
  (W9).

## 9. Questions of the lock

Each question has a default.

Answered by epistemer on 2026-11-28 (W1, W4, W7, W8, W13, W15). The
others (W2, W3, W5, W6, W9–W12, W14, W16–W18) were locked on their
defaults on 2026-11-29.

| # | Question | Default |
|---|---|---|
| W1 | Names: `remote.New`, `Source`, `Search`, `Sort`, `Scope`, `Serve`; `components.Next`, `Page`, `EmptyState`, `RowForm`; `remote.ErrScope`; `layout.LocaleMenu`, `AppLocale`, `AuthLocale`; `Collapsible`, `Disabled`, `Card.Href`, `ImageOf`, `Zoom`, `elements.ID`, `Busy`, `SameAs` | **Yes** (epistemer) |
| W2 | Where the source lives | `ui/remote`, in the root module |
| W3 | `Serve`'s parameters | `q` and `offset` |
| W4 | A source's key | **An integer column, read as an int64** (epistemer: assume every id is a 64-bit integer for now; other key types come later, additively). Keys are `bigint`: models' integer kind doesn't record a column's width, so an `int4` key given an id past 2³¹ reaches the database and fails as a 500. **A25 adds a text column as a key** (epistemer, 2026-12-23: "Take text keys") |
| W5 | `Scope`: the search link's query filters by a parent, on columns the source names | Yes |
| W6 | The combobox debounce | htmz's `delay:250ms` |
| W7 | Search submits on Enter or its button, never as you type | **Yes** (epistemer) |
| W8 | The page size | a number input from 1 to the largest of `Sizes`, with `size.was` returning to page 1; `Bind` accepts and clamps that range; the parameter stays `size`. **Yes** (epistemer) |
| W9 | `Pagination` outside a table | `Pagination(p).Form(id)` renders buttons of that form; without `Form`, links as today |
| W10 | Zoom on tables and detail rows | `Column.Image(...).Zoom()`; a detail row zooms through its value, `elements.ImageOf(...).Zoom()`. **Amended by epistemer on 2026-11-29 (W20):** `DetailRow(...).Zoom()` is dropped, as a row can't wrap its children and a script-only zoom has no keyboard or no-script path |
| W11 | Inline-editable rows | `components.RowForm` and `data-ui-dirty` |
| W12 | A confirmation check | `Field[T].SameAs(other)`, in forms (amends interface.md) |
| W13 | Locale links | **A POST form** to one app route, with a button per locale (epistemer: "security first. GET must never alter any state, even if it's the user locale"). The draft's GET is withdrawn |
| W14 | ui's htmx config keys (§2), merged by key | as listed; an app overriding `responseHandling` keeps the 422 rule itself |
| W15 | Filters without script in a browser without invoker commands | not reachable; the chips still show and remove them. **Default** (epistemer) |
| W16 | Where the combobox's next-page sentinel sits | after the listbox, the combobox's own, fed by a hidden `data-ui-next` item (W0.2) |
| W17 | The paging answer of a search (review 0030, 1: `Next` can't tell a combobox's answer from a list's) | `components.SuggestionPage(next, s...)`; `Next` is for plain lists only |
| W18 | The new keys (§7) | as listed |

## 10. What the spike found (W0.2, 2026-11-28)

`internal/spike`, served by the catalogue at `/spike/combobox` and
`/spike/table`, on htmz `embed/v0.1.0` (`2.0.11+htmz.0.1.0`), with ui's
config of §2. It was checked in the browser pane with real keys.

| # | Checked | Result |
|---|---|---|
| 1 | htmz from Go, ui's config meta | `htmx.htmz` is `0.1.0`, `observe` and `boostDocumentAttributes` read from the meta, the four `responseHandling` rules in place |
| 2 | Debounce by `delay:` | two keystrokes, one request |
| 3 | Esc within the delay | the choice is restored and no request goes: the abort clears htmz's timer |
| 4 | `hx-expect` against a sign-in redirect | nothing swapped, "Couldn't search. Try again.", the choice kept |
| 5 | Scrolling to the end | page 2 appended, ids unique, the listbox holds options only, no duplicate `q` |
| 6 | Down past the last option | loads page 2 and lands on its first option |
| 7 | A slow page 2, then a newer search | page 2 aborted (status 0); the new search answers alone. **Found:** the new search went without `q` while the script still counted the page as in flight; typing now marks it replaced |
| 8 | Enter on an option | chooses it; the form isn't submitted |
| 9 | Pager buttons, Apply, a size change | swapped without a reload; Apply goes to page 1; a new size goes to page 1 through `size.was` |
| 10 | Cancel after editing a filter | the controls return to the submitted state, so the next page doesn't carry the cancelled filter |
| 11 | A rejected filter, by address and through htmz | 422 swapped by ui's `responseHandling`; the dialog opens with the error and the chip shows it |
| 12 | Focus after Apply | **Found:** lost to the body when the open modal dialog is removed; restored at `htmx:afterSettle` |
| 13 | Script off (a sandboxed iframe without scripts) | the dialog opens by native invoker commands, Apply is a GET submission, page buttons keep the filters |
| 14 | The pushed address | **Found:** it carries empty parameters and `size.was`; §5 now answers `HX-Replace-Url` with the normalised address |
| 15 | The next-page sentinel | **Changed:** §4's draft put a server-rendered sentinel after the listbox with inherited-attribute overrides and an `hx-partial` for the next one. The spike's simpler shape replaces it: a hidden item in the answer and a sentinel the combobox owns, loaded with `htmx.ajax` on the combobox's own sync queue |

The spike's combobox is 533 lines against 541: htmz removed about 70
lines (the watcher, the timer, the answer checks), and paging added about
60. The palette sharing a listbox module (§7) is where W2 saves more.

