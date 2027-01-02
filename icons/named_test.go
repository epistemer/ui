package icons_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/epistemer/ui/icons"
	"github.com/epistemer/ui/internal/iconlist"
	"github.com/epistemer/ui/uitest"
)

func TestNamed(t *testing.T) {
	drawn := func(i icons.IconSpec) string { return uitest.Render(t, i) }
	for name, want := range map[string]icons.IconSpec{
		"house": icons.House(), "trash-2": icons.Trash2(), "arrow-start": icons.ArrowStart(), "arrow-left": icons.ArrowLeft(),
	} {
		if got, ok := icons.Named(name); !ok || drawn(got) != drawn(want) {
			t.Errorf("%s is %v, %s", name, ok, drawn(got))
		}
	}
	for _, no := range []string{"", "House", "no-such-icon"} {
		if _, ok := icons.Named(no); ok {
			t.Errorf("there is an icon named %q", no)
		}
	}
	names := icons.Names()
	if !slices.IsSorted(names) || len(slices.Compact(slices.Clone(names))) != len(names) {
		t.Error("Names isn't each name once, in order")
	}
	for _, n := range names {
		if _, ok := icons.Named(n); !ok {
			t.Errorf("Names has %q, and Named hasn't", n)
		}
	}
	// Each icon that the catalogue shows, but for Lucide's former ones.
	if got, all := len(names), len(iconlist.All); got > all || got < all*9/10 {
		t.Errorf("%d names of %d icons", got, all)
	}
	names[0] = strings.ToUpper(names[0])
	if icons.Names()[0] == names[0] {
		t.Error("a caller changed the names")
	}
}
