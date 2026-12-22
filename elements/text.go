package elements

import (
	"context"
	"io"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
)

// ParagraphSpec is a sentence or two on a page (amendment A17,
// pages-interface.md §4).
type ParagraphSpec struct {
	text  i18n.Ter
	muted bool
	attrs templ.Attributes
}

// Paragraph renders text in a <p>: help above a form, a note in a card. A
// value in a cell or a detail row is Text, a message with a tone is Alert,
// and nothing to show is components.EmptyState. A blank text renders
// nothing.
func Paragraph(text i18n.Ter) ParagraphSpec { return ParagraphSpec{text: text} }

// Muted sets it in the muted colour, for help beside what it explains.
func (p ParagraphSpec) Muted() ParagraphSpec { p.muted = true; return p }

// Attrs adds attributes to the <p>, merged as Merge does; it keeps
// data-muted.
func (p ParagraphSpec) Attrs(a templ.Attributes) ParagraphSpec {
	p.attrs = Merge(p.attrs, nil, a)
	return p
}

func (p ParagraphSpec) Render(ctx context.Context, w io.Writer) error {
	if blank(ctx, p.text) {
		return nil
	}
	own := templ.Attributes{"class": "ui-paragraph"}
	if p.muted {
		own["data-muted"] = ""
	}
	return paragraph(Merge(own, []string{"data-muted"}, p.attrs), p.text.T(ctx)).Render(ctx, w)
}

// List renders items as a bulleted list, each in an <li>: links to a few
// records, what a record still lacks. Records with more than one fact each
// are a table's rows (components.TableView.Rows), and labels with values
// are a DetailList. An item that writes nothing, such as one the viewer may
// not see, gets no bullet, and no items render nothing.
func List(items ...templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		var shown []templ.Component
		for _, it := range items {
			if it == nil {
				continue
			}
			var b strings.Builder
			if err := it.Render(ctx, &b); err != nil {
				return err
			}
			if strings.TrimSpace(b.String()) != "" {
				shown = append(shown, templ.Raw(b.String()))
			}
		}
		if len(shown) == 0 {
			return nil
		}
		return list(shown).Render(ctx, w)
	})
}
