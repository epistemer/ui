package forms

import (
	"net/url"
	"strings"
	"testing"
)

type address string

type send string

func (s send) URL() string  { return string(s) }
func (send) Method() string { return "POST" }

func (a address) URL() string { return string(a) }

// What HelpFrom can't be given is told where the form is declared.
func TestHelpFromRefuses(t *testing.T) {
	for name, c := range map[string]struct {
		declare func(f *Form, h *Field[string])
		want    string
	}{
		"a nil link":  {func(_ *Form, h *Field[string]) { h.HelpFrom(nil, h.Control()) }, "nil link"},
		"a POST link": {func(_ *Form, h *Field[string]) { h.HelpFrom(send("/a"), h.Control()) }, "GET route"},
		"with a field of a row": {func(f *Form, h *Field[string]) {
			rows := f.List("rows", func(row *Form) *Field[string] { return row.Text("name") })
			h.HelpFrom(address("/a"), h.Control(), rows.Add().Control())
		}, "in a list"},
		"no fields":    {func(_ *Form, h *Field[string]) { h.HelpFrom(address("/a")) }, "no fields"},
		"a whole form": {func(f *Form, h *Field[string]) { h.HelpFrom(address("/a"), f.Control()) }, "isn't a field"},
		"a password": {func(f *Form, h *Field[string]) {
			h.HelpFrom(address("/a"), f.Text("p").Hint(KindPassword).Control())
		}, "password"},
		"a file":       {func(f *Form, h *Field[string]) { h.HelpFrom(address("/a"), f.File("p").Control()) }, "file"},
		"another form": {func(_ *Form, h *Field[string]) { h.HelpFrom(address("/a"), New().Text("x").Control()) }, "another form"},
		"after Bind": {func(f *Form, h *Field[string]) {
			f.Bind(FromValues(url.Values{}))
			h.HelpFrom(address("/a"), h.Control())
		}, "after Bind"},
		"a row of a list": {func(f *Form, h *Field[string]) {
			rows := f.List("rows", func(row *Form) *Field[string] {
				name := row.Text("name")
				return name.HelpFrom(address("/a"), h.Control())
			})
			rows.Add()
		}, "in a list"},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if said, _ := recover().(string); !strings.Contains(said, c.want) {
					t.Errorf("said %q, want %q", said, c.want)
				}
			}()
			f := New()
			c.declare(f, f.Text("name"))
		})
	}
}
