package saved

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestText(t *testing.T) {
	m := Menu{Lines: []Line{
		{Page: "home"},
		{Section: "own-1", Names: map[string]string{"en": "Every day"}, Icon: "sun", Lines: []Line{{Page: "orders.list"}, {Section: "shop.menu.delivery"}}},
	}, Out: []string{"staff.list"}}
	b, err := m.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	var got Menu
	if err := got.UnmarshalText(b); err != nil || !reflect.DeepEqual(got, m) {
		t.Errorf("%s reads as %+v, %v", b, got, err)
	}
	// The zero value is no text, so a setting that holds it isn't set.
	if b, err := (Menu{}).MarshalText(); err != nil || b != nil {
		t.Errorf("the zero menu is %q, %v", b, err)
	}
	if err := got.UnmarshalText(nil); err != nil || !got.IsZero() {
		t.Errorf("no text reads as %+v, %v", got, err)
	}
	for name, bad := range map[string]string{
		"no JSON":                 `menu`,
		"an empty line":           `{"lines":[{}]}`,
		"a page and a section":    `{"lines":[{"page":"a","section":"b"}]}`,
		"a page that holds lines": `{"lines":[{"page":"a","lines":[{"page":"b"}]}]}`,
		"a page with names":       `{"lines":[{"page":"a","names":{"en":"b"}}]}`,
		"a name of spaces":        `{"lines":[{"section":"a","names":{"en":" \u00a0"}}]}`,
		"no name in one language": `{"lines":[{"section":"a","names":{"en":"b","de":""}}]}`,
		"a key of spaces":         `{"lines":[{"section":"  "}]}`,
		"too deep":                deep(17),
		"too deep, and empty":     strings.Replace(deep(17), `"lines":[{"page":"home"}]`, `"icon":"sun"`, 1),
		"too many lines":          many(501),
		"too long":                `{"lines":[{"section":"a","names":{"en":"` + strings.Repeat("x", 60_000) + `"}}]}`,
		"twice":                   `{"lines":[{"page":"a"},{"section":"b","lines":[{"page":"a"}]}]}`,
	} {
		kept := m
		if err := kept.UnmarshalText([]byte(bad)); err == nil {
			t.Errorf("%s was read", name)
		} else if !reflect.DeepEqual(kept, m) {
			t.Errorf("%s: refused, and the menu changed", name)
		}
	}
	for name, most := range map[string]string{"deep": deep(16), "many": many(500)} {
		if err := got.UnmarshalText([]byte(most)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// deep is a page in n sections, each in another.
func deep(n int) string {
	s := `{"page":"home"}`
	for i := range n {
		s = fmt.Sprintf(`{"section":"own-%d","lines":[%s]}`, i, s)
	}
	return `{"lines":[` + s + `]}`
}

// many is a menu of n pages.
func many(n int) string {
	var s []string
	for i := range n {
		s = append(s, fmt.Sprintf(`{"page":"p%d"}`, i))
	}
	return `{"lines":[` + strings.Join(s, ",") + `]}`
}
