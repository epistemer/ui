package catalogtest

import (
	"context"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/epistemer/ui/catalog"
)

// Check passes on a story with an app class its CSS selects, an external
// id, and ui's own button.
func TestCheck(t *testing.T) {
	story := catalog.Story{Name: "shop/card", Variants: []catalog.Variant{{
		Name: "plain",
		Render: func(context.Context) templ.Component {
			return templ.Raw(`<div class="shop-card"><a href="#page">Top</a><button class="ui-button" type="button">Buy</button></div>`)
		},
	}}}
	Check(t, []catalog.Story{story}, CSS(`.shop-card { color: inherit; }`), Prefix("shop-"), External("page"))
}

// A variant with Locales is rendered, and kept as a golden, in each of them,
// in the context its Context gives (A14, F46); a variant without keeps its
// golden's name.
func TestCheckLocales(t *testing.T) {
	type key struct{}
	story := catalog.Story{Name: "shop/hello", Variants: []catalog.Variant{{
		Name:    "greeting",
		Locales: []string{"en", "ar"},
		Context: func(ctx context.Context, locale string) context.Context { return context.WithValue(ctx, key{}, locale) },
		Render: func(ctx context.Context) templ.Component {
			return templ.Raw(`<p class="shop-hello">` + ctx.Value(key{}).(string) + `</p>`)
		},
	}}}
	Check(t, []catalog.Story{story}, CSS(`.shop-hello { color: inherit; }`), Prefix("shop-"))
}

// Context is called once for a render, and Render gets what it returned, as
// the served frame does.
func TestCheckContextOnce(t *testing.T) {
	type key struct{}
	calls := 0
	story := catalog.Story{Name: "shop/once", Variants: []catalog.Variant{{
		Name: "state",
		Context: func(ctx context.Context, _ string) context.Context {
			calls++
			return context.WithValue(ctx, key{}, new([]string))
		},
		Render: func(ctx context.Context) templ.Component {
			s := ctx.Value(key{}).(*[]string)
			*s = append(*s, "set by Render")
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				_, err := io.WriteString(w, `<p class="shop-once">`+strings.Join(*ctx.Value(key{}).(*[]string), ",")+`</p>`)
				return err
			})
		},
	}}}
	Check(t, []catalog.Story{story}, CSS(`.shop-once { color: inherit; }`), Prefix("shop-"))
	if calls != 1 {
		t.Errorf("Context called %d times, want 1", calls)
	}
}

func TestUnused(t *testing.T) {
	css := `.shop-card { color: red; } .shop-badge { color: red; } .ui-x { color: red; }`
	got := unused(css, map[string]bool{".shop-card": true}, []string{"ui-", "shop-"})
	if !slices.Equal(got, []string{".shop-badge", ".ui-x"}) {
		t.Errorf("unused: %q", got)
	}
}
