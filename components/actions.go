package components

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/elements"
)

// The action form and dialog's ids (server-state-interface.md §4.3).
const (
	actionFormID       = "ui-action-form"
	actionDialogID     = "ui-action-dialog"
	actionDialogBodyID = "ui-action-dialog-body"
	actionDialogTitle  = "ui-action-dialog-title"
)

// reasonTer is an unavailable item's reason for people.
type reasonTer struct{ err error }

func (r reasonTer) T(ctx context.Context, _ ...any) string { return errors.T(ctx, r.err) }

// requestAttrs make a Request item a submit button of the action form, so
// it posts with script off; another method than POST needs htmx.
func requestAttrs(it actions.Item) templ.Attributes {
	a := templ.Attributes{"formaction": string(it.URL)}
	if it.Method != "POST" {
		a["formmethod"] = "post"
	}
	return a
}

// once has htmx drop a second press while the first one's answer is on its way.
// Without it the second waits for the first to end, and is sent then.
const once = "this:drop"

// htmxAttrs are an item's request attributes, by its kind, and its
// confirmation.
func htmxAttrs(ctx context.Context, it actions.Item) templ.Attributes {
	a := templ.Attributes{}
	switch it.Kind {
	case actions.Request:
		a["hx-"+strings.ToLower(it.Method)] = string(it.URL)
		a["hx-swap"] = "none"
		a["hx-sync"] = once
	case actions.Open:
		a["hx-get"] = string(it.URL)
		a["hx-target"] = "#" + actionDialogBodyID
		a["hx-swap"] = "innerHTML"
		a["hx-push-url"] = "false"
		a["hx-sync"] = once
	}
	if it.Question != nil && it.Kind != actions.Open {
		for k, v := range Confirm(ctx, it.Question) {
			a[k] = v
		}
	}
	return a
}

func merge(as ...templ.Attributes) templ.Attributes {
	out := templ.Attributes{}
	for _, a := range as {
		for k, v := range a {
			out[k] = v
		}
	}
	return out
}

// ActionButtonsSpec is a row of buttons for actions (§4.2).
type ActionButtonsSpec struct {
	items []actions.Item
	attrs templ.Attributes
}

// ActionButtons renders items as buttons: the primary one solid, a danger
// one outlined in the danger tone, the rest outlined neutral. It renders
// nothing for no items.
func ActionButtons(items []actions.Item) ActionButtonsSpec { return ActionButtonsSpec{items: items} }

// Attrs adds attributes to the row's <div>, merged as elements.Merge does.
func (b ActionButtonsSpec) Attrs(a templ.Attributes) ActionButtonsSpec {
	b.attrs = elements.Merge(b.attrs, nil, a)
	return b
}

func (b ActionButtonsSpec) Render(ctx context.Context, w io.Writer) error {
	if len(b.items) == 0 {
		return nil
	}
	return actionButtons(b).Render(ctx, w)
}

// button is an item's Button, with what its kind needs.
func button(ctx context.Context, it actions.Item) elements.ButtonSpec {
	bt := elements.Button().Variant(elements.Outline).Tone(elements.Neutral)
	switch {
	case it.Primary:
		bt = elements.Button()
	case it.Danger:
		bt = bt.Tone(elements.Danger)
	}
	bt = bt.Attrs(it.Attrs)
	switch {
	case it.Reason != nil:
		return bt.Unavailable(reasonTer{it.Reason})
	case it.Kind == actions.Request:
		return bt.Submit().Attrs(merge(templ.Attributes{"form": actionFormID}, requestAttrs(it), htmxAttrs(ctx, it)))
	default:
		return bt.Href(ui.URL(string(it.URL))).Attrs(htmxAttrs(ctx, it))
	}
}

// ActionMenuSpec is a menu of actions (§4.2): an icon trigger, an item
// each, danger items last after a separator.
type ActionMenuSpec struct {
	label    i18n.Ter
	items    []actions.Item
	id       string
	labelled string
	attrs    templ.Attributes
}

// ActionMenu starts a menu of items labelled label. It renders nothing for
// no items.
func ActionMenu(label i18n.Ter, items []actions.Item) ActionMenuSpec {
	return ActionMenuSpec{label: label, items: items}
}

// ID gives the trigger a keyed id (Menu's ID), so focus can find it again
// after a swap replaced it.
func (m ActionMenuSpec) ID(id string) ActionMenuSpec { m.id = id; return m }

// LabelledBy adds the element with this id, a row's label cell, to the
// trigger's name: "Actions omar42@example.com".
func (m ActionMenuSpec) LabelledBy(id string) ActionMenuSpec { m.labelled = id; return m }

// Attrs adds attributes to the <ui-menu>, as Menu's Attrs does.
func (m ActionMenuSpec) Attrs(a templ.Attributes) ActionMenuSpec {
	m.attrs = elements.Merge(m.attrs, nil, a)
	return m
}

