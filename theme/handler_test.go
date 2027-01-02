package theme

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
)

type cfg struct {
	Defaults
	brand, font, radius string
}

func (c *cfg) ThemeBrandColor() string { return c.brand }
func (c *cfg) ThemeFontSans() string   { return c.font }
func (c *cfg) ThemeRadius() string     { return c.radius }

func newCfg() *cfg {
	d := Defaults{}
	return &cfg{brand: d.ThemeBrandColor(), font: d.ThemeFontSans(), radius: d.ThemeRadius()}
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
	return w
}

func scriptNames(t *testing.T) []string {
	t.Helper()
	files, err := fs.Glob(assetFS, "js/*.js")
	if err != nil || len(files) == 0 {
		t.Fatalf("no script modules: %v", err)
	}
	sort.Strings(files)
	for i, f := range files {
		files[i] = path.Base(f)
	}
	return files
}

// A served script is its source without the lines that are only a comment, on
// the same line numbers. A line inside a template string is no comment, and
// none starts like one.
func TestServedScriptsLoseOnlyComments(t *testing.T) {
	bundle, err := defaultBundle()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range scriptNames(t) {
		src, err := assetFS.ReadFile("js/" + name)
		if err != nil {
			t.Fatal(err)
		}
		from, to := strings.Split(string(src), "\n"), strings.Split(string(bundle.Files[name]), "\n")
		if len(from) != len(to) {
			t.Errorf("%s: %d lines served of %d", name, len(to), len(from))
			continue
		}
		quotes := 0
		for i, l := range from {
			comment := strings.HasPrefix(strings.TrimSpace(l), "//")
			if want := map[bool]string{false: l}[comment]; to[i] != want {
				t.Errorf("%s:%d: %q, want %q", name, i+1, to[i], want)
			}
			if comment && quotes%2 != 0 {
				t.Errorf("%s:%d: a template string's line is taken for a comment", name, i+1)
			}
			if !comment {
				quotes += strings.Count(l, "`")
			}
		}
	}
}

