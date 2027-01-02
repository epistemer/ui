package looks

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"iter"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/forms/files"
	"github.com/epistemer/ui/forms/rule"
	"github.com/epistemer/ui/internal/toyshop"
	"github.com/epistemer/ui/layout"
	"github.com/epistemer/ui/tables"
	"github.com/epistemer/ui/theme"
)

//go:embed acts.js
var acts string

// TestActs opens a page of its own server in the browser that UI_BROWSER names,
// under a CSP that allows nothing but that server, and does there what somebody
// would: chooses files, pastes one, opens a picture. The files are the page's
// own, so nobody's computer lends any.
func TestActs(t *testing.T) {
	browser := os.Getenv("UI_BROWSER")
	if browser == "" {
		t.Skip("no UI_BROWSER to act in; CI sets it")
	}
	th, err := theme.New("/ui", theme.Defaults{})
	if err != nil {
		t.Fatal(err)
	}
	script := func(js string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(js))
		}
	}
	mux := http.NewServeMux()
	mux.Handle("/ui/", th)
	mux.HandleFunc("/refused.js", script(`window.refused = []; document.addEventListener("securitypolicyviolation", (e) => window.refused.push(e.violatedDirective + " " + e.blockedURI));`))
	mux.HandleFunc("/acts.js", script(acts))
	mux.HandleFunc("/files/1", func(w http.ResponseWriter, _ *http.Request) {
		m := image.NewRGBA(image.Rect(0, 0, 1200, 800))
		draw.Draw(m, m.Bounds(), image.NewUniform(color.RGBA{30, 120, 70, 255}), image.Point{}, draw.Src)
		w.Header().Set("Content-Type", "image/png")
		png.Encode(w, m)
	})
	said := new(flash)
	serve := func(pattern string, h func(w http.ResponseWriter, r *http.Request) error) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Security-Policy", "default-src 'self'")
			if err := h(w, r.WithContext(components.Flash.With(actions.Gate.With(r.Context(), actions.AllowAll), said))); err != nil {
				t.Errorf("%s: %v", pattern, err)
			}
		})
	}
	serve("GET /{$}", func(w http.ResponseWriter, r *http.Request) error {
		return actsPage(th).Render(r.Context(), w)
	})
	serve("GET /dates", func(w http.ResponseWriter, r *http.Request) error { return datesPage(th).Render(r.Context(), w) })
	makers(th, serve)
	mux.HandleFunc("/seen.js", script(`window.seen = new Set(); const look = () => { for (const s of document.querySelectorAll("nav details")) seen.add(s.querySelector("summary").firstChild.data.trim() + (s.open ? " open" : " closed")); requestAnimationFrame(look); }; look();`))
	menus(t, th, serve)
	sent(th, mux, serve)
	waits(th, mux, serve)
	result, at := make(chan string, 1), new(atomic.Value)
	mux.HandleFunc("POST /result", func(_ http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		result <- string(b)
	})
	mux.HandleFunc("POST /at", func(_ http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		at.Store(string(b))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	for name, page := range map[string]string{"files": "/", "a picker's add form": "/orders/new", "a date": "/dates", "a menu": "/menu", "two presses": "/sent", "a wait": "/wait"} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
			defer cancel()
			// The page has its own clock and says when it is through: with
			// --dump-dom and a virtual one, a page that opens others hangs.
			// Its processes may still write when it is stopped, so what is left
			// of its directory is the system's to clean, and not t.TempDir's.
			dir, err := os.MkdirTemp("", "ui-acts-")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(dir)
			cmd := exec.CommandContext(ctx, browser, "--headless", "--disable-gpu", "--no-first-run",
				"--user-data-dir="+dir, "--window-size=1600,1000", srv.URL+page)
			cmd.WaitDelay = 5 * time.Second
			if err := cmd.Start(); err != nil {
				t.Fatalf("%s: %v", browser, err)
			}
			defer cmd.Wait()
			defer cancel()
			select {
			case got := <-result:
				if got != "ok" {
					t.Error(got)
				}
			case <-ctx.Done():
				t.Fatalf("%s gave no result; it was last at %q", browser, at.Load())
			}
		})
	}
}

// datesPage has a date that takes any day, and one from the fourth of May on.
func datesPage(th *theme.Theme) templ.Component {
	f := forms.New()
	f.Date("made").Label(say("Made on"))
	f.Date("sold").Label(say("Sold from")).Required().Is(rule.NotBefore(time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC)))
	f.Text("note").Label(say("Note"))
	return document(th, "Dates", components.Form(save.To(route("/toys")), f))
}

