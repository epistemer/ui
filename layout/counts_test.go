package layout

import (
	"context"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
)

func shell(a AppSpec) templ.Component {
	return with(a, templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := with(AppNav, templ.Raw("nav")).Render(ctx, w); err != nil {
			return err
		}
		return with(AppMain, templ.Raw("main")).Render(ctx, w)
	}))
}

// The navigation names where its counts are read, for a viewer who may open that.
func TestAppCounts(t *testing.T) {
	const has = `data-ui-counts="/waiting?of=me" data-ui-counts-every="60000" data-ui-counts-inside="(something in it waits)"`
	counted := shell(App().Counts(ui.URL("/waiting?of=me"), time.Minute))
	contains(t, render(t, counted), `<nav id="ui-app-nav" class="ui-app-nav" aria-label="Main" `+has+`>`)
	none := func(what, html string) {
		t.Helper()
		if strings.Contains(html, "data-ui-counts") {
			t.Errorf("%s: %s", what, html)
		}
	}
	none("an app that asks for none", render(t, shell(App())))
	none("a viewer who may not open it", renderCtx(t, actions.Gate.With(context.Background(), func(ui.Link) bool { return false }), counted))
	panicsWith(t, "too often", "more often than every second", shell(App().Counts(ui.URL("/waiting"), time.Second-1)))
}

func TestNavCounts(t *testing.T) {
	w := httptest.NewRecorder()
	if err := NavCounts(w, httptest.NewRequest("GET", "/waiting", nil), NavCount{To: ui.URL("/orders"), Waiting: 3},
		NavCount{To: ui.URL("/toys")}, NavCount{To: ui.URL("/bills?state=late"), Waiting: 1200},
		NavCount{Waiting: 5}, NavCount{To: ui.URL("javascript:x"), Waiting: 5}); err != nil {
		t.Fatal(err)
	}
	want := `{"counts":[{"to":"/orders","number":"3","says":"(3 waiting)"},{"to":"/bills?state=late","number":"1200","says":"(1200 waiting)"}]}`
	if got := w.Body.String(); got != want {
		t.Errorf("%s, want %s", got, want)
	}
	if h := w.Header(); h.Get("Content-Type") != "application/json" || h.Get("Cache-Control") != "no-store" {
		t.Errorf("headers %v", h)
	}
	w = httptest.NewRecorder()
	if err := NavCounts(w, httptest.NewRequest("GET", "/waiting", nil)); err != nil || w.Body.String() != `{"counts":[]}` {
		t.Errorf("with nothing: %s, %v", w.Body.String(), err)
	}
}
