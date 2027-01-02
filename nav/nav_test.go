package nav_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/epistemer/handlers"
	"github.com/epistemer/handlers/handlerstest"
	"github.com/epistemer/i18n"
	"github.com/epistemer/i18n/i18ntest"
	bolt "go.etcd.io/bbolt"

	"github.com/epistemer/ui/internal/testtext"
	"github.com/epistemer/ui/nav"
	"github.com/epistemer/ui/nav/internal/toys"
	"github.com/epistemer/ui/uitest"
)

// shop is the toy shop as a test uses it.
type shop struct {
	*toys.App
	t     *testing.T
	db    *bolt.DB
	tr    *i18n.Translator
	guard *handlerstest.Guard
	// arranged is an answer of the editor, for TestShots to look at.
	arranged string
}

func database(t *testing.T) *bolt.DB {
	t.Helper()
	db, err := bolt.Open(filepath.Join(t.TempDir(), "shop.db"), 0o600, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// open is the shop in English and in a language written right to left, for a
// viewer with all permissions.
func open(t *testing.T) *shop {
	t.Helper()
	tr := i18ntest.New(t, i18n.Locale{Code: "en", NativeName: "English"})
	if err := tr.CreateLocale(i18n.Locale{Code: "ar", NativeName: testtext.Arabic("Arabic"), RTL: true}); err != nil {
		t.Fatal(err)
	}
	s := &shop{t: t, db: database(t), tr: tr, guard: &handlerstest.Guard{Session: true, Granted: map[handlers.Perm]bool{toys.SeePayouts: true}}}
	app, err := toys.New(s.db, tr, s.guard)
	if err != nil {
		t.Fatal(err)
	}
	s.App = app
	return s
}

func (s *shop) get(path string, header ...string) string {
	s.t.Helper()
	r := httptest.NewRequest("GET", path, nil)
	for i := 0; i < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		s.t.Fatalf("GET %s: %d %s", path, w.Code, w.Body)
	}
	return w.Body.String()
}

// post sends a form with the script off, unless a header says otherwise.
func (s *shop) post(to handlers.Link, form url.Values, header ...string) *httptest.ResponseRecorder {
	s.t.Helper()
	r := httptest.NewRequest("POST", to.URL(), strings.NewReader(form.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for i := 0; i < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func at(place string, more ...string) url.Values {
	v := url.Values{"at": {place}}
	for _, m := range more {
		v.Set(m, "1")
	}
	return v
}

func (s *shop) bookmark(places ...string) {
	s.t.Helper()
	for _, p := range places {
		if w := s.post(toys.MenuBookmark(), at(p)); w.Code != http.StatusSeeOther {
			s.t.Fatalf("bookmark %s: %d %s", p, w.Code, w.Body)
		}
	}
}

func (s *shop) visit(places ...string) {
	s.t.Helper()
	for _, p := range places {
		if w := s.post(toys.MenuVisit(), at(p)); w.Code != http.StatusNoContent {
			s.t.Fatalf("visit %s: %d %s", p, w.Code, w.Body)
		}
	}
}

var token = regexp.MustCompile(`(?s)<(/?details)|<summary[^>]*>(.*?)</summary>|<a ([^>]*)>(.*?)</a>`)
var tags = regexp.MustCompile(`(?s)<svg.*?</svg>|<[^>]*>`)

// drawn is a page's menu as a list: a section in brackets, what it holds set in
// under it, and a star after what is marked as current.
func drawn(page string) string {
	_, page, _ = strings.Cut(page, `<nav id="ui-app-nav"`)
	page, _, _ = strings.Cut(page, "</nav>")
	text := func(s string) string { return strings.TrimSpace(tags.ReplaceAllString(s, "")) }
	var b strings.Builder
	depth := 0
	for _, m := range token.FindAllStringSubmatch(page, -1) {
		switch {
		case m[1] == "details":
			depth++
		case m[1] == "/details":
			depth--
		case m[3] == "":
			fmt.Fprintf(&b, "%s[%s]\n", strings.Repeat("  ", depth-1), text(m[2]))
		default:
			star := ""
			if strings.Contains(m[3], "aria-current") {
				star = " *"
			}
			fmt.Fprintf(&b, "%s%s%s\n", strings.Repeat("  ", depth), text(m[4]), star)
		}
	}
	return b.String()
}

// kept is the part of a page's menu above the shop's own entries.
func kept(page string) string {
	s, _, _ := strings.Cut("\n"+drawn(page), "\nHome")
	return s
}

func want(t *testing.T, got, want string) {
	t.Helper()
	if strings.TrimSpace(got) != strings.TrimSpace(want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, strings.TrimSpace(want))
	}
}

func TestMenu(t *testing.T) {
	s := open(t)
	want(t, drawn(s.get("/shop/orders")), `
Home
[Sales]
  Orders *
  [Delivery]
    Returned orders
    Carriers
  Payouts
[Shop]
  Toys
  Stock
  Staff`)
	page := s.get("/shop/orders")
	uitest.CheckIDs(t, page)
	uitest.CheckNames(t, page)
	// Sections open where the page shown is, and are closed elsewhere.
	if got := strings.Count(page, "<details"); got != 3 {
		t.Errorf("%d sections, want 3", got)
	}
	if got := strings.Count(page, " open>"); got != 1 {
		t.Errorf("%d open sections, want 1", got)
	}
}

func TestARefusedPageIsHidden(t *testing.T) {
	s := open(t)
	s.bookmark("payouts.list", "toys.list")
	s.visit("payouts.list", "stock.list")
	s.guard.Granted = nil
	want(t, drawn(s.get("/shop/")), `
[Bookmarks]
  Toys
[Recently visited]
  Stock
Home *
[Sales]
  Orders
  [Delivery]
    Returned orders
    Carriers
[Shop]
  Toys
  Stock
  Staff`)
	for _, to := range []handlers.Link{toys.MenuBookmark(), toys.MenuVisit()} {
		if w := s.post(to, at("payouts.list")); w.Code != http.StatusNotFound {
			t.Errorf("%s of a refused page: %d, want 404", to, w.Code)
		}
	}
	// It comes back with the permission.
	s.guard.Granted = map[handlers.Perm]bool{toys.SeePayouts: true}
	want(t, kept(s.get("/shop/")), "[Bookmarks]\n  Payouts\n  Toys\n[Recently visited]\n  Stock")
}

func TestWhatIsMarkedAsCurrent(t *testing.T) {
	s := open(t)
	s.bookmark("toys.view?id=7")
	for path, marked := range map[string]string{
		"/shop/":             "Home",
		"/shop/stock":        "Stock",
		"/shop/toys/7":       "Toy: Oak castle, Toys",
		"/shop/toys/8":       "Toys",
		"/shop/toys/8/edit":  "Toys",
		"/shop/orders/1":     "Orders",
		"/shop/orders?a=b/c": "Orders",
	} {
		var got []string
		for l := range strings.Lines(drawn(s.get(path))) {
			if name, ok := strings.CutSuffix(strings.TrimSpace(l), " *"); ok {
				got = append(got, name)
			}
		}
		if strings.Join(got, ", ") != marked {
			t.Errorf("%s marks %s, want %s", path, got, marked)
		}
	}
}

func TestStar(t *testing.T) {
	s := open(t)
	star := regexp.MustCompile(`(?s)<button[^>]*/menu/bookmark[^>]*>.*?</button>`)
	tag := star.FindString(s.get("/shop/toys/7"))
	for _, part := range []string{`aria-label="Bookmark this page"`, `form="ui-action-form"`, `formaction="/shop/menu/bookmark?at=toys.view%3Fid%3D7"`, `hx-post=`} {
		if !strings.Contains(tag, part) {
			t.Errorf("no %s in %s", part, tag)
		}
	}
	// A press with the script off comes back to the page as it was.
	press := func(tag, from string) *httptest.ResponseRecorder {
		_, to, _ := strings.Cut(tag, `formaction="`)
		to, _, _ = strings.Cut(to, `"`)
		r := httptest.NewRequest("POST", strings.ReplaceAll(to, "&amp;", "&"), nil)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Referer", from)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		return w
	}
	if w := press(tag, "http://example.com/shop/toys/7?tab=2"); w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/shop/toys/7?tab=2" {
		t.Errorf("%d to %q", w.Code, w.Header().Get("Location"))
	}
	want(t, kept(s.get("/shop/")), "[Bookmarks]\n  Toy: Oak castle")

	// The same press again, from a page that was still open, changes nothing.
	press(tag, "")
	want(t, kept(s.get("/shop/")), "[Bookmarks]\n  Toy: Oak castle")

	tag = star.FindString(s.get("/shop/toys/7"))
	if !strings.Contains(tag, `aria-label="Remove the bookmark"`) || !strings.Contains(tag, "ui-nav-kept") {
		t.Errorf("the star of a bookmarked page is %s", tag)
	}
	// Not led away by an address that isn't the page's.
	if w := press(tag, "http://elsewhere.example/shop/toys?x=1"); w.Header().Get("Location") != "/shop/toys/7" {
		t.Errorf("led to %q", w.Header().Get("Location"))
	}
	want(t, kept(s.get("/shop/")), "")

	// With htmx the browser is sent there.
	w := s.post(toys.MenuBookmark(), at("toys.list"), "HX-Request", "true")
	if got := w.Header().Get("HX-Redirect") + w.Header().Get("HX-Location"); !strings.Contains(got, "/shop/toys") {
		t.Errorf("htmx is answered %d %v", w.Code, w.Header())
	}
}

func TestBookmarksFollowTheirPage(t *testing.T) {
	s := open(t)
	s.bookmark("toys.view?id=7", "toys.view?id=8", "orders.view?id=3", "toys.edit?id=8")
	all := "[Bookmarks]\n  Toy: Oak castle\n  Toy: Bear\n  Order: 3\n  Change a toy: Bear"
	want(t, kept(s.get("/shop/")), all)
	for _, no := range []string{"", "nothing", "toys.view", "toys.view?id=x", "toys.view?id=7&b=1", "toys.view?nr=7", "menu.visit", "https://example.com", "toys.view?id=%zz"} {
		for _, to := range []handlers.Link{toys.MenuBookmark(), toys.MenuVisit()} {
			if w := s.post(to, at(no)); w.Code != http.StatusNotFound {
				t.Errorf("%s of %q: %d, want 404", to, no, w.Code)
			}
		}
	}
	want(t, kept(s.get("/shop/")), all)

	// A toy that was sold is in no menu. Nobody else's menu was ever touched.
	s = open(t)
	s.bookmark("toys.view?id=7", "toys.view?id=8")
	s.Names.Gone = "8"
	want(t, kept(s.get("/shop/")), "[Bookmarks]\n  Toy: Oak castle")
	s.Viewer = "omar"
	want(t, kept(s.get("/shop/")), "")
}

func TestAFullListOfBookmarks(t *testing.T) {
	s := open(t)
	s.Settings.Bookmarks = 2
	s.bookmark("toys.list", "payouts.list")
	w := s.post(toys.MenuBookmark(), at("stock.list"), "HX-Request", "true")
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "you have 2 bookmarks, the most there can be") {
		t.Errorf("a third: %d %s", w.Code, w.Body)
	}
	// With the script off, the page that it came from says so.
	w = s.post(toys.MenuBookmark(), at("stock.list"))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/shop/stock" {
		t.Fatalf("a third: %d to %q", w.Code, w.Header().Get("Location"))
	}
	if page := s.get("/shop/stock", "Cookie", strings.Split(w.Header().Get("Set-Cookie"), ";")[0]); !strings.Contains(page, "you have 2 bookmarks") {
		t.Error("the page doesn't say why")
	}
	want(t, kept(s.get("/shop/")), "[Bookmarks]\n  Toys\n  Payouts")

	// One that the viewer can't see now, and so can't remove, takes no place.
	s.guard.Granted = nil
	s.bookmark("stock.list")
	want(t, kept(s.get("/shop/")), "[Bookmarks]\n  Toys\n  Stock")
	if w := s.post(toys.MenuBookmark(), at("staff.list"), "HX-Request", "true"); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("one more: %d", w.Code)
	}
	// Taking one away works also when there are too many.
	s.Settings.Bookmarks = 1
	if w := s.post(toys.MenuBookmark(), at("toys.list", "drop")); w.Code != http.StatusSeeOther {
		t.Errorf("one taken away: %d", w.Code)
	}
	want(t, kept(s.get("/shop/")), "[Bookmarks]\n  Stock")
}

