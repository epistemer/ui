package looks

import (
	"context"
	_ "embed"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/inputs"
	"github.com/epistemer/ui/theme"
)

//go:embed help.js
var helpJS string

// TestHelpFollowsWhatIsTyped fills in a form in a browser whose help text is worked
// out from two of its fields.
func TestHelpFollowsWhatIsTyped(t *testing.T) {
	browser := os.Getenv("UI_BROWSER")
	if browser == "" {
		t.Skip("no UI_BROWSER to type in; CI sets it")
	}
	th, err := theme.New("/ui", theme.Defaults{})
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan string, 1)
	asked := make(chan url.Values, 9)
	mux := http.NewServeMux()
	mux.Handle("/ui/", th)
	mux.HandleFunc("GET /help.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		io.WriteString(w, helpJS)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		f := forms.New()
		f.Text("none").Label(say("Note"))
		from, until := f.Date("from").Label(say("From")), f.Date("until").Label(say("Until"))
		until.Help(say("as saved")).HelpFrom(ui.URL("/days"), from.Control(), until.Control())
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		ctx := actions.Gate.With(r.Context(), actions.AllowAll)
		body := templ.Join(components.Form(save.To(route("/holiday")), f).Attrs(components.Confirm(ctx, say("Sure?"))), templ.Raw(`<script type="module" src="/help.js"></script>`))
		if err := bare(th, "A holiday", body).Render(ctx, w); err != nil {
			t.Error(err)
		}
	})
	mux.HandleFunc("GET /days", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		asked <- q
		said := inputs.Help(say("5 days"))
		switch {
		case q.Get("from") == "2027-04-01":
			said = templ.Raw("<html><body><h1>Sign in</h1></body></html>")
		case q.Get("from") == "":
			said = inputs.Help(say("reset"))
		case q.Get("until") == "":
			time.Sleep(time.Second)
			said = inputs.Help(say("too late"))
		}
		if err := said.Render(r.Context(), w); err != nil && r.Context().Err() == nil {
			t.Error(err)
		}
	})
	mux.HandleFunc("POST /result", func(_ http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		result <- string(b)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	// What is left of its directory is the system's to clean: see TestActs.
	dir, err := os.MkdirTemp("", "ui-help-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	cmd := exec.CommandContext(ctx, browser, "--headless", "--disable-gpu", "--no-first-run",
		"--user-data-dir="+dir, "--window-size=1600,1000", srv.URL)
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Start(); err != nil {
		t.Fatalf("%s: %v", browser, err)
	}
	defer cmd.Wait()
	defer cancel()
	select {
	case got := <-result:
		if want := "as saved|5 days|5 days|reset"; got != want {
			t.Errorf("the help text said %q, want %q", got, want)
		}
	case <-ctx.Done():
		t.Fatal("the page didn't say what its help text said")
	}
	// The fields named, and no other, each time that one of them changed, and
	// without the question that sending the form asks.
	var got []string
	for range len(asked) {
		got = append(got, (<-asked).Encode())
	}
	want := []string{"from=2027-03-01&until=", "from=2027-03-01&until=2027-03-05", "from=2027-04-01&until=2027-03-05", "from=&until="}
	if !slices.Equal(got, want) {
		t.Errorf("the link was asked %q, want %q", got, want)
	}
}
