package looks

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/sha1"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/forms/rule"
	"github.com/epistemer/ui/theme"
)

//go:embed fill.js
var fill string

// filled are forms, and the fields that a browser with a saved login for the
// site fills in by itself. The first ones show that it does, so that an empty
// form further down means something.
var filled = []struct {
	name string
	form func(ctx context.Context) templ.Component
	want string
}{
	{"a sign-in form", func(ctx context.Context) templ.Component {
		f := forms.New()
		f.Text("email").Label(say("Email")).Is(rule.Email())
		f.Text("password").Label(say("Password")).Hint(forms.KindPassword)
		return components.Form(save.To(route("/in")), f)
	}, "email password"},
	{"a service's key, not said to be one", func(ctx context.Context) templ.Component {
		return components.Form(save.To(route("/key")), keyForm())
	}, "account key"},
	{"a service's key", func(ctx context.Context) templ.Component {
		return components.Form(save.To(route("/key")), keyForm()).Attrs(templ.Attributes{"autocomplete": "off"})
	}, ""},
	{"a new member's password, typed twice", func(ctx context.Context) templ.Component {
		f := forms.New()
		f.Text("phone").Label(say("Phone"))
		pw := f.Text("password").Label(say("Password")).Hint(forms.KindPassword)
		f.Text("again").Label(say("Repeat it")).Hint(forms.KindPassword).SameAs(pw)
		return components.Form(save.To(route("/member")), f)
	}, ""},
}

func keyForm() *forms.Form {
	f := forms.New()
	f.Text("account").Label(say("Account at Bear Post"))
	f.Text("key").Label(say("Its key")).Hint(forms.KindPassword)
	f.Text("reason").Label(say("Reason"))
	return f
}

// TestASavedLoginStaysOut opens forms in a browser that has saved a login for
// their site. Only what the browser itself does tells: it takes
// autocomplete="off" for no word about a password, whatever a page's HTML says.
func TestASavedLoginStaysOut(t *testing.T) {
	browser := os.Getenv("UI_BROWSER")
	if browser == "" {
		t.Skip("no UI_BROWSER to save a login in; CI sets it")
	}
	if runtime.GOOS != "linux" {
		t.Skip("a browser's saved logins are under a key that only Linux gives a test")
	}
	th, err := theme.New("/ui", theme.Defaults{})
	if err != nil {
		t.Fatal(err)
	}
	type said struct {
		page int
		in   string
	}
	got := make(chan said, len(filled))
	mux := http.NewServeMux()
	mux.Handle("/ui/", th)
	mux.HandleFunc("GET /fill.js", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		io.WriteString(w, fill)
	})
	mux.HandleFunc("GET /empty", func(http.ResponseWriter, *http.Request) {})
	for i, page := range filled {
		mux.HandleFunc(fmt.Sprintf("GET /%d", i), func(w http.ResponseWriter, r *http.Request) {
			next := ""
			if i+1 < len(filled) {
				next = fmt.Sprintf(` data-next="/%d"`, i+1)
			}
			ctx := actions.Gate.With(r.Context(), actions.AllowAll)
			body := templ.Join(page.form(ctx), templ.Raw(`<script type="module" src="/fill.js"`+next+`></script>`))
			if err := bare(th, page.name, body).Render(ctx, w); err != nil {
				t.Error(err)
			}
		})
		mux.HandleFunc(fmt.Sprintf("POST /filled/%d", i), func(_ http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			got <- said{i, string(b)}
		})
	}
	srv := httptest.NewServer(mux)
	defer srv.Close()
	// Its processes may still write when it is stopped, so what is left of its
	// directory is the system's to clean, and not t.TempDir's.
	dir, err := os.MkdirTemp("", "ui-fill-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	saveLogin(t, browser, dir, srv.URL)
	defer browse(t, browser, dir, srv.URL+"/0")()
	for i, page := range filled {
		select {
		case was := <-got:
			if was.page != i {
				t.Fatalf("page %d told of what was filled in, and it was page %d's turn", was.page, i)
			}
			if was.in != page.want {
				t.Errorf("%s: the browser filled in %q, want %q", page.name, was.in, page.want)
			}
		case <-time.After(30 * time.Second):
			t.Fatalf("%s: the page didn't say what was filled in", page.name)
		}
	}
}

