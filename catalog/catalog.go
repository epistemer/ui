// Package catalog shows components in their states (visual-interface.md
// §9): a registry of stories and the pages that show each variant in LTR
// and RTL, light and dark, with a width switcher and a token panel that
// re-themes them live. Its URLs are relative, so mount it anywhere:
//
//	mux.Handle("/ui/", t) // the theme the frames link
//	mux.Handle("/catalog/", http.StripPrefix("/catalog", catalog.New(t, stories...)))
//
// catalogtest runs every check on every variant.
package catalog

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/a-h/templ"

	"github.com/epistemer/ui/internal/themehook"
	"github.com/epistemer/ui/theme"
)

// Variant is one state of a story.
//
// Render gets a bare context unless Context says otherwise: a component
// that reads the translator, the locale, the actions gate or the flash
// shows its empty case in it. Context (A14, neozp D13, Confab F46) gives the
// context a variant renders in: it is called with a background context and
// the locale being shown, and returns it with the app's providers set
// (i18n's translator and locale, actions.Gate, components.Flash).
//
// Locales are the locale codes to show the variant in. Empty, the variant
// is shown once with locale "". With several, the catalogue shows a block of
// frames for each, catalogtest renders each and keeps a golden for each,
// and Context is called with each code. Locales need a Context.
type Variant struct {
	Name    string
	Render  func(ctx context.Context) templ.Component
	Context func(ctx context.Context, locale string) context.Context
	Locales []string
}

// Shown is the locale codes the variant is rendered in: Locales, or one
// empty code.
func (v Variant) Shown() []string {
	if len(v.Locales) == 0 {
		return []string{""}
	}
	return v.Locales
}

// Rendered is the variant's component and the context to render it in, for
// locale (one of Shown).
func (v Variant) Rendered(ctx context.Context, locale string) (context.Context, templ.Component) {
	if v.Context != nil {
		ctx = v.Context(ctx, locale)
	}
	return ctx, v.Render(ctx)
}

// Story is a component shown in its variants. Name is "<package>/<name>".
type Story struct {
	Name     string
	Variants []Variant
}

// Catalog serves stories.
type Catalog struct {
	theme   *theme.Theme
	stories []Story
	mux     *http.ServeMux
}

//go:embed assets/*
var assets embed.FS