func TestRecentPages(t *testing.T) {
	s := open(t)
	s.Settings.Recent = 3
	s.visit("orders.list", "toys.view?id=7", "stock.list", "staff.list", "toys.view?id=7", "returns.list")
	want(t, kept(s.get("/shop/")), "[Recently visited]\n  Returned orders\n  Toy: Oak castle\n  Staff")
	// Neither the page shown nor a bookmark is among them: older ones are.
	s.bookmark("staff.list")
	want(t, kept(s.get("/shop/returns")), "[Bookmarks]\n  Staff\n[Recently visited]\n  Toy: Oak castle\n  Stock")
	s.visit("carriers.list")
	want(t, kept(s.get("/shop/carriers")), "[Bookmarks]\n  Staff\n[Recently visited]\n  Returned orders\n  Toy: Oak castle\n  Stock")

	// Turned off: none shows, none is kept, and no page asks for it.
	s.Settings.Recent = 0
	page := s.get("/shop/")
	want(t, kept(page), "[Bookmarks]\n  Staff")
	if strings.Contains(page, "data-ui-nav-visit") {
		t.Error("recent pages are off, and the script is asked to tell of one")
	}
	s.visit("orders.list")
	s.Settings.Recent = 3
	if got := kept(s.get("/shop/")); strings.Contains(got, "Orders") {
		t.Errorf("a visit was kept while they were off:\n%s", got)
	}
}

