package jstest

import "testing"

func TestPaletteParseQuery(t *testing.T) {
	vm := load(t, "../../theme/js/palette.js")
	res, err := vm.RunString(`
		[parseQuery("/ orders "), parseQuery("@speaker"), parseQuery("  talks"), parseQuery(""), parseQuery(null)]
			.map((q) => q.mode + "|" + q.text)
	`)
	if err != nil {
		t.Fatal(err)
	}
	got := res.Export().([]any)
	want := []string{"view|orders", "entity|speaker", "all|talks", "all|", "all|"}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("parseQuery[%d] = %q, want %q", i, got[i], w)
		}
	}
}

func TestPaletteWithParam(t *testing.T) {
	vm := load(t, "../../theme/js/palette.js")
	res, err := vm.RunString(`
		[
			withParam("/admin/talks", "q", "a&b #c"),
			withParam("/admin/talks?page=2&q=old", "q", "new"),
			withParam("/admin/go?x=1#top", "id", "42"),
			withParam("/admin/palette?q=x", "mode", "entity"),
			withParam("", "q", ""),
			withParam("/a?my+key=1&my%20key=2&z=3", "my key", "x"),
		]
	`)
	if err != nil {
		t.Fatal(err)
	}
	got := res.Export().([]any)
	want := []string{
		"/admin/talks?q=a%26b%20%23c",
		"/admin/talks?page=2&q=new",
		"/admin/go?x=1&id=42#top",
		"/admin/palette?q=x&mode=entity",
		"?q=",
		"/a?z=3&my%20key=x",
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("withParam[%d] = %q, want %q", i, got[i], w)
		}
	}
}