var (
	segment = regexp.MustCompile(`^[a-z0-9-]+/[a-z0-9-]+$`)
	// LocaleCode is what a locale of Variant.Locales looks like: letters,
	// digits and hyphens, starting with one, so a tag such as "pt-BR" is
	// fine and a golden file's name stays a safe one.
	LocaleCode = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*$`)
)

// New returns a catalogue of stories whose frames link t's stylesheet and
// script; the app mounts t too. It panics on a story name that isn't
// "<segment>/<segment>" of [a-z0-9-], a duplicate story, a story without
// variants, two variants of one story with the same name, Locales without a
// Context, or a locale that isn't a code of letters, digits and - (LocaleCode)
// or is repeated (without regard to case).
func New(t *theme.Theme, stories ...Story) *Catalog {
	if t == nil {
		panic("catalog: New with a nil theme")
	}
	seen := map[string]bool{}
	for _, s := range stories {
		switch {
		case !segment.MatchString(s.Name):
			panic(fmt.Sprintf("catalog: story %q: a name is <package>/<name>, of a-z, 0-9 and -", s.Name))
		case seen[s.Name]:
			panic(fmt.Sprintf("catalog: story %q registered twice", s.Name))
		case len(s.Variants) == 0:
			panic(fmt.Sprintf("catalog: story %q has no variants", s.Name))
		}
		seen[s.Name] = true
		names := map[string]bool{}
		for _, v := range s.Variants {
			if names[v.Name] || v.Name == "" || v.Render == nil {
				panic(fmt.Sprintf("catalog: story %q: variant %q is empty, has no Render, or appears twice", s.Name, v.Name))
			}
			names[v.Name] = true
			if len(v.Locales) > 0 && v.Context == nil {
				panic(fmt.Sprintf("catalog: story %q: variant %q has Locales and no Context to give them to", s.Name, v.Name))
			}
			codes := map[string]bool{}
			for _, l := range v.Locales {
				if !LocaleCode.MatchString(l) || codes[strings.ToLower(l)] {
					panic(fmt.Sprintf("catalog: story %q: variant %q: locale %q is not a code of letters, digits and - or appears twice", s.Name, v.Name, l))
				}
				codes[strings.ToLower(l)] = true
			}
		}
	}
	// A copy all the way down, so a caller's later change to a slice can't
	// bypass what was checked above.
	own := slices.Clone(stories)
	for i := range own {
		own[i].Variants = slices.Clone(own[i].Variants)
		for j := range own[i].Variants {
			own[i].Variants[j].Locales = slices.Clone(own[i].Variants[j].Locales)
		}
	}
	c := &Catalog{theme: t, stories: own, mux: http.NewServeMux()}
	c.mux.Handle("GET /assets/", http.FileServerFS(assets))
	c.mux.HandleFunc("GET /{$}", c.index)
	c.mux.HandleFunc("GET /story", c.story)
	c.mux.HandleFunc("GET /frame", c.frame)
	c.mux.HandleFunc("GET /tokens.json", c.tokens)
	return c
}

// ServeHTTP serves the index, a page per story, a frame per variant,
// direction and scheme, the catalogue's assets and the token panel.
func (c *Catalog) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Mounted with http.StripPrefix("/catalog/", …), the path loses its
	// leading slash, and the mux would answer with a redirect to the root,
	// out of the mount. Put the slash back.
	if !strings.HasPrefix(r.URL.Path, "/") {
		r2 := *r
		u := *r.URL
		u.Path = "/" + u.Path
		if u.RawPath != "" {
			u.RawPath = "/" + u.RawPath
		}
		r2.URL = &u
		r = &r2
	}
	c.mux.ServeHTTP(w, r)
}

// Stories returns the registered stories.
func (c *Catalog) Stories() []Story { return slices.Clone(c.stories) }

func (c *Catalog) find(name string) (Story, bool) {
	i := slices.IndexFunc(c.stories, func(s Story) bool { return s.Name == name })
	if i < 0 {
		return Story{}, false
	}
	return c.stories[i], true
}

func (c *Catalog) index(w http.ResponseWriter, r *http.Request) {
	if len(c.stories) == 0 {
		http.Error(w, "no stories", http.StatusNotFound)
		return
	}
	// A relative Location, written as it is: http.Redirect would make it
	// absolute from the path StripPrefix left, losing the mount point.
	w.Header().Set("Location", storyURL(c.stories[0].Name))
	w.WriteHeader(http.StatusFound)
}

func (c *Catalog) story(w http.ResponseWriter, r *http.Request) {
	s, ok := c.find(r.URL.Query().Get("name"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	render(w, r, shell(c.theme.Head(), c.stories, s))
}

// Frame directions and schemes, as the shell lays them out.
var (
	dirs    = []string{"ltr", "rtl"}
	schemes = []string{"light", "dark"}
)

func (c *Catalog) frame(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	s, ok := c.find(q.Get("story"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	i := slices.IndexFunc(s.Variants, func(v Variant) bool { return v.Name == q.Get("variant") })
	dir, scheme := q.Get("dir"), q.Get("scheme")
	if i < 0 || !slices.Contains(dirs, dir) || !slices.Contains(schemes, scheme) {
		http.NotFound(w, r)
		return
	}
	v := s.Variants[i]
	locale := q.Get("locale")
	if !slices.Contains(v.Shown(), locale) {
		http.NotFound(w, r)
		return
	}
	// anchor=off forces the script's placement of popovers, as in a
	// browser without anchor positioning.
	ctx, comp := v.Rendered(r.Context(), locale)
	// The request's context carries the frame's own providers; the variant's
	// Context adds the app's. The page renders in the variant's.
	render(w, r.WithContext(ctx), frame(c.theme.Head(), s.Name+" — "+v.Name, locale, dir, scheme, q.Get("anchor") == "off", comp))
}

// tokens answers the token panel: the run-time tokens for the values in
// the query (themeschema's key names), derived in Go as the theme
// stylesheet derives them.
func (c *Catalog) tokens(w http.ResponseWriter, r *http.Request) {
	values := map[string]string{}
	for k, v := range r.URL.Query() {
		if len(v) > 0 {
			values[k] = v[0]
		}
	}
	out := map[string]string{}
	for _, kv := range themehook.Tokens(values) {
		out[kv[0]] = kv[1]
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func render(w http.ResponseWriter, r *http.Request, c templ.Component) {
	// Render first, so a failing story is a 500 rather than half a page.
	var b bytes.Buffer
	if err := c.Render(r.Context(), &b); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// The catalogue runs under the CSP ui promises apps (ADR 0005).
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:")
	w.Write(b.Bytes())
}

func storyURL(name string) string {
	return "story?" + url.Values{"name": {name}}.Encode()
}

func frameURL(story, variant, locale, dir, scheme string) string {
	q := url.Values{"story": {story}, "variant": {variant}, "dir": {dir}, "scheme": {scheme}}
	if locale != "" {
		q.Set("locale", locale)
	}
	return "frame?" + q.Encode()
}
