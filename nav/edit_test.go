package nav_test

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/handlers"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui/icons"
	"github.com/epistemer/ui/internal/testtext"
	"github.com/epistemer/ui/nav"
	"github.com/epistemer/ui/nav/internal/toys"
	"github.com/epistemer/ui/nav/saved"
	"github.com/epistemer/ui/uitest"
)

// before is a menu that an admin saved with the release before: Gift cards
// was there then, and Stock wasn't.
func before() saved.Menu {
	return saved.Menu{Lines: []saved.Line{
		{Section: "own-1", Names: map[string]string{"en": "Every day"}, Icon: "sun", Lines: []saved.Line{
			{Page: "orders.list", Icon: "package"},
			{Page: "gifts.list"},
			{Section: toys.Delivery.K(), Lines: []saved.Line{{Page: "returns.list"}, {Page: "payouts.list"}}},
		}},
		{Page: "home", Icon: "no-such-icon"},
		{Page: "toys.list"},
		{Page: "carriers.list"},
	}, Out: []string{"staff.list"}}
}

func TestASavedMenuMeetsARelease(t *testing.T) {
	s := open(t)
	s.Settings.Menu = before()
	page := s.get("/shop/carriers")
	// Gift cards is gone, Stock is new, and Staff was taken out.
	want(t, drawn(page), `
[Every day]
  Orders
  [Delivery]
    Returned orders
    Payouts
Home
Toys
Carriers *
[New]
  Stock`)
	uitest.CheckIDs(t, page)
	has := func(i icons.IconSpec) bool { return strings.Contains(page, shapes(t, i)) }
	if !has(icons.Sun()) || !has(icons.Package()) {
		t.Error("the icons that were chosen aren't there")
	}
	if !has(icons.House()) || !has(icons.Truck()) {
		t.Error("the app's own icons are gone: one where a name isn't known any more, and one where none was chosen")
	}
	// Permissions hold as in the app's own menu.
	s.guard.Granted = nil
	if got := drawn(s.get("/shop/carriers")); strings.Contains(got, "Payouts") {
		t.Errorf("a refused page is there:\n%s", got)
	}
	// And the first menu comes back.
	s.Settings.Menu = saved.Menu{}
	if got := drawn(s.get("/shop/")); !strings.HasPrefix(got, "Home *\n[Sales]") || strings.Contains(got, "New") {
		t.Errorf("the first menu:\n%s", got)
	}
}

// shapes are what an icon draws, which is its own.
func shapes(t *testing.T, i icons.IconSpec) string {
	t.Helper()
	var b strings.Builder
	if err := i.Render(t.Context(), &b); err != nil {
		t.Fatal(err)
	}
	return b.String()[strings.Index(b.String(), ">")+1:]
}

func TestASectionInTheViewersLanguage(t *testing.T) {
	s := open(t)
	m := before()
	m.Lines[0].Names["ar"] = testtext.Arabic("Every day")
	s.Settings.Menu = m
	if got := drawn(s.get("/shop/", "Accept-Language", "ar")); !strings.HasPrefix(got, "["+testtext.Arabic("Every day")+"]") {
		t.Errorf("in Arabic:\n%s", got)
	}
	// One that has no name in it has the app's own language's.
	delete(m.Lines[0].Names, "ar")
	if got := drawn(s.get("/shop/", "Accept-Language", "ar")); !strings.HasPrefix(got, "[Every day]") {
		t.Errorf("with no Arabic name:\n%s", got)
	}
}

// admin is somebody at the editor whose browser has no script: each press sends
// the form, and the answer is a page.
type admin struct {
	*shop
	page string
	code int
}

var (
	formOf  = regexp.MustCompile(`(?s)<form id="ui-nav-editor".*?</form>`)
	inputs  = regexp.MustCompile(`<input [^>]*>`)
	selects = regexp.MustCompile(`(?s)<select [^>]*name="([^"]*)"[^>]*>(.*?)</select>`)
	chosen  = regexp.MustCompile(`<option value="([^"]*)" selected`)
	attr    = regexp.MustCompile(` ([a-z-]+)="([^"]*)"`)
	button  = regexp.MustCompile(`<button [^>]*>`)
)

func attrs(tag string) map[string]string {
	out := map[string]string{}
	for _, m := range attr.FindAllStringSubmatch(tag, -1) {
		out[m[1]] = html.UnescapeString(m[2])
	}
	return out
}

func (s *shop) edit() *admin {
	s.t.Helper()
	return &admin{shop: s, page: s.get("/shop/menu/edit"), code: http.StatusOK}
}

