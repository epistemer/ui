package nav_test

import (
	"context"
	_ "embed"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/epistemer/ui/internal/testtext"
	"github.com/epistemer/ui/nav/internal/toys"
)

//go:embed acts.js
var acts string

// browser is the one that UI_BROWSER names, such as google-chrome; CI sets it.
func browser(t *testing.T) string {
	t.Helper()
	b := os.Getenv("UI_BROWSER")
	if b == "" {
		t.Skip("no UI_BROWSER to look with; CI sets it")
	}
	return b
}

// serve is the shop for a browser, under a CSP that allows nothing but itself,
// beside /acts, /phone and /closed, which hold it in a frame: of a phone, with its
// menu open, in /phone, and closed in /closed.
func serve(t *testing.T, s *shop) (address string, result chan string, at *atomic.Value) {
	t.Helper()
	result, at = make(chan string, 1), new(atomic.Value)
	frame := func(w http.ResponseWriter, r *http.Request) {
		to, width := r.FormValue("to"), "1200"
		if r.URL.Path != "/acts" {
			width = "390"
		}
		if to == "" {
			to = "/shop/"
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><html lang="en"><title>The shop</title><body style="margin:0"><iframe src="%s" width="%s" height="1000" style="border:0"></iframe><script type="module" src="/acts.js"></script>`, html.EscapeString(to), width)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /acts", frame)
	mux.HandleFunc("GET /phone", frame)
	mux.HandleFunc("GET /closed", frame)
	mux.HandleFunc("GET /acts.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		io.WriteString(w, acts)
	})
	said := func(do func(string)) http.HandlerFunc {
		return func(_ http.ResponseWriter, r *http.Request) { b, _ := io.ReadAll(r.Body); do(string(b)) }
	}
	mux.HandleFunc("POST /result", said(func(s string) { result <- s }))
	mux.HandleFunc("POST /at", said(func(s string) { at.Store(s) }))
	mux.HandleFunc("GET /arranging", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, s.arranged)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		// Somebody whose session ended is sent to another page, which has no editor.
		if _, err := r.Cookie("out"); err == nil && r.Method == http.MethodPost && r.URL.Path == toys.MenuSave().URL() {
			http.Redirect(w, r, toys.Staff().URL(), http.StatusSeeOther)
			return
		}
		if in := r.FormValue("in"); in != "" { // a page to look at, in this language
			r.Header.Set("Accept-Language", in)
		}
		s.ServeHTTP(w, r)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL, result, at
}

// TestActs does in a browser what somebody would with the menu: see acts.js.
func TestActs(t *testing.T) {
	name := browser(t)
	address, result, at := serve(t, open(t))
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	// Its processes may still write when it is stopped, so what is left of its
	// directory is the system's to clean, and not t.TempDir's.
	dir, err := os.MkdirTemp("", "ui-nav-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	cmd := exec.CommandContext(ctx, name, "--headless", "--disable-gpu", "--no-first-run", "--user-data-dir="+dir, "--window-size=1600,1000", address+"/acts")
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Start(); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	defer cmd.Wait()
	defer cancel()
	select {
	case got := <-result:
		if got != "ok" {
			t.Error(got)
		}
	case <-ctx.Done():
		t.Fatalf("%s gave no result; it was last at %q", name, at.Load())
	}
}

// TestShots writes pictures of the menu where UI_SHOTS says, for somebody to
// look at: wide and on a phone, in English and right to left.
func TestShots(t *testing.T) {
	to := os.Getenv("UI_SHOTS")
	if to == "" {
		t.Skip("no UI_SHOTS to write pictures to")
	}
	name, s := browser(t), open(t)
	for _, rt := range toys.Routes {
		if err := s.tr.Set("ar", rt.Label.K(), testtext.Arabic(rt.Label.T(t.Context()))); err != nil {
			t.Fatal(err)
		}
	}
	for _, l := range []interface {
		K() string
		T(context.Context, ...any) string
	}{toys.Sales, toys.Delivery, toys.Shop, toys.InStock} {
		if err := s.tr.Set("ar", l.K(), testtext.Arabic(l.T(t.Context()))); err != nil {
			t.Fatal(err)
		}
	}
	for key, text := range map[string]string{"ui.nav.bookmarks": "Bookmarks", "ui.nav.recent": "Recently visited"} {
		if err := s.tr.Set("ar", key, testtext.Arabic(text)); err != nil {
			t.Fatal(err)
		}
	}
	s.bookmark("toys.view?id=7", "payouts.list", "carriers.list")
	s.visit("staff.list", "orders.view?id=1042", "toys.view?id=8")
	a := s.edit()
	a.press("section")
	a.press("find", "name_en", "Every day", "find", "chart")
	a.press("icon:chart-pie")
	s.arranged = a.page
	address, _, _ := serve(t, s)
	for file, page := range map[string]string{
		"wide":       "/shop/carriers",
		"wide-rtl":   "/shop/carriers?in=ar",
		"closed":     "/shop/",
		"phone":      "/phone?to=/shop/carriers",
		"phone-rtl":  "/phone?to=/shop/carriers?in=ar",
		"show":       "/shop/menu",
		"edit":       "/shop/menu/edit",
		"edit-rtl":   "/shop/menu/edit?in=ar",
		"edit-open":  "/arranging",
		"phone-edit": "/closed?to=/shop/menu/edit",
		"phone-open": "/closed?to=/arranging",
		"record":     "/shop/toys/7",
	} {
		out, err := exec.CommandContext(t.Context(), name, "--headless", "--disable-gpu", "--no-first-run", "--hide-scrollbars",
			"--user-data-dir="+filepath.Join(t.TempDir(), "profile"), "--window-size=1000,1000", "--virtual-time-budget=5000",
			"--screenshot="+filepath.Join(to, file+".png"), address+page).CombinedOutput()
		if err != nil {
			t.Errorf("%s: %v\n%s", file, err, strings.TrimSpace(string(out)))
		}
	}
}
