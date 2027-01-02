package nav

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"iter"
	"maps"
	"math"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/handlers"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/option"

	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/forms/rule"
	"github.com/epistemer/ui/icons"
	"github.com/epistemer/ui/nav/saved"
)

// The text of the pages where an admin arranges the menu.
var (
	showTitle    = i18n.Key("ui.nav.show", "Side menu")
	editTitle    = i18n.Key("ui.nav.edit", "Arrange the side menu")
	startsNote   = i18n.Key("ui.nav.starts", "Nobody has changed it: it is the menu that the app starts with.")
	editNote     = i18n.Key("ui.nav.edit_note", "Nothing changes for anybody until you save.")
	resetLabel   = i18n.Key("ui.nav.reset", "Back to the first menu")
	resetAsk     = i18n.Key("ui.nav.reset_question", "Go back to the menu that the app starts with? How it is arranged now is lost.")
	savedText    = i18n.Key("ui.nav.saved", "The side menu was saved")
	newNote      = i18n.Key("ui.nav.new_note", "Pages that came with a new version. Each stays here until you move it or take it out.")
	goneNote     = i18n.Key("ui.nav.gone", "This version doesn't have it")
	upLabel      = i18n.Key("ui.nav.up", "Move %s up")
	downLabel    = i18n.Key("ui.nav.down", "Move %s down")
	changeLabel  = i18n.Key("ui.nav.change", "Change %s")
	nameLabel    = i18n.Key("ui.nav.name", "Name (%s)")
	intoLabel    = i18n.Key("ui.nav.into", "Section")
	topLabel     = i18n.Key("ui.nav.top", "None: in the menu itself")
	moveLabel    = i18n.Key("ui.nav.move", "Move to the section")
	findLabel    = i18n.Key("ui.nav.find", "Find an icon")
	findHelp     = i18n.Key("ui.nav.find_help", "By its English name, such as truck or chart.")
	findButton   = i18n.Key("ui.nav.find_button", "Find")
	noneFound    = i18n.Key("ui.nav.none_found", "No icon has that in its name.")
	moreFound    = i18n.Key("ui.nav.more_found", "%d more: type more of the name.")
	iconLabel    = i18n.Key("ui.nav.icon", "Take the icon %s")
	noIconLabel  = i18n.Key("ui.nav.no_icon", "Take this icon off")
	outLabel     = i18n.Key("ui.nav.out", "Take it out of the menu")
	unwrapLabel  = i18n.Key("ui.nav.unwrap", "Remove the section, not its pages")
	sectionLabel = i18n.Key("ui.nav.section", "Add a section")
	pageLabel    = i18n.Key("ui.nav.page", "A page that isn't in the menu")
	addLabel     = i18n.Key("ui.nav.add", "Add the page")
	unnamed      = i18n.Key("ui.nav.unnamed", "A section without a name")

	saveLabel = i18n.Key("ui.nav.save", "Save the menu")

	editMenu  = actions.New(editTitle).Primary().Icon(icons.Pencil())
	leave     = actions.New(i18n.Key("ui.nav.leave", "Leave it as it was"))
	resetMenu = actions.New(resetLabel).Danger().Confirm(resetAsk)
)

var (
	// ErrChanged refuses a save over a menu that somebody else saved since this
	// one was opened.
	ErrChanged = errors.Key("errors.ui.nav.changed", "somebody else saved the menu meanwhile: open it again, and arrange theirs", errors.Conflict)
	// ErrNoName refuses an admin's own section without a name.
	ErrNoName = errors.Key("errors.ui.nav.no_name", "give this section a name, in one language at least", errors.Invalid)
	// errMenu is a request that no editor sent.
	errMenu = errors.Key("errors.ui.nav.menu", "that isn't a menu", errors.Invalid)
	// errRoom is a press after which the menu would be more than a menu holds.
	errRoom = errors.Key("errors.ui.nav.room", "the menu has no room for that: take something out first, or put it less deep", errors.Invalid)
)

// A section's name, and how many icons show at once.
const (
	mostLetters = 60
	mostIcons   = 48
)

// usual are the icons that an admin sees before they look for one.
var usual = strings.Fields(`house layout-dashboard inbox bell calendar clock star folder file-text clipboard-list
	shopping-cart receipt credit-card wallet banknote coins percent tag store warehouse package truck map-pin
	users user user-plus id-card building phone mail message-circle megaphone gift award
	chart-column chart-line chart-pie activity list table search settings sliders-horizontal shield key lock globe wrench circle-help`)

