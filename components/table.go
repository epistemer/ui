package components

import (
	"context"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/internal/tablehook"
	"github.com/epistemer/ui/tables"
)

var (
	tableSearch    = i18n.Key("ui.components.table.search", "Search")
	tableSearchIn  = i18n.Key("ui.components.table.search_in", "Search in %s")
	tableApply     = i18n.Key("ui.components.table.apply", "Apply")
	tableClear     = i18n.Key("ui.components.table.clear", "Clear filters")
	tableRemove    = i18n.Key("ui.components.table.remove", "Remove filter")
	tableSelect    = i18n.Key("ui.components.table.select", "Select")
	tableSelectAll = i18n.Key("ui.components.table.select_all", "Select every row on this page")
	tableSelected  = i18n.Key("ui.components.table.selected", "%d selected")
	tableBulk      = i18n.Key("ui.components.table.bulk", "With the selected rows")
	tableEmpty     = i18n.Key("ui.components.table.empty", "Nothing here yet.")
	tableNoMatch   = i18n.Key("ui.components.table.no_match", "Nothing matches these filters.")
	tablePastEnd   = i18n.Key("ui.components.table.past_end", "This page is past the last one.")
	tableGoLast    = i18n.Key("ui.components.table.go_last", "Go to the last page")
	tableFilters   = i18n.Key("ui.components.table.filters", "Filters")
	tableFiltersN  = i18n.Key("ui.components.table.filters_n", "Filters, %d active")
	tableFiltersOf = i18n.Key("ui.components.table.filters_of", "Filters of %s")
	tableCancel    = i18n.Key("ui.components.table.cancel", "Cancel")
	tableExport    = i18n.Key("ui.components.table.export", "Download as CSV")
	tableTotal     = i18n.Key("ui.components.table.total", "Total")
	actionsLabel   = i18n.Key("ui.components.actions.label", "Actions")
)

// TableView is a table's rendering (server-state-interface.md §4.1),
// declared once at package level, so a page and an action's answer render
// a row alike.
type TableView[R any] struct {
	t     *tables.Table[R]
	cells map[string]func(R) templ.Component
	attrs templ.Attributes
}

// TableOf starts a table's rendering.
func TableOf[R any](t *tables.Table[R]) *TableView[R] {
	return &TableView[R]{t: t, cells: map[string]func(R) templ.Component{}}
}

// Cell replaces one column's cell, as a toned Badge for an enum. A Total
// column's f gets the row of sums too (A19).
func (tv *TableView[R]) Cell(c column.Column[R], f func(R) templ.Component) *TableView[R] {
	tv.cells[c.Name] = f
	return tv
}

// Attrs adds attributes to <ui-table>, merged as elements.Merge does.
func (tv *TableView[R]) Attrs(a templ.Attributes) *TableView[R] {
	tv.attrs = elements.Merge(tv.attrs, nil, a)
	return tv
}

// Page renders the whole table. A table with a Total column needs its
// totals (tables.View.Totals): a page with rows and without them panics,
// since a forgotten total would look like a table that has none (A19).
func (tv *TableView[R]) Page(v tables.View[R]) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if v.Err != nil {
			return v.Err
		}
		if v.Foot == nil && !v.Rejected && v.Empty == tables.NotEmpty {
			for _, h := range v.Columns {
				if h.Total {
					panic("components: Page of the table " + tv.t.ID() + ": the column " + strconv.Quote(h.Name) + " has a Total and the view has no totals: render State.Page(rows, n).Totals(sum)")
				}
			}
		}
		return tableTmpl(tv.data(v)).Render(ctx, w)
	})
}

// Row renders one row, for an action's answer, resolved with the render's
// context.
func (tv *TableView[R]) Row(row R) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		r := tv.t.Row(ctx, row)
		return rowTmpl(tv.ids(), tv.row(r), r.Selectable, r.HasActions).Render(ctx, w)
	})
}

