package inputs

import (
	"strings"
	"testing"

	"github.com/epistemer/ui/forms"
)

// Every kind of field says whether it stands beside another in a form (A34).
// A new kind fails here until somebody chose for it.
func TestEveryKindSaysWhetherItTakesTheRow(t *testing.T) {
	want := map[forms.Kind]bool{
		forms.KindText: false, forms.KindPassword: false, forms.KindNumber: false, forms.KindDate: false,
		forms.KindDateTime: false, forms.KindCheckbox: false, forms.KindToggle: false, forms.KindSelect: false,
		forms.KindRemote: false, forms.KindHidden: false,

		forms.KindMultiline: true, forms.KindMultiSelect: true, forms.KindGroup: true, forms.KindList: true,
		forms.KindFile: true, forms.KindFiles: true, forms.KindUpload: true, forms.KindUploads: true,
	}
	kinds := 0
	for k := forms.Kind(1); k.String() != ""; k++ {
		kinds++
		takes, ok := want[k]
		if !ok {
			t.Errorf("kind %s: choose whether it takes a form's whole row, here and in wide", k)
			continue
		}
		if got := wide(k); got != takes {
			t.Errorf("wide(%s) = %t, want %t", k, got, takes)
		}
	}
	if kinds != len(want) {
		t.Errorf("%d kinds, want %d", kinds, len(want))
	}
}

func TestWideFieldsAreMarked(t *testing.T) {
	f := forms.New()
	name := f.Text("name")
	note := f.Text("note").Hint(forms.KindMultiline)
	photo := f.File("photo")
	for c, wide := range map[forms.Control]bool{name.Control(): false, note.Control(): true, photo.Control(): true} {
		if got := strings.Contains(render(t, Field(c)), "ui-field-wide"); got != wide {
			t.Errorf("%s is marked: %t, want %t", c.Path(), got, wide)
		}
	}
}
