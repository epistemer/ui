package saved

import (
	"reflect"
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
		"twice":                   `{"lines":[{"page":"a"},{"section":"b","lines":[{"page":"a"}]}]}`,
	} {
		kept := m
		if err := kept.UnmarshalText([]byte(bad)); err == nil {
			t.Errorf("%s was read", name)
		} else if !reflect.DeepEqual(kept, m) {
			t.Errorf("%s: refused, and the menu changed", name)
		}
	}
}
