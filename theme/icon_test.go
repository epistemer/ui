package theme

import (
	"encoding/xml"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestTabIcon(t *testing.T) {
	c := newCfg()
	th, err := New("/ui", c)
	if err != nil {
		t.Fatal(err)
	}
	_, hash := th.runtime.current()
	at := func(name string) string { return "/ui/theme/" + hash + "/" + name }

	w := get(t, th, at("B.svg"))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/svg+xml" || w.Header().Get("Cache-Control") != immutable {
		t.Errorf("B.svg: %d %v", w.Code, w.Header())
	}
	for _, want := range []string{`fill="#2f5bd3"`, `fill="#ffffff"`, `>B</text>`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("B.svg has no %s: %s", want, w.Body)
		}
	}
	d := xml.NewDecoder(w.Body)
	for {
		if _, err := d.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("B.svg: %v", err)
		}
	}

	// A letter of any script, percent-encoded as the browser asks for it.
	if w := get(t, th, at("%CE%A9.svg")); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), ">\u03a9</text>") {
		t.Errorf("a letter that isn't Latin: %d %s", w.Code, w.Body)
	}
	// Anybody can write the address: one letter or digit, and nothing else.
	for _, name := range []string{"BB.svg", ".svg", "%3C.svg", "&.svg", "B.png", "B", "%FF.svg", "B/C.svg", "%20.svg"} {
		if w := get(t, th, at(name)); w.Code != http.StatusNotFound {
			t.Errorf("%s: %d %s, want 404", name, w.Code, w.Body)
		}
	}

	// A light brand has a dark letter, and the old address isn't kept.
	c.brand = "#ffd400"
	w = get(t, th, at("B.svg"))
	if !strings.Contains(w.Body.String(), `fill="#ffd400"`) || !strings.Contains(w.Body.String(), `fill="#000000"`) || w.Header().Get("Cache-Control") != "no-cache" {
		t.Errorf("after a change of the brand's colour: %v %s", w.Header(), w.Body)
	}
}
