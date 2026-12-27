package components

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/internal/links"
	"github.com/epistemer/ui/tables"
)

// FactsView is a section of a record's page (amendment A26,
// facts-interface.md §2), declared once over the generated columns of the
// record's own view, as TableOf is for a list.
type FactsView[R any] struct {
	title i18n.Ter
	facts []fact[R]
	err   error // the first mistake in the declaration
	used  atomic.Bool
}

// FactColumn is a column on a record's page: a table's column under a name of
// its own, so that Link, Amount, Image and Zoom are said the same in both, and
// a page's declaration doesn't read as a list's. What only a list has is
// refused (FactsView.Check).
type FactColumn[R any] = tables.Column[R]

// FactCol is the fact that c holds, for FactsOf, as tables.Col is a list's
// column.
func FactCol[R any](c column.Column[R]) FactColumn[R] { return tables.Col(c) }

type fact[R any] struct {
	name  string
	label i18n.Ter
	cell  func(context.Context, R) tables.Cell
	draw  func(R) templ.Component // Cell's; nil for none
}

// FactsOf declares a section titled title, with a labelled value for each
// column, in order:
//
//	var orderFacts = components.FactsOf(L10nOrderDetails,
//		components.FactCol(c.Customer).Link(customerPage),
//		components.FactCol(c.Status),
//		components.FactCol(c.Total).Amount(money),
//	).Cell(c.Status, statusBadge)
//
// Then a page says @orderFacts.Of(order). A label is the column's, and a
// value is drawn as a table's cell of that column: a link the viewer may not
// open is its text, a time is in ui.Zone, and nothing is elements.Empty.
// Check says what a column can't have here.
func FactsOf[R any](title i18n.Ter, cols ...FactColumn[R]) *FactsView[R] {
	v := &FactsView[R]{title: title}
	if blank(context.Background(), title) {
		v.err = errors.New("components: FactsOf with no title: a section needs its name")
		return v
	}
	if len(cols) == 0 {
		v.mistake("no columns")
	}
	for _, c := range cols {
		h, cell, err := c.Fact()
		if err != nil {
			v.mistake(err.Error())
			continue
		}
		if v.fact(h.Name) != nil {
			v.mistake("the column " + strconv.Quote(h.Name) + " is listed twice")
		}
		v.facts = append(v.facts, fact[R]{name: h.Name, label: h.Label, cell: cell})
	}
	return v
}

func (v *FactsView[R]) mistake(what string) {
	if v.err == nil {
		v.err = fmt.Errorf("components: FactsOf(%q): %s", v.title.T(context.Background()), what)
	}
}

func (v *FactsView[R]) fact(name string) *fact[R] {
	for i := range v.facts {
		if v.facts[i].name == name {
			return &v.facts[i]
		}
	}
	return nil
}

// Cell replaces one column's value, as TableView.Cell does: a toned Badge
// for an enum, a Prose for a long text. When it is nil or writes nothing, the
// value is elements.Empty. It panics after the view's first use, which every
// request shares.
func (v *FactsView[R]) Cell(c column.Column[R], f func(R) templ.Component) *FactsView[R] {
	if v.used.Load() {
		panic("components: Cell on " + strconv.Quote(c.Name) + " after the FactsOf's first use: declare one once, at package level")
	}
	if at := v.fact(c.Name); at != nil {
		at.draw = f
	} else {
		v.mistake("Cell on " + strconv.Quote(c.Name) + ", which isn't one of its columns")
	}
	return v
}

// Check reports a mistake in the declaration: no title, no columns, a column
// twice or without a label, a Cell for a column that isn't there, a column
// of many values, or one with what only a list has (Searchable, Sortable,
// Filter, Remote, Hidden, Total or CSV). An app's test calls it; Of panics on
// the same.
func (v *FactsView[R]) Check() error { return v.err }

// Of renders the section for one record: a Card headed by the title, with
// the facts and then more, which are Facts the view doesn't hold.
func (v *FactsView[R]) Of(r R, more ...templ.Component) templ.Component {
	if v.err != nil {
		panic(v.err.Error())
	}
	v.used.Store(true)
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		rows := make([]templ.Component, 0, len(v.facts)+len(more))
		for _, f := range v.facts {
			if f.draw != nil {
				rows = append(rows, Fact(f.label, f.draw(r)))
				continue
			}
			rows = append(rows, Fact(f.label, cellTmpl(cellData{c: f.cell(ctx, r)})))
		}
		return factsTmpl(v.title, append(rows, present(more)...)).Render(templ.ClearChildren(ctx), w)
	})
}