// What the database holds, as text.
func (s *shop) stored() string {
	var b strings.Builder
	s.db.View(func(tx *bolt.Tx) error {
		return tx.ForEach(func(name []byte, in *bolt.Bucket) error {
			return in.ForEach(func(k, v []byte) error { fmt.Fprintf(&b, "%s %s=%s\n", name, k, v); return nil })
		})
	})
	return b.String()
}

// neozp D9, with no exception: a page that is drawn writes nothing, and only
// says to the script what to tell.
func TestAGETWritesNothing(t *testing.T) {
	s := open(t)
	page := ""
	for range 2 {
		for _, rt := range toys.Routes {
			if rt.Method == http.MethodGet {
				page = s.get(strings.ReplaceAll(rt.Prefix+rt.Pattern, "{id}", "7"))
			}
		}
		if got := s.stored(); got != "" {
			t.Fatalf("GETs wrote:\n%s", got)
		}
	}
	if !strings.Contains(page, `<span hidden data-ui-nav-visit="/shop/menu/visit" data-ui-nav-at="menu.edit">`) {
		t.Error("the page doesn't say what to tell")
	}
	// Nor does a GET of the two routes that do write.
	for _, to := range []handlers.Link{toys.MenuBookmark(), toys.MenuVisit()} {
		w := httptest.NewRecorder()
		s.ServeHTTP(w, httptest.NewRequest("GET", to.URL()+"?at=toys.list", nil))
		if w.Code < 400 || s.stored() != "" {
			t.Errorf("GET %s: %d", to, w.Code)
		}
	}
}