// form is what the editor's fields hold.
func (a *admin) form() url.Values {
	form, v := formOf.FindString(a.page), url.Values{}
	for _, tag := range inputs.FindAllString(form, -1) {
		v.Set(attrs(tag)["name"], attrs(tag)["value"])
	}
	for _, m := range selects.FindAllStringSubmatch(form, -1) {
		v.Set(m[1], "")
		if c := chosen.FindStringSubmatch(m[2]); c != nil {
			v.Set(m[1], html.UnescapeString(c[1]))
		}
	}
	return v
}

// press sends the form with the button that asks for do, after typing in more.
func (a *admin) press(do string, more ...string) {
	a.t.Helper()
	form := formOf.FindString(a.page)
	if form == "" {
		a.t.Fatalf("no editor to press %s in:\n%s", do, a.page)
	}
	v := a.form()
	there := slices.ContainsFunc(button.FindAllString(form, -1), func(tag string) bool {
		return attrs(tag)["value"] == do && !strings.Contains(tag, " disabled")
	})
	if !there {
		a.t.Fatalf("no button for %s", do)
	}
	v.Set("do", do)
	for i := 0; i < len(more); i += 2 {
		if !v.Has(more[i]) {
			a.t.Fatalf("no field %s to fill at %s", more[i], do)
		}
		v.Set(more[i], more[i+1])
	}
	w := a.post(toys.MenuSave(), v)
	a.code, a.page = w.Code, w.Body.String()
	if a.code == http.StatusSeeOther {
		a.page = a.get(w.Header().Get("Location"), "Cookie", strings.Split(w.Header().Get("Set-Cookie"), ";")[0])
	} else {
		uitest.CheckIDs(a.t, a.page)
		uitest.CheckNames(a.t, a.page)
	}
}

// focus is what the button or field with the focus is called in the form.
func (a *admin) focus() string {
	form := formOf.FindString(a.page)
	for _, tag := range append(button.FindAllString(form, -1), inputs.FindAllString(form, -1)...) {
		if strings.Contains(tag, " autofocus") {
			if do := attrs(tag); do["name"] == "do" {
				return do["value"]
			} else {
				return do["name"]
			}
		}
	}
	return ""
}

// menu is what stands in the editor, as an admin reads it.
func (a *admin) menu() string {
	a.t.Helper()
	var b strings.Builder
	depth := -1
	for _, m := range regexp.MustCompile(`(?s)<(/?)ol|<span class="ui-nav-edit-name">(.*?)</span>\s*(?:<button|</div>)`).FindAllStringSubmatch(a.page, -1) {
		switch {
		case strings.HasPrefix(m[0], "<ol"):
			depth++
		case m[1] == "/":
			depth--
		default:
			name := html.UnescapeString(strings.Join(strings.Fields(tags.ReplaceAllString(m[2], " ")), " "))
			b.WriteString(strings.Repeat("  ", depth) + name + "\n")
		}
	}
	return b.String()
}

func TestArrangingWithNoScript(t *testing.T) {
	s := open(t)
	a := s.edit()
	want(t, a.menu(), `
Home
Sales
  Orders
  Delivery
    Returned orders
    Carriers
  Payouts
Shop
  Toys
  Stock
  Staff`)
	first := drawn(s.get("/shop/"))

	// Up and down, with the focus on the button that was pressed, or on the other
	// one where it can't go on.
	a.press("up:" + toys.Shop.K())
	if got := a.focus(); got != "up:"+toys.Shop.K() {
		t.Errorf("the focus is at %q", got)
	}
	a.press("up:" + toys.Shop.K())
	if got := a.focus(); got != "down:"+toys.Shop.K() {
		t.Errorf("at the top, the focus is at %q", got)
	}
	a.press("down:toys.list")

	// A page into another section, and a section into a section.
	a.press("open:stock.list")
	a.press("into:stock.list", "into", toys.Delivery.K())
	a.press("open:" + toys.Delivery.K())
	a.press("into:"+toys.Delivery.K(), "into", toys.Shop.K())

	// A section of one's own, with an icon that was looked for.
	a.press("section")
	if a.focus() != "name_en" {
		t.Errorf("a new section's name hasn't the focus: %q", a.focus())
	}
	a.press("find", "name_en", "Every day", "name_ar", testtext.Arabic("Every day"), "find", "Truck")
	a.press("icon:truck")
	a.press("open:home")
	a.press("into:home", "into", "own-1")

	// Out of the menu: a page, and a section, which leaves what it holds.
	a.press("open:staff.list")
	a.press("out:staff.list")
	a.press("open:" + toys.Sales.K())
	a.press("out:" + toys.Sales.K())

	// A page that the app's menu never had.
	a.press("page", "page", "menu.show")
	want(t, a.menu(), `
Shop
  Toys
  Delivery
    Returned orders
    Carriers
    Stock
Orders
Payouts
Every day
  Home
Side menu`)
	if got := drawn(s.get("/shop/")); got != first || !s.Settings.Menu.IsZero() {
		t.Fatalf("it changed before it was saved:\n%s", got)
	}

	a.press("save")
	if a.code != http.StatusSeeOther || !strings.Contains(a.page, "The side menu was saved") {
		t.Fatalf("saved: %d\n%s", a.code, a.page)
	}
	want(t, drawn(s.get("/shop/stock")), `
[Shop]
  Toys
  [Delivery]
    Returned orders
    Carriers
    Stock *
Orders
Payouts
[Every day]
  Home
Side menu`)
	if got := s.Settings.Menu; !reflect.DeepEqual(got.Out, []string{"staff.list"}) || got.Lines[3].Icon != "truck" || got.Lines[3].Names["ar"] != testtext.Arabic("Every day") {
		t.Errorf("saved %+v", got)
	}
}

