package looks

import (
	"context"
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/epistemer/ui/internal/themehook"
	_ "github.com/epistemer/ui/theme" // sets themehook.Stylesheet
	"github.com/epistemer/ui/uitest"
)

// The page has every pair of its kinds of part, so none can touch unseen.
func TestEveryPairOnce(t *testing.T) {
	got := map[[2]int]int{}
	order := pairs(len(parts))
	for i := 1; i < len(order); i++ {
		got[[2]int{order[i-1], order[i]}]++
	}
	for a := range parts {
		for b := range parts {
			if got[[2]int{a, b}] != 1 {
				t.Errorf("%s then %s: %d times, want once", parts[a].name, parts[b].name, got[[2]int{a, b}])
			}
		}
	}
	markup := uitest.Render(t, page())
	uitest.CheckIDs(t, markup)
	uitest.CheckNames(t, markup)
}

var result = regexp.MustCompile(`(?s)<pre id="result">(.*?)</pre>`)

// TestLooks opens the page in the browser that UI_BROWSER names, such as
// google-chrome, and fails for each fault the page finds in itself. With none
// it only writes the page where UI_LOOKS says, to be opened by hand.
func TestLooks(t *testing.T) {
	page, err := Measured(string(themehook.Stylesheet()))
	if err != nil {
		t.Fatal(err)
	}
	if to := os.Getenv("UI_LOOKS"); to != "" {
		if err := os.WriteFile(to, []byte(page), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	browser := os.Getenv("UI_BROWSER")
	if browser == "" {
		t.Skip("no UI_BROWSER to measure the page in; CI sets it")
	}
	file := filepath.Join(t.TempDir(), "looks.html")
	if err := os.WriteFile(file, []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	judge(t, browser, "file://"+file)
}

// judge opens a page that judges itself, and fails for each line that it writes
// into #result but "ok".
func judge(t *testing.T, browser, address string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, browser, "--headless", "--disable-gpu", "--user-data-dir="+filepath.Join(t.TempDir(), "profile"),
		"--window-size=1600,1000", "--virtual-time-budget=20000", "--dump-dom", address).Output()
	if err != nil {
		t.Fatalf("%s: %v", browser, err)
	}
	m := result.FindSubmatch(out)
	if m == nil {
		t.Fatalf("%s gave no result:\n%s", browser, out)
	}
	if got := html.UnescapeString(string(m[1])); got != "ok" {
		for line := range strings.Lines(got) {
			t.Error(strings.TrimSpace(line))
		}
	}
}
