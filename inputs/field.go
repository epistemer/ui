// Package inputs renders forms' controls as fields (visual-interface.md
// §6): one widget per kind, with its label, help and error wired by
// generated ids, and its condition handed to the ui script, which shows,
// hides and disables it as the server would.
//
//	for c := range f.Controls() {
//		@inputs.Field(c)
//	}
package inputs

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/listing"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/forms/files"
	"github.com/epistemer/ui/internal/errlist"
	"github.com/epistemer/ui/internal/formhook"
	"github.com/epistemer/ui/internal/links"
	"github.com/epistemer/ui/internal/nofill"
)

var fieldID = ui.NewID("field")

// ui's own text (§2.5, §11; rich-inputs-interface.md §7).
var (
	// choose is a select's empty first option. Without one, a browser shows
	// the first option chosen when nothing is, and the page and the server
	// disagree about the value (design finding 11).
	choose       = i18n.Key("ui.inputs.field.choose", "Choose…")
	yes          = i18n.Key("ui.inputs.field.yes", "Yes")
	no           = i18n.Key("ui.inputs.field.no", "No")
	toggleUnset  = i18n.Key("ui.inputs.toggle.unset", "No answer")
	errorWord    = i18n.Key("ui.inputs.field.error", "Error:")
	showPassword = i18n.Key("ui.inputs.field.show_password", "Show password")

	charactersLeft = i18n.Key("ui.inputs.field.characters_left", "Characters left: %d")
	pastedCut      = i18n.Key("ui.inputs.field.pasted_cut", "The text was too long. Characters left out: %d")

	choicesSearch = i18n.Key("ui.inputs.choices.search", "Search %s")
	choicesChosen = i18n.Key("ui.inputs.choices.chosen", "%s of %s chosen")

	comboboxClear   = i18n.Key("ui.inputs.combobox.clear", "Clear %s")
	comboboxResults = i18n.Key("ui.inputs.combobox.results", "Results: %d")
	comboboxNone    = i18n.Key("ui.inputs.combobox.none", "No matches")
	comboboxFailed  = i18n.Key("ui.inputs.combobox.failed", "Couldn't search. Try again.")
	comboboxLoading = i18n.Key("ui.inputs.combobox.loading", "Loading more")

	calendarOpen     = i18n.Key("ui.inputs.calendar.open", "Calendar")
	calendarFormat   = i18n.Key("ui.inputs.calendar.format", "yyyy-mm-dd")
	calendarUnread   = i18n.Key("ui.inputs.calendar.unread", "is not a date that can be read. Write it as yyyy-mm-dd.")
	calendarPrevious = i18n.Key("ui.inputs.calendar.previous", "Previous month")
	calendarNext     = i18n.Key("ui.inputs.calendar.next", "Next month")
	calendarMonth    = i18n.Key("ui.inputs.calendar.month", "Month")
	calendarYear     = i18n.Key("ui.inputs.calendar.year", "Year")
	calendarToday    = i18n.Key("ui.inputs.calendar.today", "Today")
	calendarClear    = i18n.Key("ui.inputs.calendar.clear", "Clear")

	uploadKeep         = i18n.Key("ui.inputs.upload.keep", "Keep %s")
	uploadRemove       = i18n.Key("ui.inputs.upload.remove", "Remove %s")
	uploadKeepShort    = i18n.Key("ui.inputs.upload.keep_short", "Keep") // beside the file's name
	uploadRemoveShort  = i18n.Key("ui.inputs.upload.remove_short", "Remove")
	uploadUndoName     = i18n.Key("ui.inputs.upload.undo_name", "Undo removing %s")
	uploadZoom         = i18n.Key("ui.elements.image.zoom", "Enlarge %s") // as elements.ImageOf's
	uploadDownload     = i18n.Key("ui.elements.image.download", "Download")
	uploadClose        = i18n.Key("ui.components.dialog.close", "Close")
	uploadUndo         = i18n.Key("ui.inputs.upload.undo", "Undo")
	uploadChosen       = i18n.Key("ui.inputs.upload.chosen", "%s chosen")
	comboboxAdd        = i18n.Key("ui.inputs.combobox.add", "Add %s")
	comboboxElsewhere  = i18n.Key("ui.inputs.combobox.elsewhere", "The next step is on another page. What is saved there can be found here.")
	comboboxOpenTab    = i18n.Key("ui.inputs.combobox.open_tab", "Open it in a new tab")
	uploadInvite       = i18n.Key("ui.inputs.upload.invite", "Choose a file, or drop it here")
	uploadInviteMany   = i18n.Key("ui.inputs.upload.invite_many", "Choose files, or drop them here")
	uploadUpTo         = i18n.Key("ui.inputs.upload.up_to", "Up to %s")
	uploadPictures     = i18n.Key("ui.inputs.upload.pictures", "Pictures")
	uploadVideos       = i18n.Key("ui.inputs.upload.videos", "Videos")
	uploadSound        = i18n.Key("ui.inputs.upload.sound", "Sound")
	listNone           = i18n.Key("ui.inputs.list.none", "Nothing added yet")
	uploadAgain        = i18n.Key("ui.inputs.upload.again", "Choose the files again")
	uploadTooLarge     = i18n.Key("ui.inputs.upload.too_large", "%s is larger than %s")
	uploadWrongType    = i18n.Key("ui.inputs.upload.wrong_type", "%s isn't a type this field takes")
	uploadBodyTooLarge = i18n.Key("ui.inputs.upload.body_too_large", "These files are too large to send together. Send fewer at a time.")

	listItem     = i18n.Key("ui.inputs.list.item", "Item %d")
	listAdd      = i18n.Key("ui.inputs.list.add", "Add to %s")
	listAddShort = i18n.Key("ui.inputs.list.add_short", "Add")
	listRemove   = i18n.Key("ui.inputs.list.remove", "Remove item %d")
	listAdded    = i18n.Key("ui.inputs.list.added", "Item %d added")
	listRemoved  = i18n.Key("ui.inputs.list.removed", "Item %d removed")
	listAtMost   = i18n.Key("ui.inputs.list.at_most", "Maximum: %d")
	listAtLeast  = i18n.Key("ui.inputs.list.at_least", "Minimum: %d")
	listClear    = i18n.Key("ui.inputs.list.clear", "Clear all")
	listCleared  = i18n.Key("ui.inputs.list.cleared", "All items removed")
)

