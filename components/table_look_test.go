package components

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/tables"
)

func toysPage(t *testing.T, tb *tables.Table[toy], url string, rows ...toy) string {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, url, nil).WithContext(refusing())
	return rendered(t, r.Context(), TableOf(tb).Page(tb.Bind(r).Page(rows, int64(len(rows)))))
}

// The search says which columns it looks in, by their own labels, so that
// nobody types a word that is only in another.
func TestSearchSaysWhereItLooks(t *testing.T) {
	bear := toy{ID: 1, Name: "Bear"}
	maker := toyName
	maker.Name, maker.Label = "maker", i18n.Key("t.maker", "Maker")
	one := tables.New("toys", toyID, tables.Col(toyName).Searchable(), tables.Col(maker)).Label(i18n.Static("Toys"))
	two := tables.New("toys", toyID, tables.Col(toyName).Searchable(), tables.Col(maker).Searchable()).Label(i18n.Static("Toys"))
	wants(t, toysPage(t, one, "/toys", bear), `placeholder="Search in Name"`)
	got := toysPage(t, two, "/toys", bear)
	wants(t, got, `placeholder="Search in Name, Maker"`, `class="ui-table-search ui-input-box"`)
}

// A head that sorts looks like one before anybody presses it.
func TestSortableHeadsShowIt(t *testing.T) {
	tb := func() *tables.Table[toy] {
		return tables.New("toys", toyID, tables.Col(toyName).Sortable(), tables.Col(toyKind)).Label(i18n.Static("Toys"))
	}
	got := toysPage(t, tb(), "/toys", toy{ID: 1, Name: "Bear"})
	if n := strings.Count(got, "ui-table-sort-off"); n != 1 || strings.Count(got, `aria-sort="none"`) != 1 {
		t.Errorf("%d heads show that they sort, want the one that does:\n%s", n, got)
	}
	got = toysPage(t, tb(), "/toys?sort=name", toy{ID: 1, Name: "Bear"})
	wants(t, got, `aria-sort="ascending"`)
	lacks(t, got, "ui-table-sort-off", `aria-sort="none"`)
}

var actionCell = regexp.MustCompile(`(?s)<td class="ui-table-actions">(.*?)</td>`)

// A menu is for a choice: a row with one plain link has the link, or nothing
// when a cell links there already, and a table whose every row has nothing
// has no column for it.
func TestARowsOnlyLinkNeedsNoMenu(t *testing.T) {
	view, edit := actions.New(i18n.Static("View")), actions.New(i18n.Static("Edit"))
	drop := actions.New(i18n.Static("Drop"))
	bear, kite := toy{ID: 1, Name: "Bear"}, toy{ID: 2, Name: "Kite"}
	table := func(f func(toy) []actions.Bound) *tables.Table[toy] {
		return toysTable().RowLabel(toyName).Actions(func(ctx context.Context, r toy) []actions.Item { return actions.Resolve(ctx, f(r)...) })
	}
	named, elsewhere := ui.URL("/makers/1"), ui.URL("/toys/1")

	got := toysPage(t, table(func(toy) []actions.Bound { return []actions.Bound{view.To(named)} }), "/toys", bear, kite)
	lacks(t, got, "ui-table-actions", "View", "ui-menu")

	got = toysPage(t, table(func(toy) []actions.Bound { return []actions.Bound{view.To(elsewhere)} }), "/toys", bear)
	wants(t, got, `<a aria-labelledby="toys-row-1-actions toys-row-1-label" class="ui-link" href="/toys/1" id="toys-row-1-actions">View</a>`)
	lacks(t, got, "ui-menu")

	// The other row has a choice, so the column is there, and the first row's
	// cell in it is empty.
	got = toysPage(t, table(func(r toy) []actions.Bound {
		if r.ID == 1 {
			return []actions.Bound{view.To(named)}
		}
		return []actions.Bound{view.To(named), edit.To(elsewhere)}
	}), "/toys", bear, kite)
	cells := actionCell.FindAllStringSubmatch(got, -1)
	if len(cells) != 2 || strings.TrimSpace(cells[0][1]) != "" || !strings.Contains(cells[1][1], "ui-menu") {
		t.Errorf("want an empty cell and a menu, got %q", cells)
	}

	// What does something, opens a dialog or says why not keeps its menu.
	for name, b := range map[string]actions.Bound{
		"a request":     drop.To(methodLink{"/toys/1", "DELETE"}),
		"a dialog":      actions.New(i18n.Static("Edit")).Dialog().To(elsewhere),
		"not available": view.To(named).Unless(errors.Key("t.sold", "sold", errors.Conflict)),
	} {
		if got := toysPage(t, table(func(toy) []actions.Bound { return []actions.Bound{b} }), "/toys", bear); !strings.Contains(got, "ui-menu") {
			t.Errorf("%s lost its menu:\n%s", name, got)
		}
	}
}