// mark is what an editor remembers of the menu that it began with.
func mark(m saved.Menu) (string, error) {
	text, err := m.MarshalText()
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(text)
	return hex.EncodeToString(sum[:8]), nil
}

// editor is the page that arranges the menu, between two presses. All of it is
// in the page's form, so nothing is kept here until somebody saves.
type editor struct {
	menu  saved.Menu // as it is arranged so far
	was   string     // the mark of the one that it began with
	open  string     // the line whose panel is open
	find  string     // the icons looked for in it
	focus string     // the button that was pressed, or what stands for it
	err   error
	wrong bool        // a field of names is refused, and says why
	names *forms.Form // the names of the open section, when it is an admin's own
}

// Show answers with the menu as it is arranged, to read.
func (n *Nav) Show(w http.ResponseWriter, r *http.Request) error {
	m := n.cfg.NavMenu()
	was, err := mark(m)
	if err != nil {
		return err
	}
	lines, fresh := m.Lines, n.fresh(m)
	if m.IsZero() {
		lines = starting(n.entries)
	}
	reset := n.to.Save.With(url.Values{"do": {"reset"}, "was": {was}})
	can := actions.Resolve(r.Context(), editMenu.To(n.to.Edit), resetMenu.To(reset).If(!m.IsZero()))
	return n.answer(w, r, http.StatusOK, showTitle, shown(can, m.IsZero(), n.rows(lines, editor{}), n.rows(fresh, editor{})))
}

// Edit answers with the page that arranges the menu.
func (n *Nav) Edit(w http.ResponseWriter, r *http.Request) error {
	m := n.cfg.NavMenu()
	was, err := mark(m)
	if err != nil {
		return err
	}
	if m.Lines = n.apart(m.Lines); m.IsZero() {
		m.Lines = starting(n.entries)
	}
	return n.edit(w, r, editor{menu: m, was: was})
}

// Save answers each press in the editor: the page again, with the menu as it is
// arranged now, or for a save the page that shows it. It writes only then, and
// for the press that brings back the menu that the app starts with.
func (n *Nav) Save(w http.ResponseWriter, r *http.Request) error {
	do, id, _ := strings.Cut(r.FormValue("do"), ":")
	if do == "reset" {
		return n.keep(w, r, editor{was: r.FormValue("was")}, true)
	}
	e := editor{was: r.FormValue("was"), open: r.FormValue("open"), find: strings.TrimSpace(r.FormValue("find")), focus: r.FormValue("do")}
	var ok bool
	if e.menu, ok = n.sent(r); !ok {
		return errMenu
	}
	was := size(e.menu)
	// again is the page with what was pressed, or as it was sent where the menu has no
	// room for that: one that can't be read again would stop each press after it. A menu
	// that is over the editor's size already may be one still, as long as it doesn't grow.
	var typed *forms.Form
	again := func() error {
		if size(e.menu) > max(mostText, was) {
			e.menu, _ = n.sent(r)
			e.open, e.names, e.err = r.FormValue("open"), typed, errRoom
		}
		return n.edit(w, r, e)
	}
	// The name of a section that goes may be as it likes.
	if (do != "out" || id != e.open) && !n.rename(r, &e) {
		typed, e.wrong, e.focus = e.names, true, "name"
		return again()
	}
	typed = e.names
	opened := func(id string) { e.open, e.find, e.names = id, "", nil }
	switch do {
	case "save":
		every(e.menu.Lines, func(l saved.Line) {
			if n.ours(l) && len(l.Names) == 0 && e.err == nil {
				opened(l.Section)
				e.err, e.focus = ErrNoName, "name"
			}
		})
		if e.err == nil && size(e.menu) <= mostText {
			return n.keep(w, r, e, false)
		}
		if e.err == nil {
			e.err = errRoom
		}
	case "up":
		move(&e.menu, id, -1)
	case "down":
		move(&e.menu, id, 1)
	case "open":
		if opened(id); r.FormValue("open") == id {
			opened("") // pressed again
		}
	case "into":
		n.place(&e.menu, id, r.FormValue("into"))
		e.focus = "open:" + id
	case "out":
		n.takeOut(&e.menu, id)
		opened("")
		e.focus = "section" // the line is gone, and its buttons
	case "icon":
		if in, at, ok := find(&e.menu.Lines, e.open); ok && (id == "" || slices.Contains(n.iconNames(), id)) {
			(*in)[at].Icon = id
		}
		if id == "" {
			e.focus = "find"
		}
	case "section":
		id := n.section(e.menu)
		e.menu.Lines = append(e.menu.Lines, saved.Line{Section: id})
		opened(id)
		e.focus = "name"
	case "page":
		if page := r.FormValue("page"); page != "" {
			if _, _, in := find(&e.menu.Lines, page); !in {
				n.place(&e.menu, page, "")
			}
			opened(page)
			e.focus = "open:" + page
		}
	case "find", "enter": // Enter in a field
		e.focus = "find"
	}
	return again()
}

