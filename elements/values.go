package elements

import (
	"context"
	"io"
	"strings"
	"time"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/option"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/internal/links"
)

// The value renderers (§5.4) render a value by kind, the same way in a
// table cell (D7) and a detail row. Each renders Empty instead of a value
// that isn't there: a nil Ter (but Image's alt), one whose text is empty
// or white space, a nil option, the zero time, a Link or Image with no
// address (a nil link, an empty one, or one templ.URL refuses).

func blank(ctx context.Context, t i18n.Ter) bool {
	return t == nil || strings.TrimSpace(t.T(ctx)) == ""
}

// Text renders a text in <span class="ui-text">.
func Text(t i18n.Ter) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if blank(ctx, t) {
			return emptyValue().Render(ctx, w)
		}
		return textValue("ui-text", t.T(ctx)).Render(ctx, w)
	})
}

// Bool renders a tick or a cross with a hidden Yes or No.
func Bool(v bool) templ.Component { return boolValue(v) }

// Date renders a date as <time class="ui-date">, in the time's own
// location, as i18n.StaticDate writes it.
func Date(t time.Time) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if t.IsZero() {
			return emptyValue().Render(ctx, w)
		}
		return timeValue(t.Format(time.DateOnly), i18n.StaticDate(t).T(ctx)).Render(ctx, w)
	})
}

// DateTime renders a date and time as <time class="ui-date">, as
// 2006-01-02 15:04 in the request's ui.Zone, or the time's own location
// without one.
func DateTime(t time.Time) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if t.IsZero() {
			return emptyValue().Render(ctx, w)
		}
		t := ui.InZone(ctx, t)
		return timeValue(t.Format(time.RFC3339), t.Format("2006-01-02 15:04")).Render(ctx, w)
	})
}

// Enum renders an option's label as text. A state that stands for something,
// good or bad, is a Badge with a tone (TableView.Cell): a grey one around every
// type and channel marked what nobody has to look at.
func Enum(o option.SelectOption) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if o == nil {
			return emptyValue().Render(ctx, w)
		}
		label := o.Label()
		if blank(ctx, label) {
			return emptyValue().Render(ctx, w)
		}
		return textValue("ui-text", label.T(ctx)).Render(ctx, w)
	})
}

// Link renders <a class="ui-link"> to to.
func Link(to ui.Link, text i18n.Ter) templ.Component {
	href := links.Href(to)
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if href == "" || blank(ctx, text) {
			return emptyValue().Render(ctx, w)
		}
		return linkValue(href, text.T(ctx)).Render(ctx, w)
	})
}

// Image renders <img class="ui-image">. A nil alt renders alt=""
// (decorative), never no alt.
func Image(src ui.Link, alt i18n.Ter) templ.Component {
	href := links.Href(src)
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if href == "" {
			return emptyValue().Render(ctx, w)
		}
		a := ""
		if alt != nil {
			a = alt.T(ctx)
		}
		return imageValue(href, a).Render(ctx, w)
	})
}

// Amount renders an amount already formatted (ui imports no decimal
// library) in <bdi class="ui-amount">, isolated so a currency stays in
// place in RTL, with tabular numerals.
func Amount(text i18n.Ter) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if blank(ctx, text) {
			return emptyValue().Render(ctx, w)
		}
		return amountValue(text.T(ctx)).Render(ctx, w)
	})
}

// Code renders a text somebody copies or compares letter by letter, such as
// a product's code or a setting's name, in <code class="ui-code">: in
// fixed-width letters, left to right in any locale. It breaks anywhere rather
// than widen its place. A key shown one time has a component of its own.
func Code(text string) templ.Component {
	if strings.TrimSpace(text) == "" {
		return emptyValue()
	}
	return codeValue(text)
}

// Empty renders a dash with a hidden "None".
func Empty() templ.Component { return emptyValue() }
