# The side menu: interface (amendment A37)

> **Status: locked by epistemer on 2027-01-02**
> ([#131](https://github.com/epistemer/ui/issues/131); what an admin arranges is
> [#132](https://github.com/epistemer/ui/issues/132), the second part).
> The reasons are in [ADR 0029](adr/0029-a-menu-of-routes.md).

An app's side menu is made of its routes. A route in handlers already has a translated
label, a permission and typed parameters, so the app says only which pages stand where.
People bookmark the pages that they use, and see the last ones they opened.

## 1. Modules

| Module | Requires | What |
|---|---|---|
| `github.com/epistemer/ui` (root) | unchanged | `NavSectionSpec.Icon`, CSS for a section in a section, `visits.js` |
| `github.com/epistemer/ui/nav` (new, nested, tagged `nav/v…`) | ui, handlers v0.10.0, i18n, models, errors, bbolt | the menu |
| `github.com/epistemer/ui/nav/navschema` (new, nested, tagged `nav/navschema/v…`) | cfgx | `Group()`, its settings |

ui's root still never imports handlers.

## 2. The declaration

```go
func To(page handlers.Link) Entry
func Section(label i18n.TKer, entries ...Entry) Entry
func (e Entry) Icon(i icons.IconSpec) Entry
func (e Entry) Label(l i18n.TKer) Entry

var startingMenu = []nav.Entry{
	nav.To(adminroutes.Home()).Icon(icons.House()),
	nav.Section(l10nSales,
		nav.To(adminroutes.Orders()),
		nav.Section(l10nDelivery, nav.To(adminroutes.Returns()), nav.To(adminroutes.Carriers())),
	).Icon(icons.Receipt()),
}
```

- `To` takes the link that handlers generated, so a page that isn't there fails the build.
  The page is named by its route's label; `Label` gives it another one in the menu.
- A menu holds GET pages of the HTML surface that have `//h:search` and no parameter.
- Sections nest to any depth. Each is a `layout.NavSection(…).Collapsible()`: closed until
  somebody opens it, open where the page shown is, and kept in the browser as it was left
  (A36), under its label's key. The same label can't name two sections.

## 3. The menu

```go
func New(db *bolt.DB, t *handlers.Table, starting []Entry, cfg Config,
	who func(context.Context) string, to Endpoints, opts ...Option) *Nav

type Config interface {
	NavBookmarks() int // the most bookmarks that one person keeps
	NavRecent() int    // how many recent pages show; 0 shows none
}

type Endpoints struct {
	Bookmark handlers.Link // POST
	Visit    handlers.Link // POST
}

type Option func(*Nav)

func Labels(source handlers.Link, l listing.Labeler) Option

func (n *Nav) Menu(r *http.Request) templ.Component // in layout.AppNav
func (n *Nav) Star(r *http.Request) templ.Component // in layout.PageHeader
func (n *Nav) Bookmark(w http.ResponseWriter, r *http.Request) error
func (n *Nav) Visit(w http.ResponseWriter, r *http.Request) error
func (n *Nav) Forget(ctx context.Context, who string) error

var ErrFull = errors.Key1[int]("errors.ui.nav.full", …) // Conflict
```

- **`New`** panics on a nil `db`, `t`, `cfg` or `who`, on an endpoint that isn't a POST route,
  and on an entry that is there twice or that a menu can't hold, naming its key.
- **`who`** names the viewer by something that stays theirs, such as the id of their account.
  `""` is a viewer who keeps nothing: they have the app's entries, and no star.
- **The gate** (`actions.Gate`) decides what is drawn, so it is set for the two POST routes too.
- **`Menu`** draws, in this order: `ui.nav.bookmarks`, `ui.nav.recent`, a line where either is
  there, and the app's own entries. A section where the viewer may open nothing isn't drawn.
- **`Star`** is a button named `ui.nav.bookmark`, or `ui.nav.unbookmark` with its star filled.
  It posts through the page's `#ui-action-form`, so it works with the script off. Where nothing can
  be kept, there is only the star that takes a bookmark away.
- **An error in the app's frame** is no page: where the gate refuses the route that is shown, no
  star is there, and the script tells of no visit.

### What is kept

One record for each person, in the app's bolt file, in the bucket `neozp.nav.people`:
places, each a route's key and its parameters, such as `toys.view?id=7`.

- **One page is one place,** however its address was typed: the parameters are kept as the route's
  builder writes them, so `/toys/07` is `toys.view?id=7`. A place is 1 KB at most.
- **No name is ever kept.** A record's name is read from its source when the menu is drawn:
  `Labels(toyroutes.Toys(), h.toys)` names what a parameter takes with
  `//h:param id from toys.list`, and the entry is `ui.nav.record`, "Toy: Oak castle". Without
  one it is "Toy: 7". Names stay in memory for a minute, for each viewer and language, and 10,000
  of them at most.
- **The source is the gate's too:** who may open a toy's page and not `toyroutes.Toys()` reads
  "Toy: 7", and isn't told whether there is a toy 7.
- A source that fails is logged, and its record goes by its id: the menu is on every page.
- **Gone:** a place whose route or record is no more isn't drawn, and the next bookmark drops it.
- **Refused:** one that the gate refuses is hidden, comes back with the permission, and takes
  no place of the `NavBookmarks()` that its owner may have.
- A table's filters aren't part of a place.

### What is marked as current

The entry of the page shown, and its bookmark. On a page that no entry has, the entry with
the longest address that the page's goes on from: `/toys/7/edit` marks `/toys`. An address
that ends in a slash, as the home's, marks nothing but itself.

### The two routes

- **`Bookmark`** reads `at`, the place, and `drop`, which takes it away. Asking twice is asking once.
  It answers as `components.Reply(w, r).Go` does, to the page itself with the query that it had.
  One bookmark too many is `ErrFull`, through `Reply.Fail`: a toast, on the page as it was.
- **`Visit`** reads `at` and answers 204. It writes nothing when the page is the newest already,
  or when `NavRecent()` is 0.
- Both answer `handlers.ErrNotFound` for a place that leads nowhere, whose record is gone, or that
  the sender may not open. Taking a bookmark away doesn't ask for its record.

**A GET writes nothing** (neozp D9), with no exception: drawing the menu puts
`<span hidden data-ui-nav-visit="…" data-ui-nav-at="…">` in it, and ui's script tells `Visit`
once the page is open. With the script off there are no recent pages, and bookmarks still work.

`Forget` removes all that is kept of a person, for an app that erases one.

## 4. In ui's root

- `func (n NavSectionSpec) Icon(i icons.IconSpec) NavSectionSpec`: an icon before the section's
  name, with the class `ui-nav-section-icon`.
- A `.ui-nav-section` in another is set in from it, along a line.
- `[data-ui-nav-visit]`, `[data-ui-nav-at]` (visual-interface.md §10.2): `visits.js` posts `at` to
  the address on `pageshow`, when htmx brought a page, and on `htmx:historyRestore`. 197 bytes of
  the script's budget.

## 5. The settings

`navschema.Group()` is the cfgx group `nav`, pinned with `GoName("Nav")`:

| Key | Default | Range |
|---|---|---|
| `nav.bookmarks` | 20 | 1 to 100 |
| `nav.recent` | 5 | 0 to 20 |

Both are mutable. An app without cfgx gives its own `Config`.

## 6. Texts

| Key | English |
|---|---|
| `ui.nav.bookmarks` | Bookmarks |
| `ui.nav.recent` | Recently visited |
| `ui.nav.bookmark` | Bookmark this page |
| `ui.nav.unbookmark` | Remove the bookmark |
| `ui.nav.record` | %s: %s |
| `errors.ui.nav.full` | you can have %d bookmarks at most: remove one first |