type labelKey struct {
	l  listing.Labeler
	id string
}

type labelVal struct {
	name  string
	found bool
}

type labelCache struct {
	mu sync.Mutex
	m  map[labelKey]labelVal
}

var labelCaches = ui.NewProvider[*labelCache](nil)

// WithLabelCache returns ctx with a cache of LabelOf answers by Labeler
// and id, for the request (R10). Without one, each field calls once. A
// Labeler whose dynamic type isn't comparable (a func adapter) is never
// cached.
func WithLabelCache(ctx context.Context) context.Context {
	if labelCaches.Value(ctx) != nil {
		return ctx
	}
	return labelCaches.With(ctx, &labelCache{m: map[labelKey]labelVal{}})
}

func labelOf(ctx context.Context, l listing.Labeler, id string) (string, bool, error) {
	c := labelCaches.Value(ctx)
	if c == nil || l == nil || !reflect.ValueOf(l).Comparable() {
		return l.LabelOf(ctx, id)
	}
	k := labelKey{l, id}
	c.mu.Lock()
	v, ok := c.m[k]
	c.mu.Unlock()
	if ok {
		return v.name, v.found, nil
	}
	name, found, err := l.LabelOf(ctx, id)
	if err != nil {
		return name, found, err
	}
	c.mu.Lock()
	c.m[k] = labelVal{name, found}
	c.mu.Unlock()
	return name, found, nil
}

// uploadKinds are the words for all files of a kind, "image/*".
var uploadKinds = map[string]i18n.Ter{"image": uploadPictures, "video": uploadVideos, "audio": uploadSound}

// FieldSpec is a form field being described: a widget for its control.
type FieldSpec struct {
	c      forms.Control
	attrs  templ.Attributes
	nested bool // inside a group: the group's fieldset hides and disables it
}

// Field starts a widget for c. Its kind picks the element:
//   - <input> of the right type; a checkbox (or a two-state switch, a
//     Checkbox with Hint(KindToggle)) before its label;
//   - <textarea>, <select>;
//   - a <fieldset> with a checkbox for each choice, for a multiselect;
//   - a Yes/No select wrapped in <ui-tristate> for a three-state toggle
//     (Bool), which the ui script upgrades to a three-position switch;
//   - <ui-combobox> for a remote select;
//   - the upload shape for File, Files, Upload and Uploads;
//   - a <fieldset> for a group, holding its children;
//   - a <fieldset> with <ui-repeat> for a list;
//   - <input type="hidden"> for a hidden field.
func Field(c forms.Control) FieldSpec { return FieldSpec{c: c} }

