package components

import (
	"context"
	"io"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/option"

	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/forms/rule"
	"github.com/epistemer/ui/inputs"
)

func refused(t *testing.T, f *forms.Form, sent url.Values) *forms.Form {
	t.Helper()
	r := httptest.NewRequest("POST", "/toys/new", strings.NewReader(sent.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if f.Submit(r.Context(), r) {
		t.Fatal("the form was taken")
	}
	return f
}

var errorLink = regexp.MustCompile(`<a href="#([^"]+)">([^<]*)</a>: ([^<]*)<`)

// A refused form came back at its top with the first error out of sight and
// the focus nowhere: it opens with how many fields are wrong, a link to each,
// in the page's order, and the focus.
func TestARefusedFormSaysWhatIsWrong(t *testing.T) {
	sent := url.Values{"name": {""}, "seats": {"1"}, "maker.email": {"nobody"}}
	form := func() *forms.Form {
		f := forms.New()
		f.Text("name").Label(i18n.Static("Name")).Required()
		f.Int("seats").Label(i18n.Static("Seats")).Is(rule.Min(2))
		f.Text("colour").Label(i18n.Static("Colour"))
		f.Group("maker", func(g *forms.Form) *forms.Field[string] {
			return g.Text("email").Label(i18n.Static("Maker's email")).Is(rule.Email())
		})
		type row struct{ x any }
		f.List("parts", func(g *forms.Form) row { return row{g.Text("part").Label(i18n.Static("Part"))} }).Label(i18n.Static("Parts")).MinItems(1)
		return refused(t, f, sent)
	}
	save := saveToy.To(methodLink{"/toys/new", "POST"})
	got := rendered(t, refusing(), Form(save, form()))
	alert, fields, _ := strings.Cut(got, `<div class="ui-field"`)
	wants(t, alert, `Fields to correct: 4`, `tabindex="-1"`, `autofocus`, `role="group"`)
	want := [][2]string{{"Name", "is required"}, {"Seats", "must be at least 2"}, {"Maker&#39;s email", "must be an email address"}, {"Parts", "add at least 1"}}
	links := errorLink.FindAllStringSubmatch(alert, -1)
	if len(links) != len(want) {
		t.Fatalf("%d links, want %d, in\n%s", len(links), len(want), alert)
	}
	for i, l := range links {
		if l[2] != want[i][0] || l[3] != want[i][1] {
			t.Errorf("link %d: %q: %q, want %q", i, l[2], l[3], want[i])
		}
		if strings.Count(fields, ` id="`+l[1]+`"`) != 1 {
			t.Errorf("link %d goes to %q, which isn't one element of the form", i, l[1])
		}
	}

	t.Run("in the order a page gives its fields", func(t *testing.T) {
		f := form()
		var parts []string
		body := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, name := range []string{"seats", "name"} {
				for c := range f.Controls() {
					if c.Path() == name {
						if err := inputs.Field(c).Render(ctx, w); err != nil {
							return err
						}
					}
				}
			}
			return nil
		})
		got := rendered(t, templ.WithChildren(refusing(), body), Form(save, f))
		for _, l := range errorLink.FindAllStringSubmatch(got, -1) {
			parts = append(parts, l[2])
		}
		if s := strings.Join(parts, " "); s != "Seats Name" {
			t.Errorf("links to %s, want Seats Name", s)
		}
		// What the page left out is said too, with no link: nothing is there.
		wants(t, got, "Fields to correct: 4", "<li>Parts: add at least 1", "<li>Maker&#39;s email: must be an email address")
	})
	// Several choices have their id on the first box: a link to them led nowhere
	// when there was none to choose.
	t.Run("with several choices, or none yet", func(t *testing.T) {
		for _, opts := range [][]option.SelectOption{{kind("wood")}, nil} {
			f := forms.New()
			f.Texts("colours").Label(i18n.Static("Colours")).Options(opts...)
			got := rendered(t, refusing(), Form(save, refused(t, f, url.Values{"colours": {"none of them"}})))
			links := errorLink.FindAllStringSubmatch(got, -1)
			if len(links) != 1 || strings.Count(got, ` id="`+links[0][1]+`"`) != 1 {
				t.Errorf("with %d choices, the links %q lead nowhere in\n%s", len(opts), links, got)
			}
		}
	})
	t.Run("a hidden field's", func(t *testing.T) {
		f := forms.New()
		f.Text("token").Label(i18n.Static("Page")).Hint(forms.KindHidden).Required()
		wants(t, rendered(t, refusing(), Form(save, refused(t, f, nil))), "<li>Page: is required")
	})
	t.Run("the form's own", func(t *testing.T) {
		f := nameForm()
		f.Fail(errors.Key("test.full", "the shelf is full", errors.Conflict))
		got := rendered(t, refusing(), Form(save, f))
		wants(t, got, "the shelf is full", "autofocus")
		lacks(t, got, "Fields to correct")
	})
	t.Run("a form nobody sent", func(t *testing.T) {
		lacks(t, rendered(t, refusing(), Form(save, nameForm())), "ui-alert", "autofocus")
	})
}