// Saved as it began, the menu stays the app's: a page of the next release
// stands where the app puts it, and not in "New".
func TestNothingArranged(t *testing.T) {
	was := toys.Menu
	toys.Menu = append(slices.Clone(was), nav.Section(toys.InStock)) // one that holds nothing yet
	defer func() { toys.Menu = was }()
	s := open(t)
	a := s.edit()
	a.press("down:home")
	a.press("up:home")
	a.press("save")
	if !s.Settings.Menu.IsZero() {
		t.Errorf("saved %+v", s.Settings.Menu)
	}
}

// An app may leave its whole menu to its admins.
func TestFromAnEmptyMenu(t *testing.T) {
	was := toys.Menu
	toys.Menu = nil
	defer func() { toys.Menu = was }()
	s := open(t)
	if got := drawn(s.get("/shop/")); got != "" {
		t.Errorf("starts with\n%s", got)
	}
	a := s.edit()
	a.press("section")
	a.press("page", "name_en", "Every day", "page", "orders.list")
	a.press("into:orders.list", "into", "own-1")
	a.press("save")
	want(t, drawn(s.get("/shop/")), `
[Every day]
  Orders`)
}

func TestNewPagesInTheEditor(t *testing.T) {
	s := open(t)
	s.Settings.Menu = before()
	a := s.edit()
	want(t, a.menu(), `
Every day
  Orders
  gifts.list This version doesn't have it
  Delivery
    Returned orders
    Payouts
Home
Toys
Carriers
New
  Stock`)
	a.press("open:stock.list")
	if strings.Contains(a.page, `value="icon:`) {
		t.Error("an icon is offered for a page that has no line to keep it in")
	}
	a.press("into:stock.list", "into", "own-1")
	a.press("open:gifts.list")
	a.press("out:gifts.list")
	a.press("save")
	want(t, drawn(s.get("/shop/stock")), `
[Every day]
  Orders
  [Delivery]
    Returned orders
    Payouts
  Stock *
Home
Toys
Carriers`)

	// Taken out of "New" it doesn't come back there, and can be added again.
	s.Settings.Menu = before()
	a = s.edit()
	a.press("open:stock.list")
	a.press("out:stock.list")
	if got := a.menu(); strings.Contains(got, "Stock") || strings.Contains(got, "New") {
		t.Errorf("taken out:\n%s", got)
	}
	a.press("page", "page", "stock.list")
	if got := a.menu(); !strings.HasSuffix(got, "Carriers\nStock\n") {
		t.Errorf("added again:\n%s", got)
	}
}

// Every line is in the editor, also one that the admin may not open, so that a
// save doesn't drop it for those who may.
func TestTheEditorKeepsWhatItsAdminMayNotOpen(t *testing.T) {
	s := open(t)
	s.Settings.Menu = before()
	s.guard.Granted = nil
	a := s.edit()
	if !strings.Contains(a.menu(), "Payouts") {
		t.Fatalf("no Payouts in:\n%s", a.menu())
	}
	a.press("down:home")
	a.press("save")
	if got := drawn(s.get("/shop/")); strings.Contains(got, "Payouts") {
		t.Errorf("the admin sees what they may not open:\n%s", got)
	}
	s.guard.Granted = map[handlers.Perm]bool{toys.SeePayouts: true}
	if got := drawn(s.get("/shop/")); !strings.Contains(got, "Payouts") {
		t.Errorf("the save dropped Payouts:\n%s", got)
	}
}