// menus are the pages of an app whose navigation has sections. A page comes in two
// pieces, its navigation well before its end, so what is drawn first can be seen.
func menus(t *testing.T, th *theme.Theme, serve func(string, func(http.ResponseWriter, *http.Request) error)) {
	serve("GET /menu", func(w http.ResponseWriter, r *http.Request) error {
		return document(th, "Menus", templ.Raw(`<iframe src="/menu/orders" width="1200" height="800"></iframe>`)).Render(r.Context(), w)
	})
	serve("GET /menu/{at}", func(w http.ResponseWriter, r *http.Request) error {
		var b bytes.Buffer
		at := r.PathValue("at")
		if err := layout.Document(say(at)).Head(templ.Raw(`<script src="/seen.js"></script>`), th.Head()).
			BodyAttrs(templ.Attributes{"hx-boost": "true"}).Render(templ.WithChildren(r.Context(), menu(at)), &b); err != nil {
			return err
		}
		nav, rest, ok := bytes.Cut(b.Bytes(), []byte("</nav>"))
		if !ok {
			t.Errorf("no navigation in %s", at)
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(append(nav, "</nav>"...))
		w.(http.Flusher).Flush()
		time.Sleep(300 * time.Millisecond)
		_, err := w.Write(rest)
		return err
	})
	serve("GET /menu/waiting", func(w http.ResponseWriter, r *http.Request) error {
		return layout.NavCounts(w, r, layout.NavCount{To: ui.URL("/menu/toys"), Waiting: 3})
	})
}

type server = func(pattern string, answer func(w http.ResponseWriter, r *http.Request) error)

// slowly is serve whose answers take wait, with the count of what reached the
// server at path's /count?of=.
func slowly(mux *http.ServeMux, serve server, path string, wait time.Duration) server {
	var mu sync.Mutex
	counts := map[string]int{}
	mux.HandleFunc("GET "+path+"/count", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprint(w, counts[r.FormValue("of")])
	})
	return func(pattern string, answer func(w http.ResponseWriter, r *http.Request) error) {
		serve(pattern, func(w http.ResponseWriter, r *http.Request) error {
			mu.Lock()
			counts[r.Method+" "+r.URL.Path]++
			mu.Unlock()
			time.Sleep(wait)
			if r.Context().Err() != nil { // aborted: there is nobody to answer
				return nil
			}
			return answer(w, r)
		})
	}
}

func bound(name, path string) actions.Bound { return actions.New(say(name)).To(route(path)) }

func note() *forms.Form {
	f := forms.New()
	f.Text("note").Label(say("Note"))
	return f
}

func broken(w http.ResponseWriter, _ *http.Request) error {
	http.Error(w, "broken", http.StatusInternalServerError)
	return nil
}

func csv(w http.ResponseWriter, _ *http.Request) error {
	w.Header().Set("Content-Disposition", `attachment; filename="toys.csv"`)
	_, err := io.WriteString(w, "Name\nBear\n")
	return err
}

