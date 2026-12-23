package elements

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
	"github.com/epistemer/i18n/i18ntest"

	"github.com/epistemer/ui/internal/testtext"
)

func TestProseParagraphs(t *testing.T) {
	for _, tc := range []struct {
		text string
		want []string
	}{
		{"", nil},
		{" \n\t\r\n", nil},
		{"one", []string{"one"}},
		{"one\ntwo", []string{"one\ntwo"}},
		{"one\n\ntwo", []string{"one", "two"}},
		{"\n\none\n \t \n\n\ntwo\n", []string{"one", "two"}},
		{"one\r\n\r\ntwo\r\nthree", []string{"one", "two\nthree"}}, // as a browser posts a textarea
		{"one\r\rtwo", []string{"one", "two"}},
		// Every line end Unicode has, as text pasted from elsewhere holds them.
		{"one\u2028two\vthree\u0085four", []string{"one\ntwo\nthree\nfour"}},
		{"one\u2028\u2028two", []string{"one", "two"}},
		{"one\u2029two\fthree\u2029\u2029", []string{"one", "two", "three"}},
	} {
		if got := paragraphs(tc.text); !slices.Equal(got, tc.want) {
			t.Errorf("%q: %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestProse(t *testing.T) {
	ctx := context.Background()
	if got := text(t, ctx, Prose(" \n ").Lang("ar")); got != "" {
		t.Errorf("a blank text wrote %s", got)
	}
	got := text(t, ctx, Prose("a <b>c</b>\nd\n\n<script>x</script> & e"))
	if want := `<p class="ui-paragraph">a &lt;b&gt;c&lt;/b&gt;` + "\n" + `d</p><p class="ui-paragraph">&lt;script&gt;x&lt;/script&gt; &amp; e</p>`; !strings.Contains(got, want) {
		t.Errorf("got %s, want %s in it", got, want)
	}
	if strings.Contains(got, "lang=") || !strings.Contains(got, `dir="auto"`) {
		t.Errorf("no language: %s", got)
	}
	// lang and dir are its own, set or not; the rest merges.
	got = text(t, ctx, Prose("x").Attrs(templ.Attributes{"dir": "rtl", "lang": "en"}))
	if strings.Contains(got, "lang=") || !strings.Contains(got, `dir="auto"`) {
		t.Errorf("Attrs set lang or dir: %s", got)
	}
	got = text(t, ctx, Prose("x").Lang("ar").Attrs(templ.Attributes{"dir": "ltr", "lang": "en", "id": "terms", "class": "wide"}))
	for _, want := range []string{`lang="ar"`, `dir="auto"`, `id="terms"`, `class="ui-prose wide"`} {
		if !strings.Contains(got, want) {
			t.Errorf("%s isn't in %s", want, got)
		}
	}
}

// TestProseDirection: a text reads in its own language's direction, on a
// page of any other.
func TestProseDirection(t *testing.T) {
	tr := i18ntest.New(t, i18n.Locale{Code: "en", NativeName: "English"})
	for _, l := range []i18n.Locale{{Code: "ar-EG", NativeName: "Arabic", RTL: true}, {Code: "fa", NativeName: "Persian", RTL: true}} {
		if err := tr.CreateLocale(l); err != nil {
			t.Fatal(err)
		}
	}
	for _, page := range []string{"en", "ar-EG"} {
		ctx := i18ntest.Context(t, tr, page)
		for code, want := range map[string]string{"en": "ltr", "ar-EG": "rtl", "AR-eg": "rtl", "ar": "rtl", "en-GB": "ltr", "fa": "rtl", "fr": "auto", "": "auto", " ": "auto",
			"ar_EG": "rtl", " ar_SA ": "rtl", "ar-Latn": "auto", "ar-Latn-EG": "auto", "-EG": "auto", "arabic": "auto"} {
			if got := text(t, ctx, Prose("x").Lang(code)); !strings.Contains(got, `dir="`+want+`"`) {
				t.Errorf("%q on a page in %s: %s, want %s", code, page, got, want)
			}
		}
	}
}

// TestProseLang: lang is a language tag or isn't there. A wrong one makes a
// screen reader pick a voice for no language.
func TestProseLang(t *testing.T) {
	ctx := context.Background()
	for code, want := range map[string]string{
		"ar": "ar", " ar ": "ar", "ar-EG": "ar-EG", "ar_EG": "ar-EG", "zh-Hant-TW": "zh-Hant-TW", "zh-yue-HK": "zh-yue-HK",
		"es-419": "es-419", "sl-rozaj-biske": "sl-rozaj-biske", "de-1996": "de-1996", "ar-u-nu-latn": "ar-u-nu-latn",
		"en-x-shop": "en-x-shop", "en-u-ca-gregory-x-a": "en-u-ca-gregory-x-a",
		"": "", "-EG": "", "_": "", "a": "", "ar-": "", "ar--EG": "", "ar EG": "", "not a tag": "", "ar-invalid tag!": "",
		"arabic": "", "Arabic": "", "ar-u": "", "ar-x": "", "x-shop": "", "ar\nEG": "", "ar\n": "ar", "12": "", testtext.Arabic("ar"): "",
		"\u212aa": "", // the Kelvin sign, which folds to k
	} {
		got := text(t, ctx, Prose("x").Lang(code))
		if want == "" {
			if strings.Contains(got, "lang=") {
				t.Errorf("%q: %s, want no lang", code, got)
			}
		} else if !strings.Contains(got, `lang="`+want+`"`) {
			t.Errorf("%q: %s, want lang %s", code, got, want)
		}
	}
}
