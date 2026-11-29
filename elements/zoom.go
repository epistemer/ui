package elements

import (
	"context"
	"encoding/json"
	"io"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/internal/links"
)

// ImageSpec is an image with options (amendment A11 §6.2); Image(src, alt)
// stays as it is.
type ImageSpec struct {
	src  templ.SafeURL
	alt  i18n.Ter
	zoom bool
}

// ImageOf starts an image: <img class="ui-image">, alt="" for a nil alt,
// and the empty value's dash for no address.
func ImageOf(src ui.Link, alt i18n.Ter) ImageSpec { return ImageSpec{src: links.Href(src), alt: alt} }

// Zoom wraps the thumbnail in a link to the full image, which works
// without script; the script opens it in a dialog instead, with a download
// link. The link is named by the alternative text: an image without one
// isn't zoomed.
func (i ImageSpec) Zoom() ImageSpec { i.zoom = true; return i }

func (i ImageSpec) Render(ctx context.Context, w io.Writer) error {
	if i.src == "" {
		return emptyValue().Render(ctx, w)
	}
	alt := ""
	if i.alt != nil {
		alt = i.alt.T(ctx)
	}
	if !i.zoom {
		return imageValue(i.src, alt).Render(ctx, w)
	}
	// The link is named by the alternative text: without one (a row's data,
	// say) the image isn't zoomed.
	if strings.TrimSpace(alt) == "" {
		return imageValue(i.src, alt).Render(ctx, w)
	}
	texts, _ := json.Marshal(map[string]string{"download": imageDownload.T(ctx), "close": dialogClose.T(ctx)})
	return zoomValue(i.src, alt, imageZoom.T(ctx, alt), string(texts)).Render(ctx, w)
}

// ID is a short "#id" badge beside a label (A11 §6.2). Nothing for an
// empty id.
func ID(id string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if strings.TrimSpace(id) == "" {
			return nil
		}
		return idValue("#"+id).Render(ctx, w)
	})
}