// A save leads to the menu's page, and back to the editor for an admin who may not open that one.
func TestASaveLeadsWhereItsAdminMayGo(t *testing.T) {
	s := open(t)
	for refused, want := range map[string]handlers.Link{"": toys.MenuShow(), "menu.show": toys.MenuEdit()} {
		s.Settings.Menu, s.Refused = saved.Menu{}, refused
		a := s.edit()
		if strings.Contains(a.page, `href="`+toys.MenuShow().URL()+`"`) != (refused == "") {
			t.Errorf("%q refused: the editor's way back", refused)
		}
		a.press("down:home")
		form := a.form()
		form.Set("do", "save")
		w := a.post(toys.MenuSave(), form)
		if got := w.Header().Get("Location"); w.Code != http.StatusSeeOther || got != want.URL() {
			t.Errorf("%q refused: a save answers %d and leads to %q", refused, w.Code, got)
		}
		if s.Settings.Menu.IsZero() {
			t.Errorf("%q refused: nothing is saved", refused)
		}
	}
}

func TestTwoAdmins(t *testing.T) {
	s := open(t)
	one, two := s.edit(), s.edit()
	one.press("down:home")
	one.press("save")
	two.press("open:toys.list")
	two.press("out:toys.list")
	two.press("save")
	if two.code != http.StatusUnprocessableEntity || !strings.Contains(two.page, "somebody else saved the menu meanwhile") {
		t.Errorf("the second save: %d", two.code)
	}
	if strings.Contains(two.menu(), "Toys") {
		t.Error("what the second one arranged is lost")
	}
	if got := drawn(s.get("/shop/")); !strings.Contains(got, "Toys") {
		t.Errorf("the second one's menu was saved:\n%s", got)
	}

	// At the same moment: one of them is told.
	s.Settings.Menu = saved.Menu{}
	admins := []*admin{s.edit(), s.edit(), s.edit(), s.edit()}
	for i, a := range admins {
		a.press([]string{"down:home", "down:toys.list", "down:orders.list", "down:returns.list"}[i])
	}
	var all sync.WaitGroup
	for _, a := range admins {
		form := a.form()
		form.Set("do", "save")
		all.Go(func() { a.code = a.post(toys.MenuSave(), form).Code })
	}
	all.Wait()
	done := 0
	for _, a := range admins {
		if a.code == http.StatusSeeOther {
			done++
		}
	}
	if done != 1 {
		t.Errorf("%d of four saves at once were taken, want 1", done)
	}
}

func TestBackToTheFirstMenu(t *testing.T) {
	s := open(t)
	if page := s.get("/shop/menu"); strings.Contains(page, "Back to the first menu") || !strings.Contains(page, "Nobody has changed it") {
		t.Error("the first menu can be gone back to")
	}
	s.Settings.Menu = before()
	page := s.get("/shop/menu")
	tag := regexp.MustCompile(`<button[^>]*do=reset[^>]*>`).FindString(page)
	to, err := url.Parse(attrs(tag)["formaction"])
	if err != nil || to.Path != toys.MenuSave().URL() {
		t.Fatalf("no way back in %s", tag)
	}
	if !strings.Contains(tag, "data-ui-confirm") {
		t.Errorf("it doesn't ask first: %s", tag)
	}
	old := to.Query()
	// Not over a menu that was saved since.
	s.Settings.Menu.Out = nil
	if w := s.post(toys.MenuSave(), old, "HX-Request", "true"); w.Code != http.StatusUnprocessableEntity || s.Settings.Menu.IsZero() {
		t.Errorf("over another menu: %d", w.Code)
	}
	s.Settings.Menu = before()
	if w := s.post(toys.MenuSave(), old); w.Code != http.StatusSeeOther || !s.Settings.Menu.IsZero() {
		t.Errorf("%d, and the menu is %+v", w.Code, s.Settings.Menu)
	}
}

func TestNamesOfASection(t *testing.T) {
	s := open(t)
	a := s.edit()
	a.press("section")
	a.press("save")
	if a.code != http.StatusUnprocessableEntity || !strings.Contains(a.page, "give this section a name") || a.focus() != "name_en" {
		t.Errorf("a section without a name: %d, the focus at %q", a.code, a.focus())
	}
	long := strings.Repeat("x", 61)
	a.press("save", "name_en", long)
	if a.code != http.StatusUnprocessableEntity || !strings.Contains(a.page, long) || !strings.Contains(a.page, "ui-field-error") {
		t.Errorf("a name of 61 letters: %d", a.code)
	}
	if !s.Settings.Menu.IsZero() {
		t.Fatal("a refused menu was saved")
	}
	// A section that goes needs no good name.
	gone := *a
	if gone.press("out:own-1", "name_en", long); gone.code != http.StatusOK || strings.Contains(gone.menu(), long) {
		t.Errorf("taking it away: %d\n%s", gone.code, gone.menu())
	}
	a.press("open:home", "name_en", "Later")
	a.press("save")
	if got := s.Settings.Menu.Lines; a.code != http.StatusSeeOther || got[len(got)-1].Names["en"] != "Later" {
		t.Errorf("%d, saved %+v", a.code, got)
	}
}