func TestNames(t *testing.T) {
	s := open(t)
	s.bookmark("toys.view?id=7", "toys.view?id=8")
	before := s.Names.Asked.Load()
	for range 20 {
		s.get("/shop/")
	}
	if got := s.Names.Asked.Load() - before; got > 2 {
		t.Errorf("asked for 2 names %d times", got)
	}
	// Another person is asked for anew: they may not see the same.
	s.Viewer = "omar"
	before = s.Names.Asked.Load()
	s.bookmark("toys.view?id=7")
	want(t, kept(s.get("/shop/")), "[Bookmarks]\n  Toy: Oak castle")
	if s.Names.Asked.Load() == before {
		t.Error("omar was shown a name that was read for mona")
	}
	// No name is in what is kept.
	if got := s.stored(); strings.Contains(got, "Oak") || !strings.Contains(got, `"toys.view?id=7"`) {
		t.Errorf("kept:\n%s", got)
	}

	// A table that can't be read takes no page down.
	s = open(t)
	s.Names.Err = errors.New("no table")
	s.bookmark("toys.view?id=7", "stock.list")
	want(t, kept(s.get("/shop/")), "[Bookmarks]\n  Toy: 7\n  Stock")
}

func TestForget(t *testing.T) {
	s := open(t)
	if err := s.Nav.Forget(t.Context(), "nobody"); err != nil {
		t.Fatal(err)
	}
	s.bookmark("toys.view?id=7")
	s.Viewer = "omar"
	s.bookmark("stock.list")
	if err := s.Nav.Forget(t.Context(), "mona"); err != nil {
		t.Fatal(err)
	}
	if got := s.stored(); strings.Contains(got, "mona") || !strings.Contains(got, "omar") {
		t.Errorf("kept:\n%s", got)
	}
}

