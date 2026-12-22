package elements

import (
	"context"
	"io"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
)

// ProseSpec is a long text somebody wrote (amendment A18,
// pages-interface.md §4).
type ProseSpec struct {
	text  string
	code  string
	attrs templ.Attributes
}

// Prose renders a text kept as data: the terms a customer accepts, a
// message, a note. A blank line starts a new paragraph, each drawn as
// Paragraph's, and a line break inside one stays. Nothing in the text is
// read as markup.
//
//	@elements.Prose(terms.Body).Lang(terms.Language)
//
// The page's own words are a Paragraph, with a translation key, and a value
// of a word or a line is a Text. A blank text renders nothing.
func Prose(text string) ProseSpec { return ProseSpec{text: text} }

// Lang is the language the text is written in, as the record keeps it
// ("ar"), which need not be the page's. It sets lang, and the direction of
// the app's locale of that language. A text in no known language takes its
// direction from its own first letters.
func (p ProseSpec) Lang(code string) ProseSpec { p.code = strings.TrimSpace(code); return p }

// Attrs adds attributes to the <div> around the paragraphs, merged as Merge
// does; it keeps lang and dir.
func (p ProseSpec) Attrs(a templ.Attributes) ProseSpec {
	p.attrs = Merge(p.attrs, nil, a)
	return p
}

func (p ProseSpec) Render(ctx context.Context, w io.Writer) error {
	ps := paragraphs(p.text)
	if len(ps) == 0 {
		return nil
	}
	own := templ.Attributes{"class": "ui-prose", "dir": langDir(ctx, p.code)}
	if p.code != "" {
		own["lang"] = p.code
	}
	return prose(Merge(own, []string{"lang", "dir"}, p.attrs), ps).Render(ctx, w)
}

// langDir is the direction of a text in the language code: that of the
// app's locale, the exact one or else one of the same language ("ar" for
// "ar-EG"), and "auto" when the app has none.
func langDir(ctx context.Context, code string) string {
	if code == "" {
		return "auto"
	}
	dir := func(l i18n.Locale) string {
		if l.RTL {
			return "rtl"
		}
		return "ltr"
	}
	near := "auto"
	for _, l := range i18n.Codes(ctx) {
		if strings.EqualFold(l.Code, code) {
			return dir(l)
		}
		if near == "auto" && strings.EqualFold(language(l.Code), language(code)) {
			near = dir(l)
		}
	}
	return near
}

// language is a locale code's language: "ar" of "ar-EG".
func language(code string) string {
	l, _, _ := strings.Cut(code, "-")
	return l
}

var lineEnds = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// paragraphs are text's runs of lines between blank ones.
func paragraphs(text string) []string {
	var out, run []string
	end := func() {
		if len(run) > 0 {
			out = append(out, strings.Join(run, "\n"))
			run = nil
		}
	}
	for l := range strings.SplitSeq(lineEnds.Replace(text), "\n") {
		if l = strings.TrimSpace(l); l == "" {
			end()
			continue
		}
		run = append(run, l)
	}
	end()
	return out
}
