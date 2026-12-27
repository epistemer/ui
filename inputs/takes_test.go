package inputs

import (
	"context"
	"strings"
	"testing"

	"github.com/epistemer/i18n"

	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/forms/rule"
)

func TestFileKinds(t *testing.T) {
	for accept, want := range map[string]string{
		"":                                "",
		"image/png,image/jpeg":            "PNG, JPG",
		"image/*":                         "Pictures",
		"image/*, application/pdf":        "Pictures, PDF",
		"video/*,audio/*":                 "Videos, Sound",
		"model/*":                         "model",
		".jpg, image/jpeg":                "JPG",
		"image/svg+xml,application/x-tar": "SVG, TAR",
		"application/vnd.rar":             "RAR",
		"text/csv;charset=utf-8":          "CSV",
		"application/vnd.ms-excel,.xlsx":  "XLS, XLSX",
		"*/*":                             "",
		"nonsense":                        "",
	} {
		if got := fileKinds(context.Background(), accept); got != want {
			t.Errorf("fileKinds(%q) = %q, want %q", accept, got, want)
		}
	}
}

// The drop area says what it takes, and a screen reader hears it at the input.
func TestTheDropAreaSaysWhatItTakes(t *testing.T) {
	f := forms.New()
	one := f.File("logo").Label(i18n.Static("Logo")).Is(rule.ContentType("image/png", "image/jpeg"), rule.MaxSize(2<<20))
	many := f.Files("papers").Label(i18n.Static("Papers"))
	got := render(t, Field(one.Control()))
	checkAll(t, got)
	for _, want := range []string{"Choose a file, or drop it here", ">PNG, JPG. Up to 2 MB</span>", `-takes"`} {
		if !strings.Contains(got, want) {
			t.Errorf("no %s in %s", want, got)
		}
	}
	got = render(t, Field(many.Control()))
	checkAll(t, got)
	if !strings.Contains(got, "Choose files, or drop them here") || strings.Contains(got, `-takes"`) {
		t.Errorf("a field that takes any file: %s", got)
	}
}

// An empty list says so, in place of a gap.
func TestAnEmptyListSaysSo(t *testing.T) {
	f := forms.New()
	l := f.List("mails", func(g *forms.Form) *forms.Field[string] { return g.Text("mail").Label(i18n.Static("Mail")) }).Label(i18n.Static("Mails"))
	if got := render(t, Field(l.Control())); !strings.Contains(got, `</ol><p class="ui-field-help ui-list-none">Nothing added yet</p>`) {
		t.Errorf("an empty list: %s", got)
	}
}
