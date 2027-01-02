package settings

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/epistemer/cfgx"
	"github.com/epistemer/cfgx/cfgxtest"

	"github.com/epistemer/ui/nav"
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

func TestGenerated(t *testing.T) { cfgxtest.AssertGenerated(t) }
