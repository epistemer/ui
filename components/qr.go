package components

import (
	"context"
	"fmt"
	"html"
	"io"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"
	"rsc.io/qr"

	"github.com/epistemer/ui/elements"
)

// quiet is the QR code's quiet zone, in modules (ISO/IEC 18004: four).
const quiet = 4

// QRSpec is a QR code of a text, drawn as one inline SVG on the server, with
// no script (amendment A14, neozp D13, Confab F54): an authenticator app's
// otpauth:// URI is its use. The code is dark on white in both colour
// schemes, and under forced colours, which scanners need: the picture
// carries its own white ground and black modules. An image has a name, and a person who can't
// scan needs the text: Label names the picture, and Secret shows the key to
// type beside it.
type QRSpec struct {
	text        string
	label       i18n.Ter
	secretLabel i18n.Ter
	secret      string
	attrs       templ.Attributes
}

// QR starts a QR code of text.
func QR(text string) QRSpec { return QRSpec{text: text} }

// Label is the picture's accessible name, such as "QR code for your
// authenticator app". Required: Render panics without it.
func (q QRSpec) Label(t i18n.Ter) QRSpec { q.label = t; return q }

// Secret shows text beside the code, in groups of four, for a person who
// can't scan it (the TOTP secret). label says what it is, such as "Or enter
// this key". Both are shown as text, so a screen reader reads them.
func (q QRSpec) Secret(label i18n.Ter, secret string) QRSpec {
	q.secretLabel, q.secret = label, secret
	return q
}

// Attrs adds attributes to the <figure>, merged as elements.Merge does.
func (q QRSpec) Attrs(a templ.Attributes) QRSpec {
	q.attrs = elements.Merge(q.attrs, nil, a)
	return q
}

// ErrQRTooLong is a text that doesn't fit the largest QR code.
var ErrQRTooLong = fmt.Errorf("components: QR: the text is too long for a QR code")

func (q QRSpec) Render(ctx context.Context, w io.Writer) error {
	if q.label == nil || strings.TrimSpace(q.label.T(ctx)) == "" {
		panic("components: QR with no label: a picture needs its name")
	}
	if q.text == "" {
		panic("components: QR of no text")
	}
	if q.secret != "" && (q.secretLabel == nil || strings.TrimSpace(q.secretLabel.T(ctx)) == "") {
		panic("components: QR.Secret with no label: say what the key is")
	}
	code, err := qr.Encode(q.text, qr.M)
	if err != nil {
		return ErrQRTooLong
	}
	n := code.Size
	var path strings.Builder
	// One path: each row's runs of dark modules, as rectangles.
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if !code.Black(x, y) {
				continue
			}
			run := 1
			for x+run < n && code.Black(x+run, y) {
				run++
			}
			fmt.Fprintf(&path, "M%d %dh%dv1h-%dz", x+quiet, y+quiet, run, run)
			x += run - 1
		}
	}
	// The picture is numbers and one escaped label, so it is safe as it is.
	picture := templ.Raw(fmt.Sprintf(`<svg class="ui-qr" role="img" aria-label="%s" viewBox="0 0 %d %d" shape-rendering="crispEdges" xmlns="http://www.w3.org/2000/svg"><rect width="100%%" height="100%%" fill="#fff"/><path fill="#000" d="%s"/></svg>`,
		html.EscapeString(q.label.T(ctx)), n+2*quiet, n+2*quiet, path.String()))
	attrs := elements.Merge(templ.Attributes{"class": "ui-qr-figure"}, nil, q.attrs)
	return qrFigure(attrs, picture, q.secretLabel, groups(q.secret)).Render(ctx, w)
}

// groups writes s in groups of four, as an authenticator app shows a key.
func groups(s string) string {
	s = strings.Join(strings.Fields(s), "")
	var b strings.Builder
	for i, r := range []rune(s) {
		if i > 0 && i%4 == 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}
