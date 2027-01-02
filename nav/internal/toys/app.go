package toys

import (
	"context"
	"io"
	"net/http"
	"sync/atomic"

	"github.com/a-h/templ"
	"github.com/epistemer/handlers"
	"github.com/epistemer/handlers/middleware"
	"github.com/epistemer/i18n"
	bolt "go.etcd.io/bbolt"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/nav"
	"github.com/epistemer/ui/nav/saved"
	"github.com/epistemer/ui/theme"
)

// Settings are the menu's settings, which a test changes as it goes.
type Settings struct {
	Menu              saved.Menu
	Bookmarks, Recent int
	Err               error // what saving the menu fails with
}

func (s *Settings) NavMenu() saved.Menu { return s.Menu }
func (s *Settings) NavBookmarks() int   { return s.Bookmarks }
func (s *Settings) NavRecent() int      { return s.Recent }

// Names names the toys: 7 and 8. Asked counts how often it was asked.
type Names struct {
	Asked atomic.Int64
	Gone  string // one that was sold
	Err   error  // what reading a name fails with
}

func (n *Names) LabelOf(_ context.Context, id string) (string, bool, error) {
	n.Asked.Add(1)
	if n.Err != nil {
		return "", false, n.Err
	}
	name, ok := map[string]string{"7": "Oak castle", "8": "Bear"}[id]
	return name, ok && id != n.Gone, nil
}

// App is the shop, as one viewer at a time uses it.
type App struct {
	http.Handler
	Nav      *nav.Nav
	Settings *Settings
	Names    *Names
	Viewer   string
	Refused  string // the key of a route that the viewer may not open, beside what guard refuses
	PageErr  error  // what a page of the menu's own fails with, once half of it is drawn
}

// New is the shop over db, whose pages guard lets in, in tr's languages.
func New(db *bolt.DB, tr *i18n.Translator, guard handlers.Guard) (*App, error) {
	look, err := theme.New("/ui", theme.Defaults{})
	if err != nil {
		return nil, err
	}
	a := &App{Settings: &Settings{Bookmarks: 20, Recent: 5}, Names: &Names{}, Viewer: "mona"}
	a.Nav = nav.New(db, handlers.NewTable(Routes), Menu, a.Settings, func(context.Context) string { return a.Viewer },
		nav.Endpoints{Bookmark: MenuBookmark(), Visit: MenuVisit(), Show: MenuShow(), Edit: MenuEdit(), Save: MenuSave()},
		nav.Labels(Toys(), a.Names), nav.Labels(Payouts(), a.Names),
		nav.Arrange(func(_ context.Context, m saved.Menu) error {
			if a.Settings.Err == nil {
				a.Settings.Menu = m
			}
			return a.Settings.Err
		}),
		nav.Page(func(r *http.Request, title i18n.Ter, body templ.Component) templ.Component {
			if a.PageErr != nil {
				body = templ.Join(body, templ.ComponentFunc(func(context.Context, io.Writer) error { return a.PageErr }))
			}
			return shopPage(a.Nav, look, r, title, body)
		}))

	flash := middleware.NewFlash(middleware.FlashInsecure())
	mux := http.NewServeMux()
	mux.Handle("/ui/", look)
	m := handlers.NewMount(mux, Routes, guard, handlers.WithMiddleware(flash.Middleware, func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			admit, err := guard.Admit(r)
			if err != nil {
				handlers.WriteText(w, r, err)
				return
			}
			ctx := actions.Gate.With(r.Context(), handlers.Gate(func(rt handlers.Route) bool { return rt.Key != a.Refused && admit(rt) }))
			next.ServeHTTP(w, r.WithContext(components.Flash.With(ctx, flash)))
		})
	}))
	for i, rt := range Routes {
		switch rt.Key {
		case "menu.bookmark":
			m.Handle(i, a.Nav.Bookmark)
		case "menu.visit":
			m.Handle(i, a.Nav.Visit)
		case "menu.show":
			m.Handle(i, a.Nav.Show)
		case "menu.edit":
			m.Handle(i, a.Nav.Edit)
		case "menu.save":
			m.Handle(i, a.Nav.Save)
		default:
			m.Handle(i, func(w http.ResponseWriter, r *http.Request) error {
				var title i18n.Ter = rt.Label
				if id := r.PathValue("id"); id != "" {
					title = i18n.Static(rt.Label.T(r.Context()) + " " + id)
				}
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				return shopPage(a.Nav, look, r, title, elements.Paragraph(i18n.Static("2026")).Muted()).Render(ui.WithIDs(r.Context(), ui.Sequence("p")), w)
			})
		}
	}
	m.Done()
	a.Handler = tr.Middleware()(mux)
	return a, nil
}