func TestScriptBudget(t *testing.T) {
	const budget = 37 * 1024 // neozp D12 (R2), 2026-11-30, and 1 KB more for the bar (A40), 2027-01-02
	bundle, err := defaultBundle()
	if err != nil {
		t.Fatal(err)
	}
	files := scriptNames(t)
	var raw bytes.Buffer // what is served: without comments
	for _, f := range files {
		raw.Write(bundle.Files[f])
	}
	var gz bytes.Buffer
	w, err := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(raw.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	t.Logf("theme/js: %d modules, %d bytes raw, %d bytes gzipped (budget %d bytes)", len(files), raw.Len(), gz.Len(), budget)
	if gz.Len() > budget {
		t.Errorf("theme/js gzipped size %d bytes exceeds budget %d bytes", gz.Len(), budget)
	}
	// htmz gets a line of its own (A11 §7), outside ui's budget.
	var hz bytes.Buffer
	hw, _ := gzip.NewWriterLevel(&hz, gzip.BestCompression)
	hw.Write(htmzScript)
	hw.Close()
	t.Logf("htmz: %d bytes raw, %d bytes gzipped", len(htmzScript), hz.Len())
}

func TestBundle(t *testing.T) {
	b, err := newBundle()
	if err != nil {
		t.Fatal(err)
	}
	css := string(b.Files["ui.css"])
	if !strings.HasPrefix(css, "@layer ui.reset, ui.tokens, ui.base, ui.elements, ui.inputs, ui.components, ui.layout;") {
		t.Errorf("ui.css starts %q", css[:80])
	}
	for _, want := range []string{"--ui-color-brand-text: light-dark(", "@layer ui.tokens {", "[hidden]", "prefers-reduced-motion"} {
		if !strings.Contains(css, want) {
			t.Errorf("ui.css lacks %q", want)
		}
	}
	if _, ok := b.Files["ui.js"]; !ok {
		t.Error("no ui.js")
	}
	if !bytes.Equal(b.Files["htmz.min.js"], htmzScript) || !bytes.Contains(htmzScript, []byte(`htmz`)) {
		t.Error("the bundle's htmz.min.js isn't htmz's embedded build")
	}
	again, _ := newBundle()
	if again.Hash != b.Hash {
		t.Errorf("hash not stable: %s, %s", b.Hash, again.Hash)
	}
}

func TestHandler(t *testing.T) {
	c := newCfg()
	th, err := New("/ui", c)
	if err != nil {
		t.Fatal(err)
	}
	hash := th.bundle.Hash

	w := get(t, th, "/ui/"+hash+"/ui.css")
	if w.Code != 200 || w.Header().Get("Cache-Control") != immutable || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/css") {
		t.Errorf("ui.css: %d %q %q", w.Code, w.Header().Get("Cache-Control"), w.Header().Get("Content-Type"))
	}
	if w := get(t, th, "/ui/"+hash+"/ui.js"); w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/javascript") {
		t.Errorf("ui.js: %d %q", w.Code, w.Header().Get("Content-Type"))
	}
	if w := get(t, th, "/ui/0123456789ab/ui.css"); w.Code != 404 {
		t.Errorf("another release's hash: %d, want 404", w.Code)
	}

	_, h1 := th.runtime.current()
	w = get(t, th, "/ui/theme/"+h1+".css")
	if w.Code != 200 || w.Header().Get("Cache-Control") != immutable {
		t.Errorf("current theme: %d %q", w.Code, w.Header().Get("Cache-Control"))
	}

	// An admin changes the brand: the hash changes, the old URL still
	// answers, with the new theme and no caching.
	c.brand = "#b4f601"
	_, h2 := th.runtime.current()
	if h2 == h1 {
		t.Fatal("hash unchanged after a change")
	}
	w = get(t, th, "/ui/theme/"+h1+".css")
	if w.Code != 200 || w.Header().Get("Cache-Control") != "no-cache" || !strings.Contains(w.Body.String(), "--ui-color-brand: #b4f601;") {
		t.Errorf("stale theme URL: %d %q\n%s", w.Code, w.Header().Get("Cache-Control"), w.Body.String())
	}

	var head strings.Builder
	if err := th.Head().Render(context.Background(), &head); err != nil {
		t.Fatal(err)
	}
	// In A11 §2's order: the config, the stylesheets, the sections' script, which runs
	// at once, htmz, ui's script.
	at := -1
	for _, want := range []string{`<meta name="htmx-config" content="{&#34;includeIndicatorStyles&#34;:false,`, `href="/ui/` + hash + `/ui.css"`, `href="/ui/theme/` + h2 + `.css"`, `<script src="/ui/` + hash + `/sections.js"></script>`, `<script src="/ui/` + hash + `/htmz.min.js" defer></script>`, `<script type="module" src="/ui/` + hash + `/ui.js">`} {
		i := strings.Index(head.String(), want)
		if i < 0 {
			t.Errorf("head lacks %s:\n%s", want, head.String())
			continue
		}
		if i < at {
			t.Errorf("head has %s out of order:\n%s", want, head.String())
		}
		at = i
	}
	if w := get(t, th, "/ui/"+hash+"/htmz.min.js"); w.Code != 200 || w.Header().Get("Cache-Control") != immutable || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/javascript") || !bytes.Equal(w.Body.Bytes(), htmzScript) {
		t.Errorf("htmz.min.js: %d %q %q", w.Code, w.Header().Get("Cache-Control"), w.Header().Get("Content-Type"))
	}
}

// ui's config is JSON htmz can read, with the 422 rule ahead of the other
// 4xx (A11 §2, W14).
func TestHTMXConfig(t *testing.T) {
	var c struct {
		IncludeIndicatorStyles  *bool    `json:"includeIndicatorStyles"`
		AllowEval               *bool    `json:"allowEval"`
		HistoryCacheSize        *int     `json:"historyCacheSize"`
		Observe                 *bool    `json:"observe"`
		BoostDocumentAttributes []string `json:"boostDocumentAttributes"`
		ResponseHandling        []struct {
			Code  string `json:"code"`
			Swap  bool   `json:"swap"`
			Error *bool  `json:"error"`
		} `json:"responseHandling"`
	}
	dec := json.NewDecoder(strings.NewReader(htmxConfig))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		t.Fatal(err)
	}
	if c.IncludeIndicatorStyles == nil || *c.IncludeIndicatorStyles || c.AllowEval == nil || *c.AllowEval || c.HistoryCacheSize == nil || *c.HistoryCacheSize != 0 || c.Observe == nil || !*c.Observe {
		t.Errorf("config: %s", htmxConfig)
	}
	if strings.Join(c.BoostDocumentAttributes, " ") != "lang dir" {
		t.Errorf("boostDocumentAttributes: %v", c.BoostDocumentAttributes)
	}
	var codes []string
	for _, r := range c.ResponseHandling {
		codes = append(codes, r.Code)
		if r.Code == "422" && (!r.Swap || r.Error == nil || *r.Error) {
			t.Errorf("422 must swap without error: %+v", r)
		}
	}
	if strings.Join(codes, " ") != "204 [23].. 422 [45].. ..." {
		t.Errorf("responseHandling order: %v", codes)
	}
}