// Previews does nothing more than a file or upload field does by itself since
// amendment A34: a chosen picture shows before it is sent, and an app's CSP has
// nothing to allow for it. On any other kind it panics.
func (f FieldSpec) Previews() FieldSpec {
	if !f.isUpload() {
		panic(fmt.Sprintf("inputs: Previews on %q (%s): only file and upload fields show previews", f.c.Path(), f.c.Kind()))
	}
	return f
}

// Attrs adds attributes to the control element itself (not its wrapper),
// merged as elements.Merge does. The field keeps the attributes that
// carry its value and state.
func (f FieldSpec) Attrs(a templ.Attributes) FieldSpec {
	f.attrs = elements.Merge(f.attrs, nil, a)
	return f
}

var (
	fieldOwned  = []string{"id", "name", "type", "required", "disabled", "aria-invalid", "value", "checked", "multiple", "data-ui-when-off"}
	switchOwned = append(slices.Clone(fieldOwned), "role")
)

// ltrTypes hold text that reads left to right in any locale (ADR 0004).
var ltrTypes = map[string]bool{"email": true, "url": true, "tel": true}

// textTypes take a placeholder.
var textTypes = map[string]bool{"text": true, "email": true, "url": true, "tel": true, "search": true, "password": true, "number": true}

func (f FieldSpec) inputType() string {
	for k, v := range f.c.Attrs() {
		if k == "type" {
			return v
		}
	}
	switch f.c.Kind() {
	case forms.KindPassword:
		return "password"
	case forms.KindNumber:
		return "number"
	case forms.KindDate:
		return "date"
	case forms.KindDateTime:
		return "datetime-local"
	case forms.KindCheckbox:
		return "checkbox"
	case forms.KindToggle:
		if f.c.TwoState() {
			return "checkbox"
		}
	case forms.KindHidden:
		return "hidden"
	case forms.KindFile, forms.KindFiles, forms.KindUpload, forms.KindUploads:
		return "file"
	}
	return "text"
}

func (f FieldSpec) isUpload() bool {
	switch f.c.Kind() {
	case forms.KindFile, forms.KindFiles, forms.KindUpload, forms.KindUploads:
		return true
	}
	return false
}

// isTwoStateSwitch reports whether the field is a Checkbox hinted as
// KindToggle, rendered as a CSS-only two-state switch (confab-1-interface.md §3.2).
func (f FieldSpec) isTwoStateSwitch() bool {
	return f.c.Kind() == forms.KindToggle && f.c.TwoState()
}

// isCheckboxRow reports whether the field uses the checkbox row shape
// (input before its label, help above, error below).
func (f FieldSpec) isCheckboxRow() bool {
	return f.c.Kind() == forms.KindCheckbox || f.isTwoStateSwitch()
}

// isTristate reports whether the field is a three-state toggle (Bool),
// wrapped in <ui-tristate>.
func (f FieldSpec) isTristate() bool {
	return f.c.Kind() == forms.KindToggle && !f.c.TwoState()
}

// isSelect reports whether the field renders as a <select>.
func (f FieldSpec) isSelect() bool {
	switch f.c.Kind() {
	case forms.KindSelect:
		return true
	case forms.KindToggle:
		return !f.c.TwoState()
	}
	return false
}

// value is the field's text: forms keeps one, the last non-blank one, for
// a field of one value.
func (f FieldSpec) value() string {
	if t := f.c.Text(); len(t) > 0 {
		return t[len(t)-1]
	}
	return ""
}

// ticked is the server's rule for a checkbox: a value that isn't one
// strconv.ParseBool reads as false.
func ticked(text string) bool {
	if text == "" {
		return false
	}
	b, err := strconv.ParseBool(text)
	return err != nil || b
}

func (f FieldSpec) hiddenWrapper() bool {
	// A field inside a group without a condition of its own follows its
	// group, whose fieldset hides and disables it.
	_, own := f.c.When()
	return !f.c.Active() && (!f.nested || own)
}

