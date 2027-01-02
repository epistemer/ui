# Changelog

All notable changes to this module. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

## [v0.17.0] - 2027-01-03

### Added

- **What somebody pressed shows while it is on its way** (amendment A40,
  [ADR 0031](docs/adr/0031-what-shows-while-it-waits.md)), with nothing to declare. After 300 ms the
  button that was pressed has a ring. For anything else that leads to a page or a dialog, a thin
  bar grows along the top of the page, also for pages that the browser loads, where it has the
  Navigation API. An action that leads to another page shows it until that page is there. After
  a second, a status line says "Loading". Tables and remote selects keep their own signs, and what the page asks
  for by itself has none.
- **Admins arrange the side menu** (`nav/v0.2.0`, `nav/navschema/v0.2.0`; amendment A38,
  [docs/nav-interface.md](docs/nav-interface.md) §5,
  [ADR 0030](docs/adr/0030-a-menu-that-admins-arrange.md)): the order, sections of their own, up to 16
  inside each other, with a name in each language, and icons. `nav.Arrange`, `nav.Page` and three routes of the
  app that call `Show`, `Edit` and `Save`. It is kept in the setting `nav.menu`. A page that a
  release brings is in a section called "New" until somebody places it.
- `icons.Named(name)` and `icons.Names()`: an icon by its Lucide name, for one that is chosen while
  the app runs. Only a program that calls `Named` has every icon in it.

### Changed

- `Button().Submit().Busy()` is needed only in a form written by hand, whose answer is a page. It
  keeps the focus now: the button isn't disabled, and has `aria-busy`. `hx-disabled-elt` is gone
  from it.
- The shells have a status line, `#ui-loading`, which tests that compare whole pages see.
- The script's budget is 37 KB, from 36.
- `nav.Config` has one more method, `NavMenu() saved.Menu`. An app that takes its settings from
  `navschema.Group()` gets it when it generates them again; another returns `saved.Menu{}`.

### Fixed

- **A browser put the reader's own login into forms that ask for somebody else's** (amendment
  A41): a service's account and key, or a new member's phone and password. It goes by
  a password field and the text field before it, and sends what it filled in with the next
  save. Nothing to declare that wasn't there before:
  - `components.Form(…).Attrs(templ.Attributes{"autocomplete": "off"})` is now kept for its
    password fields too. Browsers take the word "off" for every field but a password, so
    each gets `autocomplete="new-password"`, which Chrome does go by. **Put it on each form
    that asks for a secret which isn't the reader's own password.**
  - A password that is typed twice (`SameAs`) is a new one, and both of its fields say so.
  - A sign-in form, and a field for the current password, are filled in as before. A field's own
    `autocomplete`, given with `inputs.Field(c).Attrs`, wins over both.
- **Two presses send one request** (amendment A39). A second press on an action's button or menu
  entry, or on the Save of a form that htmx sends (a dialog's, a row's, a picker's, one on a page whose
  body is boosted), was kept until the first one's answer and sent then. It is dropped now
  (`hx-sync="this:drop"`), also on the star and the editor of `ui/nav`.
  A dialog's action asks once, so no second answer takes the place of the form that somebody
  types in. So it is while an answer leads to another page, and for a form that the browser
  sends itself: a second press waits for that page, for 10 seconds at most. An answer, a failure or
  an abort frees the button at once. Nothing to declare; tests that compare HTML see
  the new attribute. **The server's own guard against a request that comes twice stays
  needed**: a page can be open twice, and a script can be off.
- **A page's title keeps its room beside many actions**: they stand under it where they
  would leave it less than 15rem. The title and the description are in a
  `ui-page-heading` now, so tests that compare HTML see one more `div`.
- **The app's bar on a narrow screen**, under 48rem: its parts stand apart. The locale
  menu is its icon there, and a button with an avatar is that alone, with their texts
  kept for a screen reader; the page search is its icon until it has the focus; a long
  brand is cut. Any other button keeps its text.

## [v0.16.0] - 2027-01-02

### Added

- **A side menu made of routes**, the new nested module `ui/nav` (`nav/v0.1.0`; amendment
  A37, [docs/nav-interface.md](docs/nav-interface.md), [ADR 0029](docs/adr/0029-a-menu-of-routes.md)).
  The app declares its pages and sections once, from handlers' generated links. People
  bookmark a page with a star in its header, and see the last ones they opened. A page that
  the gate refuses isn't there, and the one shown is marked. Its two settings are in
  `ui/nav/navschema` (`nav/navschema/v0.1.0`), for cfgx.
- `NavSectionSpec.Icon`: an icon before a section's name.
- `visits.js`: tells the app which page was opened, where its menu asks for it.

### Changed

- A section of the navigation inside another is set in from it, along a line, and an entry
  that follows a section stands apart from it.

## [v0.15.0] - 2026-12-28

### Changed

How a page looks, with nothing to declare and no exported name new or changed
(amendment A32, [ADR 0024](docs/adr/0024-space-and-measuring.md)). **Look at your pages
after the upgrade**, and take out rules of your own that spaced ui's parts: an app's
CSS wins over ui's. Tests that compare HTML see the new markup below.

- **A page's parts stand apart**: 24 px in `main`, 16 in a card, whatever they are. The
  browser's own margin around the page is gone.
- **Buttons, inputs, selects, avatars and the search in the bar are one height**, 40 px,
  whatever the size of their text; a small button is 28 and a large one 48. New
  tokens: `--ui-control-height`, `-height-s`, `-height-l`, `--ui-bar-height`,
  `--ui-popup-height`, `--ui-text-width`, `--ui-color-backdrop`.
- **What belongs to an input is inside it**: the icon of a table's search, a password's
  eye, a remote select's cross and a chevron that it lacked, the palette's search icon.
  The markup is one `ui-input-box` around the input, and `ui-field-row` is only a
  checkbox's. The class `ui-palette-input` is gone, and `ui-input-button` is new.
- **A table's search says where it looks**, "Search in Number, Customer", from its columns'
  labels (`ui.components.table.search_in`), and fills its row.
- **A column that sorts shows it** before anybody presses it, and has `aria-sort="none"`.
- **A row whose only action is a link** has the link, not a menu of one; where a cell
  links there already it has nothing, and the column goes when no row has any. The link
  that names a row fills its cell, and the row under the pointer is shaded.
- **A table alone in a `Section`** fills the card, without an edge of its own. Under
  a title that is the table's own name, its caption is for a screen reader only.