// apart are lines with no section that has a page's key: it gets one of an admin's own. The
// editor knows a line by its key alone, so the two would be one to it, and the page could be
// nowhere. A release can bring a page with the key of a section that an older one declared.
func (n *Nav) apart(lines []saved.Line) []saved.Line {
	taken := saved.Menu{Lines: lines}
	var copied func([]saved.Line) []saved.Line
	copied = func(lines []saved.Line) []saved.Line {
		out := slices.Clone(lines)
		for i, l := range out {
			if _, is := n.table.ByKey(l.Section); is {
				out[i].Section = n.section(taken)
				taken.Lines = append(slices.Clip(taken.Lines), saved.Line{Section: out[i].Section})
			}
			out[i].Lines = copied(l.Lines)
		}
		return out
	}
	return copied(lines)
}

// mostText is how large the editor lets a menu grow, in bytes. What a Menu reads is 4,000
// more, since apart may give each of 500 sections a key that is 6 longer.
const mostText = 60_000

// size is a menu's in bytes, and more than any menu has for one that can't be read again.
func size(m saved.Menu) int {
	text, err := m.MarshalText()
	if err != nil || new(saved.Menu).UnmarshalText(text) != nil {
		return math.MaxInt
	}
	return len(text)
}

// sent is the menu that the editor's page sent, and false for a text that is none.
func (n *Nav) sent(r *http.Request) (m saved.Menu, ok bool) {
	// An app may start with an empty menu, whose text is "": the field is there.
	if err := m.UnmarshalText([]byte(r.PostForm.Get("menu"))); err != nil || !r.PostForm.Has("menu") {
		return m, false
	}
	m.Lines = n.apart(m.Lines)
	return m, size(m) < math.MaxInt
}

// section is an id for one more section of an admin's own.
func (n *Nav) section(m saved.Menu) string {
	for i := 1; ; i++ {
		id := "own-" + strconv.Itoa(i)
		_, _, taken := find(&m.Lines, id)
		_, page := n.table.ByKey(id)
		if _, ours := n.declared[id]; !taken && !page && !ours {
			return id
		}
	}
}

// keep saves what was arranged, unless somebody saved another meanwhile.
func (n *Nav) keep(w http.ResponseWriter, r *http.Request, e editor, reset bool) error {
	m := e.menu
	if len(m.Out) == 0 && reflect.DeepEqual(m.Lines, starting(n.entries)) {
		m = saved.Menu{} // as it began, so it stays the app's: a new page goes where the app puts it
	}
	err := n.replace(r.Context(), e.was, m)
	switch {
	case errors.Is(err, ErrChanged) && reset:
		return components.Reply(w, r).Fail(err).Else(n.to.Show)
	case errors.Is(err, ErrChanged):
		e.err = err
		return n.edit(w, r, e)
	case err != nil:
		return err
	}
	to := n.to.Show
	if !actions.Allowed(r.Context(), to) { // who may arrange the menu, and not open its page
		to = n.to.Edit
	}
	return components.Reply(w, r).Success(savedText).Go(to)
}

// replace writes m in place of the menu with the mark was, and of no other. One
// save waits for another here, so that none goes between the look and the write.
func (n *Nav) replace(ctx context.Context, was string, m saved.Menu) error {
	n.saving.Lock()
	defer n.saving.Unlock()
	now, err := mark(n.cfg.NavMenu())
	if err != nil {
		return err
	}
	if now != was {
		return ErrChanged
	}
	return n.write(ctx, m)
}