// wide reports whether a kind takes a form's whole row. Only a short, single
// input stands beside another: what holds several, or grows with what is in it,
// has the width. Every kind says which it is, so that a new one can't be
// added without choosing.
func wide(k forms.Kind) bool {
	switch k {
	case forms.KindText, forms.KindPassword, forms.KindNumber, forms.KindDate, forms.KindDateTime,
		forms.KindCheckbox, forms.KindToggle, forms.KindSelect, forms.KindRemote:
		return false
	case forms.KindMultiline, forms.KindMultiSelect, forms.KindGroup, forms.KindList,
		forms.KindFile, forms.KindFiles, forms.KindUpload, forms.KindUploads:
		return true
	case forms.KindHidden:
		return false // it has no place on the page
	}
	panic(fmt.Sprintf("inputs: kind %d (%s) doesn't say whether it takes a form's whole row", k, k))
}

func (f FieldSpec) fieldClass() string {
	if wide(f.c.Kind()) {
		return "ui-field ui-field-wide"
	}
	return "ui-field"
}

func (f FieldSpec) wrapperAttrs(class string) (templ.Attributes, error) {
	a := templ.Attributes{}
	if class != "" {
		a["class"] = class
	}
	if cond, ok := f.c.When(); ok {
		b, err := json.Marshal(cond)
		if err != nil {
			return nil, err
		}
		a["data-ui-when"] = string(b)
	}
	if f.hiddenWrapper() {
		a["hidden"] = true
	}
	return a, nil
}

func (f FieldSpec) controlAttrs(ctx context.Context) templ.Attributes {
	typ := f.inputType()
	ownClass := "ui-input"
	switch {
	case f.isUpload():
		ownClass = "ui-input ui-upload-input"
	case f.isTwoStateSwitch():
		ownClass = "ui-input ui-switch"
	}
	own := templ.Attributes{
		"class": ownClass,
		"id":    fieldID.Get(ctx),
		"name":  f.c.Path(),
		// A required checkbox must be ticked, which is what the attribute
		// means.
		"required": f.c.Required(),
	}
	if f.hiddenWrapper() {
		// Disabled for its condition: the marker tells the ui script it may
		// enable it again, which it never does for a control the app
		// disabled itself.
		own["disabled"] = true
		own["data-ui-when-off"] = ""
	}
	switch {
	case f.isSelect():
	case f.c.Kind() == forms.KindMultiline:
		own["dir"] = "auto"
	default:
		own["type"] = typ
		if ltrTypes[typ] {
			own["dir"] = "ltr"
		} else if typ == "text" {
			own["dir"] = "auto"
		}
		switch typ {
		case "checkbox":
			if f.isTwoStateSwitch() {
				own["role"] = "switch"
			}
			own["value"] = "true"
			own["checked"] = ticked(f.value())
		case "file":
			own["multiple"] = f.c.Kind() == forms.KindFiles || f.c.Kind() == forms.KindUploads
		case "password":
			if nofill.Asked(ctx) {
				// "off" doesn't keep a browser from filling in the login that it
				// has saved for the site; this does.
				own["autocomplete"] = "new-password"
			}
		default:
			if v := f.value(); v != "" {
				own["value"] = v
			}
		}
	}
	// forms' Placeholder falls back to the label. ui's fields always show
	// their label, so render one only on text inputs, and only when it says
	// something else (spike finding 12).
	if textTypes[typ] && !f.isSelect() || f.c.Kind() == forms.KindMultiline {
		if p, l := f.c.Placeholder(), f.c.Label(); p != nil && (l == nil || p.T(ctx) != l.T(ctx)) {
			own["placeholder"] = p.T(ctx)
		}
	}
	var described []string
	if f.c.Kind() == forms.KindRemote {
		described = append(described, fieldID.Part(ctx, "chosen"))
	}
	if f.helped(ctx) {
		described = append(described, fieldID.Part(ctx, "help"))
	}
	if f.isUpload() && f.takes(ctx) != "" {
		described = append(described, fieldID.Part(ctx, "takes"))
	}
	if f.c.Lost() {
		described = append(described, fieldID.Part(ctx, "lost"))
	}
	if f.c.Err() != nil {
		own["aria-invalid"] = "true"
		described = append(described, fieldID.Part(ctx, "error"))
	}
	if len(described) > 0 {
		own["aria-describedby"] = strings.Join(described, " ")
	}
	// The control's own attributes (maxlength, min, pattern …), then the
	// caller's; neither may change what carries the value and state.
	fromControl := templ.Attributes{}
	for k, v := range f.c.Attrs() {
		fromControl[k] = v
	}
	if t := f.checkTexts(ctx, typ); len(t) > 0 {
		own["data-ui-texts"] = marshalTexts(t)
	}
	owned := fieldOwned
	if f.isTwoStateSwitch() {
		owned = switchOwned
	}
	return elements.Merge(elements.Merge(own, owned, fromControl), owned, f.attrs)
}