- `elements.Enum`, and so an enum's cell, is text and not a grey badge.
- **A form in the action dialog has a Cancel**, which closes it.
- Cards and tables have one corner and one inset. The palette takes the width that the
  bar has left. The navigation's edge reaches the foot of a short page.
- A file input's button looks like a button.
- The script is served without the lines that are only a comment, a third of it.

What is typed or chosen in a form stays, again with nothing to declare and no exported
name new or changed (amendment A33, [ADR 0025](docs/adr/0025-what-is-typed-stays.md)):

- **Several choices are checkboxes**, in columns, and not a `<select multiple>`, where a
  plain click forgets the others. Above 12 they have a search box and "3 of 26 chosen".
  The names and values that are sent are the same.
- **A refused form opens with what is wrong**: how many fields, a link to each with its
  error, and the focus. An error of a hidden field, or of one that the page left out,
  is said there too: such a form came back without a word
  (`ui.components.form.errors`).
- **A field that is left says what the server would**, in the server's words and language,
  where the browser can tell: a rule's `min`, `max`, length, pattern, email or URL, and
  `Required` once something was typed and taken out. They are in the control's
  `data-ui-texts`, so the HTML of a form that nobody refused has their words: a test that
  asks whether a page says one looks for it in a `ui-field-error`. A change takes a
  message and its red away until the next check. More new texts:
  `ui.inputs.field.characters_left` and `.pasted_cut`, `ui.inputs.choices.search` and
  `.chosen`, and `ui.inputs.list.add_short`.
- A remote select opens on a click, with its first choices, also when one is chosen.
- A list's Add and Remove are quiet, a plus and a cross; a row's fields stand side by side;
  a list of single values has no box around each. The classes `ui-list-add`,
  `ui-list-remove` and `ui-list-clear` are gone: `data-ui-add`, `data-ui-remove` and
  `data-ui-clear` are the hooks.
- A textarea starts with three lines and grows with its text, to half the window.

Adding a record from its own picker, which takes two new names, and a form that uses the
width it has, with nothing to declare (amendment A34,
[ADR 0026](docs/adr/0026-pairs-and-pictures.md)):

- **A record that isn't there yet is added from its picker**: `Field.Add(link)` puts a plus
  beside a remote select. It opens the form of the page at `link` in a dialog, and
  `Reply(w, r).Choose(id, names)`, in the handler that saves it, has the new record
  chosen. Nothing typed in the form around it is lost. The page stays as it was for whoever
  opens it by its address, and who may not open it sees no plus.
- **A form's short fields stand in twos** where the form is 688 px wide or more, their labels
  and inputs level. Text, password, number, date, checkbox, toggle and select are short.
  A text area, several choices, a group, a list and files have the row, and a group
  pairs up the short fields in it. Declare fields that belong together one after the other.
- **A chosen picture is seen before it is sent**, and a saved one (a `files.Stored` with
  `Href` and `Image`) is as large, up to 160 px tall; a click opens either as large as the
  window. It needs nothing from the app's CSP: `img-src blob:` can go, and
  `FieldSpec.Previews` does nothing more than a field does by itself.
- **A saved file's name is there once**, with "Remove" beside it. It was there three times.
  New texts: `ui.inputs.upload.keep_short`, `.remove_short`, `.undo_name`, `.invite`,
  `.invite_many`, `.up_to`, `.pictures`, `.videos` and `.sound`, `ui.inputs.combobox.add`,
  `.elsewhere` and `.open_tab`, and `ui.components.reply.not_yet`. The classes
  `ui-upload-picture` and `ui-upload-name` are new, and `ui-upload-thumb` and
  `data-ui-previews` are gone.
- **A file field says what it takes**: that a file can be dropped there, the kinds and the
  largest size, from the rules that it has. The class `ui-upload-zone` is new.
- **A date's calendar opens with the first press on it.** Typing a date is as it was.
- **A list with no row says so**, "Nothing added yet" (`ui.inputs.list.none`), where a legend
  stood over a gap.
- **The browser's tab has an icon**: the picture that the page shows as its brand, or the first
  letter of the name there on the theme's colour. A page with a `<link rel="icon">` of its
  own keeps it.

A date in the page's language, and a code asked for in the picker's dialog, with no exported
name new or changed (amendment A35, [ADR 0027](docs/adr/0027-a-calendar.md)):

- **A date has a calendar of ui's own**, in the page's language, with its week. It opens with a
  press on the field, follows what is typed, and goes a month or a year on with the
  keyboard or with its selects. The field shows a date as a page writes it, 2026-12-27, and
  sends the same. It reads 27/12/2026 and 27 Dec 2026 too, and digits of any script; a date
  that could be two, such as 3/4/2026, is refused with a word on how to write it. On a phone
  the browser's own calendar stays, and so it does for a date with a time. New texts:
  `ui.inputs.calendar.*`. The markup around a date input is `<ui-calendar>`.
- **A page that asks who is there stands in the picker's dialog**, and the save goes on after it:
  the record is chosen, and nothing typed is lost. It has to be a page of `layout.Auth`. An app
  that keeps the request meanwhile passes on `HX-Target`, with `HX-Request`, when it sends it
  again.
- On a phone the search in the bar is its icon until it is pressed, and then has the whole bar.
  Its placeholder and its results had the width of a few letters.

The navigation's sections stay as they were left, with no exported name new or changed
(amendment A36, [ADR 0028](docs/adr/0028-sections-as-they-were-left.md)):

- **A section with `Collapsible()` stays open or closed as somebody left it**, on every page.
  The browser keeps it, and it is so from the first drawing on: `Head` loads one more small
  script. The section with the page shown is always open when a page comes. One that nobody
  touched is closed, or open with `.Attrs(templ.Attributes{"open": true})`.
- It has a chevron instead of the browser's triangle, and its name can be pressed as wide as
  an entry.
- **A closed section shows that something in it waits**, where an entry in it has a number
  (`App().Counts`). A new text: `ui.layout.app.waiting_inside`.

### Fixed

- **A second choice of files replaced the first ones**, and leaving the browser's dialog
  by Cancel emptied the field. They add up now, and a pasted picture is taken too.
- **The wheel over a focused number changed it.** It scrolls the page. The two small arrows,
  which a click could hit by mistake, are gone; the arrow keys work.
- **A number that takes decimals refused them** in the browser's eyes: `step="any"`.
- **A number or a date that the browser can't read was sent as nothing.** The submit waits
  and says so.
- **Text pasted over a field's longest length was cut without a word.** It says how much
  was left out, and near the end how much still fits.