// RowsSpec is a declared table's rows alone (amendment A17,
// pages-interface.md §3).
type RowsSpec[R any] struct {
	tv         *TableView[R]
	rows       []R
	key        string
	label      i18n.Ter
	selectable bool
	chosen     []string
}

// Rows renders rows as the table's own markup and nothing around it: its
// caption, heads, cells and row actions, with no search, filters, pager or
// address. It is for the few rows a record's page holds, which its handler
// already has:
//
//	@VersionsView.Rows(data.Versions)
//
// With no rows the table says so (tables.Table.Empty) under its caption.
// Reply's Replace and Remove work on its rows, by RowID and Row of the same
// declaration; Refresh doesn't, as there is no address to ask.
func (tv *TableView[R]) Rows(rows []R) RowsSpec[R] { return RowsSpec[R]{tv: tv, rows: rows} }

// Key sets apart two of the same table on one page, such as a table of
// rules per section, or its rows beside its page: the table's id becomes
// "<name>-rows-<key>", and its rows' ids start with it (RowID), so one
// record can be in both.
func (s RowsSpec[R]) Key(k string) RowsSpec[R] { s.key = k; return s }

// Label is a caption for these rows, in place of the table's.
func (s RowsSpec[R]) Label(l i18n.Ter) RowsSpec[R] { s.label = l; return s }

// Selectable gives each row a checkbox that belongs to the form around the
// table (Form), and the head one for every row. The handler reads the
// ticked keys with tables.Table.Selected, as for bulk actions; chosen are
// the keys ticked at first. Rows are named by the table's row label, so
// one without a text column panics.
func (s RowsSpec[R]) Selectable(chosen ...string) RowsSpec[R] {
	s.selectable, s.chosen = true, chosen
	return s
}

// Row is one of these rows, for a row action's answer: with its checkbox when
// they are Selectable (ticked when key is among the chosen), and its ids.
//
//	rows := ToysView.Rows(nil).Selectable(picked...)
//	Reply(w, r).Replace(rows.RowID(id), rows.Row(toy))
//
// TableView.Row is a row of the table's page, whose cells can differ.
func (s RowsSpec[R]) Row(row R) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		s.rows = []R{row}
		d := s.data(ctx)
		// The row it replaces had an action to run, so its table has the
		// column, though this row may have no action left.
		return rowTmpl(d.ids, d.rows[0], d.selectable, s.tv.t.Row(ctx, row).HasActions).Render(ctx, w)
	})
}

// RowID is the id of the row with key: the table's own, or under Key's.
func (s RowsSpec[R]) RowID(key string) string {
	if s.key == "" {
		return s.tv.t.RowID(key)
	}
	return s.tableID() + strings.TrimPrefix(s.tv.t.RowID(key), s.tv.t.ID())
}

// tableID is the rows' table's id. A key has RowID's escaping, so any makes
// one valid token.
func (s RowsSpec[R]) tableID() string {
	if s.key == "" {
		return s.tv.t.ID()
	}
	return s.tv.t.ID() + "-rows-" + strings.TrimPrefix(s.tv.t.RowID(s.key), s.tv.t.ID()+"-row-")
}

func (s RowsSpec[R]) Render(ctx context.Context, w io.Writer) error {
	return rowsTmpl(s.data(ctx)).Render(ctx, w)
}

func (s RowsSpec[R]) data(ctx context.Context) tableData {
	v := s.tv.t.Rows(ctx, s.rows)
	if s.selectable && !slices.ContainsFunc(v.Columns, func(h tables.Head) bool { return h.RowLabel }) {
		panic("components: Rows of the table " + s.tv.t.ID() + " are Selectable and have no row label: RowLabel a shown text column, or show one")
	}
	d := s.tv.data(v)
	if s.label != nil {
		d.label = s.label
	}
	d.ids.table = s.tableID()
	d.ids.caption, d.ids.status = d.ids.table+"-caption", d.ids.table+"-status"
	d.ids.sel = "" // the checkboxes belong to the form around them
	d.selectable = s.selectable && len(d.rows) > 0
	for i := range d.rows {
		r := &d.rows[i]
		r.id = s.RowID(r.key)
		r.labelID = r.id + "-label"
		for j := range r.cells {
			if r.cells[j].labelID != "" {
				r.cells[j].labelID = r.labelID
			}
		}
		r.checked = d.selectable && slices.Contains(s.chosen, r.key)
	}
	return d
}

