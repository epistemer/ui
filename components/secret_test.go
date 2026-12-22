package components

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
)

// A new key or password, shown one time (amendment A20).

var storeKey = i18n.Static("New store key")

func TestSecret(t *testing.T) {
	const value = "toy-9QmZ4tVb7Xw2"
	html := render(t, Secret(storeKey, value))
	wants(t, html,
		`<ui-secret class="ui-secret"`,
		`<span class="ui-secret-label">New store key</span>`,
		// Nothing around the value: its text is what is copied.
		`<code class="ui-secret-value" dir="ltr" translate="no">`+value+`</code>`,
		`aria-label="Copy New store key"`,
		`<p class="ui-secret-status ui-visually-hidden" role="status"></p>`,
		`&#34;copied&#34;:&#34;Copied&#34;`,
	)
	if n := strings.Count(html, value); n != 1 {
		t.Errorf("the value is there %d times, want once:\n%s", n, html)
	}
	// No dead button: it is hidden until the script shows it.
	button := html[strings.Index(html, "<button"):]
	button = button[:strings.Index(button, ">")+1]
	wants(t, button, ` hidden`, `type="button"`, ` data-ui-copy`)
}

func TestSecretEscapes(t *testing.T) {
	html := render(t, Secret(i18n.Static(`Key for "A & B"`), `a<b>&"c' d`))
	wants(t, html, `translate="no">a&lt;b&gt;&amp;&#34;c&#39; d</code>`, `aria-label="Copy Key for &#34;A &amp; B&#34;"`)
	lacks(t, html, "<b>")
}

func TestSecretAttrs(t *testing.T) {
	s := Secret(storeKey, "k1")
	html := render(t, s.Attrs(templ.Attributes{"id": "store-key", "class": "shop-key", "data-ui-texts": "{}"}))
	wants(t, html, `class="ui-secret shop-key"`, `id="store-key"`, `&#34;copy&#34;`)
	lacks(t, render(t, s), "shop-key") // a copy, not the same spec
}

func TestSecretPanics(t *testing.T) {
	ctx := context.Background()
	mustPanic(t, "no label", func() { _ = Secret(nil, "k1").Render(ctx, nil) })
	mustPanic(t, "no label", func() { _ = Secret(i18n.Static(" "), "k1").Render(ctx, nil) })
	mustPanic(t, "no value", func() { _ = Secret(storeKey, " \n").Render(ctx, nil) })
	mustPanic(t, "no value", func() { _ = SecretSpec{label: storeKey}.Render(ctx, nil) })
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("the connection is gone") }

// Neither a panic, nor an error, nor a spec printed in a log has the value.
func TestSecretStaysOut(t *testing.T) {
	const value = "toy-9QmZ4tVb7Xw2"
	func() {
		defer func() {
			if got := fmt.Sprint(recover()); got == "<nil>" || strings.Contains(got, value) {
				t.Errorf("panic %q", got)
			}
		}()
		_ = Secret(nil, value).Render(context.Background(), nil)
	}()
	if err := Secret(storeKey, value).Render(context.Background(), brokenWriter{}); err == nil || strings.Contains(fmt.Sprintf("%v %+v %#v", err, err, err), value) {
		t.Errorf("error %v", err)
	}
	s := Secret(storeKey, value)
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q"} {
		if got := fmt.Sprintf(verb, s) + fmt.Sprintf(verb, &s); strings.Contains(got, value) {
			t.Errorf("%s prints the value: %s", verb, got)
		}
	}
}