- An upload field with an error has its red edge like the others.
- After a form's reset, the names of the files that had been chosen stayed on the page.
- A range filter wraps in a narrow dialog instead of scrolling it sideways.
- The dialogs' backdrop turned a dark page white.
- A date and its time stay in order in a right-to-left page.
- A select's chevron has no line of light through it.
- An error of a field with several choices, when there was nothing to choose from yet, had a link
  that led nowhere.
- The drawer of a narrow screen gave the focus to nothing when its first link was in a closed
  section. It goes to the section's name.
- A date and time with a bound that has seconds, `NotBefore(time.Now())`, called each whole
  minute wrong. Its `min` is the first whole minute, and its `max` the last.
- A refused form's link to a toggle that may be left unset leads to it.

## [v0.14.0] - 2026-12-27

What a page of tables does by itself, for every app and with nothing to declare
(amendment A30). It is all in the script: without it the pages are as they were.

### Added

- **A page of tables opens as it was left.** The ways back to it, a breadcrumb, a
  form's Cancel and the page that an action's answer goes to, open it with the
  search, the filters, the sort and the page that it was left with. Any other link,
  such as one of the menu, opens it afresh. The tab keeps the addresses in its
  session storage, so an app that signs somebody out should say
  `Clear-Site-Data: "storage"`.
- **A row is a card on a narrow screen**, under 40rem, where a table has more than
  three columns: a line for each column, with its name before the value. The
  columns to sort by stay above the rows. Before, a wide table scrolled sideways.
- `Table.Only(link, c.State.Is(v), ...)`: a link to the table's page with its
  filters set, from questions to its own columns instead of parameters written
  as text. The link stays what it is, so the gate still knows its route. A filter
  that the page can't show panics, and a value that no filter can say, such as blank
  text, gives a link with no address (amendment A29,
  [filtered-link-interface.md](docs/filtered-link-interface.md)).
- `components.DialogOrPage(w, r, status, title, body, page)`: answers with what
  a `Dialog` action opens, in the action dialog when the request loads into it
  and on the app's page anywhere else. A `Form` in it needs no `InDialog`, its
  Cancel shows on the page only, and a refusal that htmx asked for goes out as the
  422 it shows, but for 401, 413 and 5xx (amendment A28,
  [dialog-interface.md](docs/dialog-interface.md)).
- **How much waits, beside the navigation's entries** (amendment A31):
  `layout.App().Counts(from, every)` has the script read `from`, which
  `layout.NavCounts(w, r, counts...)` answers. The tab keeps the numbers, so opening a
  page asks nothing until they are older than `every`. They are read again only when
  somebody uses the page, as a request counts as use of the session: a page left
  open is still signed out. A page whose navigation has no counts, such as that of
  signing in, makes the tab forget them.

### Changed

- models v0.9.0 is required, which has `column.Only` (its A14).

### Fixed

- A link inside a form in the action dialog leads out of it. On a boosted body it
  took the form's `hx-target`, so the page it leads to was put in the dialog and what
  was typed was lost. The form has `hx-disinherit` now, which a golden file of it
  shows, and `InActionDialog` is false for a boosted request.
- **A request of the script's that fails says so**, in a toast that stays until it is
  closed. A refused action (any 4xx but 422, any 5xx) or one that got no answer, and
  a table whose filter or page couldn't be read, changed nothing on the page and said
  nothing. `components.Toasts` holds the words, `ui.components.toast.failed`, in a
  `<template>` beside its region.

## [v0.13.1] - 2026-12-23

### Fixed
- `forms.FromRequest`, and so `Submit`, leaves the form it read on the request, in
  `r.PostForm`, as net/http does. It read the body and kept nothing there, or for
  a multipart one only `r.MultipartForm`, so `r.ParseForm` or `r.PostFormValue` after it found a
  blank form: a page that keeps what was sent, to send it again after a
  confirmation, would send an empty one.

## [v0.13.0] - 2026-12-23

A record's page as a declaration, an export that is an action, and what an
app's pages still wrote by hand (amendments A22 to A26, ui#90). Needs **models
v0.8.0**: run `go tool genx` after the upgrade, and read its changelog.

### Added
- `components.FactsOf(title, cols...)`: a section of a record's page, declared
  once over its view's generated columns, each a `components.FactCol(c)`, and
  drawn as a table's cells are, with `Cell`, `Check` and `Of(record, more...)`;
  `components.FactColumn[R]`, which is `tables.Column[R]` under a name of its
  own; `components.Fact` for a value the view doesn't hold;
  `tables.Column.Fact`, which it reads (amendment A26,
  [facts-interface.md](docs/facts-interface.md)).
- `components.Section(title, parts...)`: a part of a page under a heading;
  `components.Facts(title, facts...)`: one of values that no view holds (A26).
- `components.Form(…).Before(parts...)`: parts inside the form above its
  fields, such as the selectable rows it is about (A26).
- `elements.With(parent, children...)`: a component's children, said in Go
  (A26).
- `components.AllowedLink(to, text)`: a link in a `Cell` or a `Fact`, which is
  its text for a viewer who may not open it (A26).
- `components.ActionTabs(label, items, current)`: a record's tabs from its
  actions, so a page the viewer may not open has none (A26).
- `remote.New` takes a text column as its key, for records whose id is text
  (A25, ui#90).
- A filter on a view's array column, "the orders with this product" (amendment
  A24, [many-filter-interface.md](docs/many-filter-interface.md)):
  `tables.Col(c.ProductIds).Hidden().Filter().Remote(search, labeler)` over text
  or integers, and `tables.Col(c.PaymentKinds).Hidden().Filter()` over an enum.
  Needs models with `column.Many` and `listing.Has` (its A12, v0.8.0).
- **`Table.ExportAs(action)`** (amendment A22,
  [export-interface.md](docs/export-interface.md)): a table's CSV export
  through an action, for one that is recorded, has a permission of its own or
  asks first. The action's address carries the table's search, filters and
  sort. `State.WriteFile(w, list)` writes the file to any writer, to save it
  and lead to it with `Reply`'s `Go`. New with it: `View.ExportItem`.
