package stories

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/catalog/catalogtest"
	"github.com/epistemer/ui/internal/themehook"
)

// TestStories runs every check on every variant of ui's own stories, and
// the reverse check on ui's CSS: every component rule is used by some
// story (visual-interface.md §9.1).
func TestStories(t *testing.T) {
	themehook.ReverseCheck = true
	themehook.ScriptSelectors = map[string]bool{
		".ui-tristate-track":             true,
		".ui-tristate-track[data-state]": true,
		".ui-tristate-knob":              true,
		".ui-tristate-state":             true,
		".ui-calendar-popup":             true, // a date's calendar (A35)
		".ui-calendar-head":              true,
		".ui-calendar-days":              true,
		".ui-calendar-foot":              true,
		".ui-zoom":                       true, // the zoom dialog (A11 §6.2)
		".ui-zoom-image":                 true,
		".ui-nav-count":                  true, // how much waits (A31)
		".ui-nav-count[data-inside]":     true, // and that something in a closed section does (A36)
	}
	defer func() {
		themehook.ReverseCheck = false
		themehook.ScriptSelectors = nil
	}()
	catalogtest.Check(t, All())
}

// The account menu asks the page's own gate, as an app that copies it must.
func TestAccountMenuAsksTheGate(t *testing.T) {
	var b strings.Builder
	ctx := actions.Gate.With(ui.WithIDs(context.Background(), ui.Sequence("t")), func(l ui.Link) bool { return l.URL() == "/account" })
	if err := accountMenu().Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	if got := b.String(); !strings.Contains(got, `"/account"`) || strings.Contains(got, "/account/devices") || strings.Contains(got, "/sign-out") {
		t.Errorf("a gate that allows /account alone:\n%s", got)
	}
}

func TestDemoCustomerSearch(t *testing.T) {
	mux := http.NewServeMux()
	Demo(mux)

	// Substring, case-insensitive.
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/demo/customers/search?q=ANN", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `data-value="7"`) || !strings.Contains(w.Body.String(), "Ann Lee") || strings.Contains(w.Body.String(), "data-ui-more") {
		t.Errorf("q=ANN: %d\n%s", w.Code, w.Body.String())
	}

	// An app's own handler without paging shows its first page only
	// (A11 §4): no more item, no next link.
	w = httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/demo/customers/search", nil))
	if body := w.Body.String(); w.Code != http.StatusOK || strings.Count(body, `role="option"`) != 20 || strings.Contains(body, "data-ui-more") || strings.Contains(body, "data-ui-next") {
		t.Errorf("empty q: %d\n%s", w.Code, body)
	}
}