func TestRuntimeRejectsInjection(t *testing.T) {
	c := newCfg()
	c.brand = "#fff; } body { display: none"
	c.font = `x; } @import "https://evil.example/x.css`
	c.radius = "1rem; } *{"
	css, _ := newRuntime(c).current()
	s := string(css)
	for _, bad := range []string{"display: none", "@import", "evil", "*{"} {
		if strings.Contains(s, bad) {
			t.Errorf("theme stylesheet contains %q:\n%s", bad, s)
		}
	}
	d := Defaults{}
	for _, want := range []string{"--ui-color-brand: " + d.ThemeBrandColor() + ";", "--ui-font-sans: " + d.ThemeFontSans() + ";", "--ui-radius: " + d.ThemeRadius() + ";"} {
		if !strings.Contains(s, want) {
			t.Errorf("invalid value didn't fall back: want %q in\n%s", want, s)
		}
	}
	if strings.Count(s, "{") != strings.Count(s, "}") {
		t.Errorf("unbalanced braces:\n%s", s)
	}
}

func TestValidators(t *testing.T) {
	for _, s := range []string{"#abc", "#A1B2C3"} {
		if !isColor(s) {
			t.Errorf("ValidColor(%q) = false", s)
		}
	}
	for _, s := range []string{"abc", "#abcd", "red", "#fff;", "rgb(0 0 0)"} {
		if isColor(s) {
			t.Errorf("ValidColor(%q) = true", s)
		}
	}
	for _, s := range []string{"0", "4px", "0.5rem", "2rem", "32px"} {
		if !isRadius(s) {
			t.Errorf("ValidLength(%q) = false", s)
		}
	}
	for _, s := range []string{"33px", "3rem", "-1px", "1", "1vw", "calc(1px)"} {
		if isRadius(s) {
			t.Errorf("ValidLength(%q) = true", s)
		}
	}
	for _, s := range []string{`system-ui, sans-serif`, `"Noto Sans Arabic", "Segoe UI", sans-serif`, `Inter, 'Segoe UI', sans-serif`} {
		if !isFont(s) {
			t.Errorf("ValidFont(%q) = false", s)
		}
	}
	for _, s := range []string{`Comic Sans`, `"a\"b"`, `x; }`, `url(x)`, `"x"; color: red`, `Inter,`, `'x"`} {
		if isFont(s) {
			t.Errorf("ValidFont(%q) = true", s)
		}
	}
}

func TestPrefix(t *testing.T) {
	for _, p := range []string{"", "ui", "//evil.example", "/ui//x", "/ui?x", `/ui"`, "/ui\tx", "/u i"} {
		if _, err := New(p, Defaults{}); err == nil {
			t.Errorf("New(%q) accepted", p)
		}
	}
	if _, err := New("/ui", nil); err == nil {
		t.Error("New with a nil Config accepted")
	}
}

func TestRuntimeConcurrent(t *testing.T) {
	c := &lockedCfg{cfg: *newCfg()}
	r := newRuntime(c)
	done := make(chan bool)
	for i := range 8 {
		go func() {
			for j := range 50 {
				if i == 0 && j%10 == 0 {
					c.set(fmt.Sprintf("#%06x", j*0x10203))
				}
				css, hash := r.current()
				if len(css) == 0 || len(hash) != 12 {
					t.Error("empty theme")
				}
			}
			done <- true
		}()
	}
	for range 8 {
		<-done
	}
}

type lockedCfg struct {
	mu  sync.Mutex
	cfg cfg
}

func (c *lockedCfg) set(brand string) { c.mu.Lock(); c.cfg.brand = brand; c.mu.Unlock() }
func (c *lockedCfg) ThemeBrandColor() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cfg.brand
}
func (c *lockedCfg) ThemeDangerColor() string  { return c.cfg.ThemeDangerColor() }
func (c *lockedCfg) ThemeWarningColor() string { return c.cfg.ThemeWarningColor() }
func (c *lockedCfg) ThemeSuccessColor() string { return c.cfg.ThemeSuccessColor() }
func (c *lockedCfg) ThemeInfoColor() string    { return c.cfg.ThemeInfoColor() }
func (c *lockedCfg) ThemeFontSans() string     { return c.cfg.ThemeFontSans() }
func (c *lockedCfg) ThemeFontMono() string     { return c.cfg.ThemeFontMono() }
func (c *lockedCfg) ThemeRadius() string       { return c.cfg.ThemeRadius() }

