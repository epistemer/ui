package links

import (
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/a-h/templ"

	"github.com/epistemer/ui"
)

type route struct{ path string }

func (r route) URL() string { return r.path }

type ptrRoute struct{ path string }

func (r *ptrRoute) URL() string { return r.path }

func TestHref(t *testing.T) {
	for _, c := range []struct {
		l    ui.Link
		want templ.SafeURL
	}{
		{nil, ""},
		{ui.URL(""), ""},
		{ui.URL("  "), ""},
		{ui.URL("javascript:alert(1)"), ""},
		{ui.URL("/orders?page=2"), "/orders?page=2"},
		{ui.URL("https://example.com/a"), "https://example.com/a"},
		{ui.URL("mailto:shop@example.com"), "mailto:shop@example.com"},
		{route{"/orders/7"}, "/orders/7"},
		{(*ptrRoute)(nil), ""},
		{(*route)(nil), ""},
		{&ptrRoute{"/toys"}, "/toys"},
		{ui.URL("data:image/png;base64,AAAA"), ""},
	} {
		if got := Href(c.l); got != c.want {
			t.Errorf("Href(%v) = %q, want %q", c.l, got, c.want)
		}
	}
}

func TestLocal(t *testing.T) {
	for target, want := range map[string]string{
		"/orders?page=2":      "/orders",
		"/":                   "/",
		"//evil.example/s":    "/evil.example/s",
		"/%2Fevil.example/s":  "/%2Fevil.example/s",
		"/%5Cevil.example/s":  "/%5Cevil.example/s",
		`/\evil.example/s`:    "/%5Cevil.example/s",
		"/c%23/toys":          "/c%23/toys",
		"/a%3Fb/100%25%20off": "/a%3Fb/100%25%20off",
		"/a%2Fb/toys":         "/a%2Fb/toys",
		"/caf%C3%A9":          "/caf%C3%A9",
	} {
		got := Local(httptest.NewRequest("GET", target, nil).URL)
		if got != want {
			t.Errorf("%s: %q, want %q", target, got, want)
		}
		// Read back, it is one path on this site, with nothing after it.
		if u, err := url.Parse(got); err != nil || u.Host != "" || u.Scheme != "" || u.RawQuery != "" || u.Fragment != "" {
			t.Errorf("%s: %q reads as %+v, %v", target, got, u, err)
		}
	}
	// A path changed on the way, as by a middleware, is escaped anew.
	if got := Local(&url.URL{Path: "/c#/toys", RawPath: "/shop/c%23/toys"}); got != "/c%23/toys" {
		t.Errorf("a changed path: %q", got)
	}
}
