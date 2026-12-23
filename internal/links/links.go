// Package links turns a ui.Link into the address the visual packages
// render (visual-interface.md §2.7), and a request's address into one to
// link back to.
package links

import (
	"net/url"
	"reflect"
	"strings"

	"github.com/a-h/templ"

	"github.com/epistemer/ui"
)

// Href is l's address, sanitised by templ.URL, or "" when l is no address:
// nil (a typed nil pointer too, whose URL would panic), an empty URL, or one
// templ.URL refuses, such as javascript: or data:.
func Href(l ui.Link) templ.SafeURL {
	if l == nil {
		return ""
	}
	if v := reflect.ValueOf(l); v.Kind() == reflect.Pointer && v.IsNil() {
		return ""
	}
	s := strings.TrimSpace(l.URL())
	if s == "" {
		return ""
	}
	u := templ.URL(s)
	if u == templ.FailedSanitizationURL {
		return ""
	}
	return u
}

// Local is u's path as an address on this site: escaped as the request wrote
// it, so that a %2F, %3F or %23 in it stays part of the path, with one leading
// slash, never a scheme or a host.
func Local(u *url.URL) string {
	return "/" + strings.TrimLeft(u.EscapedPath(), "/")
}