// The bundle is served gzipped when the client accepts it, with Vary and
// an ETag per encoding (neozp D12, R2).
func TestBundleEncoding(t *testing.T) {
	th, err := New("/ui", Defaults{})
	if err != nil {
		t.Fatal(err)
	}
	path := "/ui/" + th.bundle.Hash + "/ui.js"
	serve := func(h map[string]string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		for k, v := range h {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		th.ServeHTTP(w, r)
		return w
	}
	want := th.bundle.Files["ui.js"]

	plain := serve(nil)
	if plain.Header().Get("Content-Encoding") != "" || !bytes.Equal(plain.Body.Bytes(), want) {
		t.Fatalf("without Accept-Encoding: encoding %q, %d bytes", plain.Header().Get("Content-Encoding"), plain.Body.Len())
	}
	if plain.Header().Get("Vary") != "Accept-Encoding" {
		t.Errorf("Vary = %q", plain.Header().Get("Vary"))
	}

	gz := serve(map[string]string{"Accept-Encoding": "br, gzip;q=0.8"})
	if gz.Header().Get("Content-Encoding") != "gzip" || gz.Header().Get("Vary") != "Accept-Encoding" {
		t.Fatalf("gzip: encoding %q, vary %q", gz.Header().Get("Content-Encoding"), gz.Header().Get("Vary"))
	}
	if gz.Header().Get("Content-Length") != strconv.Itoa(gz.Body.Len()) {
		t.Errorf("Content-Length %q for %d bytes", gz.Header().Get("Content-Length"), gz.Body.Len())
	}
	zr, err := gzip.NewReader(bytes.NewReader(gz.Body.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(zr)
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("gzipped body doesn't decompress to ui.js: %v", err)
	}
	if gz.Header().Get("ETag") == plain.Header().Get("ETag") || gz.Header().Get("ETag") == "" {
		t.Errorf("ETags %q and %q: want one per encoding", gz.Header().Get("ETag"), plain.Header().Get("ETag"))
	}

	for _, ae := range []string{"gzip;q=0", "identity", "*;q=0", "gzip;q=0, *", "gzip;q=-1, *", "gzip;q=NaN, *", "gzip;q=2"} {
		if w := serve(map[string]string{"Accept-Encoding": ae}); w.Header().Get("Content-Encoding") != "" {
			t.Errorf("Accept-Encoding %q: got gzip", ae)
		}
	}
	if w := serve(map[string]string{"Accept-Encoding": "*"}); w.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf(`Accept-Encoding "*": want gzip`)
	}

	nm := serve(map[string]string{"Accept-Encoding": "gzip", "If-None-Match": gz.Header().Get("ETag")})
	if nm.Code != http.StatusNotModified || nm.Body.Len() != 0 {
		t.Errorf("If-None-Match: %d, %d bytes", nm.Code, nm.Body.Len())
	}
	if w := serve(map[string]string{"If-None-Match": gz.Header().Get("ETag")}); w.Code != 200 {
		t.Errorf("the gzip tag matched the plain body: %d", w.Code)
	}
	if nm.Header().Get("Content-Encoding") != "" || nm.Header().Get("ETag") == "" {
		t.Errorf("304 headers: %v", nm.Header())
	}
	for _, inm := range []string{`"other", W/` + gz.Header().Get("ETag"), "*"} {
		if w := serve(map[string]string{"Accept-Encoding": "gzip", "If-None-Match": inm}); w.Code != http.StatusNotModified {
			t.Errorf("If-None-Match %s: %d", inm, w.Code)
		}
	}
	if w := serve(map[string]string{"If-None-Match": "W/*"}); w.Code != 200 {
		t.Errorf("If-None-Match W/*: %d", w.Code)
	}
	if plain.Header().Get("Content-Length") != strconv.Itoa(len(want)) {
		t.Errorf("plain Content-Length %q", plain.Header().Get("Content-Length"))
	}

	r := httptest.NewRequest("HEAD", path, nil)
	r.Header.Set("Accept-Encoding", "gzip")
	hw := httptest.NewRecorder()
	th.ServeHTTP(hw, r)
	if hw.Code != 200 || hw.Body.Len() != 0 || hw.Header().Get("Content-Length") != gz.Header().Get("Content-Length") || hw.Header().Get("Content-Encoding") != "gzip" {
		t.Errorf("HEAD: %d, %d bytes, %v", hw.Code, hw.Body.Len(), hw.Header())
	}
}