- `components.MenuActions(items)`: actions as the items of a menu with a
  trigger of its own, such as an account menu that signs out (A23, ui#90).
- `elements.Code(text)`: a code in fixed-width letters, left to right in any
  locale (A23, ui#90).

### Changed
- `uitest.Golden` writes a letter outside ASCII as a character reference, such
  as `&#233;`, so a golden file holds none. A file that has the letters still
  passes.

### Fixed
- A page whose path holds an escaped `#`, `?`, `%` or `/`, such as
  `/categories/c%23/toys`, keeps it in the addresses `tables` builds (since
  v0.3.0) and in a remote select's next page (since v0.7.0). They were cut
  short at it, or pointed elsewhere.
- `remote`: a text `Scope` value that isn't valid UTF-8, or holds a zero byte,
  is `ErrScope` (400), and such a search finds nothing. PostgreSQL refused
  both, which was a 500 (since v0.7.0).
- The pager's "Rows a page" box shows its whole number. It cut off "10".

## [v0.12.0] - 2026-12-22

Pages without HTML (amendments A17 to A21, ui#79):
[pages-interface.md](docs/pages-interface.md).

### Added
- `components.Form(submit, form)`: a page's whole form, submitted by a
  declared action, with `Cancel`, `InDialog` and `Attrs`.
- `TableView.Rows(rows)`: a declared table's rows with no search, pager or
  address, with `Key`, `Label`, `Selectable` (checkboxes for the form
  around them), and `Row` and `RowID` for a row action's answer; `Table.Rows`, its view; `Table.Empty`, what a table with no
  rows says.
- `Table.Serve(w, r, list, page)`: the handler of a page whose list is one
  table, CSV export and rejected filters included.
- `elements.Paragraph` and `elements.List`.
- `ui.Zone`: the location `DateTime`, a table's Time cells and filters and
  its CSV export use, set once per request; `ui.InZone`.
- `elements.Prose(text)`: a long text kept as data, such as terms or a note,
  in paragraphs, all of it escaped; `Lang(code)` gives it its own language
  and direction (amendment A18, [pages-interface.md](docs/pages-interface.md)
  §4A).
- **Totals** (amendment A19, [totals-interface.md](docs/totals-interface.md)):
  `tables.Column.Total` and `tables.View.Totals(sum)` give a table a foot,
  with each total in its column's own format. The app's query adds up, over
  every page; ui never does, and the CSV has no total line. A page with rows
  of such a table panics when `Totals` was forgotten. New with it:
  `View.Foot`, `tables.Foot`, `Head.Total`, `Cell.Blank` and the key
  `ui.components.table.total`.
- **`components.Secret(label, value)`** (amendment A20,
  [secret-interface.md](docs/secret-interface.md)): a new key or password,
  shown one time, with a copy button that says "Copied" only once the browser
  has copied, and selects the value where it can't.
- **`elements.Markdown(text).Lang(code)`** (amendment A21,
  [markdown-interface.md](docs/markdown-interface.md)): a text kept as data
  and written in Markdown, such as an API's document, with headings one level
  down, lists, tables, code, quotes and links. HTML in it shows as typed,
  images are links, and an address `ui.Link` refuses is text. ui's go.mod
  gains `github.com/yuin/goldmark` v1.8.8, which only reads the text
  ([ADR 0022](docs/adr/0022-markdown.md)). New keys:
  `ui.elements.markdown.code` and `ui.elements.markdown.table`.

### Changed
- `tables.Column.Link`: where the request's `actions.Gate` refuses the
  address, the cell shows its text with no link.
- A column's `Amount`, `Link` and `Image` functions aren't called for a null
  value, which showed as nothing before too.

### Fixed
- A table with no `Searchable` column showed a search box that searched
  nothing. It has none now, and leaves the page's `q` alone.
- Enter in a page-size box submits it whatever the form's first button is.
- `Column.Link` on an integer, bool, date, time or enum column, or on a number
  kept as a float: the cell was a dash, with no link. The link now holds the
  value as its column shows it, with the search's marks in a searchable text
  column.
- The key beside `components.QR(…).Secret` keeps its order on a right-to-left
  page, isn't offered for translation, and is selected by one click in Safari
  too.

## [v0.11.1] - 2026-12-20

### Fixed
- `tables.Table.RowID` escapes a hyphen of the key. A key that began with one
  (a base64url id does, one time in 64) gave a row id holding `--`, and
  `components.Table` panicked building the row's actions menu.

## [v0.11.0] - 2026-12-12

### Added
- A table as a CSV file (amendment A16, neozp#28): `Table.Exportable`,
  `Column.CSV`, `State.Exporting` and `State.WriteCSV`, `View.Export`, which
  `components.TableOf` renders as a "Download as CSV" link under the pager;
  `CSVWriter` and `SafeCell` for any list. The export answers from the page's
  own handler, streams in pages of a thousand, and escapes cells a
  spreadsheet would run as formulas. Format: [export-interface.md](docs/export-interface.md).
- `forms.TimeIn(name, layout, loc)`: a time field whose text is a wall time in
  `loc`, parsed and shown there; its `NotBefore` and `NotAfter` attributes and
  messages show the bound in `loc` too. `Time` is `TimeIn` with UTC. Amendment
  A15, forms Q7, locked by epistemer on 2026-12-11.

### Fixed (before the tag, from the cross-model review of 2026-12-14)
- `SafeCell` also escapes a part after a `;` or a tab, where a spreadsheet
  whose list separator is `;` starts a new cell: `a;=HYPERLINK(...)` is
  written `a;'=HYPERLINK(...)`. A cell that starts with a tab now reads
  `'\t'=1`.
- A CSV export that fails after its first bytes logs the cause with `slog`
  before it aborts the response; net/http logs nothing for an abort.

## [v0.10.1] - 2026-12-05

Three bugs epistemer found using Confab; no amendment, no API change.
`palette` is tagged `palette/v0.10.1`; `theme/themeschema` stays at v0.2.0.

### Fixed
- The command palette's chip sat outside the search bar. The form is now the
  one bordered box, holding the chip and then the input (which draws no box of
  its own), with the focus ring around both and the popup hanging from the
  form's width. Checked in LTR and RTL.
- A one-line `<select class="ui-input">` drew the browser's chevron on the
  control's very edge. It now draws its own, one spacing unit in from the end
  edge in the text colour, with the text stopping short of it; mirrored in RTL.
  Under forced colours, which drop background images, the browser's own
  control comes back.
- A table's sticky headers painted over the app's navigation drawer when the
  table scrolled under it. `.ui-table-scroll` now isolates its stacking
  context (`isolation: isolate`), so the drawer is on top. Checked in a
  browser at 500 px with the drawer open: without the rule the headers are the
  element at a point over the drawer, with it the drawer is.

## [v0.10.0] - 2026-12-02

Amendment A14 ([d13-interface.md](docs/d13-interface.md)), from neozp D13
(epistemer, 2026-12-02). All additive. `palette` is tagged `palette/v0.10.0`;
`theme/themeschema` stays at v0.2.0.

### Added
- `components.ReplySpec.Success`, `Warning` and `Error`: a toast with a tone,
  and its level in the flash across a redirect (Confab F34).
- `catalog.Variant.Context` and `Locales`; `catalogtest.Check` renders and
  keeps a golden for each locale (Confab F46).
- `remote.Source.Label(func(R) string)` (Confab F78).
- `components.QR`: a server-drawn SVG QR code with its key as text, encoded
  by `rsc.io/qr` ([ADR 0018](docs/adr/0018-qr-code-encoder.md), Confab F54).

### Changed
- `ui/remote` sets models' `listing.Query.NoTotal`, so a search keystroke
  costs no `COUNT(*)`; ui requires models v0.6.0.
- `catalog.New` copies its stories' `Variants` and `Locales`.

## [v0.9.0] - 2026-11-30

Amendment A13, from neozp decisions D10–D12 (epistemer, 2026-11-30).
`palette` is tagged `palette/v0.9.0`; `theme/themeschema` stays at v0.2.0.

### Changed
- `actions.Resolve` (**breaking**, D9 U1): a `Danger` or `Confirm` action
  bound to a GET link panics, naming it. Make the route POST (or another
  unsafe method), or make the action a `Dialog`, which keeps its GET.
- `theme`: release files are gzipped once at start-up and served gzipped
  when the client accepts it, with `Vary: Accept-Encoding`, `Content-Length`
  and an `ETag` per encoding; `If-None-Match` gets 304. A first visit now
  downloads about 50 kB of script instead of 168 kB.
- The script's budget is 36 KiB gzipped (was 32 KiB).

### Documented
- A DELETE, PATCH or PUT action needs script; an action that must work
  without it takes a POST route (neozp D11, Confab F18).

## [v0.8.0] - 2026-11-29

Amendment A12 ([palette-interface.md](docs/palette-interface.md)), decided by
epistemer on 2026-11-29. Nothing else changes: `palette` is tagged
`palette/v0.8.0`, `theme/themeschema` stays at v0.2.0.

### Changed
- `ui/palette` (**breaking**, amendment A12): the shell given to `Page`
  takes the request first, `func(r *http.Request, title i18n.Ter, body templ.Component) templ.Component`,
  so it can read the current nav item and the colour scheme (Confab F36).
  

## [v0.7.0] - 2026-11-29

htmz, remote sources, tables as one form, and the other gaps: amendment A11
([w-interface.md](docs/w-interface.md), ADRs 0016 and 0017), locked by
epistemer on 2026-11-29 after review 0030, with W1, W4, W7, W8, W13 and W15
answered and the rest on their defaults; W10 amended by W20, so a detail
row zooms through its value, `ImageOf(…).Zoom()`. ui now requires
`github.com/epistemer/htmz/embed` v0.1.0. `theme/themeschema` (v0.2.0) and
`palette` (v0.6.0) are unchanged.

### Added
- `ui/theme`: `Head` serves htmz (neozp's fork of htmx 2) from the same
  hashed directory as ui's assets, with ui's `<meta name="htmx-config">`:
  no indicator styles, no eval, no history cache, htmz's `observe` and
  `boostDocumentAttributes` (`lang`, `dir`), and a `responseHandling` that
  swaps 422 (ADR 0016).
- `ui/remote` (ADR 0017): a source per record type, `New(list, key, label)`
  with `Search`, `Sort`, `Scope`, `LabelOf` and `Serve`, and `ErrScope`. It
  is the type's `listing.Labeler` and its whole search handler, which pages
  20 at a time.
- `ui/components`: `SuggestionPage`; `Next` and `Page` for any list;
  `EmptyState`; `RowForm` with `Buttons`; `Tab.Disabled`;
  `Pagination.Form`.
- `ui/elements`: `ID`, `ImageOf` with `Zoom`, `Card.Href`, `Button.Busy`.
- `ui/layout`: `LocaleMenu` (a POST form; a GET never changes a locale,
  neozp D9), the `AppLocale` and `AuthLocale` slots, and
  `NavSection.Collapsible`.
- `ui/forms`: `Field[T].SameAs` and `ErrSame`, checked live by the script.
- `ui/tables`: `Column.Zoom` and `Cell.Zoom`; `Pager.PageParam` and
  `SizeParam` (`Pagination` falls back on `page` and `size` when a hand-built
  Pager names none).
- The script: the combobox loads the next page as its list scrolls or
  Down passes its last option; the filter dialog; Clear all on list
  fields; an avatar's fallback to its initials; the zoom dialog; dirty
  rows; Busy buttons; the confirmation check. `listbox.js` is shared by
  the combobox and the palette.
- Keys: `ui.inputs.combobox.loading`, `ui.components.table.filters`,
  `filters_n`, `filters_of` and `cancel`, `ui.components.next.more`,
  `ui.components.row.save` and `undo`, `ui.elements.image.zoom` and
  `download`, `ui.inputs.list.clear` and `cleared`,
  `ui.layout.locale.label`; the errors `errors.forms.same` and
  `errors.remote.scope`.

### Changed
- A table's search, filters and pager are one submitted form (A11 §5):
  - filters sit in a modal dialog, applied with Apply, and Cancel or Esc
    restores what was submitted;
  - search runs on Enter or its button;
  - the pager's pages are buttons of the state form;
  - the size is a number input from 1 to the largest of `Sizes`, which
    `Bind` clamps, with a hidden `size.was` that sends a changed size to
    page 1;
  - chips and Clear swap the whole table;
  - the address is cleaned after a swap;
  - TableOf's empty states are `EmptyState`.
- `Pager.Sizes` always lists a paged table's sizes, with a size bound
  between them as the current one.
- `<ui-combobox>` runs on htmz: a `delay:` trigger, an abort that clears
  it, `hx-expect`, and a 200-only answer. It no longer inherits a table's
  `hx-push-url`.
- An avatar with `Src` is a `<span role="img">` holding the picture over
  its initials, so `Attrs` land on the `<span>`.
- `Suggestions` renders the first `SuggestionLimit` with no more item: a
  handler that passed `SuggestionLimit+1` rows to show "keep typing" now
  shows one page; to page, answer `SuggestionPage(next, …)` or move to
  `ui/remote`.
- `Bind` accepts any page size from 1 to the largest of `Sizes`, where it
  took only the sizes on offer.
- `theme.Head` renders a `<meta name="htmx-config">` first: an app that
  sets its own `responseHandling` after it replaces the list and must keep
  the 422 rule.

### Removed
- The key `ui.inputs.combobox.more` and `Suggestions`' `data-ui-more`
  item: a handler that pages answers `SuggestionPage`.
- The script's htmx workarounds:
  - layout.js's `lang`/`dir` and history code;
  - actions.js's forced 422 swap;
  - repeat.js's `htmx.process`;
  - the combobox's htmx watcher, timer and answer checks.
- The catalogue's own copy of htmx. An app that loads htmx itself must
  stop.

## [v0.6.0] - 2026-11-28

The command palette (neozp H5, neozp ADR 0002): amendment A10
([palette-interface.md](docs/palette-interface.md), ADR 0015), locked by
epistemer with the defaults of P4–P8, P10 and A10.1–A10.5. A new nested
module, `palette/v0.6.0`, requires handlers v0.5.0. `theme/themeschema` is
unchanged at v0.2.0.

### Added
- `ui/components`: `Palette` (`PaletteSpec`, `Attrs`), `PaletteItem`,
  `PaletteChip`, `PaletteItems` and `PaletteLinks`; nine keys
  `ui.components.palette.*`.
- The script's `<ui-palette>`: the `/` shortcut, the `/` and `@` modes,
  chips for views and entity routes, Backspace and Escape, and parameter
  forms in the palette's dialog. Its search is a `fetch` with the
  combobox's answer checks, and its forms load through htmx.
- CSS for the palette, and the palette in the App shell's story.
- `github.com/epistemer/ui/palette`: `New`, `Endpoints`, `Labels`, `Page`,
  `Palette.Element`, `Search`, `Form` and `Go`. It maps handlers' parameter
  kinds and sources to forms fields, and builds links with
  `Table.Link`. Three keys `ui.palette.*`.

## [v0.5.0] - 2026-11-24

From Confab's iteration 1 (findings of 2026-11-23, answered by epistemer on
2026-11-24): clarifications A8 and amendment A9
([confab-1-interface.md](docs/confab-1-interface.md), locked 2026-11-24
with the defaults of Q1–Q10). `theme/themeschema` is unchanged at v0.2.0.

### Added
- `ui/icons` (A9 U8, ADR 0014): every icon of Lucide 1.77.0 (2,532
  functions, 126 of them `…Start`/`…End` variants that mirror in RTL),
  generated as Go from vendored, checked shapes (`go generate ./icons`);
  `IconSpec` with `Size`, `Stroke`, `Color`, `Label` and `Attrs`. The
  catalogue lists every icon at `/icons`.
- `ui/forms`: `Control.TwoState` (A9 U6).
- `ui/inputs`: a `Checkbox` with `Hint(KindToggle)` renders a two-state
  switch (`role="switch"`, CSS only); a `Bool` renders its select inside
  `<ui-tristate>`, which ui's script upgrades to a three-position switch
  (No, no answer, Yes). New key `ui.inputs.toggle.unset` (A9 U6).
- `ui/forms/rule`: `HasPostCode` (A9 U5).
- `ui/components`: `Flasher` and `Flash`, mirroring handlers/middleware's
  flash; `Toasts` shows the messages the request's flash delivers (A9 U1).
- A test holds the ui script to 32 kB gzipped (A9 Q8).

### Changed
- `layout.NavItem` asks `actions.Allowed`: refused, it renders nothing; with
  no `actions.Gate` in the context it panics. A `NavSection` whose items all
  render nothing renders nothing (A9 U3).
- `rule.PostCode` passes a country it doesn't know instead of panicking;
  the country is compared trimmed and in upper case, the value in upper
  case (A9 U5).
- `components.Reply`: `Go` no longer panics after a toast or a change (the
  change is dropped); the toast, or `Fail`'s message, goes to the request's
  `Flash` on `Go` and on the no-script 303 (A9 U1).
- `formstest.AssertLabelled` skips hidden fields (A9 U7).
- The 22 icon functions return `IconSpec`, a `templ.Component`: a
  `func() templ.Component` holding one, or a variable inferred from one and
  given another component, no longer compiles (A9 U8).

### Fixed
- The GB, CR and LI post code patterns accepted junk around a valid code;
  every pattern is anchored as a whole.
- `.ui-table-scroll` is `position: relative`: the visually hidden texts in
  a table's cells no longer widen the page, which shifted RTL pages (F23).
- `ui/inputs` renders `dir="auto"` on text inputs and textareas, so a
  left-to-right value reads the right way round in a right-to-left page;
  email, url and tel keep `dir="ltr"`, and `Attrs` can override it (F27).
- The ui script copies `lang` and `dir` from a boosted page's `<html>`,
  and from a page htmx loads or restores for back/forward (F24).
- `<ui-combobox>` upgrades when htmx loads after it connected (a deferred
  htmx after ui's script, or one injected later) instead of staying a text
  input of the id (F6).

### Documented (clarifications A8)
- A form struct's handles can't be named after `Form`'s methods (F10);
  `KindToggle` is a three-state select (F26); a table with a remote filter
  is built in the handler's constructor at startup (F11, U4).

## [v0.4.0] - 2026-11-23

Amendment A7 (rich-inputs-interface.md, locked 2026-11-22): the remote select, uploads and list fields. Requires models v0.4.0, as v0.3.0 did. `theme/themeschema` is unchanged at v0.2.0.

### Added
- `ui/forms/files` (U1, amendment A7): `Stored` and `Upload`.
- `ui/forms` (U1, amendment A7): `Form.Upload` (`KindUpload`) and
  `Form.Uploads` (`KindUploads`), `Field[T].Remote` (`KindRemote`),
  `Control.Remote`, `Control.Stored`, `Control.Lost` and `Control.Bounds`;
  `Control.Children` on a new list yields `MinItems` blank items.
- `ui/forms/rule` (U1, amendment A7): `Files`, `MinFiles` (`ErrMinFiles`),
  `MaxFiles` (`ErrMaxFiles`), and `MaxSize`'s `data-ui-max-size` attribute.
- `ui/inputs` (U2, amendment A7): `WithLabelCache`, `FieldSpec.Previews`,
  and `Field` rendering for `KindRemote` (`<ui-combobox>` with htmx search
  attributes and `LabelOf` lookup), `KindUpload`/`KindUploads` (and the
  upload shape for `KindFile`/`KindFiles`), and `KindList` (`<ui-repeat>`
  with its item groups and `<template>` row).
- `ui/components` (U2, amendment A7): `Suggestion`, `SuggestionLimit` and
  `Suggestions`, with CSS for comboboxes, uploads and list fields.
- The ui script (U3, amendment A7): `<ui-combobox>` (`theme/js/combobox.js`,
  searching through htmx with script-side debouncing, `htmx:beforeSwap`
  origin/path/suggestions verification, keyboard and focus rules, and
  `.ui-combobox-clear`), `<ui-repeat>` (`theme/js/repeat.js`, cloning
  template rows, rewriting own path prefixes and suffixing ids at every
  depth, calling `htmx.process`, renumbering, and enforcing bounds with
  `aria-disabled`), and upload behaviours (`theme/js/upload.js`, keep cards,
  chosen file list with `DataTransfer` removal and optional `blob:` image
  previews, client size/type checks with a capturing submit guard, upload
  progress from `xhr.upload`, and 413 handling).
- `ui/tables` (U4, amendment A7): `Column.Remote(search, labeler)` for a
  remote-select filter on a `Text` or `Integer` column with `listing.Eq`
  on its typed value, `View.Err` for propagating a remote filter's
  `LabelOf` failure (checked by `components.TableOf.Page`), and chip
  resolution through `LabelOf` (once per link filter per request for a
  valid state; miss falls back to the id).
- `internal/toyshop` (U4): a `customer_id` remote filter on the orders
  table with `GET /shop/customers/search`, plus the order form at
  `GET/POST /shop/orders/new` (customer remote select, receipt `Uploads`
  with stored files served at `GET /shop/files/{key}`, repeatable `lines`
  list with product remote select via `GET /shop/products/search`,
  1.5 MiB `http.MaxBytesHandler` returning 413, and `inputs.WithLabelCache`).

### Changed
- `inputs.Field` renders `KindList` with `<ui-repeat>` instead of returning
  an error, and renders `KindFile` and `KindFiles` in the `.ui-upload`
  drop-zone shape.
- `Form.List` builds its template row when declared, not on first use, so a mistake in an item's build function (such as `Upload` in a list) panics at declaration (I10). A build function runs once more, at declaration, and must not read the list's own handle.

### Fixed
- `ui/inputs`: `WithLabelCache` now checks cacheability dynamically with `reflect.ValueOf(l).Comparable()` (avoiding panics on comparable static types holding non-comparable dynamic values) and never caches failed `LabelOf` calls.
- `ui/inputs`: `Field` now checks `actions.Allowed` before `links.Href` for a remote field's search link and a stored file's non-nil `Href`, so an empty or sanitised URL cannot hide a missing `actions.Gate`.
- `ui/inputs` and `theme/js/upload.js`: stored upload items carry `data-ui-name`, which the keep-card button reads for `"Remove %s"` even when a file has no link.
- `ui/forms`: single-file `Upload` now keeps the last posted file, matching `File`, and clearing an inactive conditional upload field resets its keep map so every stored file re-renders kept.
- `theme/js/upload.js`: the submit guard inspects `form.elements` and ignores `:disabled` file inputs; keep cards sync on checkbox `change` and form `reset` (dispatched from the toggle button); `fitsAccept` strips MIME parameters and defers untyped files unless every accept entry is an extension; htmx progress, 413 and bar-hiding listeners resolve `form`, ignore `<ui-combobox>` and GET requests, skip `:disabled` file inputs, clear `bodyTooLarge` errors on `htmx:beforeSend` and file input `change`, scope drag highlights to `.ui-upload-input`, and set up a swapped root matching `.ui-upload`.
- `theme/js/combobox.js`: `htmx:beforeSwap` refuses stale or debounced answers silently, while `htmx:responseError` and `htmx:sendError` stop propagation, ignore non-pending requests and avoid announcing a response `beforeSwap` already refused; `#restore()` restores the hidden input, syncs the clear button and fires `input`+`change` when its value changed; ArrowDown/ArrowUp wait on an in-flight search instead of opening stale options and Escape cancels pending searches; the form `reset` listener is removed in `disconnectedCallback` via `AbortController`.
- `theme/js/repeat.js`: `add()` falls back to dispatching `input` on the enclosing form's first named control when a cloned row has no non-file named control, before focusing.


## [v0.3.0] - 2026-11-22

Actions and tables, amendment A6 (server-state-interface.md, locked
2026-11-22), milestones T1–T3. ui now requires models v0.4.0; route
links come from handlers v0.2.0 (`handlers.Link`, `handlers.Gate`), which
ui doesn't import. `theme/themeschema` is unchanged and stays at v0.2.0.

### Added
- `ui/actions`: `New` and its builders, `To`, `Unless`, `If`, `Resolve`,
  `Item`, `Gate`, `AllowAll`, `Allowed`. An action is absent when the
  request's gate refuses its link, and unavailable with a reason when the
  record's state forbids it.
- `ui/actions/actionstest`: `Context`, `Refuse`, `Assert`, `Unavailable`.
- `ui/tables` (T2): `New`, `Col` and its options, `Table` (`Label`,
  `RowLabel`, `Sort`, `Sizes`, `Unpaged`, `Prefixed`, `Actions`, `Bulk`,
  `Check`, `ID`, `RowID`, `Selected`, `SelectionName`, `Bind`, `Row`),
  `State` (a `listing.Source`; `Valid`, `Errors`, `Answer`, `Page`,
  `Rejected`), `Targeted`, and the view's types. On models v0.4.0's
  `column`.
- `ui/tables/tablestest`: `Bind`, `Query`, `Errors`, `Check`.
- `tables.ErrRange` (`errors.tables.range`), a range filter whose start
  is after its end.
- `ui/components` (T3): `TableOf` (`Cell`, `Attrs`, `Page`, `Row`) and
  `Pagination` (`Attrs`), with their CSS.
- The ui script (T3): `<ui-table>` (the header checkbox, the count of
  checked rows, status and focus after a swap), state requests built from
  the live address, and `Reply`'s refresh.
- `cmd/catalog` serves the toy shop's tables and actions at `/shop/orders`.
- `ui/components`: `ActionButtons`, `ActionMenu` (`ID`, `LabelledBy`),
  `ActionForm`, `ActionDialog`, `ActionTitle`, `InActionDialog`, and
  `Reply` (`Toast`, `Replace`, `Remove`, `Refresh`, `Fail`, `Else`, `Go`,
  `ErrNotLocal`).
- `ButtonSpec.Unavailable` and `MenuItemSpec.Unavailable`: aria-disabled,
  focusable, inert, described by a reason. Menus' arrow keys stop on them.
- `MenuSpec.ID`, a keyed id for a menu's trigger.
- The ui script: a 422 swaps; the action dialog opens with what is loaded
  into it, is named by its `ActionTitle`, and gives focus back after the
  answer.

### Changed
- `layout.App` and `layout.Auth` render `ActionForm` and `ActionDialog`
  beside the confirmation and the toasts.

### Fixed
- `forms.FromRequest` (and so `Submit`) bound a body that something had
  already parsed (`r.ParseForm`, a middleware) as a blank form. It reads
  `r.PostForm` or `r.MultipartForm` then.
- The ui script lost a toast that arrived as the modal dialog it was
  going into closed. It goes to the page's region instead.

## [v0.2.0] - 2026-11-22

The visual packages, to the contract locked on 2026-11-22
(visual-interface.md), with the kernel's amendments A4 (uitest) and A5
(links). ui ships its own
CSS and script (ADRs 0004 and 0005); a nested module,
`theme/themeschema/v0.2.0`, carries the cfgx group.

### Added
- The kernel's `Link`, an alias of `interface{ URL() string }`, and
  `URL(s)` for a literal or external address (amendment A5, ADR 0008).
  Everything in the visual packages that takes an address takes a
  `ui.Link` (`ButtonSpec.Href`, `AvatarSpec.Src`, `elements.Link`,
  `elements.Image`, `MenuItemSpec.Href`, `Tab`, `NavItem`, `Crumb.Href`)
  and renders it through `templ.URL`. A nil link, an empty one, or one
  `templ.URL` refuses is no address (visual-interface.md §2.7).
- `ui/theme`: the token table, `Config` with `Defaults` and the checks
  `CheckColor`, `CheckFont` and `CheckRadius` (errors `errors.theme.*`),
  and `Theme`. `Theme` serves ui's stylesheet and script under one release
  hash, and the run-time theme whose accent colours are derived for
  contrast. Its `Head` links both (visual-interface.md §3).
- `github.com/epistemer/ui/theme/themeschema`, a nested module: the cfgx
  group `theme`, whose generated settings satisfy `theme.Config`.
- `ui/catalog`: stories shown in LTR and RTL, light and dark, with a width
  switcher and a live token panel, on relative URLs so it mounts anywhere
  (§9).
- `ui/catalog/catalogtest`: `Check` runs a golden, `CheckIDs`,
  `CheckNames` and `CheckSelectors` on every variant, then the reverse
  selector check on the app's CSS (§9.1).
- uitest: `CheckNames` and `CheckSelectors` with `Prefix` (amendment A4).
- `go run ./cmd/catalog` serves ui's own stories.
- `ui/icons`: 22 icons from Lucide (ISC, ADR 0007) and `Labelled` (§4).
- `ui/elements`: `Button` (with `Label` and the `Neutral` tone), `Badge`,
  `Alert`, `Card` with its slots, `Avatar`, `Spinner`, `Tooltip` with
  `TooltipTrigger`, `Separator`, `VerticalSeparator`, `Heading`, the value
  renderers (`Text`, `Bool`, `Date`, `DateTime`, `Enum`, `Link`, `Image`,
  `Amount`, `Empty`), `Merge`, and the `Variant`, `Size` and `Tone` types
  (§2.2, §2.3, §5).
- The ui script hides a tooltip on Esc and sets `<html data-ui-ready>`.
- `ui/inputs`: `Field(c forms.Control)` renders a field for every kind
  but lists (§6):
  - help above the control, and errors led by an icon and a hidden
    "Error:";
  - checkbox and password rows;
  - the password reveal;
  - groups as fieldsets that carry their condition, help and error.

  The ui script reveals passwords, and refreshes conditions when a page
  is restored from the back-forward cache.
- `ui/components` (§7):
  - `Dialog` with its slots and `DialogClose`;
  - `Confirm` and `ConfirmDialog`;
  - `Menu` and `MenuItem` (`Href`, `Disabled`, `Danger`, `Submit`);
  - `Tabs` and `Tab`;
  - `Toasts`, `Toast` and `ToastSwap`;
  - `DetailList` and `DetailRow`.

  The ui script adds `<ui-toasts>` and `<ui-toast>`, which move toasts
  into an open modal dialog and back. Menus are placed by script where
  anchor positioning is missing, flipping and clamping to the viewport.
- `ui/layout` (§8):
  - `Document`, with `lang` and `dir` from the request's locale, and
    `ColorScheme` with `ColorSchemeOf`;
  - `App` with its slots, `NavItem`, `NavSection` and `ColorSchemeMenu`;
  - `Auth` with its slots;
  - `PageHeader` with `Crumb`.

  The ui script opens and closes the app's navigation drawer on narrow
  screens, and keeps the colour scheme picked in the cookie
  `ui-color-scheme`.

## [v0.1.0] - 2026-11-21

The first release: the kernel and forms, the whole of the interface locked
on 2026-11-21 with amendments A1–A3.

### Added

- **Kernel (`ui`).** `Provider[T]` for typed values a subtree reads.
  `ID` with `Scope`, `Get` and `Part` for generated ids unique across
  separately rendered fragments, and `Key` for stable keyed ids; `IDSource`,
  `Sequence` and `WithIDs`. Named slots: `NewSlot`, `NewSlotOf[T]`,
  `Slotted`, `Place`, `Filled`, `Value`, with a strict block (only fills,
  run once), lexical lookups in fill content, no buffering, and the errors
  `ErrStrayContent`, `ErrFilledTwice`, `ErrNotDeclared`, `ErrNoComponent`,
  `ErrInBlock`.
- **Test kit (`ui/uitest`).** `Render`, `RenderErr` and `Context` with
  deterministic ids; `Golden` with a readable normaliser and `-update`;
  `CheckIDs` and `External` for id references (labels, aria, href, htmx).
- **Forms (`ui/forms`).** `Form` and `Field[T]` declared once as typed
  handles; `Source` from a request or values; constructors for text,
  numbers (`Number[T]`), booleans, checkboxes, dates, times, files, enums
  (models' `option.SelectOption`) and text marshallers (`Parsed[T]`);
  presence as state; conversion stages (`Conv`, `As`); conditions (`Cond`,
  `When`) shared with the client through a JSON wire format and
  conformance vectors; groups and lists posting path names; `FieldError`
  and declared errors; `Control` and `Kind` for renderers.
- **Rules (`ui/forms/rule`).** `Rule[T]`, `New`, `Err`, `Check` and a
  catalogue for strings, ordered values, decimals, times, files and slices,
  each with a declared, translatable default error.
- **`ui/forms/formstest`.** `Submit`, `Errors`, `AssertLabelled`.
- Examples in `examples/shop`: slotted components with goldens, and the
  store and promotion forms.

[v0.3.0]: https://github.com/epistemer/ui/releases/tag/v0.3.0
[v0.2.0]: https://github.com/epistemer/ui/releases/tag/v0.2.0
[v0.1.0]: https://github.com/epistemer/ui/releases/tag/v0.1.0
