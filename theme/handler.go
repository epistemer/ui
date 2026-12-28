package theme

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// Theme serves ui's assets and the run-time theme under a prefix, and
// renders the head tags that load them.
type Theme struct {
	prefix  string // such as "/ui", without a trailing slash
	bundle  *bundle
	runtime *runtimeTheme
}

// New returns a Theme mounted at prefix, reading run-time values from c.
// The prefix is a path on the app's own origin: it starts with one slash.
func New(prefix string, c Config) (*Theme, error) {
	badByte := strings.ContainsFunc(prefix, func(r rune) bool { return r < 0x21 || r == 0x7f })
	if !strings.HasPrefix(prefix, "/") || strings.Contains(prefix, "//") || badByte || strings.ContainsAny(prefix, `\?#"'<>`) {
		return nil, fmt.Errorf("theme: prefix %q: want a path on this origin, such as /ui", prefix)
	}
	if c == nil {
		return nil, fmt.Errorf("theme: New(%q, nil): pass theme.Defaults{} for the token table's values", prefix)
	}
	b, err := defaultBundle()
	if err != nil {
		return nil, err
	}
	return &Theme{prefix: strings.TrimSuffix(prefix, "/"), bundle: b, runtime: newRuntime(c)}, nil
}

const immutable = "public, max-age=31536000, immutable"

// ServeHTTP serves <prefix>/<hash>/<file>, <prefix>/theme/<hash>.css and the
// tab's icon at <prefix>/theme/<hash>/<letter>.svg.
func (t *Theme) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rest, ok := strings.CutPrefix(r.URL.Path, t.prefix+"/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	if name, ok := strings.CutPrefix(rest, "theme/"); ok {
		body, hash := t.runtime.current()
		kind, now := "text/css; charset=utf-8", hash+".css"
		if _, icon, ok := strings.Cut(name, "/"); ok {
			if body, ok = t.runtime.tabIcon(icon); !ok {
				http.NotFound(w, r)
				return
			}
			kind, now = "image/svg+xml", hash+"/"+icon
		}
		w.Header().Set("Content-Type", kind)
		if name == now {
			w.Header().Set("Cache-Control", immutable)
		} else {
			// A page rendered before a change: give it the current theme,
			// and don't let anything cache it under the old name.
			w.Header().Set("Cache-Control", "no-cache")
		}
		w.Write(body)
		return
	}
	hash, file, ok := strings.Cut(rest, "/")
	if !ok || hash != t.bundle.Hash {
		http.NotFound(w, r)
		return
	}
	b, ok := t.bundle.Files[file]
	if !ok {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	switch {
	case strings.HasSuffix(file, ".css"):
		h.Set("Content-Type", "text/css; charset=utf-8")
	case strings.HasSuffix(file, ".js"):
		h.Set("Content-Type", "text/javascript; charset=utf-8")
	}
	h.Set("Cache-Control", immutable)
	h.Set("Vary", "Accept-Encoding")
	// The release hash names the bytes; each encoding gets its own tag.
	etag := `"` + t.bundle.Hash + `"`
	if gz, ok := t.bundle.Gzip[file]; ok && acceptsGzip(r.Header.Values("Accept-Encoding")) {
		b, etag = gz, `"`+t.bundle.Hash+`-gzip"`
		h.Set("Content-Encoding", "gzip")
	}
	h.Set("ETag", etag)
	if (r.Method == http.MethodGet || r.Method == http.MethodHead) && matchesETag(r.Header.Values("If-None-Match"), etag) {
		// A 304 carries the validators and caching headers only.
		h.Del("Content-Type")
		h.Del("Content-Encoding")
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.Set("Content-Length", strconv.Itoa(len(b)))
	if r.Method == http.MethodHead {
		return
	}
	w.Write(b)
}

// acceptsGzip reports whether Accept-Encoding admits gzip: named, or
// through "*", with a quality above zero (RFC 9110 §12.5.3). A quality
// outside 0–1, or one that doesn't parse, counts as zero.
func acceptsGzip(values []string) bool {
	var gzip, star float64
	var gzipSeen, starSeen bool
	for _, v := range values {
		for _, part := range strings.Split(v, ",") {
			name, params, _ := strings.Cut(strings.TrimSpace(part), ";")
			q := 1.0
			for _, p := range strings.Split(params, ";") {
				k, val, ok := strings.Cut(strings.TrimSpace(p), "=")
				if ok && strings.EqualFold(strings.TrimSpace(k), "q") {
					f, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
					if err != nil || !(f >= 0 && f <= 1) {
						f = 0
					}
					q = f
				}
			}
			switch strings.ToLower(strings.TrimSpace(name)) {
			case "gzip", "x-gzip":
				gzip, gzipSeen = q, true
			case "*":
				star, starSeen = q, true
			}
		}
	}
	if gzipSeen {
		return gzip > 0
	}
	return starSeen && star > 0
}

// matchesETag reports whether If-None-Match is "*" or names etag, by
// RFC 9110 §13.1.2's weak comparison. ui's tags hold no commas, so a
// list splits on them.
func matchesETag(values []string, etag string) bool {
	for _, v := range values {
		if strings.TrimSpace(v) == "*" {
			return true
		}
		for _, tag := range strings.Split(v, ",") {
			if strings.TrimPrefix(strings.TrimSpace(tag), "W/") == etag {
				return true
			}
		}
	}
	return false
}

// Head renders ui's htmx config, the stylesheet, the theme stylesheet,
// the script that opens the navigation's sections as they were left (A36), htmz
// and ui's script, in that order (amendment A11 §2). The theme's
// tokens come after ui's own, in the same layer. The sections' script runs
// at once, before the page is drawn. htmz is a deferred
// classic script and ui.js a module: both run after parsing, in document
// order, and htmz processes the page on DOMContentLoaded, after both. An
// app adds or overrides config keys with its own htmx-config meta after
// Head; htmz merges them by key, the later winning.
func (t *Theme) Head() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		_, hash := t.runtime.current()
		base := t.prefix + "/" + t.bundle.Hash + "/"
		_, err := io.WriteString(w,
			`<meta name="htmx-config" content="`+templ.EscapeString(htmxConfig)+`">`+
				`<link rel="stylesheet" href="`+templ.EscapeString(base+"ui.css")+`">`+
				`<link rel="stylesheet" href="`+templ.EscapeString(t.prefix+"/theme/"+hash+".css")+`">`+
				`<script src="`+templ.EscapeString(base+"sections.js")+`"></script>`+
				`<script src="`+templ.EscapeString(base+htmzFile)+`" defer></script>`+
				`<script type="module" src="`+templ.EscapeString(base+"ui.js")+`"></script>`)
		return err
	})
}