// A viewer whom who doesn't name has the shop's menu and keeps nothing.
func TestNobody(t *testing.T) {
	s := open(t)
	s.Viewer = ""
	page := s.get("/shop/toys")
	want(t, kept(page), "")
	for _, no := range []string{"/menu/bookmark", "data-ui-nav-visit"} {
		if strings.Contains(page, no) {
			t.Errorf("%s for nobody", no)
		}
	}
	for _, to := range []handlers.Link{toys.MenuBookmark(), toys.MenuVisit()} {
		if w := s.post(to, at("toys.list")); w.Code != http.StatusNotFound {
			t.Errorf("%s: %d", to, w.Code)
		}
	}
	if got := s.stored(); got != "" {
		t.Errorf("kept:\n%s", got)
	}
}

func TestMistakesStopTheAppAtItsStart(t *testing.T) {
	db, table, cfg := database(t), handlers.NewTable(toys.Routes), &toys.Settings{}
	who := func(context.Context) string { return "mona" }
	ends := nav.Endpoints{Bookmark: toys.MenuBookmark(), Visit: toys.MenuVisit()}
	menu := func(es ...nav.Entry) func() {
		return func() { nav.New(db, table, es, cfg, who, ends) }
	}
	for name, c := range map[string]struct {
		do   func()
		says string
	}{
		"a page twice":            {menu(nav.To(toys.Orders()), nav.Section(toys.Sales, nav.To(toys.Orders()))), "orders.list is twice"},
		"a section twice":         {menu(nav.Section(toys.Sales), nav.Section(toys.Sales)), "shop.menu.sales is twice"},
		"a page with a parameter": {menu(nav.To(toys.Toy(7))), "toys.view can't be in a menu"},
		"a POST":                  {menu(nav.To(toys.MenuVisit())), "menu.visit can't be in a menu"},
		"no page":                 {menu(nav.To(handlers.Link{})), "no label"},
		"a page of elsewhere": {func() { nav.New(db, handlers.NewTable(), []nav.Entry{nav.To(toys.Home())}, cfg, who, ends) },
			"home can't be in a menu"},
		"no endpoint": {func() { nav.New(db, table, nil, cfg, who, nav.Endpoints{Bookmark: toys.MenuBookmark()}) }, "Visit"},
		"a GET endpoint": {func() {
			nav.New(db, table, nil, cfg, who, nav.Endpoints{Bookmark: toys.Home(), Visit: toys.MenuVisit()})
		}, "POST"},
		"nobody":           {func() { nav.New(db, table, nil, cfg, nil, ends) }, "who is looking"},
		"names of nothing": {func() { nav.Labels(toys.Toys(), nil) }, "Labels"},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if got := fmt.Sprint(recover()); !strings.Contains(got, c.says) {
					t.Errorf("panics with %q, want %q in it", got, c.says)
				}
			}()
			c.do()
		})
	}
}

// Names come in the viewer's language, and one that was read in another isn't
// shown in it.
func TestInAnotherLanguage(t *testing.T) {
	s := open(t)
	s.bookmark("toys.view?id=7")
	s.get("/shop/")
	said := map[string]string{"route.toys.view": "Toy", "ui.nav.bookmarks": "Bookmarks", "shop.menu.stock": "Stock"}
	for key, text := range said {
		if err := s.tr.Set("ar", key, testtext.Arabic(text)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.tr.Set("ar", "ui.nav.record", "%[2]s (%[1]s)"); err != nil {
		t.Fatal(err)
	}
	before := s.Names.Asked.Load()
	page := s.get("/shop/stock", "Accept-Language", "ar")
	if !strings.Contains(page, `dir="rtl"`) {
		t.Error("the page isn't right to left")
	}
	want(t, kept(page), "["+testtext.Arabic("Bookmarks")+"]\n  Oak castle ("+testtext.Arabic("Toy")+")")
	if !strings.Contains(drawn(page), testtext.Arabic("Stock")+" *") {
		t.Errorf("no entry in the page's language:\n%s", drawn(page))
	}
	if s.Names.Asked.Load() == before {
		t.Error("a name read in English was shown in Arabic")
	}
}