// rename reads the names of the open section, when it is an admin's own, and is
// false when one of them is refused.
func (n *Nav) rename(r *http.Request, e *editor) bool {
	in, at, ok := find(&e.menu.Lines, e.open)
	if !ok || !n.ours((*in)[at]) || !r.PostForm.Has("names") { // the panel's own mark
		return true
	}
	l := &(*in)[at]
	e.names = n.nameForm(r.Context(), *l)
	valid := e.names.Submit(r.Context(), r)
	names := map[string]string{} // with those in a language that isn't offered now
	maps.Copy(names, l.Names)
	for _, in := range languages(r.Context()) {
		if s := strings.TrimSpace(r.PostForm.Get(nameField(in))); s != "" {
			names[in.Code] = s
		} else {
			delete(names, in.Code)
		}
	}
	if l.Names = names; len(names) == 0 {
		l.Names = nil
	}
	return valid
}

// ours reports whether the line is a section that an admin made, or named: one
// of the app's own may have had its name from an admin while a release was without
// it.
func (n *Nav) ours(l saved.Line) bool {
	d, declared := n.declared[l.Section]
	return l.Page == "" && (!declared || !d.section || len(l.Names) > 0)
}

// nameForm has a field for a section's name in each language that the app
// offers.
func (n *Nav) nameForm(ctx context.Context, l saved.Line) *forms.Form {
	f := forms.New()
	for _, in := range languages(ctx) {
		f.Text(nameField(in)).Label(i18n.With(nameLabel, in.NativeName)).Is(rule.MaxLen(mostLetters)).Set(l.Names[in.Code])
	}
	return f
}

func languages(ctx context.Context) []i18n.Locale {
	if tr := i18n.FromContext(ctx); tr != nil {
		return tr.Offered()
	}
	return []i18n.Locale{i18n.Code(ctx)}
}

func nameField(in i18n.Locale) string {
	return "name_" + strings.ReplaceAll(strings.ToLower(in.Code), "-", "_")
}

// answer writes a page of the app's around body.
func (n *Nav) answer(w http.ResponseWriter, r *http.Request, status int, title i18n.Ter, body templ.Component) error {
	var b bytes.Buffer // whole, or the error's own answer
	if err := n.page(r, title, body).Render(r.Context(), &b); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err := b.WriteTo(w)
	return err
}

func (n *Nav) edit(w http.ResponseWriter, r *http.Request, e editor) error {
	text, err := e.menu.MarshalText()
	if err != nil {
		return err
	}
	ctx := r.Context()
	p := page{
		save: n.to.Save, back: n.to.Show, menu: string(text), was: e.was, open: e.open, focus: e.focus, err: e.err,
		rows: n.rows(e.menu.Lines, e), fresh: n.rows(n.fresh(e.menu), e), others: n.others(ctx, e.menu),
	}
	if l, ok := n.opened(e); ok {
		p.panel = n.panel(ctx, e, l)
	}
	p.refocus()
	status := http.StatusOK
	if e.err != nil || e.wrong {
		status = http.StatusUnprocessableEntity
	}
	return n.answer(w, r, status, editTitle, editing(p))
}

// opened is the line whose panel is open, which may be a new page.
func (n *Nav) opened(e editor) (saved.Line, bool) {
	if in, at, ok := find(&e.menu.Lines, e.open); ok {
		return (*in)[at], true
	}
	for _, l := range n.fresh(e.menu) {
		if l.Page == e.open {
			return l, true
		}
	}
	return saved.Line{}, false
}

// page is the editor as it is drawn.
type page struct {
	save, back             handlers.Link
	menu, was, open, focus string
	err                    error
	rows, fresh            []row
	others                 *forms.Form
	panel                  *panel
}

// row is a line as the two pages draw it.
type row struct {
	id          string
	label       i18n.Ter
	icon        *icons.IconSpec
	gone        bool // no page of this release
	fresh       bool // in "New", where nothing has an order
	first, last bool
	section     bool
	rows        []row
}

// panel is what can be changed of the open line.
type panel struct {
	row
	names  *forms.Form
	into   *forms.Form
	find   *forms.Form
	icons  []choice
	more   int // icons that were found and don't show
	chosen bool
}

type choice struct {
	name   string
	icon   icons.IconSpec
	chosen bool
}

func (n *Nav) rows(lines []saved.Line, e editor) []row {
	out := make([]row, 0, len(lines))
	for i, l := range lines {
		_, _, placed := find(&e.menu.Lines, l.ID())
		out = append(out, row{id: l.ID(), label: n.title(l), icon: n.icon(l), section: l.Page == "", first: i == 0, last: i == len(lines)-1,
			fresh: !placed, rows: n.rows(l.Lines, e)})
		if l.Page != "" {
			_, there := n.leads(l.Page)
			out[i].gone = !there
		}
	}
	return out
}

