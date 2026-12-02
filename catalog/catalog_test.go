package catalog_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/epistemer/ui/catalog"
	"github.com/epistemer/ui/theme"
)

func newCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	th, err := theme.New("/ui", theme.Defaults{})
	if err != nil {
		t.Fatal(err)
	}
	hello := templ.Raw(`<p>hello</p>`)
	return catalog.New(th, catalog.Story{Name: "x/hello", Variants: []catalog.Variant{
		{Name: "plain", Render: func(context.Context) templ.Component { return hello }},
		{Name: "with & space", Render: func(context.Context) templ.Component { return hello }},
	}})
}

func TestPages(t *testing.T) {
	c := newCatalog(t)
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	if w := get("/"); w.Code != 302 || w.Header().Get("Location") != "story?name=x%2Fhello" {
		t.Errorf("index: %d %q", w.Code, w.Header().Get("Location"))
	}
	w := get("/story?name=x/hello")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `aria-current="page"`) || strings.Count(w.Body.String(), "<iframe") != 8 ||
		!strings.Contains(w.Body.String(), `variant=with+%26+space`) || !strings.Contains(w.Body.String(), `id="variant-1"`) {
		t.Errorf("story page: %d\n%s", w.Code, w.Body.String())
	}
	if csp := w.Header().Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self'") || !strings.Contains(csp, "style-src 'self'") {
		t.Errorf("CSP %q", csp)
	}
	w = get("/frame?story=x/hello&variant=plain&dir=rtl&scheme=dark")
	body := w.Body.String()
	if w.Code != 200 || !strings.Contains(body, `dir="rtl"`) || !strings.Contains(body, `data-color-scheme="dark"`) || !strings.Contains(body, "<p>hello</p>") {
		t.Errorf("frame: %d\n%s", w.Code, body)
	}
	if w := get("/frame?story=x%2Fhello&variant=with+%26+space&dir=ltr&scheme=light"); w.Code != 200 {
		t.Errorf("escaped variant: %d", w.Code)
	}
	for _, bad := range []string{"/frame?story=x/hello&variant=plain&dir=up&scheme=dark", "/frame?story=x/none&variant=plain&dir=ltr&scheme=dark", "/story?name=none"} {
		if w := get(bad); w.Code != 404 {
			t.Errorf("%s: %d, want 404", bad, w.Code)
		}
	}
	w = get("/tokens.json?brand_color=%23b4f601")
	var tokens map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &tokens); err != nil {
		t.Fatal(err)
	}
	if tokens["--ui-color-brand"] != "#b4f601" || tokens["--ui-color-on-brand"] != "#000000" {
		t.Errorf("tokens: %v", tokens)
	}
}

// Mounted under a prefix, every link stays inside it.
func TestMounted(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/catalog/", http.StripPrefix("/catalog", newCatalog(t)))
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	if w := get("/catalog/"); w.Code != 302 || w.Header().Get("Location") != "story?name=x%2Fhello" {
		t.Errorf("index: %d %q", w.Code, w.Header().Get("Location"))
	}
	body := get("/catalog/story?name=x%2Fhello").Body.String()
	for _, abs := range []string{`href="/assets`, `src="/assets`, `src="/frame`, `href="/story`} {
		if strings.Contains(body, abs) {
			t.Errorf("story page links outside the mount: %s", abs)
		}
	}
	if w := get("/catalog/assets/catalog.css"); w.Code != 200 {
		t.Errorf("assets under the mount: %d", w.Code)
	}
	frame := get("/catalog/frame?story=x%2Fhello&variant=plain&dir=ltr&scheme=light")
	if frame.Code != 200 || strings.Contains(frame.Body.String(), `href="/assets`) {
		t.Errorf("frame under the mount: %d\n%s", frame.Code, frame.Body.String())
	}
	if w := get("/catalog/tokens.json?brand_color=%23000000"); w.Code != 200 || !strings.Contains(w.Body.String(), "--ui-color-brand") {
		t.Errorf("tokens under the mount: %d", w.Code)
	}
}

// Mounted with a trailing slash in the prefix, nothing escapes either.
func TestMountedTrailingSlash(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/catalog/", http.StripPrefix("/catalog/", newCatalog(t)))
	for _, path := range []string{"/catalog/", "/catalog/story?name=x%2Fhello", "/catalog/frame?story=x%2Fhello&variant=plain&dir=ltr&scheme=light"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if loc := w.Header().Get("Location"); strings.HasPrefix(loc, "/") || w.Code >= 300 && w.Code != 302 {
			t.Errorf("%s: %d, Location %q", path, w.Code, loc)
		}
	}
}

