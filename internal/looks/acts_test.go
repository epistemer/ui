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
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/forms/files"
	"github.com/epistemer/ui/layout"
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
	serve := func(pattern string, h func(w http.ResponseWriter, r *http.Request) error) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Security-Policy", "default-src 'self'")
			if err := h(w, r.WithContext(actions.Gate.With(r.Context(), actions.AllowAll))); err != nil {
				t.Errorf("%s: %v", pattern, err)
			}
		})
	}
	serve("GET /{$}", func(w http.ResponseWriter, r *http.Request) error {
		return actsPage(th).Render(r.Context(), w)
	})
	makers(th, serve)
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
	for name, page := range map[string]string{"files": "/", "a picker's add form": "/orders/new"} {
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

// makerNames names the makers that an order may be for: the seventh, and not
// the eighth, who waits for somebody to approve it.
type makerNames struct{}

func (makerNames) LabelOf(_ context.Context, id string) (string, bool, error) {
	return "Bear Works (7)", id == "7", nil
}

func makerForm() (*forms.Form, *forms.Field[string]) {
	f := forms.New()
	return f, f.Text("name").Label(say("Name")).Required()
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
	serve("POST /makers", func(w http.ResponseWriter, r *http.Request) error {
		f, name := makerForm()
		if !f.Submit(r.Context(), r) {
			return add(w, r, http.StatusUnprocessableEntity, f)
		}
		if name.Value() == "Prove it" {
			w.Header().Set("HX-Redirect", "/confirm")
			w.WriteHeader(http.StatusNoContent)
			return nil
		}
		id := int64(7)
		if name.Value() == "Waiting" {
			id = 8
		}
		return components.Reply(w, r).Success(say("Saved")).Choose(id, makerNames{}).Go(ui.URL(fmt.Sprintf("/makers/%d", id)))
	})
	serve("GET /makers/{id}", func(w http.ResponseWriter, r *http.Request) error {
		return document(th, "Maker "+r.PathValue("id"), templ.Raw("")).Render(r.Context(), w)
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
