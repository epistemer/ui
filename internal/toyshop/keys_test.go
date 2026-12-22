package toyshop

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/epistemer/ui/uitest"
)

// TestStoreKey makes a till's key in the action dialog and on a page of its
// own: the answer to the POST shows it once and isn't kept by a cache, and
// the shop keeps only its hash.
func TestStoreKey(t *testing.T) {
	h, s := server(t)
	styles := css(t)
	dlg := map[string]string{"HX-Request": "true", "HX-Target": "ui-action-dialog-body"}

	if html := do(h, "GET", "/shop/orders", "", nil).Body.String(); !strings.Contains(html, `hx-get="/shop/keys/new"`) {
		t.Error("the orders page doesn't offer a new store key")
	}
	if w := do(h, "GET", "/shop/keys/new", "", dlg); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `hx-target="#ui-action-dialog-body"`) {
		t.Errorf("the dialog's form: %d\n%s", w.Code, w.Body)
	}
	if w := do(h, "POST", "/shop/keys/new", "till=", dlg); w.Code != http.StatusUnprocessableEntity || strings.Contains(w.Body.String(), "ui-secret") {
		t.Errorf("a key for no till: %d\n%s", w.Code, w.Body)
	}

	value := regexp.MustCompile(`<code class="ui-secret-value"[^>]*>([^<]+)</code>`)
	seen := map[string]bool{}
	for name, hx := range map[string]map[string]string{"dialog": dlg, "page": nil} {
		w := do(h, "POST", "/shop/keys/new", "till=Front", hx)
		html := w.Body.String()
		if w.Code != http.StatusOK || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(html, "<html") != (hx == nil) {
			t.Errorf("%s: %d %v", name, w.Code, w.Header())
		}
		m := value.FindStringSubmatch(html)
		if m == nil {
			t.Fatalf("%s: no key in\n%s", name, html)
		}
		key := m[1]
		if strings.Count(html, key) != 1 || seen[key] {
			t.Errorf("%s: the key is there twice, or was made before", name)
		}
		seen[key] = true
		for k, v := range w.Header() {
			if strings.Contains(strings.Join(v, " "), key) {
				t.Errorf("%s: the header %s holds the key", name, k)
			}
		}
		if till, ok := s.KeyOf(key); !ok || till != "Front" {
			t.Errorf("%s: the shop doesn't know its key", name)
		}
		uitest.CheckIDs(t, html, external)
		uitest.CheckNames(t, html)
		uitest.CheckSelectors(t, html, styles)
	}
}
