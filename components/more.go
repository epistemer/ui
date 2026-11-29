package components

import (
	"context"
	"io"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/internal/links"
)

var (
	nextMore = i18n.Key("ui.components.next.more", "More")
	rowSave  = i18n.Key("ui.components.row.save", "Save")
	rowUndo  = i18n.Key("ui.components.row.undo", "Undo")
)

// Next is the infinite scroll of a plain list (A11 §6.4): a "More" link
// to the next page, with its htmz attributes rendered by the server
// (observe doesn't see attributes a script adds). It is the last item of
// its Page: as it scrolls into view, or on a click, the next page's Page
// children (its items and its own Next) take its place, in the same
// container; a sign-in page or an error is refused, and the link stays.
// The next link's address answers a whole page, Page inside the app's
// shell, so without script it is a new page. A nil link renders nothing.
// The page a Next loads holds one Page: its select takes the first.
//
//	@components.Page(append(items, components.Next(nextLink))...)
func Next(next ui.Link) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		u := links.Href(next)
		if u == "" {
			return nil
		}
		return nextLink(u).Render(ctx, w)
	})
}

// Page wraps a page's items and its Next, <div data-ui-page>, whose
// children the next page's Next selects.
func Page(items ...templ.Component) templ.Component {
	return pageItems(items)
}

// EmptyStateSpec is a block for nothing to show (A11 §6.2): an icon, a
// title, a hint and an optional action. TableOf's empty states render it.
type EmptyStateSpec struct {
	title, hint i18n.Ter
	icon        templ.Component
	action      templ.Component
	attrs       templ.Attributes
}

// EmptyState starts an empty state titled title.
func EmptyState(title i18n.Ter) EmptyStateSpec { return EmptyStateSpec{title: title} }

// Icon sets its icon, decorative.
func (e EmptyStateSpec) Icon(c templ.Component) EmptyStateSpec { e.icon = c; return e }

// Hint adds a sentence under the title.
func (e EmptyStateSpec) Hint(t i18n.Ter) EmptyStateSpec { e.hint = t; return e }

// Action adds what to do about it, a button or a link.
func (e EmptyStateSpec) Action(c templ.Component) EmptyStateSpec { e.action = c; return e }

// Attrs adds attributes to its <div>, merged as elements.Merge does.
func (e EmptyStateSpec) Attrs(a templ.Attributes) EmptyStateSpec {
	e.attrs = elements.Merge(e.attrs, nil, a)
	return e
}

func (e EmptyStateSpec) Render(ctx context.Context, w io.Writer) error {
	if e.title == nil || strings.TrimSpace(e.title.T(ctx)) == "" {
		panic("components: EmptyState with no title: say what there is none of")
	}
	return emptyState(elements.Merge(templ.Attributes{"class": "ui-empty-state"}, nil, e.attrs), e).Render(ctx, w)
}

// RowFormSpec is an inline-editable row's form (A11 §6.3, W11).
type RowFormSpec struct {
	id     string
	action templ.SafeURL
}

// RowForm renders a row's own <form id> (outside the table, as a row
// can't hold a form); the row's controls join it by form=. Buttons renders
// its Save and Undo, which show only while a control differs from its
// default (data-ui-dirty; without script they always show). Undo is a
// reset; Save posts, and the handler answers with Reply and the row's new
// markup.
func RowForm(id string, action ui.Link) RowFormSpec {
	if strings.TrimSpace(id) == "" {
		panic("components: RowForm with no id: the row's controls name it with form=")
	}
	return RowFormSpec{id: id, action: links.Href(action)}
}

// Buttons renders Save and Undo, for the row's last cell.
func (r RowFormSpec) Buttons() templ.Component { return rowFormButtons(r.id) }

func (r RowFormSpec) Render(ctx context.Context, w io.Writer) error {
	if r.action == "" {
		panic("components: RowForm with no action: Save posts to it")
	}
	return rowForm(r.id, r.action).Render(ctx, w)
}