// browse opens address in a browser whose profile is in dir, until stop.
func browse(t *testing.T, browser, dir, address string) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cmd := exec.CommandContext(ctx, browser, "--headless", "--disable-gpu", "--no-first-run", "--password-store=basic",
		"--user-data-dir="+dir, "--window-size=1600,1000", address)
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) } // it writes its files first
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatalf("%s: %v", browser, err)
	}
	return func() { cancel(); cmd.Wait() }
}

// saveLogin puts a made-up login for site into the browser's new profile in dir,
// as somebody has who said yes to "Save password?". No browser has a way to
// do that from outside, so it goes into the browser's own file, whose
// columns are asked for: they change with its versions.
func saveLogin(t *testing.T, browser, dir, site string) {
	t.Helper()
	file := filepath.Join(dir, "Default", "Login Data")
	sql := func(args ...string) ([]byte, error) {
		out, err := exec.CommandContext(t.Context(), "sqlite3", args...).Output()
		if bad, ok := errors.AsType[*exec.ExitError](err); ok {
			err = fmt.Errorf("%w: %s", err, bad.Stderr)
		}
		return out, err
	}
	var columns []struct {
		Name, Type string
		PK         int
	}
	var unread error
	for range 3 {
		stop := browse(t, browser, dir, site+"/empty")
		for range 100 {
			if i, err := os.Stat(file); err == nil && i.Size() > 0 {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		time.Sleep(time.Second) // for the rest of what it writes
		stop()
		var out []byte
		if out, unread = sql("-json", file, "pragma table_info(logins)"); unread == nil && len(out) > 0 {
			unread = json.Unmarshal(out, &columns)
		}
		if len(columns) > 0 {
			break
		}
	}
	if len(columns) == 0 {
		t.Fatalf("the browser made no place for saved logins that can be read: %v", unread)
	}
	const when = "13380000000000000" // in 2024, in microseconds since 1601
	text := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
	given := map[string]string{
		"origin_url": text(site + "/0"), "action_url": text(site + "/in"), "signon_realm": text(site + "/"),
		"username_element": text("email"), "username_value": text("ada@example.com"),
		"password_element": text("password"), "password_value": fmt.Sprintf("X'%x'", sealed(t, "ada's own password")),
		"date_created": when, "date_last_used": when, "date_password_modified": when, "times_used": "3",
	}
	var names, values []string
	for _, c := range columns {
		if c.PK > 0 {
			continue
		}
		v, ok := given[c.Name]
		kind := strings.ToUpper(c.Type)
		switch {
		case ok:
		case strings.Contains(kind, "INT"):
			v = "0"
		case strings.Contains(kind, "BLOB"):
			v = "X''"
		default:
			v = "''"
		}
		names, values = append(names, c.Name), append(values, v)
	}
	if _, err := sql(file, "insert into logins ("+strings.Join(names, ",")+") values ("+strings.Join(values, ",")+")"); err != nil {
		t.Fatalf("no login could be saved: %v", err)
	}
}

// sealed is a password as Chrome keeps it on Linux with no keyring: under a
// key that is the same everywhere.
func sealed(t *testing.T, password string) []byte {
	t.Helper()
	key, err := pbkdf2.Key(sha1.New, "peanuts", []byte("saltysalt"), 1, 16)
	if err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	pad := aes.BlockSize - len(password)%aes.BlockSize
	b := append([]byte(password), strings.Repeat(string(rune(pad)), pad)...)
	cipher.NewCBCEncrypter(block, []byte(strings.Repeat(" ", aes.BlockSize))).CryptBlocks(b, b)
	return append([]byte("v10"), b...)
}