// checkTexts are what the ui script says on leaving the field with a value
// that the browser can tell is wrong (forms.js): the server's own words, since
// the script can't translate, by what is wrong. A confirmation (SameAs) has
// its error's text (A11 §6.3), and a field with a longest length what tells
// how much still fits.
func (f FieldSpec) checkTexts(ctx context.Context, typ string) map[string]string {
	t := map[string]string{}
	attrs := maps.Collect(f.c.Attrs())
	if _, ok := attrs["data-ui-same"]; ok {
		t["same"] = forms.ErrSame.T(ctx)
	}
	if f.isCheckboxRow() || f.isUpload() || f.c.Kind() == forms.KindRemote {
		return t
	}
	converts := typ == "number" || typ == "date" || typ == "datetime-local"
	for name, err := range formhook.Checks(f.c) {
		if name == "invalid" && !converts {
			continue // any text converts, or only the server knows
		}
		t[name] = errors.T(ctx, err)
	}
	if typ == "date" && t["invalid"] == forms.ErrInvalid.T(ctx) {
		t["invalid"] = calendarUnread.T(ctx)
	}
	if len(t) > 0 {
		t["error"] = errorWord.T(ctx)
	}
	if _, ok := attrs["maxlength"]; ok {
		t["left"], t["cut"] = charactersLeft.T(ctx), pastedCut.T(ctx)
	}
	return t
}

// noteError tells the form around the field of the error it shows
// (errlist).
func (f FieldSpec) noteError(ctx context.Context, err error) {
	errlist.Add(ctx, errlist.Entry{ID: fieldID.Get(ctx), Path: f.c.Path(), Label: f.labelText(ctx), Err: err})
}

// choicesAtAGlance is how many choices a field shows with no search box.
const choicesAtAGlance = 12

func choicesCount(ctx context.Context, opts []forms.Choice) string {
	n := 0
	for _, o := range opts {
		if o.Selected {
			n++
		}
	}
	return choicesChosen.T(ctx, strconv.Itoa(n), strconv.Itoa(len(opts)))
}

// onePlainField reports whether a list's rows hold one ordinary field each, a
// list of values: they need no box around each and no label of their own.
func onePlainField(tpl []FieldSpec, items []listItemData) bool {
	row := tpl
	if row == nil && len(items) > 0 {
		row = items[0].children
	}
	if len(row) != 1 {
		return false
	}
	switch row[0].c.Kind() {
	case forms.KindGroup, forms.KindList, forms.KindHidden, forms.KindMultiSelect:
		return false
	}
	return !row[0].isCheckboxRow() && !row[0].isUpload()
}

// choices are the options of a select, a toggle's Yes and No included,
// and whether an empty first option is needed.
func (f FieldSpec) choices(ctx context.Context) (opts []forms.Choice, empty bool) {
	if f.c.Kind() == forms.KindToggle {
		v := f.value()
		b, err := strconv.ParseBool(v)
		set := v != "" && err == nil
		if v == "on" {
			b, set = true, true
		}
		opts = []forms.Choice{
			{Value: "true", Label: yes, Selected: set && b},
			{Value: "false", Label: no, Selected: set && !b},
		}
		return opts, true
	}
	for o := range f.c.Options() {
		opts = append(opts, o)
	}
	// Always the same first option, fresh or re-rendered, unless the
	// options have an empty value of their own; required makes the browser
	// ask for another.
	empty = f.c.Kind() == forms.KindSelect && !slices.ContainsFunc(opts, func(o forms.Choice) bool { return o.Value == "" })
	return opts, empty
}

// hiddenAttrs are a hidden field's: its value, its state, then the
// control's own attributes and the caller's, which can't change them.
func (f FieldSpec) hiddenAttrs() templ.Attributes {
	own := templ.Attributes{"type": "hidden", "name": f.c.Path(), "value": f.value()}
	if f.hiddenWrapper() {
		own["disabled"] = true
		own["data-ui-when-off"] = ""
	}
	fromControl := templ.Attributes{}
	for k, v := range f.c.Attrs() {
		fromControl[k] = v
	}
	return elements.Merge(elements.Merge(own, fieldOwned, fromControl), fieldOwned, f.attrs)
}

