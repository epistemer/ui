package components

import (
	"context"
	"encoding/json"
	"io"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui/elements"
)

// The secret's own text (secret-interface.md §2).
var (
	secretCopy      = i18n.Key("ui.components.secret.copy", "Copy")
	secretCopyLabel = i18n.Key("ui.components.secret.copy_label", "Copy %s")
	secretCopied    = i18n.Key("ui.components.secret.copied", "Copied")
	secretSelected  = i18n.Key("ui.components.secret.selected", "Couldn't copy. The text is selected, ready for you to copy.")
)

// SecretSpec is a new key or password, shown one time (amendment A20,
// secret-interface.md).
type SecretSpec struct {
	label i18n.Ter
	// A pointer, so a spec printed in a log shows an address, not the value.
	value *string
	attrs templ.Attributes
}

// Secret shows value, a key or password that was just made, under its
// label, with a button that copies it:
//
//	@components.Secret(L10nStoreKey, key)
//
// The value is text in the page and nowhere else: not in an attribute, an
// id or a script. One click selects all of it. The button shows only where
// the script runs, and says Copied only once the browser has copied; where
// it refuses (a page not on https, a permission denied), the value is
// selected instead and a line says so.
//
// The rest is the handler's: answer the POST that made the value with
// Cache-Control: no-store, keep only its hash, and never put it in an
// address, a flash message or a log.
//
// A blank label or value panics at render; no panic holds the value.
func Secret(label i18n.Ter, value string) SecretSpec {
	return SecretSpec{label: label, value: &value}
}

// Attrs adds attributes to the <ui-secret>, merged as elements.Merge does;
// it keeps data-ui-texts. Don't put the value in one.
func (s SecretSpec) Attrs(a templ.Attributes) SecretSpec {
	s.attrs = elements.Merge(s.attrs, nil, a)
	return s
}

func (s SecretSpec) Render(ctx context.Context, w io.Writer) error {
	if s.label == nil || strings.TrimSpace(s.label.T(ctx)) == "" {
		panic("components: Secret with no label: say what the value is")
	}
	if s.value == nil || strings.TrimSpace(*s.value) == "" {
		panic("components: Secret with no value")
	}
	texts, _ := json.Marshal(map[string]string{
		"copy":     secretCopy.T(ctx),
		"copied":   secretCopied.T(ctx),
		"selected": secretSelected.T(ctx),
	})
	own := templ.Attributes{"class": "ui-secret", "data-ui-texts": string(texts)}
	return secret(elements.Merge(own, []string{"data-ui-texts"}, s.attrs), s.label.T(ctx), *s.value).Render(ctx, w)
}

// secretButton is the copy button, hidden until the script shows it. Its
// name says what it copies and stays the same while its word changes.
func secretButton(ctx context.Context, label string) elements.ButtonSpec {
	return elements.Button().Variant(elements.Outline).Tone(elements.Neutral).Size(elements.Small).
		Attrs(templ.Attributes{"aria-label": secretCopyLabel.T(ctx, label), "data-ui-copy": "", "hidden": true})
}