// Fact is one labelled value that the record's view doesn't hold, for
// FactsView.Of. A value that is nil or writes nothing is elements.Empty.
func Fact(label i18n.Ter, value templ.Component) templ.Component {
	return factTmpl(label, orEmpty(value))
}

// Facts is a section, as FactsView.Of writes one, of Facts that no view
// holds, such as what another service answered:
//
//	components.Facts(L10nParcel, components.Fact(L10nWeight, elements.Text(weight)), …)
//
// With none it says so with elements.Empty. A nil one is left out.
func Facts(title i18n.Ter, facts ...templ.Component) templ.Component {
	rows := present(facts)
	if len(rows) == 0 {
		return Section(title, elements.Empty())
	}
	return titled("Facts", title, factsTmpl(title, rows))
}

// Section is a part of a page under a heading: a Card with the title and
// parts one after another, such as a table's Rows and a note. A nil part is
// left out.
func Section(title i18n.Ter, parts ...templ.Component) templ.Component {
	return titled("Section", title, sectionTmpl(title, templ.Join(present(parts)...)))
}

// sectionTitle is the title of the section around a part, so that a table in
// it with the same name doesn't say it twice.
var sectionTitle = ui.NewProvider("")

// titled is body, drawn under title by the function named what. With none to read it panics:
// a screen reader finds a section by its heading.
func titled(what string, title i18n.Ter, body templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if blank(ctx, title) {
			panic("components: " + what + " with no title: a section needs its name")
		}
		return body.Render(ctx, w)
	})
}

func blank(ctx context.Context, t i18n.Ter) bool {
	return t == nil || strings.TrimSpace(t.T(ctx)) == ""
}

func present(cs []templ.Component) []templ.Component {
	return slices.DeleteFunc(slices.Clone(cs), func(c templ.Component) bool { return c == nil })
}

// AllowedLink is a link to a page the viewer may open, else its text alone:
// what a Link column shows, for a Cell or a Fact that has to word it itself.
// It asks the request's actions.Gate, and panics without one. No link is the
// text too, and a blank text elements.Empty.
func AllowedLink(to ui.Link, text i18n.Ter) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if links.Href(to) != "" && actions.Allowed(ctx, to) {
			return elements.Link(to, text).Render(ctx, w)
		}
		return elements.Text(text).Render(ctx, w)
	})
}

func orEmpty(value templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		var b bytes.Buffer
		if value != nil {
			if err := value.Render(templ.ClearChildren(ctx), &b); err != nil {
				return err
			}
		}
		if len(bytes.TrimSpace(b.Bytes())) == 0 {
			return elements.Empty().Render(ctx, w)
		}
		_, err := w.Write(b.Bytes())
		return err
	})
}

// actionTabs are the items' tabs, once each is known to be a page's.
func actionTabs(ctx context.Context, label i18n.Ter, items []actions.Item, current ui.Link) []TabSpec {
	if blank(ctx, label) {
		panic("components: ActionTabs with no label: a row of tabs needs its name")
	}
	tabs := make([]TabSpec, len(items))
	here := links.Href(current)
	for i, it := range items {
		if blank(ctx, it.Label) {
			panic("components: ActionTabs has an action with no label: a tab needs its name")
		}
		if it.Kind != actions.Navigate {
			panic("components: ActionTabs has the action " + it.Label.T(ctx) + ", which changes something or opens a dialog: a tab is a page")
		}
		tabs[i] = actionTab(it, here)
	}
	return tabs
}

// actionTab is an action's tab. The page shown, here, stays Current even when
// its action is unavailable: the viewer is already on it.
func actionTab(it actions.Item, here templ.SafeURL) TabSpec {
	t := Tab(ui.URL(string(it.URL))).Attrs(it.Attrs)
	switch {
	case here != "" && it.URL == here:
		return t.Current(true)
	case it.Reason != nil:
		return t.Disabled(reasonTer{it.Reason})
	}
	return t
}
