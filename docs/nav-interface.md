# The side menu: interface (amendments A37 and A38)

> **Status: locked by epistemer on 2027-01-02**
> ([#131](https://github.com/epistemer/ui/issues/131) is A37; what an admin arranges, §5, is
> [#132](https://github.com/epistemer/ui/issues/132), A38).
> The reasons are in [ADR 0029](adr/0029-a-menu-of-routes.md) and
> [ADR 0030](adr/0030-a-menu-that-admins-arrange.md).

An app's side menu is made of its routes. A route in handlers already has a translated
label, a permission and typed parameters, so the app says only which pages stand where.
People bookmark the pages that they use, and see the last ones they opened. Admins arrange
the menu for everybody, where the app lets them.

## 1. Modules

| Module | Requires | What |
|---|---|---|
| `github.com/epistemer/ui` (root) | unchanged | `NavSectionSpec.Icon`, CSS for a section in a section, `visits.js`, `icons.Named` |
| `github.com/epistemer/ui/nav` (new, nested, tagged `nav/v…`) | ui, handlers v0.10.0, i18n, models, errors, bbolt | the menu |
| `…/ui/nav/saved` (a package of `ui/nav`) | the standard library | `Menu`, an arranged menu as a setting keeps it |
| `github.com/epistemer/ui/nav/navschema` (new, nested, tagged `nav/navschema/v…`) | cfgx, `ui/nav/saved` | `Group()`, its settings |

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
	NavMenu() saved.Menu // as an admin arranged it; zero is the one that the app starts with (A38)
	NavBookmarks() int   // the most bookmarks that one person keeps
	NavRecent() int      // how many recent pages show; 0 shows none
}

type Endpoints struct {
	Bookmark handlers.Link // POST
	Visit    handlers.Link // POST
	// Where admins arrange the menu (§5). Left out, nobody does.
	Show handlers.Link // GET
	Edit handlers.Link // GET
	Save handlers.Link // POST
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
  there, the app's entries as they are arranged, and `ui.nav.new` (§5). A section where the viewer may open nothing isn't drawn.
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
- `func Named(name string) (IconSpec, bool)` and `func Names() []string` in `icons` (A38): an icon
  by its Lucide name, for one that somebody chooses while the app runs. `Names` are today's;
  `Named` also knows those that Lucide renamed. Only a program that calls `Named` has every icon
  in it, about 1 MB.

## 5. What an admin arranges (A38)

```go
func Arrange(write func(context.Context, saved.Menu) error) Option
func Page(shell func(r *http.Request, title i18n.Ter, body templ.Component) templ.Component) Option

func (n *Nav) Show(w http.ResponseWriter, r *http.Request) error // the menu, to read
func (n *Nav) Edit(w http.ResponseWriter, r *http.Request) error // the page that arranges it
func (n *Nav) Save(w http.ResponseWriter, r *http.Request) error // each press in that page

var ErrChanged = errors.Key("errors.ui.nav.changed", …) // Conflict
var ErrNoName = errors.Key("errors.ui.nav.no_name", …)  // Invalid
```

Three routes, `Arrange` and `Page`: an app gives all five or none, or `New` panics. Who may
arrange the menu is the permission of those routes. `write` keeps the menu in the setting that
`NavMenu` reads, and `Page` is the app's own page around the body that `Show`, `Edit` and `Save`
answer with.

An admin moves a line up or down, puts it in another section, gives it another icon, takes it out,
adds a page that the menu doesn't have, and makes sections with a name in each language that the
app offers. A page's name stays its route's label. The choice has all pages that a menu can hold,
those that the admin may not open themselves too: each viewer still sees only what the gate admits.

- **Nothing changes for anybody until `Save the menu`.** What is arranged so far is in the page's
  form. Each other press answers with the page again, which htmx puts in the place of the form,
  and the focus stays on the button that was pressed. With the script off it is a page load. A save
  leads to `Show`, or back to `Edit` for who may not open that one.
- **Two at once:** a save over a menu that somebody else saved since is `ErrChanged`, 422, with what
  was arranged still on the page. `Nav` looks and writes under one lock, so let nothing but `write`
  change `nav.menu` while the app runs.
- **An answer with no editor in it,** such as a sign-in page once the session ended, leaves the
  editor as it is, with a word that the press failed.
- **Saved as it began,** the menu stays the zero one, so a page of the next release stands where the
  app puts it. `ui.nav.reset` goes back to that one, after a question.

### What is saved

```go
package saved

type Menu struct {
	Lines []Line
	Out   []string // pages of the app's own menu that were taken out
}

type Line struct {
	Page    string            // a route's key, or:
	Section string            // the key of a label that the app declares, or an admin's own, "own-1"
	Names   map[string]string // of an admin's own section, by language code, none of them empty
	Icon    string            // as icons.Named knows it; "" is the app's own
	Lines   []Line
}

func (m Menu) IsZero() bool
func (m Menu) MarshalText() ([]byte, error)     // JSON, and "" for the zero menu
func (m *Menu) UnmarshalText(text []byte) error // refuses what isn't a menu
```

A menu has 500 lines, 16 sections inside each other and 60,000 bytes at most, since every page
draws it. A press that would go past that is refused with `errors.ui.nav.room`, and the menu stays
as it was; `New` panics where the app starts with more. A section whose key is a route's gets one of
an admin's own in the editor, so that the page with that key has its place; `New` panics where the app
declares such a section. The new key may be longer, so a Menu reads 64,000 bytes: what the editor
opens over 60,000 can be moved around, and is saved once something is taken out.

### An arranged menu and a new release

- **New:** a page of the app's own menu that an admin has neither placed nor taken out is in a
  section called `ui.nav.new`, after all others, for everybody who may open it. It stays there
  until an admin moves it or takes it out.
- **Gone:** a page that the release doesn't have isn't drawn. The editor shows it with
  `ui.nav.gone`, so it can be taken out, and it comes back with the page.
- A section that the app doesn't declare any more keeps its pages, and goes by its key until an
  admin names it, as one of their own: give a section's label a key that stays. Where it comes back,
  it keeps the admin's name until that is taken off.
- An icon that `Named` doesn't know is the app's own again.

## 6. The settings

`navschema.Group()` is the cfgx group `nav`, pinned with `GoName("Nav")`:

| Key | Default | Range |
|---|---|---|
| `nav.menu` | empty: the menu that the app starts with | a `saved.Menu`; `Save` writes it |
| `nav.bookmarks` | 20 | 1 to 100 |
| `nav.recent` | 5 | 0 to 20 |

All are mutable. An app without cfgx gives its own `Config`. With it, `write` is

```go
nav.Arrange(func(ctx context.Context, m saved.Menu) error {
	return s.Update(ctx, func(u *settings.Update) error { u.SetNavMenu(m); return nil }, cfgx.By(staffID(ctx)))
})
```

## 7. Texts

| Key | English |
|---|---|
| `ui.nav.bookmarks` | Bookmarks |
| `ui.nav.recent` | Recently visited |
| `ui.nav.bookmark` | Bookmark this page |
| `ui.nav.unbookmark` | Remove the bookmark |
| `ui.nav.new` | New |
| `ui.nav.record` | %s: %s |
| `ui.nav.show` | Side menu |
| `ui.nav.edit` | Arrange the side menu |
| `ui.nav.starts` | Nobody has changed it: it is the menu that the app starts with. |
| `ui.nav.edit_note` | Nothing changes for anybody until you save. |
| `ui.nav.reset` | Back to the first menu |
| `ui.nav.reset_question` | Go back to the menu that the app starts with? How it is arranged now is lost. |
| `ui.nav.saved` | The side menu was saved |
| `ui.nav.new_note` | Pages that came with a new version. Each stays here until you move it or take it out. |
| `ui.nav.gone` | This version doesn't have it |
| `ui.nav.up` | Move %s up |
| `ui.nav.down` | Move %s down |
| `ui.nav.change` | Change %s |
| `ui.nav.name` | Name (%s) |
| `ui.nav.into` | Section |
| `ui.nav.top` | None: in the menu itself |
| `ui.nav.move` | Move to the section |
| `ui.nav.find` | Find an icon |
| `ui.nav.find_help` | By its English name, such as truck or chart. |
| `ui.nav.find_button` | Find |
| `ui.nav.none_found` | No icon has that in its name. |
| `ui.nav.more_found` | %d more: type more of the name. |
| `ui.nav.icon` | Take the icon %s |
| `ui.nav.no_icon` | Take this icon off |
| `ui.nav.out` | Take it out of the menu |
| `ui.nav.unwrap` | Remove the section, not its pages |
| `ui.nav.section` | Add a section |
| `ui.nav.page` | A page that isn't in the menu |
| `ui.nav.add` | Add the page |
| `ui.nav.unnamed` | A section without a name |
| `ui.nav.save` | Save the menu |
| `ui.nav.leave` | Leave it as it was |
| `errors.ui.nav.full` | you can have %d bookmarks at most: remove one first |
| `errors.ui.nav.changed` | somebody else saved the menu meanwhile: open it again, and arrange theirs |
| `errors.ui.nav.no_name` | give this section a name, in one language at least |
| `errors.ui.nav.menu` | that isn't a menu |
| `errors.ui.nav.room` | the menu has no room for that: take something out first, or put it less deep |