func TestIconsToChoose(t *testing.T) {
	a := open(t).edit()
	a.press("open:home")
	count := func() int { return strings.Count(a.page, `value="icon:`) }
	if n := count(); n == 0 || n > 48 {
		t.Errorf("%d icons before one is looked for", n)
	}
	a.press("enter", "find", "arrow") // Enter in the field
	if n := count(); n != 48 || !strings.Contains(a.page, " more: type more of the name") || a.focus() != "find" {
		t.Errorf("%d icons named arrow, the focus at %q", n, a.focus())
	}
	a.press("find", "find", "no such thing")
	if count() != 0 || !strings.Contains(a.page, "No icon has that in its name") {
		t.Error("an icon was found for no such thing")
	}
	a.press("find", "find", "map pin house")
	a.press("icon:map-pin-house")
	a.press("icon:")
	if strings.Contains(formOf.FindString(a.page), `icon&#34;:`) {
		t.Error("the app's own icon didn't come back")
	}
}

// A request that no editor sent changes nothing, whatever is in it.
func TestRequestsThatNoEditorSent(t *testing.T) {
	s := open(t)
	menu := `{"lines":[{"page":"home"},{"section":"own-1","names":{"en":"A"},"lines":[{"section":"own-2","names":{"en":"B"}}]}]}`
	for name, c := range map[string]struct {
		form url.Values
		code int
	}{
		"nothing":        {url.Values{}, http.StatusBadRequest},
		"no menu at all": {url.Values{"do": {"save"}}, http.StatusBadRequest},
		"no menu":        {url.Values{"do": {"save"}, "menu": {"x"}}, http.StatusBadRequest},
		"a page twice":   {url.Values{"do": {"save"}, "menu": {`{"lines":[{"page":"home"},{"page":"home"}]}`}}, http.StatusBadRequest},
		"no mark":        {url.Values{"do": {"save"}, "menu": {menu}}, http.StatusUnprocessableEntity},
	} {
		if w := s.post(toys.MenuSave(), c.form); w.Code != c.code || !s.Settings.Menu.IsZero() {
			t.Errorf("%s: %d, want %d; the menu is %+v", name, w.Code, c.code, s.Settings.Menu)
		}
	}
	// Over a menu that is there: back, with a word about it.
	s.Settings.Menu = before()
	if w := s.post(toys.MenuSave(), url.Values{"do": {"reset"}}); w.Code != http.StatusSeeOther || !reflect.DeepEqual(s.Settings.Menu, before()) {
		t.Errorf("reset with no mark: %d, and the menu is %+v", w.Code, s.Settings.Menu)
	}
	for do, form := range map[string]url.Values{
		"a section into itself":         {"do": {"into:own-1"}, "into": {"own-2"}},
		"into a page":                   {"do": {"into:own-1"}, "into": {"home"}},
		"into no section":               {"do": {"into:home"}, "into": {"nothing"}},
		"a page that a menu can't hold": {"do": {"page"}, "page": {"toys.view"}},
		"a POST":                        {"do": {"into:menu.visit"}, "into": {""}},
		"up from the top":               {"do": {"up:home"}},
		"an icon that there isn't":      {"do": {"icon:nothing"}, "open": {"home"}},
		"no press that there is":        {"do": {"dance"}},
	} {
		form.Set("menu", menu)
		w := s.post(toys.MenuSave(), form)
		if got := attrs(regexp.MustCompile(`<input[^>]*name="menu"[^>]*>`).FindString(w.Body.String()))["value"]; w.Code != http.StatusOK || got != menu {
			t.Errorf("%s: %d, and the menu is %s", do, w.Code, got)
		}
	}
}

func TestASaveThatFails(t *testing.T) {
	s := open(t)
	s.Settings.Err = errors.New("no disk")
	a := s.edit()
	a.press("down:home")
	form := a.form()
	form.Set("do", "save")
	if w := s.post(toys.MenuSave(), form); w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "<html") || !s.Settings.Menu.IsZero() {
		t.Errorf("%d\n%s", w.Code, w.Body)
	}
	// Once there is a disk the same press saves it.
	s.Settings.Err = nil
	if w := s.post(toys.MenuSave(), form); w.Code != http.StatusSeeOther || s.Settings.Menu.IsZero() {
		t.Errorf("again: %d", w.Code)
	}
	// So with the menu that the app starts with: the admin's stays until it is written.
	s.Settings.Err = errors.New("no disk")
	form = s.edit().form()
	form.Set("do", "reset")
	if w := s.post(toys.MenuSave(), form); w.Code != http.StatusInternalServerError || s.Settings.Menu.IsZero() {
		t.Errorf("back to the first menu: %d", w.Code)
	}
}

