# ui: interface of the remote select, uploads and list fields

| | |
|---|---|
| Status | **Locked by epistemer on 2026-11-22** as amendment A7: R1, R2, R4 (htmx), R7, R9, R15, R16, R23, R24, R27, L1 and L7 (no marker) answered, the rest on their defaults. It amends [interface.md](interface.md) (forms, §10 records it), [visual-interface.md](visual-interface.md) (§13.6) and [server-state-interface.md](server-state-interface.md) (§6, tables). Amended by A11 ([w-interface.md](w-interface.md) §3, §4, locked 2026-11-29): the combobox scrolls for more (R6 reversed, the `more` key deleted) and runs on htmz. A change that alters what an app writes or gets back is an amendment |
| Date | 2026-11-22 |
| Roadmap item | D8.4 |
| Inputs | [rich-inputs-design.md](rich-inputs-design.md) (R1–R28, the spike's findings §8.1), ADRs [0011](adr/0011-remote-select.md)–[0013](adr/0013-list-fields.md), reviews [0019](reviews/0019-rich-inputs-design.md) and [0020](reviews/0020-d8-2-spike.md), the spike in `internal/spike`, handlers' ADR 0006 (a route's own body limit, drafted with this) |

The contract of what forms, inputs, components, tables, the CSS and the
ui script gain for the remote select, uploads and list fields. It
follows the design and the spike: a part the spike didn't try is marked
*(not spiked)*, as the visual lock did.

The conventions of visual-interface.md §2 hold: builders, variants as
data attributes, `Attrs` on every spec, programmer mistakes panic (at
declaration in forms and tables, at render in inputs), `Ter` for every
text, logical CSS.

## 1. Module

| Package | Gains imports | Spiked as |
|---|---|---|
| `ui/forms` | models' `listing` (standard library only) and `ui/forms/files` | `internal/spike` (`remote`, `upload`, by path) |
| `ui/forms/files` *(new, L1)* | the standard library | `internal/spike` (`storedFile`, `upload`) |
| `ui/forms/rule` | `ui/forms/files` | not spiked |
| `ui/inputs` | `ui/actions` | `internal/spike/spike.templ` |
| `ui/components` | nothing new | `internal/spike` (`suggestions`) |
| `ui/tables` | nothing new | a stand-in form in `<ui-table>` |

## 2. forms (amends interface.md)

### 2.1 Remote fields (§5.4, §5.10)

```go
// Remote makes the field a remote select (KindRemote): its value is a
// record's id, searched at search and named by l. forms never calls l.
func (f *Field[T]) Remote(search interface{ URL() string }, l listing.Labeler) *Field[T]

// Add puts a plus beside a remote select, which adds a record that isn't
// there yet: the form of the page at link opens in a dialog (A34).
func (f *Field[T]) Add(link interface{ URL() string }) *Field[T]

// Remote gives a remote field's search link and Labeler, and id: the
// value formatted, or "" when the field is absent or its text didn't
// convert. ok is false for any other field.
func (c Control) Remote() (search interface{ URL() string }, l listing.Labeler, id string, ok bool)
```

- Legal on a field whose kind is `KindText` or an integer `KindNumber`
  (`Text`, `Int`, `Number[T]` of an integer type, a `Parsed` id type).
  It panics on any other field, with a nil link or `Labeler`, combined
  with `Options` or `Hint` in either order, and after `Bind`. `Hint` with
  `KindRemote`, `KindUpload` or `KindUploads` panics.
- `Control.Attrs` of an integer remote field gives `inputmode="numeric"`
  (for the text input without script); a text one gives none.
- Binding and validating are the field's type's. A row found is not a
  row allowed: whether this user may pick the id is the app's `Check`.
- **A `Labeler` answers `false`, not an error, for an id that can't name
  a row** (`abc` for a uuid column). Every `Labeler` an app passes must;
  an error means the store failed.
- **`Add`** *(A34)* comes after `Remote`. It panics on any other field, with a
  nil link, and after `Bind`. The gate decides about the plus as it does about any
  link: who may not open the page has none. The page and its route stay as they
  are, and the handler that saves says which record it saved, with `Reply`'s
  `Choose` ([server-state-interface.md](server-state-interface.md) §4.4):

  ```go
  f.Number[int64]("customer_id").Remote(routes.CustomerSearch(), h.customers).Add(routes.CustomerNew())

  return components.Reply(w, r).Choose(id, h.customers).Go(routes.Customer(id))
  ```

### 2.2 Uploads (§5.3, §5.10) *(single-file replacement, `Required` and the counts not spiked)*

```go
package files // ui/forms/files

// Stored is a file the record already has.
type Stored struct {
	Key   string                   // the app's key, posted back to keep it
	Name  string                   // shown
	Href  interface{ URL() string } // where it opens; nil for none
	Image bool                     // Href is an image: shown as a thumbnail
}

// Upload is an upload field's value.
type Upload struct {
	Kept  []Stored                // stored files still kept, in the order given
	Added []*multipart.FileHeader // files chosen now
}
```

```go
package forms

func (f *Form) Upload(name string, stored []files.Stored) *Field[files.Upload]  // KindUpload: one file in all
func (f *Form) Uploads(name string, stored []files.Stored) *Field[files.Upload] // KindUploads

// Stored yields each stored file with its keep state: posted, after Bind;
// true before.
func (c Control) Stored() iter.Seq2[files.Stored, bool]

// Lost is true for a file field (File, Files, Upload, Uploads) that was
// posted files in a form that failed: the browser won't send them again.
func (c Control) Lost() bool
```

- **Presence** (§5.3's table gains a row): an upload field is present
  when `Kept` and `Added` hold at least one file between them. Before
  `Bind` its value is `Upload{Kept: stored}` (a copy), present when
  `stored` isn't empty.
- **Binding**: kept files post as `<path>.keep=<key>`; new files under
  `<path>`. A posted key not among `stored` is dropped; a repeated key
  counts once; `Kept` keeps `stored`'s order.
- `Upload` holds one file: with `len(stored) > 1` it panics at
  declaration; of several files posted it takes the first, as `File`
  does; an added file empties the value's `Kept`, while the control still
  reports the posted keep state.
- `Required` holds with one kept or added file.
- `Set`, `SetPtr`, `Options` and `Hint` on an upload field panic; the
  value comes from `stored` and the request only. `Options` on `File` or
  `Files` panics too.
- `Upload` or `Uploads` declared in a list's item panics (R26); `File`
  and `Files` are legal there.
- `stored` with an empty or repeated `Key`, or an empty `Name`, panics.
  `Image` with a nil `Href` draws no thumbnail.
- `Control.Text()` of an upload field is nil. `Control.Stored()` of any
  other control, or of one with no stored files, is an empty iterator,
  never nil.
- **`Lost()`** is evaluated when called: true for an active file field
  (`KindFile`, `KindFiles`, `KindUpload`, `KindUploads`) that was posted
  at least one file, has no error of its own, and whose form has an
  error (`Form.Err() != nil`, so a `Fail` after `Bind` counts).
- **An oversized body**: `Submit` reports it as `ErrUnreadable` wrapping
  the `*http.MaxBytesError`. A handler returns that error as is rather
  than re-rendering, so handlers' `Status` answers 413 and the script
  keeps the person's files (design §4.5):

  ```go
  if !f.Submit(ctx, r) {
  	var big *http.MaxBytesError
  	if errors.As(f.Err(), &big) {
  		return f.Err() // 413
  	}
  	// … re-render with 422
  }
  ```

### 2.3 Lists (§5.8, §5.10)

```go
// Bounds gives a list's effective bounds: max is DefaultMaxItems when
// MaxItems wasn't set. Zero for any other control.
func (c Control) Bounds() (min, max int)
```

- **A new form's list** (R27): `Control().Children()` of a list that was
  neither bound nor given items by `Add` yields `MinItems` blank items,
  built at indices `0..MinItems-1` as the template row is. The list
  itself isn't changed: `Items()` stays empty and `Add` appends as
  before. *(not spiked)*
- **An item that posts nothing** (L7, decided: no marker). §5.8 stays as
  locked: an index counts only through a member's name. A row whose
  controls all post nothing when empty is dropped on bind, before its
  rules run (so a `Required` in it doesn't fire): unchecked checkboxes
  (`Checkbox`), a multi-select with nothing chosen (`Texts` with
  options), and controls a condition disabled. Text inputs, selects
  (`Bool`, `Enum`, a single `Options`), and file inputs always post. A
  list whose rows could hold only the first kind adds a field of the
  second. forms' doc comment on `List` says so (review 0022).

### 2.4 Rules (§6.2) *(not spiked)*

```go
func Files(rules ...Rule[*multipart.FileHeader]) Rule[files.Upload] // each added file
func MinFiles(n int) Rule[files.Upload]                             // kept plus added
func MaxFiles(n int) Rule[files.Upload]
```

- `MaxSize` adds `data-ui-max-size` (bytes) to `Control.Attrs`, as
  `ContentType` adds `accept`; `Files` passes its inner rules'
  attributes on.
- Errors, declared in `rule` with the others: `ErrMinFiles`
  (`errors.forms.rule.min_files`, "choose at least %d") and
  `ErrMaxFiles` (`errors.forms.rule.max_files`, "choose at most %d").
  forms' own `ErrMinItems` and `ErrMaxItems` stay the list's.

### 2.5 Kinds

`KindRemote`, `KindUpload` and `KindUploads` join `Kind`, after
`KindList`, so existing values keep their numbers.

## 3. inputs (amends visual-interface.md §6)

```go
// WithLabelCache returns ctx with a cache of LabelOf answers by Labeler
// and id, for the request (R10). Without one, each field calls once. A
// Labeler whose dynamic type isn't comparable (a func adapter) is never
// cached.
func WithLabelCache(ctx context.Context) context.Context

// Previews does nothing more than a file or upload field does by itself since
// amendment A34: a chosen picture shows before it is sent, and an app's CSP has
// nothing to allow for it. On any other kind it panics.
func (f FieldSpec) Previews() FieldSpec
```

Rendering a `KindRemote` field, or a stored file with an `Href`, asks
`actions.Allowed`; with no `actions.Gate` in the context it panics (A6's
S9).

### 3.1 What each new kind renders

| Kind | Element |
|---|---|
| `KindRemote` | `<ui-combobox class="ui-combobox" id="…" data-ui-search="…" data-ui-texts="…">` with the htmx attributes of design §3.3 (`hx-get` the search link, `hx-trigger="ui-search"`, `hx-params="none"`, `hx-target="find .ui-combobox-options"`, `hx-select="[data-ui-suggestions] > li"`, `hx-swap="innerHTML"`, `hx-sync="this:replace"`), holding the text input of the id (`name` = path, `Control.Attrs` applied), `<span class="ui-combobox-chosen" id="…-chosen">` with the chosen name, named by the input's `aria-describedby`, then `<div class="ui-combobox-popup" popover="manual">` holding `<ul class="ui-combobox-options" role="listbox" id="…-options">` (named by the input's `aria-controls` once upgraded) and `<p class="ui-combobox-status">`, and a visually hidden live region. Text that didn't convert: the input holds it, the span is empty. A refused search link: no `data-ui-search` and no `hx-*` (R7). With `Add` and an admitted link *(A34)*, both stand in `<div class="ui-picker">`: the combobox, then `<button type="button" class="ui-button" data-ui-picker-add="…">` with a plus, named "Add" and the field's label, hidden without script |
| `KindDate` *(A35)* | `<ui-calendar class="ui-input-box" data-ui-texts="…">` holding the `date` input of the id, as visual-interface §6.1 has it, a hidden `<button class="ui-input-button ui-calendar-open" tabindex="-1">` with the calendar's icon, which the script shows, and a `<template>` with the two chevrons |
| `KindUpload`, `KindUploads`, `KindFile`, `KindFiles` | `<div class="ui-field ui-upload" data-ui-texts="…">`: label, help, the lost note (`<p class="ui-field-help ui-upload-lost">`, when `Lost`, named by the input's `aria-describedby`, not an error), for an upload field `<ul class="ui-upload-files">` of `<li class="ui-upload-file">` each holding the picture *(A34)* (`Image` with an admitted `Href`: `<a class="ui-upload-picture" data-ui-zoom>` around the image), the name once *(A34)* (`ui-upload-name`: a link when the gate admits `Href`, else text), the checkbox `name="<path>.keep"` checked by its keep state, and its `<label>`, "Keep" to see and "Keep" with the name for a screen reader; then the file input (`ui-upload-input`, `multiple` for `KindUploads` and `KindFiles`, `Control.Attrs` applied) over `<div class="ui-upload-zone">`, which says in words that files can be dropped there, which kinds and how large *(A34)*, `<ul class="ui-upload-chosen">`, `<progress class="ui-upload-progress" max="100" hidden>`, a visually hidden status, the error. `File` and `Files` change from visual-interface §6.1's plain input *(not spiked for them)* |
| `KindList` | `<fieldset class="ui-list">` with its legend and help; `<ui-repeat data-ui-path data-ui-next data-ui-min data-ui-max data-ui-texts>` (bounds from `Control.Bounds`) holding `<ol class="ui-list-items">` of `<li class="ui-list-item">`, each a `<fieldset class="ui-group">` with the legend "Item n", its fields in `<div class="ui-list-fields">` side by side and a quiet `<button type="button" class="ui-button" data-variant="ghost" data-ui-remove hidden>` at the row's end, a cross with its whole name for a screen reader *(A33)*; a list whose rows are one plain field is `ui-list-items ui-list-plain`, without boxes; a `<template>` of the template row in the same markup; `<p class="ui-list-none">`, which shows while the list has no row *(A34)*; a quiet `<button type="button" class="ui-button" data-variant="ghost" data-ui-add hidden>` that shows a plus and "Add"; a visually hidden status; then the list's error. `inputs.Field` no longer returns an error for a list |

- `data-ui-texts` is a JSON object of the element's texts, translated
  (ADR 0005: the script holds no catalogue). What the server knows it
  fills in: the field's or list's label (`clear`, `add`) and the maximum
  size (`tooLarge`). What only the script knows stays a verb, one per
  text: a count or a file name. The script fills it in a single pass, so
  a `%s` inside a file name stays as it is. Keys per element are §7's
  second column.
- Ids are generated per field as today; the template row's are its own,
  and the script suffixes a clone's.

## 4. components (amends visual-interface.md §7)

```go
// Suggestion is one answer of a search: an id and its name (R5).
type Suggestion struct {
	Value string
	Label i18n.Ter
}

// SuggestionLimit is how many suggestions an answer shows. A handler
// fetches one more, so Suggestions can tell there were more.
const SuggestionLimit = 20

// Suggestions renders a search's answer, which the combobox hx-selects:
// <ul data-ui-suggestions> of <li role="option" aria-selected="false"
// data-value> with the label as text, the first SuggestionLimit, then
// <li data-ui-more hidden> when there were more. No ids: the script gives
// them, unique per combobox, after the swap.
func Suggestions(s ...Suggestion) templ.Component
```

## 5. tables (amends server-state-interface.md §6) *(chips and a real table not spiked)*

```go
// Remote makes the column's filter a remote select with listing.Eq; the
// chip names the value through l (R13).
func (c Column[R]) Remote(search ui.Link, l listing.Labeler) Column[R]
```

- Legal on a `Text` or `Integer` column with `Filter()`, or on a column of
  many of either (A24, by `listing.Has`); otherwise the
  table's `Check` reports it, as for other column options. A nil link or
  `Labeler` panics at once.
- Rendering the filter needs an `actions.Gate`, as any remote field
  does. The chip and the filter field each ask `LabelOf` once; with
  `inputs.WithLabelCache`, the field's answer is cached (the chip is
  computed by `tables`, which doesn't import `inputs`).
- The filter field is `Text` or `Number[int64]` with `Remote`; its
  parameter is owned by the table like any filter's.
- The chip asks for a valid state only: a miss shows the id, an error
  fails the request. *Clarification (U4, Claude):* the error travels in
  a new field, `View[R].Err`, which `TableOf(…).Page(v)` returns from its
  render, so the handler answers 500; an app that renders a view itself
  checks it. `Page`'s signature is unchanged.
- *(A8, a clarification.)* A `Labeler` usually reads the database, which
  exists only at run time, so a table with a remote filter can't be a
  package-level variable as other tables are. Build it in the handler's
  constructor, at startup, and call its `Check` there, so a declaration
  mistake stops the start rather than a request:

  ```go
  func NewOrders(q *db.Queries) (*Orders, error) {
  	t := tables.New("orders", c.ID,
  		tables.Col(c.CustomerID).Hidden().Filter().Remote(adminroutes.CustomerSearch(), customers{q}),
  		…)
  	if err := t.Check(); err != nil {
  		return nil, err
  	}
  	return &Orders{table: t, view: components.TableOf(t)}, nil
  }
  ```

  Don't build it lazily in a request (`sync.Once`): a panic there leaves
  it unbuilt for every later request.

## 6. The script (amends visual-interface.md §10)

| Element or behaviour | Does |
|---|---|
| `.ui-upload` *(A33)* | Files chosen again join the ones a field of several holds, and the browser's dialog left by Cancel changes nothing. A pasted picture goes to the field around the focus, else to the only one in sight that takes it; text pasted into a text box stays text |
| `.ui-upload` pictures *(A34)* | A chosen picture is painted on a `<canvas>` in a `<button class="ui-upload-picture">` before its name, up to 160 px tall and never larger than it is, so no CSP is asked; a click opens it as large as the window, as a saved one's does. A file that the browser can't draw stays a name. Remove and Undo show the word alone, with the name for a screen reader |
| A picker's plus *(A34)* | Loads the page that adds a record, and takes its title and its first form into a dialog of its own, over the form that is being filled in. The form is sent with htmx to where it says, so wrong values show in the dialog. An answer with `Choose` puts the record in the picker and closes the dialog; the form around it keeps all that was typed. Cancel, Escape and the cross close it, and any other link in it opens a new tab. An answer that leaves for another page (`HX-Redirect`) takes neither form. *(A35)* That page is asked for: one of `layout.Auth` stands in the dialog, with its title, its body and its toasts, while the add form waits as it was left. Its forms and buttons answer there; the save that goes on after it chooses the record, a refusal of it shows the add form with its errors, and an answer that leads back to the address of the page around, or to the add page, shows the add form to be sent again. For any other page a line above the add form says so, with a link that opens it in a new tab. One with no such form in it closes the dialog, and says that it failed if it was never opened |
| `type="datetime-local"`, and a date on a touch screen *(A34)* | The press that gives it the focus opens the browser's calendar. Once it has the focus a press only moves among its parts, so a date can be typed |
| `<ui-calendar>` *(A35)* | Makes its `date` input a text input, `role="combobox"`, that shows and sends `2006-01-02`; not where the pointer is coarse. A press on it opens the calendar, a popover with `role="dialog"`: previous, the month and the year as selects, next, a `role="grid"` of six weeks, Today, and Clear where the field isn't required. The names and the week's first day are `Intl`'s for the page's `lang`, the digits those of the page's dates. What is typed is followed, and written as the page writes a date when the field is left: any marks between the numbers, digits of any script, a month by its name, the year in four digits, first or last. A text that is no day, or could be two, is `badInput` to the checks of A33, and `min` and `max` hold as before. Keys: Down goes in, Escape comes out, and in the grid the arrows, Home, End, Page Up and Down, with Shift a year, Enter and Space |
| `<ui-combobox>` | *(A33: a click opens it, and the first choices come, also when one is chosen: `q` is empty until something is typed.)* Upgrades the shape of §3.1 when it has `data-ui-search` and `globalThis.htmx` exists (otherwise the field stays the text input of the id; one that connected before htmx loaded upgrades when htmx appears, on `DOMContentLoaded`, `load` or htmx's first `htmx:load`, A8): the hidden input takes the name; the visible one becomes `role="combobox"` (`aria-autocomplete="list"`, `aria-expanded`, `aria-controls`), with a clear button (`tabindex="-1"`). It removes `inputmode` and the chosen span, and that span's id from `aria-describedby`; unconverted text stays in the visible input. Searching (design §3.3): it debounces typing itself (250 ms) and then dispatches `ui-search` on itself (at once for Down and Alt+Down); adds `q` in `htmx:configRequest`, keeping the link's query; when the text is committed clears its timer and aborts a request in flight with an `htmx:abort` event; in its own `htmx:beforeSwap` listener, stopping the event there, refuses anything but a 200 whose `responseURL` has the link's origin and path and whose body holds `data-ui-suggestions`; after a swap gives each option the id `<input id>-opt-<n>`, removes the `data-ui-more` item and puts the `more` text in the status, counts and announces; on a refused answer, `htmx:responseError` or `htmx:sendError` says it failed. It never references the `htmx` object but to test that it exists. Keyboard and events as design §3.4 *(the htmx search not spiked: the spike's script used `fetch`)* |
| `<ui-repeat>` | Shows its own Add and Remove buttons; clones the template, rewriting its own path prefix in `name`, `data-ui-path` and `data-ui-when` at every depth, suffixing this level's ids and every reference to them; rewrites the clone while it is detached, appends it, then calls `globalThis.htmx?.process(item)` on it; renumbers legends and Remove buttons; evaluates conditions before focusing the first visible, enabled control; announces; marks Add and Remove unavailable at the bounds with the reason (`aria-disabled`) |
| Uploads | Keep cards over the checkboxes; the chosen list with Remove (through `DataTransfer`); size and type checks with `setCustomValidity` and a capturing `submit` refusal (forms are `novalidate`); the drop highlight; the type check defers to the server for a file the system gives no type; progress from the request's own `xhr.upload` (`htmx:beforeSend`); a 413 with files chosen puts `body_too_large` on the upload fields and keeps the form (a send error is left to htmx); choosing files again clears it |

Announcements go through a timer, never an animation frame.

## 7. Keys

| Key | English | Where (`data-ui-texts` key) |
|---|---|---|
| `ui.inputs.combobox.clear` | Clear %s | `clear`, label filled |
| `ui.inputs.combobox.results` | Results: %d | `results` |
| `ui.inputs.combobox.none` | No matches | `none` |
| `ui.inputs.combobox.failed` | Couldn't search. Try again. | `failed` |
| `ui.inputs.combobox.more` | Keep typing to narrow these down | `more` |
| `ui.inputs.combobox.add` *(A34)* | Add %s | server, the plus, label filled |
| `ui.inputs.combobox.elsewhere` *(A34)* | The next step is on another page. What is saved there can be found here. | `elsewhere` |
| `ui.inputs.combobox.open_tab` *(A34)* | Open it in a new tab | `openTab` |
| `ui.inputs.upload.invite`, `.invite_many` *(A34)* | Choose a file, or drop it here; Choose files, or drop them here | server, in the drop area |
| `ui.inputs.upload.up_to` *(A34)* | Up to %s | server, there too |
| `ui.inputs.upload.pictures`, `.videos`, `.sound` *(A34)* | Pictures, Videos, Sound | server, for `image/*` and the like |
| `ui.inputs.upload.keep` | Keep %s | server, in the label |
| `ui.inputs.upload.remove` | Remove %s | `remove` |
| `ui.inputs.upload.undo` | Undo | `undo` |
| `ui.inputs.upload.keep_short` *(A34)* | Keep | server, beside the name |
| `ui.inputs.upload.remove_short` *(A34)* | Remove | `removeShort` |
| `ui.inputs.upload.undo_name` *(A34)* | Undo removing %s | `undoName` |
| `ui.elements.image.zoom`, `.download`, `ui.components.dialog.close` *(A34)* | as elements' and components' | `zoom`, `download`, `close` |
| `ui.inputs.upload.chosen` | %s chosen | `chosen` |
| `ui.inputs.upload.again` | Choose the files again | server |
| `ui.inputs.upload.too_large` | %s is larger than %s | `tooLarge`, size filled |
| `ui.inputs.upload.wrong_type` | %s isn't a type this field takes | `wrongType` |
| `ui.inputs.upload.body_too_large` | These files are too large to send together. Send fewer at a time. | `bodyTooLarge` |
| `ui.inputs.list.item` | Item %d | server, and `item` |
| `ui.inputs.list.add` | Add to %s | server, label filled |
| `ui.inputs.list.add_short` | Add | server, what the button shows |
| `ui.inputs.list.remove` | Remove item %d | server, and `remove` |
| `ui.inputs.calendar.open`, `.previous`, `.next`, `.month`, `.year`, `.today`, `.clear` *(A35)* | Calendar, Previous month, Next month, Month, Year, Today, Clear | in `data-ui-texts` of `<ui-calendar>`; `.open` also on its button |
| `ui.inputs.calendar.format` *(A35)* | yyyy-mm-dd | `format`, the placeholder |
| `ui.inputs.calendar.unread` *(A35)* | is not a date that can be read. Write it as yyyy-mm-dd. | `invalid` of the input, unless the app gave its own (`InvalidWith`) |
| `ui.inputs.list.none` *(A34)* | Nothing added yet | server |
| `ui.inputs.list.added` | Item %d added | `added` |
| `ui.inputs.list.removed` | Item %d removed | `removed` |
| `ui.inputs.list.at_most` | Maximum: %d | `atMost` |
| `ui.inputs.list.at_least` | Minimum: %d | `atLeast` |

## 8. Questions of the lock

R1–R28 are the design's (§9 there). These are the contract's own:

| # | Question | Default | Alternative |
|---|---|---|---|
| L1 | Where `Stored` and `Upload` live | **Decided** by epistemer. A leaf package `ui/forms/files` (`files.Stored`, `files.Upload`), because `rule` can't import forms, which imports it | Upload rules as methods on a field type of its own (`f.Upload(…).MaxFiles(3)`), keeping the types in forms |
| L2 | `Control.Remote`'s shape | One method giving link, `Labeler`, id and ok | Three methods (`Search()`, `Labeler()`, `ID()`) |
| L3 | `Column.Remote` without `Filter()` | `Check` reports it | `Remote` implies `Filter()` |
| L4 | The script-off upload's keep control | A checked checkbox per stored file, `name="<path>.keep"` | A hidden input per kept file, with a remove checkbox |
| L5 | What `Suggestions` takes | `...Suggestion` | `[]Suggestion` and a `More(bool)` builder, so a handler that pages can say so without a 21st row |
| L6 | The parameter the combobox sends | `q`, fixed | A `data-ui-param` per field |
| L7 | An item that posts no name (only unchecked checkboxes) | **Decided** by epistemer: no marker; §5.8 stays, and such a row uses `Bool` or holds a field that always posts. As drafted: a bare marker forms counts | — |

## 9. Not spiked

Marked above, collected: a single-file `Upload` replacing its stored
file; `Required`, `MinFiles` and `MaxFiles` on uploads; the lost note on
`File` and `Files`; a text (uuid) id; `MinItems` blank items in a new
list; the search through htmx (the spike used `fetch`); `Column.Remote` and its chip in a real table; goldens (the build
adds them); a screen-reader pass; the upgrade's flash, measured in a
visible pane.