// tableData is a view without its row type, for the templates.
type tableData struct {
	ids        tableIDs
	attrs      templ.Attributes
	own        string
	label      i18n.Ter
	url, path  string
	rejected   bool
	heads      []tables.Head
	rows       []rowData
	foot       []footCell
	search     tables.Search
	searchIn   []i18n.Ter // the labels of the columns it looks in
	filters    []forms.Control
	chips      []tables.Chip
	clear      templ.SafeURL
	hidden     [][2]string
	sort, size [2]string
	pager      tables.Pager
	bulk       []actions.Item
	empty      tables.Empty
	emptyText  i18n.Ter
	emptyLink  templ.SafeURL
	export     templ.SafeURL
	exportItem *actions.Item // in place of export (A22)
	status     string
	selectable bool
	hasActions bool
}

type tableIDs struct {
	table, state, results, sel, caption, status, selection string
	filters, filtersOpen                                   string
}

type rowData struct {
	id, key, labelID string
	cells            []cellData
	actions          []actions.Item
	checked          bool
	linked           bool // a cell links where the one action goes
}

type cellData struct {
	c       tables.Cell
	custom  templ.Component
	labelID string
}

// footCell is a cell of the row of totals: a total, the row's name, or
// blank.
type footCell struct {
	cellData
	name   bool
	before bool // a total before the name, which its <th> doesn't head
}

func (tv *TableView[R]) ids() tableIDs {
	n := tv.t.ID()
	return tableIDs{n, n + "-state", n + "-results", n + "-select", n + "-caption", n + "-status", tv.t.SelectionName(), n + "-filters", n + "-filters-open"}
}

func (tv *TableView[R]) data(v tables.View[R]) tableData {
	d := tableData{
		ids: tv.ids(), attrs: tv.attrs, own: strings.Join(v.Own, " "), label: v.Label,
		url: v.URL, path: strings.SplitN(v.URL, "?", 2)[0], rejected: v.Rejected,
		heads: v.Columns, search: v.Search, chips: v.Chips, clear: v.Clear, hidden: v.Hidden,
		sort: v.Sort, size: v.Size, pager: v.Pager, bulk: v.Bulk, empty: v.Empty, emptyText: v.EmptyText,
		emptyLink: v.EmptyLink, export: v.Export, exportItem: v.ExportItem, status: v.Status,
	}
	d.filters = v.Filters
	if d.search.Name != "" {
		d.searchIn = tablehook.SearchLabels(tv.t)
	}
	if d.emptyText == nil {
		d.emptyText = tableEmpty
	}
	for _, r := range v.Rows {
		d.rows = append(d.rows, tv.row(r))
		d.selectable = d.selectable || r.Selectable
	}
	// A column of actions that every row shows already, by a link in a cell,
	// would be a column of nothing.
	d.hasActions = slices.ContainsFunc(d.rows, func(r rowData) bool { return len(r.actions) > 0 && !r.linked })
	d.foot = tv.foot(v.Foot)
	return d
}

// foot is the row of totals (A19). The first column with no total holds the
// row's name; tables.Table.Check sees that there is one.
func (tv *TableView[R]) foot(f *tables.Foot[R]) []footCell {
	if f == nil {
		return nil
	}
	var out []footCell
	named := false
	for _, c := range f.Cells {
		fc := footCell{cellData: cellData{c: c}}
		if c.Blank {
			fc.name, named = !named, true
		} else {
			fc.before = !named
			if custom, ok := tv.cells[c.Column]; ok {
				fc.custom = custom(f.Sum)
			}
		}
		out = append(out, fc)
	}
	return out
}