// sent are pages on which two presses on a button are one request.
func sent(th *theme.Theme, mux *http.ServeMux, serve server) {
	slow := slowly(mux, serve, "/sent", 400*time.Millisecond)
	serve("GET /sent", func(w http.ResponseWriter, r *http.Request) error {
		return document(th, "Presses", templ.Raw(`<iframe src="/sent/page" width="1200" height="800"></iframe>`)).Render(r.Context(), w)
	})
	serve("GET /sent/page", func(w http.ResponseWriter, r *http.Request) error {
		items := actions.Resolve(r.Context(),
			bound("Ship", "/sent/ship"), bound("Break", "/sent/break"), bound("Leave", "/sent/leave"),
			actions.New(say("Reassign")).Dialog().To(ui.URL("/sent/reassign")))
		f := note()
		f.Number[int64]("maker").Label(say("Maker")).Remote(ui.URL("/makers/suggest"), makerNames{}).Add(ui.URL("/sent/maker"))
		return layout.Document(say("Presses")).Head(th.Head()).Render(templ.WithChildren(r.Context(),
			shell(templ.Join(elements.Link(ui.URL("/sent/file"), say("As a file")), components.ActionButtons(items), components.Form(bound("Save", "/sent/save"), f)))), w)
	})
	serve("GET /sent/boosted", func(w http.ResponseWriter, r *http.Request) error {
		return layout.Document(say("Boosted")).Head(th.Head()).BodyAttrs(templ.Attributes{"hx-boost": "true"}).
			Render(templ.WithChildren(r.Context(), shell(components.Form(bound("Refuse", "/sent/refuse"), note()))), w)
	})
	slow("POST /sent/refuse", broken)
	slow("GET /sent/file", csv)
	slow("GET /sent/maker", func(w http.ResponseWriter, r *http.Request) error {
		return document(th, "New maker", components.Form(bound("Add", "/sent/maker"), note())).Render(r.Context(), w)
	})
	slow("POST /sent/maker", func(w http.ResponseWriter, r *http.Request) error {
		if r.FormValue("note") == "Break" {
			return broken(w, r)
		}
		return components.Reply(w, r).Success(say("Added")).Choose(7, makerNames{}).Go(ui.URL("/sent/after"))
	})
	slow("POST /sent/ship", func(w http.ResponseWriter, r *http.Request) error {
		return components.Reply(w, r).Success(say("Shipped")).Else(ui.URL("/sent/page"))
	})
	slow("POST /sent/break", broken)
	leave := func(w http.ResponseWriter, r *http.Request) error {
		return components.Reply(w, r).Go(ui.URL("/sent/after"))
	}
	slow("POST /sent/leave", leave)
	slow("POST /sent/save", leave)
	slow("GET /sent/after", func(w http.ResponseWriter, r *http.Request) error {
		return layout.Document(say("After")).Head(th.Head()).Render(templ.WithChildren(r.Context(), shell(templ.Raw(""))), w)
	})
	slow("GET /sent/reassign", func(w http.ResponseWriter, r *http.Request) error {
		body := components.Form(bound("Move", "/sent/reassign"), note())
		return components.DialogOrPage(w, r, http.StatusOK, say("Reassign"), body, func(int, templ.Component) error { return nil })
	})
	slow("POST /sent/reassign", func(w http.ResponseWriter, r *http.Request) error {
		return components.Reply(w, r).Success(say("Moved")).Else(ui.URL("/sent/page"))
	})
}

// waits are pages whose answers take long enough to see that they are on their way.
func waits(th *theme.Theme, mux *http.ServeMux, serve server) {
	slow := slowly(mux, serve, "/wait", 1500*time.Millisecond)
	page := func(title string, boost bool, main ...templ.Component) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			return layout.Document(say(title)).Head(templ.Raw(`<script src="/refused.js"></script>`), th.Head()).
				BodyAttrs(templ.Attributes{"hx-boost": fmt.Sprint(boost)}).Render(templ.WithChildren(ctx, shell(templ.Join(main...))), w)
		})
	}
	serve("GET /wait", func(w http.ResponseWriter, r *http.Request) error {
		return document(th, "Waits", templ.Raw(`<iframe src="/wait/page" width="1200" height="800"></iframe>`)).Render(r.Context(), w)
	})
	table := tables.New("stock", tc.ID, tables.Col(tc.Name).Sortable()).Label(say("Stock")).
		ExportAs(func(context.Context) actions.Bound { return bound("Export", "/wait/export") })
	first := func(w http.ResponseWriter, r *http.Request) error {
		dialog := actions.New(say("Reassign")).Dialog().To(ui.URL("/wait/reassign"))
		items := actions.Resolve(r.Context(), bound("Ship", "/wait/ship"), bound("Break", "/wait/break"), bound("Leave", "/wait/leave"), dialog)
		st := table.Bind(r)
		rows, n, err := toyshop.NewStore().ListToyListView(r.Context(), st)
		if err != nil {
			return err
		}
		f := note()
		f.Number[int64]("maker").Label(say("Maker")).Remote(ui.URL("/makers/suggest"), makerNames{}).Add(ui.URL("/wait/maker"))
		return page("Waits", r.URL.Path == "/wait/page",
			elements.Link(ui.URL("/wait/after"), say("After")),
			components.ActionButtons(items), components.ActionMenu(say("More"), actions.Resolve(r.Context(), dialog)),
			components.TableOf(table).Page(st.Page(rows, n)),
			components.Form(bound("Save", "/wait/save"), f),
		).Render(r.Context(), w)
	}
	serve("GET /wait/plain", first) // one whose links and forms the browser has
	// At once as the first page, and slow for what somebody does there.
	serve("GET /wait/page", func(w http.ResponseWriter, r *http.Request) error {
		if r.Header.Get("HX-Request") != "" {
			time.Sleep(1500 * time.Millisecond)
		}
		return first(w, r)
	})
	slow("GET /wait/after", func(w http.ResponseWriter, r *http.Request) error {
		return page("After", true).Render(r.Context(), w)
	})
	reply := func(text string) func(w http.ResponseWriter, r *http.Request) error {
		return func(w http.ResponseWriter, r *http.Request) error {
			return components.Reply(w, r).Success(say(text)).Else(ui.URL("/wait/page"))
		}
	}
	leave := func(to string) func(w http.ResponseWriter, r *http.Request) error {
		return func(w http.ResponseWriter, r *http.Request) error { return components.Reply(w, r).Go(ui.URL(to)) }
	}
	// An app's own redirect: Reply.Go goes nowhere for a picker.
	slow("GET /wait/maker", func(w http.ResponseWriter, _ *http.Request) error {
		w.Header().Set("HX-Redirect", "/wait/code")
		w.WriteHeader(http.StatusNoContent)
		return nil
	})
	slow("GET /wait/code", func(w http.ResponseWriter, r *http.Request) error {
		return bare(th, "Code", components.Form(bound("Check", "/wait/code"), note())).Render(r.Context(), w)
	})
	slow("POST /wait/ship", reply("Shipped"))
	slow("POST /wait/break", broken)
	slow("POST /wait/leave", leave("/wait/after"))
	slow("POST /wait/save", leave("/wait/after"))
	slow("POST /wait/export", leave("/wait/file"))
	slow("GET /wait/file", csv)
	slow("GET /wait/reassign", func(w http.ResponseWriter, r *http.Request) error {
		body := components.Form(bound("Move", "/wait/reassign"), note())
		return components.DialogOrPage(w, r, http.StatusOK, say("Reassign"), body, func(int, templ.Component) error { return nil })
	})
	slow("POST /wait/reassign", reply("Moved"))
}