// title is a line's label, and words for a section that has no name yet.
func (n *Nav) title(l saved.Line) i18n.Ter {
	if n.ours(l) && len(l.Names) == 0 {
		return unnamed
	}
	return n.label(l)
}

// others is the choice of the pages that could be in the menu and aren't. It is
// nil when all of them are.
func (n *Nav) others(ctx context.Context, m saved.Menu) *forms.Form {
	placed := map[string]bool{}
	every(m.Lines, func(l saved.Line) { placed[l.Page] = true })
	for _, l := range n.fresh(m) {
		placed[l.ID()] = true // it has a line of its own in "New"
	}
	var all []option.SelectOption
	for _, rt := range n.table.Routes() {
		if inMenu(rt) && !placed[rt.Key] {
			all = append(all, option.Static(rt.Key, n.label(saved.Line{Page: rt.Key}).T(ctx)))
		}
	}
	if len(all) == 0 {
		return nil
	}
	slices.SortStableFunc(all, func(a, b option.SelectOption) int { return strings.Compare(a.Label().T(ctx), b.Label().T(ctx)) })
	f := forms.New()
	f.Text("page").Label(pageLabel).Options(all...)
	return f
}

func (n *Nav) panel(ctx context.Context, e editor, l saved.Line) *panel {
	p := &panel{row: n.rows([]saved.Line{l}, e)[0], into: forms.New(), find: forms.New(), chosen: l.Icon != ""}
	if n.ours(l) {
		if p.names = e.names; p.names == nil {
			p.names = n.nameForm(ctx, l)
		}
	}
	// Each section but this one and those in it, under the names of those around it.
	sections := []option.SelectOption{option.Static("", topLabel.T(ctx))}
	in := ""
	var walk func(lines []saved.Line, around string)
	walk = func(lines []saved.Line, around string) {
		for _, s := range lines {
			if s.ID() == l.ID() || s.Page != "" {
				continue
			}
			name := around + n.title(s).T(ctx)
			sections = append(sections, option.Static(s.Section, name))
			for _, held := range s.Lines {
				if held.ID() == l.ID() {
					in = s.Section
				}
			}
			walk(s.Lines, name+" / ")
		}
	}
	walk(e.menu.Lines, "")
	p.into.Text("into").Label(intoLabel).Options(sections...).Set(in)
	p.find.Text("find").Label(findLabel).Help(findHelp).Set(e.find)

	names := usual
	if e.find != "" {
		like := strings.Join(strings.Fields(strings.ToLower(e.find)), "-")
		names = slices.DeleteFunc(n.iconNames(), func(name string) bool { return !strings.Contains(name, like) })
	}
	p.more = max(0, len(names)-mostIcons)
	for _, name := range names[:len(names)-p.more] {
		if i, ok := n.named(name); ok {
			p.icons = append(p.icons, choice{name, i, name == l.Icon})
		}
	}
	return p
}

// refocus finds the button that has the focus once the page is there: the one
// that was pressed, or its neighbour when it can't be pressed any more.
func (p *page) refocus() {
	do, id, _ := strings.Cut(p.focus, ":")
	var find func([]row)
	find = func(rows []row) {
		for _, r := range rows {
			if r.id == id && (r.first && do == "up" || r.last && do == "down") {
				p.focus = map[string]string{"up": "down:", "down": "up:"}[do] + id
				if r.first && r.last {
					p.focus = "open:" + id
				}
			}
			find(r.rows)
		}
	}
	find(p.rows)
}

// pressed are the attributes of a button that asks for do.
func pressed(p page, do string) templ.Attributes {
	a := templ.Attributes{"name": "do", "value": do}
	if do == p.focus {
		a["autofocus"] = true
	}
	return a
}

// focused gives a field the focus, where it stands for what was pressed.
func focused(p page, on string) templ.Attributes {
	if p.focus == on {
		return templ.Attributes{"autofocus": true}
	}
	return nil
}

func expanded(open bool) templ.Attributes {
	return templ.Attributes{"aria-expanded": strconv.FormatBool(open)}
}

func taken(c choice) templ.Attributes {
	return templ.Attributes{"title": c.name, "aria-pressed": strconv.FormatBool(c.chosen)}
}

func numbered(f *forms.Form) iter.Seq2[int, forms.Control] {
	return func(yield func(int, forms.Control) bool) {
		i := 0
		for c := range f.Controls() {
			if !yield(i, c) {
				return
			}
			i++
		}
	}
}