// textareaValue keeps a value's leading newline: the HTML parser drops the
// first newline after <textarea>.
func (f FieldSpec) textareaValue() string { return "\n" + f.value() }

func marshalTexts(m map[string]string) string {
	b, _ := json.Marshal(m)
	return string(b)
}

func (f FieldSpec) labelText(ctx context.Context) string {
	if l := f.c.Label(); l != nil {
		return l.T(ctx)
	}
	return ""
}

func (f FieldSpec) comboboxAttrs(ctx context.Context) templ.Attributes {
	a := templ.Attributes{
		"class": "ui-combobox ui-input-box",
		"id":    fieldID.Part(ctx, "combobox"),
		"data-ui-texts": marshalTexts(map[string]string{
			"clear":   comboboxClear.T(ctx, f.labelText(ctx)),
			"results": comboboxResults.T(ctx),
			"none":    comboboxNone.T(ctx),
			"failed":  comboboxFailed.T(ctx),
			"loading": comboboxLoading.T(ctx),
		}),
	}
	search, _, _, _ := f.c.Remote()
	if actions.Allowed(ctx, search) {
		if u := links.Href(search); u != "" {
			s := string(u)
			a["data-ui-search"] = s
			a["hx-get"] = s
			// htmz debounces typing; the script's htmx:abort clears that
			// delay (A11 §4). No "changed": a restore sets the text without an
			// input event, so htmx's remembered value would go stale and drop
			// the next search.
			a["hx-trigger"] = "ui-search, input delay:250ms from:find input[role=combobox]"
			a["hx-params"] = "none"
			a["hx-target"] = "find .ui-combobox-options"
			a["hx-select"] = "[data-ui-suggestions] > li"
			a["hx-swap"] = "innerHTML"
			a["hx-sync"] = "this:replace"
			// A sign-in page or an error page is never shown as results.
			a["hx-expect"] = "[data-ui-suggestions]"
			// Inside a table's state form, which pushes its address, a search
			// must not inherit that.
			a["hx-push-url"] = "false"
		}
	}
	return a
}

// helped reports whether the field has a place for a help text: with HelpFrom
// the text may come later.
func (f FieldSpec) helped(ctx context.Context) bool {
	if f.c.Help() != nil {
		return true
	}
	link, _ := f.helpLink(ctx)
	return link != ""
}

// helpLink is where the help text is asked for again (HelpFrom), with the names
// of the fields that it is worked out from. It is "" for none, and for who may
// not open it.
func (f FieldSpec) helpLink(ctx context.Context) (string, []string) {
	link, names := formhook.HelpFrom(f.c)
	if link == nil || !actions.Allowed(ctx, link) {
		return "", nil
	}
	return string(links.Href(link)), names
}

// helpAttrs are the help text's, with what asks for it again (HelpFrom), or nil
// where the field has no place for one.
func (f FieldSpec) helpAttrs(ctx context.Context) templ.Attributes {
	a := templ.Attributes{"class": "ui-field-help", "id": fieldID.Part(ctx, "help")}
	href, names := f.helpLink(ctx)
	switch {
	case href != "":
	case f.c.Help() != nil:
		return a
	default:
		return nil
	}
	a["aria-live"] = "polite"
	a["hx-get"] = href
	// forms.js passes over the change of another field, and asks once after a reset,
	// when the fields have their values back.
	a["hx-trigger"] = "change from:closest form, ui-ask"
	a["hx-include"] = "closest form"
	// The comma at the end keeps htmx from taking a field called "none" for its
	// word for no fields at all.
	a["hx-params"] = strings.Join(names, ",") + ","
	a["hx-target"] = "this"
	a["hx-select"] = "[data-ui-help]"
	a["hx-swap"] = "innerHTML"
	a["hx-sync"] = "this:replace" // the last change's answer is the one that stays
	// A sign-in page or an error page is never shown as help.
	a["hx-expect"] = "[data-ui-help]"
	a["hx-push-url"] = "false"
	return a
}

