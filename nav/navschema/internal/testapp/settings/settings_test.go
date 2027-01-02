package settings

import (
	"maps"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/epistemer/cfgx"
	"github.com/epistemer/cfgx/cfgxtest"

	"github.com/epistemer/ui/nav"
	"github.com/epistemer/ui/nav/saved"
)

var _ nav.Config = (*Serve)(nil)

func load(t *testing.T, file string, env map[string]string) (*Serve, error) {
	t.Helper()
	all := map[string]string{"SHOP_STORAGE_STORE": file}
	maps.Copy(all, env)
	return LoadServe(t.Context(), cfgx.WithEnv(all))
}

func TestSettings(t *testing.T) {
	file := filepath.Join(t.TempDir(), "shop.db")
	s, err := load(t, file, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.NavBookmarks() != 20 || s.NavRecent() != 5 {
		t.Errorf("starts with %d bookmarks and %d recent pages, want 20 and 5", s.NavBookmarks(), s.NavRecent())
	}
	// Both change in the running app. Recent pages can be turned off, and stay so
	// when it starts again.
	if err := s.Update(t.Context(), func(u *Update) error { u.SetNavBookmarks(2); u.SetNavRecent(0); return nil }); err != nil {
		t.Fatal(err)
	}
	for _, when := range []string{"after an update", "started again"} {
		if s.NavBookmarks() != 2 || s.NavRecent() != 0 {
			t.Errorf("%s: %d and %d, want 2 and 0", when, s.NavBookmarks(), s.NavRecent())
		}
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		if s, err = load(t, file, nil); err != nil {
			t.Fatal(err)
		}
	}
	s.Close()
	for key, bad := range map[string]string{"SHOP_NAV_BOOKMARKS": "101", "SHOP_NAV_RECENT": "21"} {
		if s, err := load(t, filepath.Join(t.TempDir(), "shop.db"), map[string]string{key: bad}); err == nil {
			s.Close()
			t.Errorf("%s=%s loaded", key, bad)
		}
	}
}

// The menu is kept as it was arranged, with its history, and the zero one is
// the app's own again.
func TestMenu(t *testing.T) {
	file := filepath.Join(t.TempDir(), "shop.db")
	s, err := load(t, file, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !s.NavMenu().IsZero() {
		t.Errorf("starts with %+v", s.NavMenu())
	}
	menu := saved.Menu{Lines: []saved.Line{{Page: "orders.list"}, {Section: "own-1", Names: map[string]string{"en": "Every day"}}}, Out: []string{"home"}}
	set := func(m saved.Menu) {
		t.Helper()
		if err := s.Update(t.Context(), func(u *Update) error { u.SetNavMenu(m); return nil }, cfgx.By("mona")); err != nil {
			t.Fatal(err)
		}
	}
	set(menu)
	s.Close()
	if s, err = load(t, file, nil); err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if !reflect.DeepEqual(s.NavMenu(), menu) {
		t.Errorf("started again with %+v, want %+v", s.NavMenu(), menu)
	}
	if past, err := s.Store().History(KeyNavMenu, 10); err != nil || len(past) != 1 {
		t.Errorf("the history is %v, %v", past, err)
	}
	set(saved.Menu{})
	if !s.NavMenu().IsZero() {
		t.Errorf("after the zero menu: %+v", s.NavMenu())
	}
}

func TestGenerated(t *testing.T) { cfgxtest.AssertGenerated(t) }
