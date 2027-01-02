package forms_test

import (
	"context"
	stderrors "errors"
	"maps"
	"net/url"
	"strings"
	"testing"

	"github.com/epistemer/ui/forms"
)

// TestSameAs: a confirmation equals its field, checked after every field
// has its value; data-ui-same names the other field (A11 §6.3).
func TestSameAs(t *testing.T) {
	build := func() (*forms.Form, *forms.Field[string], *forms.Field[string]) {
		f := forms.New()
		pw := f.Text("password").Raw().Required()
		again := f.Text("again").Raw().SameAs(pw)
		return f, pw, again
	}
	for name, tc := range map[string]struct {
		values url.Values
		want   error
	}{
		"same":            {url.Values{"password": {"s3cret"}, "again": {"s3cret"}}, nil},
		"different":       {url.Values{"password": {"s3cret"}, "again": {"secret"}}, forms.ErrSame},
		"empty again":     {url.Values{"password": {"s3cret"}}, forms.ErrSame},
		"password failed": {url.Values{"again": {"x"}}, nil}, // the password's own error shows instead
	} {
		f, _, again := build()
		f.Bind(forms.FromValues(tc.values))
		f.Validate(context.Background())
		if err := again.Err(); !stderrors.Is(err, tc.want) && err != tc.want {
			t.Errorf("%s: err %v, want %v", name, err, tc.want)
		}
	}

	_, _, again := build()
	attrs := maps.Collect(again.Control().Attrs())
	if attrs["data-ui-same"] != "password" {
		t.Errorf("Attrs: %v", attrs)
	}

	// Inactive: neither checked nor compared.
	f := forms.New()
	pw := f.Text("password").Raw()
	more := f.Checkbox("more")
	again2 := f.Text("again").Raw().SameAs(pw).When(more.Eq(true))
	f.Bind(forms.FromValues(url.Values{"password": {"a"}, "again": {"b"}}))
	f.Validate(context.Background())
	if again2.Err() != nil {
		t.Errorf("inactive confirmation: %v", again2.Err())
	}

	// Declarations that make no sense panic.
	for name, fn := range map[string]func(){
		"nil":     func() { f := forms.New(); f.Text("a").SameAs(nil) },
		"itself":  func() { f := forms.New(); a := f.Text("a"); a.SameAs(a) },
		"twice":   func() { f := forms.New(); a, b := f.Text("a"), f.Text("b"); b.SameAs(a).SameAs(a) },
		"another": func() { f, g := forms.New(), forms.New(); a := f.Text("a"); g.Text("b").SameAs(a) },
		"group": func() {
			f := forms.New()
			a := f.Text("a")
			f.Group("g", func(g *forms.Form) *forms.Field[string] { return g.Text("b").SameAs(a) })
		},
		"after Bind": func() {
			f := forms.New()
			a, b := f.Text("a"), f.Text("b")
			f.Bind(forms.FromValues(nil))
			b.SameAs(a)
		},
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: no panic", name)
				}
			}()
			fn()
		}()
	}
}

// TestSameAsInList: a confirmation inside a list item compares within its
// item, and its data-ui-same names the item's field.
func TestSameAsInList(t *testing.T) {
	f := forms.New()
	type pair struct{ a, b *forms.Field[string] }
	f.List("keys", func(g *forms.Form) pair {
		a := g.Text("key")
		return pair{a, g.Text("again").SameAs(a)}
	})
	f.Bind(forms.FromValues(url.Values{"keys[0].key": {"x"}, "keys[0].again": {"x"}, "keys[1].key": {"y"}, "keys[1].again": {"z"}}))
	f.Validate(context.Background())
	var errs []string
	for e := range f.Errors() {
		errs = append(errs, e.Path+": "+e.Err.Error())
	}
	if len(errs) != 1 || !strings.HasPrefix(errs[0], "keys[1].again") {
		t.Errorf("errors %v, want keys[1].again only", errs)
	}
	for c := range f.Controls() {
		for item := range c.Children() {
			for fc := range item.Children() {
				if fc.Path() == "keys[1].again" {
					if same := maps.Collect(fc.Attrs())["data-ui-same"]; same != "keys[1].key" {
						t.Errorf("data-ui-same %q", same)
					}
				}
			}
		}
	}
}

// A password that is typed twice is a new one, in both of its fields, so that
// no browser puts a saved one in. One typed once is not known to be.
func TestSameAsIsANewPassword(t *testing.T) {
	f := forms.New()
	old := f.Text("old").Hint(forms.KindPassword)
	pw := f.Text("password")
	again := f.Text("again").SameAs(pw).Hint(forms.KindPassword)
	pw.Hint(forms.KindPassword)
	mail := f.Text("mail")
	mailAgain := f.Text("mail_again").SameAs(mail)
	for name, want := range map[*forms.Field[string]]string{old: "", pw: "new-password", again: "new-password", mail: "", mailAgain: ""} {
		if got := collectAttrs(name.Control())["autocomplete"]; got != want {
			t.Errorf("%s: autocomplete %q, want %q", name.Control().Path(), got, want)
		}
	}
}