func TestNewPanics(t *testing.T) {
	th, _ := theme.New("/ui", theme.Defaults{})
	v := catalog.Variant{Name: "a", Render: func(context.Context) templ.Component { return templ.NopComponent }}
	bad := map[string][]catalog.Story{
		"bad name":                  {{Name: "Elements/Button", Variants: []catalog.Variant{v}}},
		"one segment":               {{Name: "button", Variants: []catalog.Variant{v}}},
		"duplicate":                 {{Name: "x/y", Variants: []catalog.Variant{v}}, {Name: "x/y", Variants: []catalog.Variant{v}}},
		"no variants":               {{Name: "x/y"}},
		"same variant":              {{Name: "x/y", Variants: []catalog.Variant{v, v}}},
		"locales without a context": {{Name: "x/y", Variants: []catalog.Variant{{Name: "a", Render: v.Render, Locales: []string{"en"}}}}},
		"locale twice":              {{Name: "x/y", Variants: []catalog.Variant{{Name: "a", Render: v.Render, Context: ctxOf, Locales: []string{"en", "en"}}}}},
		"locale not a code":         {{Name: "x/y", Variants: []catalog.Variant{{Name: "a", Render: v.Render, Context: ctxOf, Locales: []string{"-"}}}}},
		"locale twice by case":      {{Name: "x/y", Variants: []catalog.Variant{{Name: "a", Render: v.Render, Context: ctxOf, Locales: []string{"pt-BR", "pt-br"}}}}},
		"locale with a dot":         {{Name: "x/y", Variants: []catalog.Variant{{Name: "a", Render: v.Render, Context: ctxOf, Locales: []string{"../x"}}}}},
	}
	for name, stories := range bad {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: New accepted it", name)
				}
			}()
			catalog.New(th, stories...)
		}()
	}
}

func ctxOf(ctx context.Context, _ string) context.Context { return ctx }

type localeKey struct{}

// A variant with a Context renders in what it gives, in each of its
// locales (A14, F46): a frame per locale, and a frame for a locale the
// variant doesn't show is a 404.
func TestVariantContextAndLocales(t *testing.T) {
	th, err := theme.New("/ui", theme.Defaults{})
	if err != nil {
		t.Fatal(err)
	}
	c := catalog.New(th, catalog.Story{Name: "x/where", Variants: []catalog.Variant{{
		Name: "picker",
		Context: func(ctx context.Context, locale string) context.Context {
			return context.WithValue(ctx, localeKey{}, locale)
		},
		Render: func(ctx context.Context) templ.Component {
			return templ.Raw("<p>locale=" + ctx.Value(localeKey{}).(string) + "</p>")
		},
		Locales: []string{"en", "ar"},
	}}})
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		c.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	w := get("/story?name=x/where")
	if n := strings.Count(w.Body.String(), "<iframe"); n != 8 {
		t.Errorf("a block of 4 frames for each of 2 locales: %d frames\n%s", n, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "locale=ar") || !strings.Contains(w.Body.String(), "locale=en") {
		t.Errorf("the page doesn't link the ar frames:\n%s", w.Body.String())
	}
	for _, loc := range []string{"en", "ar"} {
		f := get("/frame?story=x/where&variant=picker&dir=ltr&scheme=light&locale=" + loc)
		if f.Code != 200 || !strings.Contains(f.Body.String(), "<p>locale="+loc+"</p>") {
			t.Errorf("%s: %d\n%s", loc, f.Code, f.Body.String())
		}
	}
	// The frame's page is in the locale it shows.
	if f := get("/frame?story=x/where&variant=picker&dir=ltr&scheme=light&locale=ar"); !strings.Contains(f.Body.String(), `<html lang="ar"`) {
		t.Errorf("the frame's lang:\n%s", f.Body.String())
	}
	for _, bad := range []string{"", "&locale=fr", "&locale=EN"} {
		if f := get("/frame?story=x/where&variant=picker&dir=ltr&scheme=light" + bad); f.Code != 404 {
			t.Errorf("%q: %d, want 404 (the variant is shown in en and ar only)", bad, f.Code)
		}
	}
}

// A caller changing its slices after New can't add a locale New never saw.
func TestNewCopiesLocales(t *testing.T) {
	th, _ := theme.New("/ui", theme.Defaults{})
	locales := []string{"ar"}
	c := catalog.New(th, catalog.Story{Name: "x/y", Variants: []catalog.Variant{{
		Name: "a", Context: ctxOf, Locales: locales,
		Render: func(context.Context) templ.Component { return templ.NopComponent },
	}}})
	locales[0] = "../../evil"
	w := httptest.NewRecorder()
	c.ServeHTTP(w, httptest.NewRequest("GET", "/frame?story=x/y&variant=a&dir=ltr&scheme=light&locale=../../evil", nil))
	if w.Code != 404 {
		t.Errorf("a locale New never saw: %d, want 404", w.Code)
	}
}
