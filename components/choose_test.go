package components

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
)

// names knows the seventh customer, fails on the ninth, and finds no other.
type names struct{}

func (names) LabelOf(_ context.Context, id string) (string, bool, error) {
	if id == "9" {
		return "", false, errRefused
	}
	return `Ann "A" Lee`, id == "7", nil
}

// Only in a form that a picker opened does an answer choose, and there it never
// leaves the page.
func TestReplyChoose(t *testing.T) {
	const target, step = "ui-picker-body-3", "ui-picker-step-3"
	at := ui.URL("/customers/7")
	for _, c := range []struct {
		name   string
		hx     bool
		target string
		reply  func(*ReplySpec) error
		status int
		header map[string]string
		body   []string
	}{
		{"chosen", true, target, func(a *ReplySpec) error { return a.Success(i18n.Static("Saved")).Choose(int64(7), names{}).Go(at) },
			200, map[string]string{"HX-Reswap": "none", "HX-Redirect": "", "HX-Trigger-After-Settle": `{"ui-action-done":true,"ui-choose":{"id":"7","name":"Ann \"A\" Lee"}}`}, []string{"Saved"}},
		{"by Else", true, target, func(a *ReplySpec) error { return a.Choose("7", names{}).Else(at) },
			200, map[string]string{"HX-Trigger-After-Settle": `{"ui-action-done":true,"ui-choose":{"id":"7","name":"Ann \"A\" Lee"}}`}, nil},
		{"not found", true, target, func(a *ReplySpec) error { return a.Success(i18n.Static("Saved")).Choose(8, names{}).Go(at) },
			200, map[string]string{"HX-Trigger-After-Settle": `{"ui-action-done":true,"ui-choose":{}}`}, []string{"Saved", "can&#39;t be chosen yet"}},
		{"says nothing", true, target, func(a *ReplySpec) error { return a.Go(at) },
			200, map[string]string{"HX-Redirect": "", "HX-Trigger-After-Settle": `{"ui-action-done":true}`}, nil},
		{"with a change", true, target, func(a *ReplySpec) error { return a.Refresh("customers").Choose(7, names{}).Else(at) },
			200, map[string]string{"HX-Trigger-After-Settle": `{"ui-action-done":true,"ui-choose":{"id":"7","name":"Ann \"A\" Lee"}}`}, nil},
		{"refused", true, target, func(a *ReplySpec) error { return a.Choose(7, names{}).Fail(errRefused).Go(at) },
			422, map[string]string{"HX-Redirect": "", "HX-Trigger-After-Settle": ""}, []string{"not now"}},
		{"after a page in between", true, step, func(a *ReplySpec) error { return a.Choose(7, names{}).Go(at) },
			200, map[string]string{"HX-Redirect": "", "HX-Trigger-After-Settle": `{"ui-action-done":true,"ui-choose":{"id":"7","name":"Ann \"A\" Lee"}}`}, nil},
		{"the page in between itself", true, step, func(a *ReplySpec) error { return a.Success(i18n.Static("Sent")).Go(at) },
			204, map[string]string{"HX-Redirect": "/customers/7", "HX-Trigger-After-Settle": ""}, nil},
		{"a page", false, "", func(a *ReplySpec) error { return a.Choose(7, names{}).Go(at) },
			303, map[string]string{"Location": "/customers/7", "HX-Trigger-After-Settle": ""}, nil},
		{"a boosted page", true, "", func(a *ReplySpec) error { return a.Choose(7, names{}).Go(at) },
			204, map[string]string{"HX-Redirect": "/customers/7", "HX-Trigger-After-Settle": ""}, nil},
		{"the action dialog", true, "ui-action-dialog-body", func(a *ReplySpec) error { return a.Refresh("customers").Choose(7, names{}).Else(at) },
			200, map[string]string{"HX-Trigger-After-Settle": `{"ui-action-done":true,"ui-table-refresh":{"id":"customers"}}`}, nil},
	} {
		w, r := req(c.hx, c.target)
		if err := c.reply(Reply(w, r)); err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if w.Code != c.status {
			t.Errorf("%s: status %d, want %d", c.name, w.Code, c.status)
		}
		for k, want := range c.header {
			if got := w.Header().Get(k); got != want {
				t.Errorf("%s: %s = %q, want %q", c.name, k, got, want)
			}
		}
		for _, b := range c.body {
			if !strings.Contains(w.Body.String(), b) {
				t.Errorf("%s: no %q in %s", c.name, b, w.Body)
			}
		}
	}

	// A name that can't be read is the handler's to answer: nothing is written.
	w, r := req(true, target)
	if err := Reply(w, r).Choose(9, names{}).Go(at); !errors.Is(err, errRefused) || w.Body.Len() != 0 {
		t.Errorf("a name that fails: %v, %s", err, w.Body)
	}
	for name, f := range map[string]func(*ReplySpec){
		"a blank id": func(a *ReplySpec) { a.Choose(" ", names{}) },
		"no names":   func(a *ReplySpec) { a.Choose(7, nil) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s didn't panic", name)
				}
			}()
			w, r := req(true, target)
			f(Reply(w, r))
		}()
	}
}