func (tv *TableView[R]) row(r tables.Row[R]) rowData {
	rd := rowData{id: r.ID, key: r.Key, labelID: r.LabelID, actions: r.Actions}
	for _, c := range r.Cells {
		cd := cellData{c: c}
		if f, ok := tv.cells[c.Column]; ok {
			cd.custom = f(r.Row)
		}
		if c.Label {
			cd.labelID = r.LabelID
		}
		if a := onlyLink(r.Actions); a != nil && c.Link == a.URL && cd.custom == nil {
			rd.linked = true
		}
		rd.cells = append(rd.cells, cd)
	}
	return rd
}

// onlyLink is a row's one action when it is a plain link, which needs no menu
// to open it, and nil otherwise.
func onlyLink(items []actions.Item) *actions.Item {
	if len(items) != 1 {
		return nil
	}
	if it := items[0]; it.Kind == actions.Navigate && it.Reason == nil {
		return &it
	}
	return nil
}

// swapAttrs are a state control's htmx attributes (§4.1): they target the
// results, or the whole table for the state form, and replace a request
// still in flight for the same table.
func swapAttrs(table, target, get string) templ.Attributes {
	return templ.Attributes{
		"hx-get":      get,
		"hx-target":   "#" + target,
		"hx-select":   "#" + target,
		"hx-swap":     "outerHTML",
		"hx-push-url": "true",
		"hx-sync":     "#" + table + ":replace",
	}
}

// link swaps the results: a sort, a page past the end.
func (d tableData) link(u templ.SafeURL) templ.Attributes {
	return swapAttrs(d.ids.table, d.ids.results, string(u))
}

// whole swaps the whole table: a chip, Clear, a no-match's clear. They and
// the filter dialog sit outside the results, so a removed filter leaves no
// stale chip or dialog value behind (A11 §5, review 0030).
func (d tableData) whole(u templ.SafeURL) templ.Attributes {
	return swapAttrs(d.ids.table, d.ids.table, string(u))
}

// filtersLabel names the Filters button with the active filters' count.
func (d tableData) filtersLabel(ctx context.Context) string {
	if n := len(d.chips); n > 0 {
		return tableFiltersN.T(ctx, n)
	}
	return tableFilters.T(ctx)
}

// searchHint says what the search looks in, "Search in Number, Customer", or
// nothing for columns with no label.
func (d tableData) searchHint(ctx context.Context) string {
	var in []string
	for _, l := range d.searchIn {
		if s := strings.TrimSpace(l.T(ctx)); s != "" {
			in = append(in, s)
		}
	}
	if len(in) == 0 {
		return ""
	}
	return tableSearchIn.T(ctx, strings.Join(in, ", "))
}

func headAttrs(h tables.Head) templ.Attributes {
	a := templ.Attributes{"scope": "col", "data-kind": kindName(h.Kind)}
	switch {
	case h.Sorted && h.Desc:
		a["aria-sort"] = "descending"
	case h.Sorted:
		a["aria-sort"] = "ascending"
	case h.Sortable:
		a["aria-sort"] = "none"
	}
	return a
}

// checkAttrs are a row's checkbox's: its form is the table's selection
// form, or, for Rows, the one around it.
func checkAttrs(x tableIDs, r rowData) templ.Attributes {
	a := templ.Attributes{"type": "checkbox", "name": x.selection, "value": r.key, "aria-labelledby": x.table + "-select-label " + r.labelID}
	if x.sel != "" {
		a["form"] = x.sel
	}
	if r.checked {
		a["checked"] = true
	}
	return a
}

// columns is how many cells a row has.
func (d tableData) columns() string {
	n := len(d.heads)
	if d.selectable {
		n++
	}
	if d.hasActions {
		n++
	}
	return strconv.Itoa(max(n, 1))
}

