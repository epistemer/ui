package stories

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
	bolt "go.etcd.io/bbolt"

	"github.com/epistemer/ui"
)

// locales is a Translator with English and Arabic, for the locale menu's
// stories: on a bbolt file of its own, opened once per process.
var locales = sync.OnceValue(func() *i18n.Translator {
	dir, err := os.MkdirTemp("", "ui-stories-i18n-")
	if err != nil {
		panic(err)
	}
	db, err := bolt.Open(filepath.Join(dir, "i18n.db"), 0o600, nil)
	if err != nil {
		panic(err)
	}
	t := i18n.New(db, i18n.Locale{Code: "en", NativeName: "English"}, nil)
	if err := t.Load(); err != nil {
		panic(err)
	}
	for _, l := range []i18n.Locale{{Code: "ar-EG", NativeName: "Arabic", RTL: true}, {Code: "fr", NativeName: "Fran\u00e7ais"}} {
		if err := t.CreateLocale(l); err != nil {
			panic(err)
		}
	}
	return t
})

// inLocale renders c with the stories' Translator, in English.
func inLocale(c templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		t := locales()
		l, _ := t.Locale("en")
		return c.Render(i18n.WithContext(ctx, t, l), w)
	})
}

// demoLocale is the locale route the menu posts to: it sets the cookie and
// goes back, to a local address only (a GET never changes it, neozp D9).
func demoLocale(w http.ResponseWriter, r *http.Request) {
	t := locales()
	if err := t.SetCookie(w, r.PostFormValue("locale")); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	back := r.PostFormValue("back")
	if back == "" {
		if u, err := url.Parse(r.Referer()); err == nil && u.Host == r.Host {
			back = u.RequestURI()
		}
	}
	if !strings.HasPrefix(back, "/") || strings.HasPrefix(back, "//") || strings.HasPrefix(back, "/\\") {
		back = "/"
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}

// demoToys answers a page of toys for components.Next's story: a whole
// page, its items in components.Page and the next page's Next, three pages
// in all (A11 §6.4).
func demoToys(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	page = min(max(page, 1), 3)
	var items []templ.Component
	for i := range 3 {
		items = append(items, toyItem(fmt.Sprintf("Toy %d", (page-1)*3+i+1)))
	}
	var next ui.Link
	if page < 3 {
		next = ui.URL(fmt.Sprintf("/demo/toys?page=%d", page+1))
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	toysPage(items, next).Render(r.Context(), w)
}
