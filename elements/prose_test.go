package elements

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
	"github.com/epistemer/i18n/i18ntest"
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
	// lang and dir are its own; the rest merges.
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
	for _, l := range []i18n.Locale{{Code: "ar-EG", NativeName: "العربية", RTL: true}, {Code: "fa", NativeName: "فارسی", RTL: true}} {
		if err := tr.CreateLocale(l); err != nil {
			t.Fatal(err)
		}
	}
	for _, page := range []string{"en", "ar-EG"} {
		ctx := i18ntest.Context(t, tr, page)
		for code, want := range map[string]string{"en": "ltr", "ar-EG": "rtl", "AR-eg": "rtl", "ar": "rtl", "en-GB": "ltr", "fa": "rtl", "fr": "auto", "": "auto", " ": "auto"} {
			if got := text(t, ctx, Prose("x").Lang(code)); !strings.Contains(got, `dir="`+want+`"`) {
				t.Errorf("%q on a page in %s: %s, want %s", code, page, got, want)
			}
		}
	}
}