// Help is the answer to the link of a field's HelpFrom: text, or nothing for a
// nil one, where what is typed so far says nothing yet.
//
//	src, err := forms.FromRequest(r)
//	if err != nil {
//		return err
//	}
//	in := newHolidayForm() // the page's own
//	in.Bind(src)
//	return inputs.Help(daysOf(in)).Render(r.Context(), w) // nil while a date is missing
func Help(text i18n.Ter) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		said := ""
		if text != nil {
			said = text.T(ctx)
		}
		return helpText(said).Render(ctx, w)
	})
}

// addHref is the page that Add names, or "" for none and for one that the
// gate refuses.
func (f FieldSpec) addHref(ctx context.Context) string {
	link := formhook.AddLink(f.c)
	if link == nil || !actions.Allowed(ctx, link) {
		return ""
	}
	return string(links.Href(link))
}

type storedFile struct {
	file files.Stored
	kept bool
	href templ.SafeURL
}

func (f FieldSpec) storedFiles(ctx context.Context) []storedFile {
	var out []storedFile
	for s, kept := range f.c.Stored() {
		sf := storedFile{file: s, kept: kept}
		if s.Href != nil && actions.Allowed(ctx, s.Href) {
			sf.href = links.Href(s.Href)
		}
		out = append(out, sf)
	}
	return out
}

func (f FieldSpec) uploadTexts(ctx context.Context) string {
	size := f.maxFileSize()
	return marshalTexts(map[string]string{
		"remove":       uploadRemove.T(ctx),
		"removeShort":  uploadRemoveShort.T(ctx),
		"undo":         uploadUndo.T(ctx),
		"undoName":     uploadUndoName.T(ctx),
		"zoom":         uploadZoom.T(ctx),
		"download":     uploadDownload.T(ctx),
		"close":        uploadClose.T(ctx),
		"chosen":       uploadChosen.T(ctx),
		"tooLarge":     fmt.Sprintf(uploadTooLarge.T(ctx), "%s", size),
		"wrongType":    uploadWrongType.T(ctx),
		"bodyTooLarge": uploadBodyTooLarge.T(ctx),
	})
}

// maxFileSize is the largest file that the field's rules let through, or "".
func (f FieldSpec) maxFileSize() string {
	n, err := strconv.ParseInt(f.fileAttr("data-ui-max-size"), 10, 64)
	if err != nil {
		return ""
	}
	return formatFileSize(n)
}

// calendarTexts are the words of a date's calendar. The names of the months and
// the days are the browser's, in the page's language.
func calendarTexts(ctx context.Context) string {
	return marshalTexts(map[string]string{
		"open":     calendarOpen.T(ctx),
		"format":   calendarFormat.T(ctx),
		"previous": calendarPrevious.T(ctx),
		"next":     calendarNext.T(ctx),
		"month":    calendarMonth.T(ctx),
		"year":     calendarYear.T(ctx),
		"today":    calendarToday.T(ctx),
		"clear":    calendarClear.T(ctx),
	})
}

// zoomTexts are the words of a saved picture's dialog, as elements.ImageOf's.
func zoomTexts(ctx context.Context) string {
	return marshalTexts(map[string]string{"download": uploadDownload.T(ctx), "close": uploadClose.T(ctx)})
}

