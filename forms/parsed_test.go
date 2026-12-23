package forms_test

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/epistemer/ui/forms"
)

// A body net/http already parsed binds from what it kept, not as a blank
// form (the D7.2 spike found a handler that read ids first).
func TestFromRequestAfterParseForm(t *testing.T) {
	r := httptest.NewRequest("POST", "/?q=query", strings.NewReader("name=Bear&id=1&id=2"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := r.ParseForm(); err != nil {
		t.Fatal(err)
	}
	f := forms.New()
	name := f.Text("name")
	if !f.Submit(context.Background(), r) || name.Value() != "Bear" {
		t.Fatalf("after ParseForm: valid %v, name %q", f.Valid(), name.Value())
	}
	src, err := forms.FromRequest(r)
	if err != nil {
		t.Fatal(err)
	}
	if got := src.Values("q"); got != nil {
		t.Errorf("the query leaked into the body's values: %v", got)
	}
}

func TestFromRequestAfterParseMultipartForm(t *testing.T) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	mw.WriteField("name", "Kite")
	mw.Close()
	r := httptest.NewRequest("POST", "/", &body)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		t.Fatal(err)
	}
	f := forms.New()
	name := f.Text("name")
	if !f.Submit(context.Background(), r) || name.Value() != "Kite" {
		t.Fatalf("after ParseMultipartForm: valid %v, name %q", f.Valid(), name.Value())
	}
}

// What was read stays on the request: whoever asks it next, such as an error
// page that keeps the form until the person has confirmed who they are, finds
// the same form and not a blank one.
func TestFromRequestLeavesTheForm(t *testing.T) {
	var multi bytes.Buffer
	mw := multipart.NewWriter(&multi)
	mw.WriteField("name", "Bear")
	mw.Close()
	for kind, r := range map[string]*http.Request{
		"application/x-www-form-urlencoded": httptest.NewRequest("POST", "/?q=query", strings.NewReader("name=Bear")),
		mw.FormDataContentType():            httptest.NewRequest("POST", "/?q=query", &multi),
	} {
		r.Header.Set("Content-Type", kind)
		f := forms.New()
		name := f.Text("name")
		if !f.Submit(context.Background(), r) || name.Value() != "Bear" {
			t.Fatalf("%s: valid %v, name %q", kind, f.Valid(), name.Value())
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil && !errors.Is(err, http.ErrNotMultipart) {
			t.Errorf("%s, read again: %v", kind, err)
		}
		if got := r.PostFormValue("name"); got != "Bear" {
			t.Errorf("%s, read again: name %q", kind, got)
		}
		if got := r.FormValue("q"); got != "query" {
			t.Errorf("%s: the query is %q", kind, got)
		}
		again := forms.New()
		name = again.Text("name")
		if !again.Submit(context.Background(), r) || name.Value() != "Bear" {
			t.Errorf("%s, submitted again: name %q", kind, name.Value())
		}
	}
}
