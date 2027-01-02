package components

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"iter"
	"slices"
	"strings"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/inputs"
	"github.com/epistemer/ui/internal/errlist"
	"github.com/epistemer/ui/internal/links"
	"github.com/epistemer/ui/internal/nofill"
)

var (
	formCancel = i18n.Key("ui.components.form.cancel", "Cancel")
	formErrors = i18n.Key("ui.components.form.errors", "Fields to correct: %d")
)

// FormSpec is a declared form as a page shows it (amendment A17,
// pages-interface.md §2).
type FormSpec struct {
	submit actions.Bound
	form   *forms.Form
	cancel ui.Link
	dialog *bool // nil: as DialogOrPage says around it
	attrs  templ.Attributes
	before []templ.Component
}

// Form renders f as a page's form, submitted by a declared action bound to
// its address:
//
//	@components.Form(saveSupplier.To(adminroutes.SupplierNewSubmit()), f.Form).
//		Cancel(adminroutes.Suppliers())
//
// It writes the <form>, f's error, a field for each control and a row with
// the submit button. A refused form opens with what is wrong with it: how many
// fields, and a link to each, with the focus there, since the first error may
// be far down the page. The button is the action: its label and icon, Danger's
// tone, Confirm's question, and the reason of an Unless. As for a button,
// the form isn't there when the gate refuses the address, or with
// If(false).
//
// The method is the link's: a GET link makes a search form, and any other
// than GET and POST panics, because a form without script can send no
// other. A Dialog action panics too: it opens a form and doesn't submit
// one. A form with a file field posts as multipart/form-data.
//
// Children, when they write anything, take the place of the fields: a table
// whose cells hold them (TableView.Rows), or fields in an order of their
// own.
func Form(submit actions.Bound, f *forms.Form) FormSpec {
	if f == nil {
		panic("components: Form with no form")
	}
	return FormSpec{submit: submit, form: f}
}

// Cancel adds a link that leaves the form. It isn't there without an
// address, or when the gate refuses it.
func (s FormSpec) Cancel(to ui.Link) FormSpec { s.cancel = to; return s }

// InDialog makes the form answer inside the action dialog, when in is
// true: pass InActionDialog(r). A refused submit's answer (422) then takes
// the form's place there, and its Cancel closes the dialog: the address given
// to Cancel is for the page. Under DialogOrPage a form needs none of it: InDialog(false) there is
// for a form that leaves the dialog for its page.
func (s FormSpec) InDialog(in bool) FormSpec { s.dialog = &in; return s }

// Before puts parts inside the form, above its fields: the selectable rows that
// the submit is about, or a note.
//
//	components.Form(send, f.Form).Before(chosen.Rows(orders))
//
// A nil part is left out.
func (s FormSpec) Before(parts ...templ.Component) FormSpec {
	s.before = append(slices.Clone(s.before), present(parts)...)
	return s
}

// Attrs adds attributes to the <form>, merged as elements.Merge does. The
// form keeps method, action, enctype and novalidate, and htmx's own ways to
// say them (hx-post, hx-encoding); in a dialog, hx-target, hx-swap and hx-sync too.
//
// autocomplete="off" is for a form that asks for what isn't the reader's own,
// such as the key of a service or another person's password. The browser then
// puts no saved login into its fields, a password either (amendment A41).
func (s FormSpec) Attrs(a templ.Attributes) FormSpec {
	s.attrs = elements.Merge(s.attrs, nil, a)
	return s
}

// formOwned are what the action and the form decide: where a submit goes and
// how, under htmx too.
var formOwned = []string{"method", "action", "enctype", "novalidate",
	"hx-get", "hx-post", "hx-put", "hx-patch", "hx-delete", "hx-encoding",
	"data-hx-get", "data-hx-post", "data-hx-put", "data-hx-patch", "data-hx-delete", "data-hx-encoding"}