// What is sent can't leave everybody without a menu, whoever sends it.
func TestNobodyIsLeftWithoutAMenu(t *testing.T) {
	s := open(t)
	was := attrs(regexp.MustCompile(`<input[^>]*name="was"[^>]*>`).FindString(s.edit().page))["value"]
	nested := `{"page":"home"}`
	for i := range 900 {
		nested = fmt.Sprintf(`{"section":"%d","names":{"en":"a"},"lines":[%s]}`, i, nested)
	}
	for name, lines := range map[string]string{
		"a name of spaces":           `{"section":"own-1","names":{"en":"   "}}`,
		"a key of spaces":            `{"section":"   ","names":{"en":"A"}}`,
		"900 sections in each other": nested,
	} {
		w := s.post(toys.MenuSave(), url.Values{"do": {"save"}, "was": {was}, "menu": {`{"lines":[` + lines + `]}`}})
		if w.Code != http.StatusBadRequest || !s.Settings.Menu.IsZero() {
			t.Errorf("%s: %d, and the menu is %+v", name, w.Code, s.Settings.Menu)
		}
	}
	// A name of spaces that an app's own store gave back is none.
	s.Settings.Menu = saved.Menu{Lines: []saved.Line{{Section: "own-1", Names: map[string]string{"en": " "}, Lines: []saved.Line{{Page: "home"}}}}}
	if got := drawn(s.get("/shop/")); !strings.HasPrefix(got, "[own-1]") {
		t.Errorf("a section with a name of spaces:\n%s", got)
	}
}

// A section with a page's key doesn't stand in that page's way: not in what is sent, nor in
// what was kept before a release brought the page, and not for a page that the app's own menu
// hasn't got.
func TestASectionWithAPagesKey(t *testing.T) {
	menu := saved.Menu{Lines: []saved.Line{
		{Section: "home", Names: map[string]string{"en": "A"}, Lines: []saved.Line{{Page: "orders.list"}, {Section: "menu.show", Names: map[string]string{"en": "B"}}}},
		{Section: "own-1", Names: map[string]string{"en": "C"}},
	}}
	s := open(t)
	s.Settings.Menu = menu
	if got := drawn(s.get("/shop/stock")); !strings.Contains(got, "[New]\n  Home") {
		t.Errorf("no Home in:\n%s", got)
	}
	a := s.edit()
	if s.Settings.Menu.Lines[0].Section != "home" || s.Settings.Menu.Lines[0].Lines[1].Section != "menu.show" {
		t.Errorf("opening the editor changed the setting: %+v", s.Settings.Menu)
	}
	if got := strings.Count(a.page, `value="open:home"`); got != 1 {
		t.Errorf("%d lines answer to home, want the page alone", got)
	}
	a.press("open:home")
	a.press("into:home", "into", "own-1")
	a.press("page", "page", "menu.show")
	a.press("open:own-2")
	a.press("out:own-2")
	a.press("save")
	if a.code != http.StatusSeeOther {
		t.Fatalf("%d\n%s", a.code, a.page)
	}
	got := drawn(s.get("/shop/stock"))
	if got, _, _ = strings.Cut(got, "[New]"); got != "Orders\n[C]\n  Home\nSide menu\n" {
		t.Errorf("arranged:\n%s", got)
	}

	// The same as it is sent by hand.
	s = open(t)
	text, err := menu.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	form := s.edit().form()
	form.Set("menu", string(text))
	form.Set("do", "save")
	if w := s.post(toys.MenuSave(), form); w.Code != http.StatusSeeOther || s.Settings.Menu.Lines[0].Section != "own-2" || s.Settings.Menu.Lines[0].Lines[1].Section != "own-3" {
		t.Errorf("%d, saved %+v", w.Code, s.Settings.Menu)
	}
}