func (m ActionMenuSpec) Render(ctx context.Context, w io.Writer) error {
	if len(m.items) == 0 {
		return nil
	}
	if m.label == nil || strings.TrimSpace(m.label.T(ctx)) == "" {
		panic("components: ActionMenu with no label: a menu needs its name")
	}
	return actionMenu(m).Render(ctx, w)
}

func (m ActionMenuSpec) menu() MenuSpec {
	mn := Menu(m.label).Attrs(m.attrs)
	if m.id != "" {
		mn = mn.ID(m.id)
	}
	return mn
}

// triggerAttrs name the trigger by its own text and, with LabelledBy, the
// row's label.
func (m ActionMenuSpec) triggerAttrs(trigger templ.Attributes) templ.Attributes {
	if m.labelled == "" {
		return trigger
	}
	id, _ := trigger["id"].(string)
	return merge(trigger, templ.Attributes{"aria-labelledby": id + " " + m.labelled})
}

func split(items []actions.Item) (plain, danger []actions.Item) {
	for _, it := range items {
		if it.Danger {
			danger = append(danger, it)
		} else {
			plain = append(plain, it)
		}
	}
	return plain, danger
}

// menuItem is an item's MenuItem, with what its kind needs.
func menuItem(ctx context.Context, it actions.Item) MenuItemSpec {
	mi := MenuItem().Attrs(it.Attrs)
	if it.Danger {
		mi = mi.Danger()
	}
	switch {
	case it.Reason != nil:
		return mi.Unavailable(reasonTer{it.Reason})
	case it.Kind == actions.Request:
		return mi.Submit(actionFormID).Attrs(merge(requestAttrs(it), htmxAttrs(ctx, it)))
	default:
		return mi.Href(ui.URL(string(it.URL))).Attrs(htmxAttrs(ctx, it))
	}
}

// inDialog is set while DialogOrPage renders what the action dialog shows,
// so that a Form in it answers there.
var inDialog = ui.NewProvider(false)

// DialogOrPage answers a request for what a Dialog action opens, and for the
// submit of its form (amendment A28, dialog-interface.md). In the action
// dialog it is body alone, named by title; anywhere else, such as a browser
// without script or a link opened in a new tab, page answers with it, in the
// app's own page:
//
//	func (h *H) reassignPage(w http.ResponseWriter, r *http.Request, status int, o Order, f reassignForm) error {
//		form := components.Form(saveReassign.To(adminroutes.OrderReassign(o.ID)), f.Form).Cancel(adminroutes.Order(o.ID))
//		return components.DialogOrPage(w, r, status, L10nReassign, form, func(status int, body templ.Component) error {
//			return h.page(w, r, status, L10nReassign, body)
//		})
//	}
//
// A Form in body needs no InDialog: in the dialog it answers there, and
// its Cancel closes it. The page shows title itself, as its heading.
//
// A refusal that htmx asked for is sent as 422, the one that it swaps in: in the
// dialog, and to page for a boosted form. 401, 413 and a fault of the server
// (500 or more) stay as they are, for what listens to them: a sign-in, the
// upload that keeps its files, the message that a request failed. Without htmx
// page gets every status as it is. A nil or blank title, a nil body or page
// panics.
func DialogOrPage(w http.ResponseWriter, r *http.Request, status int, title i18n.Ter, body templ.Component, page func(status int, body templ.Component) error) error {
	if title == nil || body == nil || page == nil {
		panic("components: DialogOrPage with no title, no body or no page")
	}
	if strings.TrimSpace(title.T(r.Context())) == "" {
		panic("components: DialogOrPage with a blank title")
	}
	// One address has two answers, so a cache keeps them apart.
	const vary = "HX-Request, HX-Target, HX-Boosted"
	if r.Header.Get("HX-Request") == "true" {
		status = shownStatus(status)
	}
	if !InActionDialog(r) {
		w.Header().Add("Vary", vary)
		return page(status, body)
	}
	var b bytes.Buffer
	if err := templ.Join(ActionTitle(title), body).Render(inDialog.With(r.Context(), true), &b); err != nil {
		return err
	}
	w.Header().Add("Vary", vary)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err := w.Write(b.Bytes())
	return err
}

// shownStatus is the status that makes htmx show an answer which asks the user
// to correct something (htmxConfig's responseHandling), or status itself.
func shownStatus(status int) int {
	if status < 400 || status >= 500 || status == http.StatusUnauthorized || status == http.StatusRequestEntityTooLarge {
		return status
	}
	return http.StatusUnprocessableEntity
}

// InActionDialog reports whether r loads into the action dialog, so its
// handler renders the form alone, with its ActionTitle (§4.3). DialogOrPage
// asks it for a handler. A boosted link or form goes to a page of its own, also
// from within the dialog.
func InActionDialog(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true" && r.Header.Get("HX-Target") == actionDialogBodyID && r.Header.Get("HX-Boosted") != "true"
}