func (s FormSpec) Render(ctx context.Context, w io.Writer) error {
	children, ctx := templ.GetChildren(ctx), templ.ClearChildren(ctx)
	dialog := inDialog.Value(ctx)
	if s.dialog != nil {
		dialog = *s.dialog
	}
	items := actions.Resolve(ctx, s.submit)
	if len(items) == 0 {
		return nil
	}
	it := items[0]
	if it.Kind == actions.Open {
		panic("components: Form submits the Dialog action " + it.Label.T(ctx) + ": an action opens the form, another submits it")
	}
	own := templ.Attributes{"class": "ui-form", "action": string(it.URL), "novalidate": true}
	switch it.Method {
	case "GET":
		own["method"] = "get"
	case "POST":
		own["method"] = "post"
		// The submit's alone: a boosted link in the form would inherit it. On a page
		// too, whose body may be boosted.
		own["hx-sync"] = once
		own["hx-disinherit"] = "hx-sync"
		if dialog {
			own["hx-post"] = string(it.URL)
			own["hx-target"] = "#" + actionDialogBodyID
			own["hx-swap"] = "innerHTML"
			// A link would put the page it leads to in the dialog.
			own["hx-disinherit"] = "hx-target hx-swap hx-sync"
		}
	default:
		panic(fmt.Sprintf("components: Form submits %q by %s: a form sends GET or POST, so give the change a POST route", it.Label.T(ctx), it.Method))
	}
	if it.Method == "POST" && hasFile(s.form) {
		own["enctype"] = "multipart/form-data"
		if dialog {
			own["hx-encoding"] = "multipart/form-data"
		}
	}
	if off, err := saysOff(ctx, s.attrs); err != nil {
		return err
	} else if off {
		ctx = nofill.With(ctx)
	}
	// The fields first: what they show as wrong stands above them.
	var fields bytes.Buffer
	fctx, wrong := errlist.With(ctx)
	if err := children.Render(fctx, &fields); err != nil {
		return err
	}
	if len(bytes.TrimSpace(fields.Bytes())) == 0 {
		fields.Reset()
		for c := range s.form.Controls() {
			if err := inputs.Field(c).Render(fctx, &fields); err != nil {
				return err
			}
		}
	}
	wrong.Entries = append(wrong.Entries, unseen(ctx, s.form.Controls(), wrong.Entries)...)
	owned := formOwned
	if dialog && it.Method == "POST" {
		owned = append(slices.Clone(owned), "hx-target", "hx-swap", "hx-sync", "hx-disinherit", "data-hx-target", "data-hx-swap", "data-hx-sync", "data-hx-disinherit")
	}
	d := formData{
		attrs:  elements.Merge(own, owned, s.attrs),
		err:    s.form.Control().Err(),
		wrong:  wrong.Entries,
		body:   templ.Raw(fields.String()),
		submit: submitButton(ctx, it),
		item:   it,
		before: s.before,
		dialog: dialog,
	}
	if !dialog && links.Href(s.cancel) != "" && actions.Allowed(ctx, s.cancel) {
		d.cancel = s.cancel
	}
	return formTmpl(d).Render(ctx, w)
}

// saysOff reports whether a form with attributes a is written with
// autocomplete="off". It goes by what templ writes, since a value may be
// one of several types, and some leave the attribute out.
func saysOff(ctx context.Context, a templ.Attributes) (bool, error) {
	v, ok := a["autocomplete"] // elements.Merge has every name in lower case
	if !ok {
		return false, nil
	}
	var b strings.Builder
	err := templruntime.RenderAttributes(ctx, &b, io.Discard, "form", templ.Attributes{"autocomplete": v})
	return strings.EqualFold(strings.Join(strings.Fields(b.String()), ""), `autocomplete="off"`), err
}

type formData struct {
	attrs  templ.Attributes
	before []templ.Component
	err    error           // the form's own
	wrong  []errlist.Entry // the fields'
	body   templ.Component // the fields, or the children in their place
	submit elements.ButtonSpec
	item   actions.Item
	cancel ui.Link
	dialog bool // Cancel closes the action dialog
}

// unseen are the errors that no field shows: a hidden field's, or one of a
// field that the page left out. A form refused for one of them would
// otherwise come back without a word.
func unseen(ctx context.Context, controls iter.Seq[forms.Control], seen []errlist.Entry) []errlist.Entry {
	var out []errlist.Entry
	for c := range controls {
		if !c.Active() {
			continue
		}
		if err := c.Err(); err != nil && !slices.ContainsFunc(seen, func(e errlist.Entry) bool { return e.Path == c.Path() }) {
			e := errlist.Entry{Path: c.Path(), Err: err}
			if l := c.Label(); l != nil {
				e.Label = l.T(ctx)
			}
			out = append(out, e)
		}
		out = append(out, unseen(ctx, c.Children(), seen)...)
	}
	return out
}

// errorAttrs are those of the message above a refused form: the focus goes to
// it when the page loads, and when htmx or the dialog puts the form in place,
// so its reader starts there and Tab goes on from it.
func (d formData) errorAttrs(ctx context.Context) templ.Attributes {
	a := templ.Attributes{"tabindex": "-1", "autofocus": true}
	if len(d.wrong) > 0 {
		a["role"], a["aria-label"] = "group", formErrors.T(ctx, len(d.wrong))
	}
	return a
}

// errorTitle is nil when only the form itself has an error.
func (d formData) errorTitle(ctx context.Context) i18n.Ter {
	if len(d.wrong) == 0 {
		return nil
	}
	return i18n.Static(formErrors.T(ctx, len(d.wrong)))
}

// submitButton is an action's button inside its own form: solid, in the
// danger tone for a Danger action.
func submitButton(ctx context.Context, it actions.Item) elements.ButtonSpec {
	bt := elements.Button()
	if it.Danger {
		bt = bt.Tone(elements.Danger)
	}
	bt = bt.Attrs(it.Attrs)
	if it.Reason != nil {
		return bt.Unavailable(reasonTer{it.Reason})
	}
	bt = bt.Submit()
	if it.Question != nil {
		bt = bt.Attrs(Confirm(ctx, it.Question))
	}
	return bt
}

// hasFile reports whether a control of f, in a group or a list's rows too,
// takes files.
func hasFile(f *forms.Form) bool {
	for c := range f.Controls() {
		if takesFiles(c) {
			return true
		}
	}
	return false
}

func takesFiles(c forms.Control) bool {
	switch c.Kind() {
	case forms.KindFile, forms.KindFiles, forms.KindUpload, forms.KindUploads:
		return true
	case forms.KindList:
		row, ok := c.Template()
		return ok && takesFiles(row)
	}
	for cc := range c.Children() {
		if takesFiles(cc) {
			return true
		}
	}
	return false
}
