package forms_test

import (
	"context"
	"strings"
	"testing"

	"github.com/epistemer/ui/forms"
)

type address string

func (a address) URL() string { return string(a) }

type nobody struct{}

func (nobody) LabelOf(context.Context, string) (string, bool, error) { return "", false, nil }

func TestAddPanics(t *testing.T) {
	for name, tc := range map[string]struct {
		declare func(f *forms.Form)
		says    string
	}{
		"on a text":     {func(f *forms.Form) { f.Text("name").Add(address("/new")) }, "call Remote first"},
		"before Remote": {func(f *forms.Form) { f.Int("maker").Add(address("/new")).Remote(address("/q"), nobody{}) }, "call Remote first"},
		"no link":       {func(f *forms.Form) { f.Int("maker").Remote(address("/q"), nobody{}).Add(nil) }, "nil link"},
		"after Bind": {func(f *forms.Form) {
			m := f.Int("maker").Remote(address("/q"), nobody{})
			f.Bind(forms.FromValues(nil))
			m.Add(address("/new"))
		}, "Add"},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if got, _ := recover().(string); !strings.Contains(got, tc.says) {
					t.Errorf("panicked with %q, want %q in it", got, tc.says)
				}
			}()
			tc.declare(forms.New())
		})
	}
}
