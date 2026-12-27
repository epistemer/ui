package inputs

import (
	"context"
	"strings"
	"testing"

	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/uitest"
)

// The plus is there for who may open the page that it opens, and for nobody else.
func TestAPickerAdds(t *testing.T) {
	f := forms.New()
	lbl := &countLabeler{names: map[string]string{}}
	c := f.Number[int64]("customer").Label(i18n.Static("Customer")).Remote(ui.URL("/customers/search"), lbl).Add(ui.URL("/customers/new"))
	plain := f.Number[int64]("other").Label(i18n.Static("Other")).Remote(ui.URL("/customers/search"), lbl)

	got := render(t, Field(c.Control()))
	checkAll(t, got)
	for _, want := range []string{`<div class="ui-picker"><ui-combobox`, `data-ui-picker-add="/customers/new"`, `aria-label="Add Customer"`, `type="button"`} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in %s", want, got)
		}
	}
	if got := render(t, Field(plain.Control())); strings.Contains(got, "ui-picker") {
		t.Errorf("a picker without Add has a plus: %s", got)
	}
	may := func(path string) string {
		return uitest.Render(t, Field(c.Control()), uitest.Context(func(ctx context.Context) context.Context {
			return actions.Gate.With(ctx, func(l ui.Link) bool { return l.URL() == path })
		}))
	}
	if got := may("/customers/search"); strings.Contains(got, "ui-picker") || !strings.Contains(got, "data-ui-search") {
		t.Errorf("who may search and not add: %s", got)
	}
}