func formatFileSize(b int64) string {
	const (
		gb = 1024 * 1024 * 1024
		mb = 1024 * 1024
		kb = 1024
	)
	switch {
	case b > 0 && b%gb == 0:
		return fmt.Sprintf("%d GB", b/gb)
	case b > 0 && b%mb == 0:
		return fmt.Sprintf("%d MB", b/mb)
	case b > 0 && b%kb == 0:
		return fmt.Sprintf("%d KB", b/kb)
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func (f FieldSpec) listTexts(ctx context.Context) string {
	return marshalTexts(map[string]string{
		"item":    listItem.T(ctx),
		"remove":  listRemove.T(ctx),
		"added":   listAdded.T(ctx),
		"removed": listRemoved.T(ctx),
		"atMost":  listAtMost.T(ctx),
		"atLeast": listAtLeast.T(ctx),
		"cleared": listCleared.T(ctx),
	})
}

// fieldsetAttrs are the attributes of a fieldset that is a field of its own (a
// group, a list, several choices): wrapper's, what describes it, then the
// caller's, which can't change what carries its state. With an error, a link
// to it (errlist) can move the focus there.
func (f FieldSpec) fieldsetAttrs(ctx context.Context, wrapper templ.Attributes) templ.Attributes {
	own := elements.Merge(wrapper, nil, nil)
	var described []string
	if f.helped(ctx) {
		described = append(described, fieldID.Part(ctx, "help"))
	}
	if f.c.Err() != nil {
		described = append(described, fieldID.Part(ctx, "error"))
		if f.c.Kind() != forms.KindMultiSelect {
			own["id"], own["tabindex"] = fieldID.Get(ctx), "-1"
		}
	}
	if len(described) > 0 {
		own["aria-describedby"] = strings.Join(described, " ")
	}
	return elements.Merge(own, []string{"disabled", "hidden", "data-ui-when", "data-ui-when-off"}, f.attrs)
}

type listItemData struct {
	n        int
	children []FieldSpec
}

func itemChildren(c forms.Control) []FieldSpec {
	var out []FieldSpec
	for ch := range c.Children() {
		out = append(out, FieldSpec{c: ch, nested: true})
	}
	return out
}

// Render renders the field.
func (f FieldSpec) Render(ctx context.Context, w io.Writer) error {
	switch f.c.Kind() {
	case forms.KindList:
		wrapper, err := f.wrapperAttrs("ui-list")
		if err != nil {
			return err
		}
		if f.hiddenWrapper() {
			wrapper["disabled"] = true
			wrapper["data-ui-when-off"] = ""
		}
		var items []listItemData
		n := 0
		for it := range f.c.Children() {
			n++
			items = append(items, listItemData{n: n, children: itemChildren(it)})
		}
		var tpl []FieldSpec
		if t, ok := f.c.Template(); ok {
			tpl = itemChildren(t)
		}
		return list(f, items, tpl, func(ctx context.Context) templ.Attributes {
			return f.fieldsetAttrs(ctx, wrapper)
		}).Render(ctx, w)
	case forms.KindGroup:
		wrapper, err := f.wrapperAttrs("ui-group")
		if err != nil {
			return err
		}
		if f.hiddenWrapper() {
			wrapper["disabled"] = true // a fieldset disables what it holds
			wrapper["data-ui-when-off"] = ""
		}
		children := itemChildren(f.c)
		// Attrs go to the group's fieldset, after its own; it keeps what
		// carries its state.
		return group(f, children, func(ctx context.Context) templ.Attributes {
			return f.fieldsetAttrs(ctx, wrapper)
		}).Render(ctx, w)
	case forms.KindMultiSelect:
		wrapper, err := f.wrapperAttrs(f.fieldClass() + " ui-choices")
		if err != nil {
			return err
		}
		if f.hiddenWrapper() {
			wrapper["disabled"] = true
			wrapper["data-ui-when-off"] = ""
		}
		opts, _ := f.choices(ctx)
		if len(opts) > choicesAtAGlance {
			wrapper["data-ui-texts"] = marshalTexts(map[string]string{
				"chosen": choicesChosen.T(ctx, "%s", strconv.Itoa(len(opts))),
				"none":   comboboxNone.T(ctx),
			})
		}
		return choicesField(f, func(ctx context.Context) templ.Attributes { return f.fieldsetAttrs(ctx, wrapper) }).Render(ctx, w)
	case forms.KindHidden:
		wrapper, err := f.wrapperAttrs("")
		if err != nil {
			return err
		}
		return hidden(f, wrapper).Render(ctx, w)
	case forms.KindRemote:
		_, l, id, _ := f.c.Remote()
		var chosen string
		if id != "" {
			name, ok, err := labelOf(ctx, l, id)
			if err != nil {
				return err
			}
			if ok {
				chosen = name
			} else {
				chosen = id
			}
		}
		wrapper, err := f.wrapperAttrs(f.fieldClass())
		if err != nil {
			return err
		}
		return remoteField(f, wrapper, chosen, f.addHref(ctx)).Render(ctx, w)
	case forms.KindFile, forms.KindFiles, forms.KindUpload, forms.KindUploads:
		wrapper, err := f.wrapperAttrs(f.fieldClass() + " ui-upload")
		if err != nil {
			return err
		}
		wrapper["data-ui-texts"] = f.uploadTexts(ctx)
		return uploadField(f, wrapper, f.storedFiles(ctx)).Render(ctx, w)
	}
	wrapper, err := f.wrapperAttrs(f.fieldClass())
	if err != nil {
		return err
	}
	return field(f, wrapper).Render(ctx, w)
}
