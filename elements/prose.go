package elements

import (
	"context"
	"io"
	"regexp"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
)

// ProseSpec is a long text somebody wrote (amendment A18,
// pages-interface.md §4A).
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
// ("ar" or "ar_EG"), which need not be the page's. It sets lang, and the
// direction of the app's locale of that language. A code that can't be a
// language's sets no lang. A text in no known language takes its direction
// from its own first letters.
func (p ProseSpec) Lang(code string) ProseSpec { p.code = code; return p }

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
	return prose(Merge(langAttrs(ctx, "ui-prose", p.code), []string{"lang", "dir"}, p.attrs), ps).Render(ctx, w)
}

// langAttrs are the attributes of an element of the class holding a text in
// the language code: dir always, and lang when code is a language's.
func langAttrs(ctx context.Context, class, code string) templ.Attributes {
	code = strings.ReplaceAll(strings.TrimSpace(code), "_", "-") // POSIX writes ar_EG
	if !langTag.MatchString(code) {
		code = ""
	}
	own := templ.Attributes{"class": class, "dir": langDir(ctx, code)}
	if code != "" {
		own["lang"] = code
	}
	return own
}

// langTag is a well-formed language tag (RFC 5646 §2.1), with its language
// and its script. It leaves out what no language in use has: a language of
// four letters or more, and the grandfathered and private tags.
var langTag = regexp.MustCompile(`^([A-Za-z]{2,3})(?:-[A-Za-z]{3}){0,3}` +
	`(?:-([A-Za-z]{4}))?` + // script
	`(?:-(?:[A-Za-z]{2}|[0-9]{3}))?` + // region
	`(?:-(?:[A-Za-z0-9]{5,8}|[0-9][A-Za-z0-9]{3}))*` + // variants
	`(?:-[0-9A-WY-Za-wy-z](?:-[A-Za-z0-9]{2,8})+)*` + // extensions
	`(?:-[Xx](?:-[A-Za-z0-9]{1,8})+)?$`)

// langDir is the direction of a text in the language code, a langTag or "":
// that of the app's locale, the exact one or else one of the same language
// and script ("ar" for "ar-EG", never "ar-Latn"), and "auto" when the app
// has none.
func langDir(ctx context.Context, code string) string {
	tag := langTag.FindStringSubmatch(code)
	if tag == nil {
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
		of := langTag.FindStringSubmatch(l.Code)
		if near == "auto" && of != nil && strings.EqualFold(of[1], tag[1]) && strings.EqualFold(of[2], tag[2]) {
			near = dir(l)
		}
	}
	return near
}

// lineEnds makes every line end Unicode has a \n, and every paragraph or
// page end two. A browser breaks a line at \n alone, and pasted text holds
// the others: \v and U+2028 are a word processor's line break.
var lineEnds = strings.NewReplacer("\r\n", "\n", "\r", "\n",
	"\v", "\n", "\u0085", "\n", "\u2028", "\n",
	"\f", "\n\n", "\u2029", "\n\n")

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