func cellAttrs(c cellData) templ.Attributes {
	a := templ.Attributes{"data-kind": kindName(c.c.Kind)}
	if c.labelID != "" {
		a["id"] = c.labelID
	}
	return a
}

func kindName(k column.Kind) string {
	switch k {
	case column.Integer, column.Number:
		return "number"
	case column.Bool:
		return "bool"
	case column.Date, column.Time:
		return "date"
	case column.Enum:
		return "enum"
	}
	return "text"
}

// numberText is an integer's or a number's text: a numeric's exact
// digits when it has them.
func numberText(c tables.Cell) string {
	switch {
	case c.Kind == column.Integer:
		return strconv.FormatInt(c.Value.Int, 10)
	case c.Value.Text != "":
		return c.Value.Text
	}
	return strconv.FormatFloat(c.Value.Num, 'f', -1, 64)
}

// blankValue reports whether c has no value to show, though it isn't null.
// It is a dash then, and no link.
func blankValue(c tables.Cell) bool {
	if c.Amount != nil {
		return false
	}
	switch c.Kind {
	case column.Text:
		return strings.TrimSpace(c.Value.Text) == ""
	case column.Date, column.Time:
		return c.Value.Time.IsZero() && c.Value.Text == ""
	case column.Enum:
		return c.Value.Enum == nil
	}
	return false
}

type piece struct {
	Text string
	Hit  bool
}

// marked splits text around the search's hits, case ignored; no marks
// where lowering a rune changes its length in bytes.
func marked(text, q string) []piece {
	if q == "" || !utf8.ValidString(text) || !utf8.ValidString(q) || !sameLengths(text) || !sameLengths(q) {
		return []piece{{text, false}}
	}
	lt, lq := strings.ToLower(text), strings.ToLower(q)
	var out []piece
	for {
		i := strings.Index(lt, lq)
		if i < 0 {
			if text != "" {
				out = append(out, piece{text, false})
			}
			return out
		}
		if i > 0 {
			out = append(out, piece{text[:i], false})
		}
		out = append(out, piece{text[i : i+len(q)], true})
		text, lt = text[i+len(q):], lt[i+len(q):]
	}
}

// sameLengths reports whether lowering s keeps every rune's length in
// bytes, so offsets in the lowered text are offsets in s.
func sameLengths(s string) bool {
	for _, r := range s {
		if utf8.RuneLen(unicode.ToLower(r)) != utf8.RuneLen(r) {
			return false
		}
	}
	return true
}

// bulkAttrs make a bulk item a submit button of the selection form (§4.1).
func bulkAttrs(ctx context.Context, d tableData, it actions.Item, n int) templ.Attributes {
	a := templ.Attributes{
		"id":         d.ids.table + "-bulk-" + strconv.Itoa(n),
		"form":       d.ids.sel,
		"formaction": string(it.URL),
		"hx-include": "#" + d.ids.sel,
	}
	if it.Kind == actions.Open {
		a["formmethod"] = "get"
	} else if it.Method != "POST" {
		a["formmethod"] = "post"
	}
	return merge(a, htmxAttrs(ctx, it))
}

func bulkButton(ctx context.Context, d tableData, it actions.Item, n int) elements.ButtonSpec {
	bt := elements.Button().Variant(elements.Outline).Tone(elements.Neutral)
	switch {
	case it.Primary:
		bt = elements.Button()
	case it.Danger:
		bt = bt.Tone(elements.Danger)
	}
	bt = bt.Attrs(it.Attrs)
	if it.Reason != nil {
		return bt.Unavailable(reasonTer{it.Reason}).Attrs(templ.Attributes{"id": d.ids.table + "-bulk-" + strconv.Itoa(n)})
	}
	return bt.Submit().Attrs(bulkAttrs(ctx, d, it, n))
}

func rowMenu(r rowData) ActionMenuSpec {
	return ActionMenu(actionsLabel, r.actions).ID(r.id + "-actions").LabelledBy(r.labelID)
}

func imageLink(u templ.SafeURL) ui.Link { return ui.URL(string(u)) }