// Whatever a press is refused for, the page holds a menu that the next one can send.
func TestTheEditorHoldsAMenuThatItCanRead(t *testing.T) {
	// A menu with room for a few letters more, a section without a name, and another.
	full := func() *admin {
		s := open(t)
		a := s.edit()
		a.press("section")
		m := saved.Menu{Lines: []saved.Line{{Section: "own-1"}, {Section: "own-2", Names: map[string]string{"en": "B"}}}}
		for i := 3; ; i++ {
			more := saved.Menu{Lines: append(slices.Clone(m.Lines), saved.Line{Section: fmt.Sprintf("own-%d", i), Names: map[string]string{"en": strings.Repeat("x", 60), "de": strings.Repeat("x", 60)}})}
			if text, _ := more.MarshalText(); len(text) > 60_000-20 {
				break
			}
			m = more
		}
		text, _ := m.MarshalText()
		m.Lines[1].Names["fr"] = strings.Repeat("y", 60_000-20-len(text))
		text, err := m.MarshalText()
		if err != nil || len(text) > 60_000 {
			t.Fatalf("a menu of %d bytes, %v", len(text), err)
		}
		v := a.form()
		v.Set("menu", string(text))
		v.Del("names")
		v.Set("open", "")
		v.Set("do", "open:own-2")
		w := s.post(toys.MenuSave(), v)
		a.code, a.page = w.Code, w.Body.String()
		return a
	}
	for name, typed := range map[string]string{
		"a good name, and another section has none": strings.Repeat("n", 50),
		"a name that is too long":                   strings.Repeat("n", 90),
	} {
		a := full()
		a.press("save", "name_en", typed)
		if a.code != http.StatusUnprocessableEntity || !strings.Contains(a.page, "the menu has no room for that") || !strings.Contains(a.page, typed) {
			t.Errorf("%s: %d", name, a.code)
		}
		a.press("open:own-2", "name_en", "B")
		if a.code != http.StatusOK {
			t.Errorf("after %s the next press is %d", name, a.code)
		}
	}
}

// fullMenu has 60,000 bytes, which is all that the editor lets a menu have, and sections with the
// keys of pages, which the editor gives longer ones.
func fullMenu(t *testing.T) saved.Menu {
	t.Helper()
	m := saved.Menu{Lines: []saved.Line{
		{Section: "home", Names: map[string]string{"en": "A"}},
		{Section: "own-1", Names: map[string]string{"en": "B"}, Lines: []saved.Line{{Page: "orders.list"}}},
	}}
	text, err := m.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	m.Lines[1].Names["en"] += strings.Repeat("b", 60_000-len(text))
	if text, err = m.MarshalText(); err != nil || len(text) != 60_000 {
		t.Fatalf("%d bytes, %v", len(text), err)
	}
	return m
}

// A full menu that a release makes longer, by a page with a section's key, can still be arranged:
// it takes nothing more, and what is taken out makes room.
func TestAFullMenuAndANewPage(t *testing.T) {
	s := open(t)
	s.Settings.Menu = fullMenu(t)
	a := s.edit()
	held := a.form().Get("menu")
	if len(held) <= 60_000 {
		t.Fatalf("the menu has %d bytes in the editor, so this tests nothing", len(held))
	}
	a.press("down:own-2") // no longer than it was
	if a.code != http.StatusOK || a.form().Get("menu") == held || strings.Contains(a.page, "no room") {
		t.Fatalf("a move in a full menu: %d", a.code)
	}
	a.press("section")
	if a.code != http.StatusUnprocessableEntity || !strings.Contains(a.page, "no room") {
		t.Errorf("one more section in a full menu: %d", a.code)
	}
	a.press("save")
	if a.code != http.StatusUnprocessableEntity || !strings.Contains(a.page, "no room") || s.Settings.Menu.Lines[0].Section != "home" {
		t.Errorf("a save of more than 60,000 bytes: %d", a.code)
	}
	a.press("open:own-2")
	a.press("out:own-2")
	a.press("save")
	if a.code != http.StatusSeeOther || len(s.Settings.Menu.Lines) != 1 {
		t.Errorf("after one is taken out: %d, %d lines", a.code, len(s.Settings.Menu.Lines))
	}
}

// A menu that is sent by hand is refused when the editor couldn't hold it: JSON writes each < in
// six bytes, and what is sent needn't.
func TestAMenuThatGrowsAsItIsRead(t *testing.T) {
	s := open(t)
	form := s.edit().form()
	form.Set("menu", `{"lines":[{"section":"own-1","names":{"en":"`+strings.Repeat("<", 20_000)+`"}}]}`)
	form.Set("do", "section")
	if w := s.post(toys.MenuSave(), form); w.Code != http.StatusBadRequest {
		t.Errorf("%d", w.Code)
	}
}

// A new section's key is nobody else's, nor is a page's label a section's.
func TestASectionsOwnKey(t *testing.T) {
	db, cfg := database(t), &toys.Settings{}
	n := nav.New(db, handlers.NewTable(toys.Routes), []nav.Entry{nav.Section(adminsKey)}, cfg,
		func(context.Context) string { return "mona" }, nav.Endpoints{Bookmark: toys.MenuBookmark(), Visit: toys.MenuVisit()})
	if got := n.Section(saved.Menu{Lines: []saved.Line{{Section: "own-2"}}}); got != "own-3" {
		t.Errorf("the next section is %s, want own-3", got)
	}
	s := open(t)
	s.Settings.Menu = saved.Menu{Lines: []saved.Line{{Section: "orders.list", Lines: []saved.Line{{Page: "home"}}}}}
	if got := drawn(s.get("/shop/")); !strings.HasPrefix(got, "[orders.list]") {
		t.Errorf("a section with a page's key has its label:\n%s", got)
	}
}