// makerNames names the makers that an order may be for: the seventh, and not
// the eighth, who waits for somebody to approve it.
type makerNames struct{}

func (makerNames) LabelOf(_ context.Context, id string) (string, bool, error) {
	return "Bear Works (7)", id == "7", nil
}

func makerForm() (*forms.Form, *forms.Field[string]) {
	f := forms.New()
	name := f.Text("name").Label(say("Name")).Required()
	f.Files("papers").Label(say("Papers"))
	return f, name
}

// makers are the pages of an order and of the maker it is for. The add page
// knows nothing of a picker: only what answers its save does.
func makers(th *theme.Theme, serve func(string, func(http.ResponseWriter, *http.Request) error)) {
	add := func(w http.ResponseWriter, r *http.Request, status int, f *forms.Form) error {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(status)
		form := components.Form(save.To(route("/makers")), f).Cancel(ui.URL("/makers"))
		return document(th, "New maker", templ.Join(with(layout.PageHeader(say("New maker")), ""), form)).Render(r.Context(), w)
	}
	serve("GET /orders/new", func(w http.ResponseWriter, r *http.Request) error {
		f := forms.New()
		f.Number[int64]("maker").Label(say("Maker")).Remote(ui.URL("/makers/suggest"), makerNames{}).Add(ui.URL("/makers/new"))
		f.Text("note").Label(say("Note"))
		return document(th, "New order", components.Form(save.To(route("/orders")), f)).Render(r.Context(), w)
	})
	serve("GET /makers/new", func(w http.ResponseWriter, r *http.Request) error {
		f, _ := makerForm()
		return add(w, r, http.StatusOK, f)
	})
	var kept url.Values
	create := func(w http.ResponseWriter, r *http.Request) error {
		f, name := makerForm()
		if !f.Submit(r.Context(), r) {
			return add(w, r, http.StatusUnprocessableEntity, f)
		}
		leave := func(to string) error {
			w.Header().Set("HX-Redirect", to)
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
		switch _, err := r.Cookie("proved"); {
		case name.Value() == "Elsewhere":
			return leave("/makers/8")
		case strings.HasPrefix(name.Value(), "Prove") && err != nil:
			kept = r.PostForm
			return leave("/confirm")
		case name.Value() == "With a paper" && (r.MultipartForm == nil || len(r.MultipartForm.File["papers"]) != 1):
			name.Fail(errPaper)
			return add(w, r, http.StatusUnprocessableEntity, f)
		case name.Value() == "Prove taken":
			name.Fail(errTaken)
			return add(w, r, http.StatusUnprocessableEntity, f)
		}
		id := int64(7)
		if name.Value() == "Waiting" {
			id = 8
		}
		return components.Reply(w, r).Success(say("Saved")).Choose(id, makerNames{}).Go(ui.URL(fmt.Sprintf("/makers/%d", id)))
	}
	serve("POST /makers", create)
	// The page that asks who is there before a save goes on, as an app's own does:
	// it knows nothing of pickers, and passes on whom the answer is for.
	confirm := func(w http.ResponseWriter, r *http.Request, status int, code string) error {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(status)
		f := forms.New()
		c := f.Text("code").Label(say("Code")).Required()
		if code != "" {
			c.Fail(errCode)
		}
		body := templ.Join(components.ActionButtons(actions.Resolve(r.Context(), sendCode.To(route("/confirm/send")))),
			components.Form(save.To(route("/confirm")), f), elements.Link(ui.URL("/makers"), say("Not now")))
		return bare(th, "Confirm it's you", body).Render(r.Context(), w)
	}
	serve("GET /confirm", func(w http.ResponseWriter, r *http.Request) error { return confirm(w, r, http.StatusOK, "") })
	serve("POST /confirm/send", func(w http.ResponseWriter, r *http.Request) error {
		return components.Reply(w, r).Success(say("The code is on its way")).Go(ui.URL("/confirm"))
	})
	serve("POST /confirm", func(w http.ResponseWriter, r *http.Request) error {
		if code := r.FormValue("code"); code != "42" {
			return confirm(w, r, http.StatusUnprocessableEntity, code)
		}
		http.SetCookie(w, &http.Cookie{Name: "proved", Value: "1", Path: "/"})
		if kept.Get("name") == "Prove again" { // one with a file, which nothing keeps
			w.Header().Set("HX-Redirect", "/orders/new")
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
		again := httptest.NewRequestWithContext(r.Context(), http.MethodPost, "/makers", strings.NewReader(kept.Encode()))
		again.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		for _, h := range []string{"HX-Request", "HX-Target"} {
			again.Header.Set(h, r.Header.Get(h))
		}
		again.AddCookie(&http.Cookie{Name: "proved", Value: "1"})
		return create(w, again)
	})
	serve("GET /makers/{id}", func(w http.ResponseWriter, r *http.Request) error {
		return document(th, "Maker "+r.PathValue("id"), templ.Raw("")).Render(r.Context(), w)
	})
}

var (
	sendCode = actions.New(say("Send a code"))
	errPaper = errors.Key("looks.paper", "The paper didn't come along")
	errTaken = errors.Key("looks.taken", "That name is taken")
	errCode  = errors.Key("looks.code", "That code is wrong")
)

// flash carries messages to the next page, for one person.
type flash struct{ texts []i18n.Ter }

func (f *flash) Add(_ context.Context, _ string, msg i18n.Ter, _ ...any) {
	f.texts = append(f.texts, msg)
}

func (f *flash) Messages(context.Context) iter.Seq2[string, i18n.Ter] {
	texts := f.texts
	f.texts = nil
	return func(yield func(string, i18n.Ter) bool) {
		for _, t := range texts {
			if !yield("success", t) {
				return
			}
		}
	}
}

// bare is a page with no app around it.
func bare(th *theme.Theme, title string, body templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layout.Document(say(title)).Head(th.Head()).Render(templ.WithChildren(ctx, card(say(title), body)), w)
	})
}

