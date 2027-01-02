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

// A help text that follows what is typed asks its link with the named fields and
// no others, and stays as it is for who may not open the link.
func TestAHelpTextThatFollows(t *testing.T) {
	f := forms.New()
	from := f.Date("from").Label(i18n.Static("From"))
	f.Text("note").Label(i18n.Static("Note"))
	until := f.Date("until").Label(i18n.Static("Until"))
	until.Help(i18n.Static("3 days")).HelpFrom(ui.URL("/holidays/days"), from.Control(), until.Control())

	got := render(t, Field(until.Control()))
	checkAll(t, got)
	for _, want := range []string{">3 days", `hx-get="/holidays/days"`, `hx-params="from,until,"`, `hx-include="closest form"`, `hx-expect="[data-ui-help]"`, `aria-live="polite"`} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in %s", want, got)
		}
	}
	refused := uitest.Render(t, Field(until.Control()), uitest.Context(func(ctx context.Context) context.Context {
		return actions.Gate.With(ctx, func(ui.Link) bool { return false })
	}))
	if strings.Contains(refused, "hx-get") || !strings.Contains(refused, "3 days") {
		t.Errorf("who may not open the link: %s", refused)
	}
}

// Without a text to begin with there is a place for the one that comes, which the
// field is described by.
func TestAHelpTextThatComesLater(t *testing.T) {
	f := forms.New()
	until := f.Date("until").Label(i18n.Static("Until"))
	until.HelpFrom(ui.URL("/holidays/days"), until.Control())
	got := render(t, Field(until.Control()))
	checkAll(t, got) // its aria-describedby names an element that is there
	if !strings.Contains(got, `aria-describedby`) || !strings.Contains(got, `hx-get="/holidays/days"`) {
		t.Errorf("%s", got)
	}
	// And none for who never gets one.
	refused := uitest.Render(t, Field(until.Control()), uitest.Context(func(ctx context.Context) context.Context {
		return actions.Gate.With(ctx, func(ui.Link) bool { return false })
	}))
	if strings.Contains(refused, "ui-field-help") || strings.Contains(refused, "aria-describedby") {
		t.Errorf("who may not open the link: %s", refused)
	}
}

// A field that becomes a password after HelpFrom is refused there, and one
// that is named twice is sent once.
func TestAHelpTextsFields(t *testing.T) {
	f := forms.New()
	code, until := f.Text("code").Label(i18n.Static("Code")), f.Date("until").Label(i18n.Static("Until"))
	until.HelpFrom(ui.URL("/holidays/days"), until.Control(), code.Control(), until.Control())
	if got := render(t, Field(until.Control())); !strings.Contains(got, `hx-params="until,code,"`) {
		t.Errorf("%s", got)
	}
	for _, kind := range []forms.Kind{forms.KindPassword, forms.KindFile} {
		func() {
			defer func() {
				if said, _ := recover().(string); !strings.Contains(said, "can't be in an address") {
					t.Errorf("%v: %v", kind, said)
				}
			}()
			code.Hint(kind)
		}()
	}
	// Not one that the text isn't worked out from any more.
	code = f.Text("other").Label(i18n.Static("Other"))
	until.HelpFrom(ui.URL("/holidays/days"), code.Control()).HelpFrom(ui.URL("/holidays/days"), until.Control())
	code.Hint(forms.KindPassword)
}

func TestHelpAnswer(t *testing.T) {
	if got := render(t, Help(i18n.Static("<b>3</b> days"))); got != `<span data-ui-help>&lt;b&gt;3&lt;/b&gt; days</span>` {
		t.Errorf("%s", got)
	}
	if got := render(t, Help(nil)); got != `<span data-ui-help></span>` {
		t.Errorf("no text: %s", got)
	}
}