// A page that fails to draw is an error, and not the first half of a page.
func TestAPageThatFails(t *testing.T) {
	s := open(t)
	s.PageErr = errors.New("no page")
	r := httptest.NewRequest("GET", "/shop/menu/edit", nil)
	w := httptest.NewRecorder()
	if s.ServeHTTP(w, r); w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "ui-nav-editor") {
		t.Errorf("%d\n%s", w.Code, w.Body)
	}
}

// A section can't be put deeper than a menu goes, and nothing else is lost.
func TestNoRoomForThat(t *testing.T) {
	s := open(t)
	inner := saved.Line{Section: "own-1", Names: map[string]string{"en": "1"}}
	for i := 2; i <= 16; i++ {
		inner = saved.Line{Section: fmt.Sprintf("own-%d", i), Names: map[string]string{"en": strconv.Itoa(i)}, Lines: []saved.Line{inner}}
	}
	s.Settings.Menu = saved.Menu{Lines: []saved.Line{inner, {Section: "own-17", Names: map[string]string{"en": "17"}, Lines: []saved.Line{{Page: "home"}}}}}
	a := s.edit()
	a.press("open:own-17")
	a.press("into:own-17", "into", "own-1")
	if a.code != http.StatusUnprocessableEntity || !strings.Contains(a.page, "the menu has no room for that") {
		t.Errorf("%d", a.code)
	}
	a.press("into:own-17", "into", "own-3")
	a.press("save")
	if a.code != http.StatusSeeOther || s.Settings.Menu.Lines[0].Section != "own-16" || len(s.Settings.Menu.Lines) != 1 {
		t.Errorf("%d, saved %+v", a.code, s.Settings.Menu)
	}
}

// A section of the app's that an admin named while a release was without it keeps
// that name, and the admin can take it off.
func TestANameOnASectionOfTheApps(t *testing.T) {
	s := open(t)
	s.Settings.Menu = saved.Menu{Lines: []saved.Line{{Section: toys.Sales.K(), Names: map[string]string{"en": "Tills"}, Lines: []saved.Line{{Page: "orders.list"}}}}}
	if got := drawn(s.get("/shop/orders")); !strings.HasPrefix(got, "[Tills]") {
		t.Errorf("its name:\n%s", got)
	}
	a := s.edit()
	a.press("open:" + toys.Sales.K())
	a.press("save", "name_en", "")
	if got := drawn(s.get("/shop/orders")); a.code != http.StatusSeeOther || !strings.HasPrefix(got, "[Sales]") {
		t.Errorf("%d, without it:\n%s", a.code, got)
	}
}

func TestArrangingIsAllOrNothing(t *testing.T) {
	db, table := database(t), handlers.NewTable(toys.Routes)
	who := func(context.Context) string { return "mona" }
	write := nav.Arrange(func(context.Context, saved.Menu) error { return nil })
	shell := nav.Page(func(_ *http.Request, _ i18n.Ter, body templ.Component) templ.Component { return body })
	all := nav.Endpoints{Bookmark: toys.MenuBookmark(), Visit: toys.MenuVisit(), Show: toys.MenuShow(), Edit: toys.MenuEdit(), Save: toys.MenuSave()}
	some := all
	some.Show = handlers.Link{}
	for name, do := range map[string]func(){
		"no page to show it on": func() { nav.New(db, table, nil, &toys.Settings{}, who, some, write, shell) },
		"nobody to keep it":     func() { nav.New(db, table, nil, &toys.Settings{}, who, all, shell) },
		"no shell":              func() { nav.New(db, table, nil, &toys.Settings{}, who, all, write) },
		"no endpoints": func() {
			nav.New(db, table, nil, &toys.Settings{}, who, nav.Endpoints{Bookmark: all.Bookmark, Visit: all.Visit}, write, shell)
		},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("the app starts")
				}
			}()
			do()
		})
	}
}

// Two presses are one request: what the first one answers has the menu that the
// second would be about.
func TestTheEditorSendsOnce(t *testing.T) {
	a := open(t).edit()
	form, _, _ := strings.Cut(formOf.FindString(a.page), ">")
	for name, want := range map[string]string{"hx-sync": "this:drop", "hx-disinherit": "hx-sync"} {
		if got := attrs(form)[name]; got != want {
			t.Errorf("the editor's %s is %q, want %q", name, got, want)
		}
	}
}