// document is a page of the app, with what acts on it.
func document(th *theme.Theme, title string, main templ.Component) templ.Component {
	head := templ.Raw(`<script src="/refused.js"></script>`)
	acts := templ.Raw(`<script type="module" src="/acts.js"></script>`)
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layout.Document(say(title)).Head(head, th.Head()).Render(templ.WithChildren(ctx, templ.Join(shell(main), acts)), w)
	})
}

func actsPage(th *theme.Theme) templ.Component {
	f := forms.New()
	f.Text("name").Label(say("Name"))
	f.Uploads("papers", []files.Stored{
		{Key: "1", Name: "castle.png", Href: ui.URL("/files/1"), Image: true},
		{Key: "2", Name: "rules.txt", Href: ui.URL("/files/2")},
	}).Label(say("Papers"))
	f.Files("photos").Label(say("Photos"))
	return document(th, "Acts", components.Form(save.To(route("/toys")), f))
}

// The page is one that a reader's tools can read, before any browser does.
func TestActsPage(t *testing.T) {
	th, err := theme.New("/ui", theme.Defaults{})
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := actsPage(th).Render(actions.Gate.With(context.Background(), actions.AllowAll), &b); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`name="photos"`, `name="papers"`, `ui-app-brand`, `src="/files/1"`} {
		if !bytes.Contains(b.Bytes(), []byte(part)) {
			t.Errorf("no %s for acts.js to act on", part)
		}
	}
}
