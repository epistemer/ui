package stories

import (
	"context"
	"io"
	"net/http/httptest"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/forms/rule"
	"github.com/epistemer/ui/icons"
	"github.com/epistemer/ui/internal/testtext"
	"github.com/epistemer/ui/internal/toyshop"
)

// The stories of a page that holds no HTML (A17): its form, its few rows,
// its sentences.

var (
	actAddToy  = actions.New(i18n.Static("Add toy")).Primary().Icon(icons.Plus())
	actSearch  = actions.New(i18n.Static("Search")).Icon(icons.Search())
	actRetire  = actions.New(i18n.Static("Retire toy")).Danger().Confirm(i18n.Static("Retire this toy?"))
	errRetired = errors.Key("errors.shop.retired", "the toy is retired already", errors.Conflict)
	errTaken   = errors.Key("errors.shop.name_taken", "another toy has this name", errors.Conflict)

	toysLink = ui.URL("/shop/toys")
	addToy   = demoRoute{"/shop/toys/new", "POST"}
	retire   = demoRoute{"/shop/toys/4/retire", "POST"}
)

// toyForm is a form as an app declares it, bound from post when it isn't
// nil.
func toyForm(ctx context.Context, post url.Values, photo bool) *forms.Form {
	f := forms.New()
	f.Text("name").Label(i18n.Static("Name")).Required().Is(rule.MinLen(2))
	f.Int("stock").Label(i18n.Static("Stock")).Is(rule.Min(0))
	if photo {
		f.File("photo").Label(i18n.Static("Photo"))
	}
	if post != nil {
		r := httptest.NewRequest("POST", addToy.url, strings.NewReader(post.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		f.Submit(ctx, r)
	}
	return f
}

// open renders what c makes, with a gate that admits everything.
func open(c func(ctx context.Context) templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		ctx = actions.Gate.With(ctx, actions.AllowAll)
		return c(ctx).Render(ctx, w)
	})
}

func formStory(post url.Values, photo bool, fail error) templ.Component {
	return open(func(ctx context.Context) templ.Component {
		f := toyForm(ctx, post, photo)
		if fail != nil {
			f.Fail(fail)
		}
		return components.Form(actAddToy.To(addToy), f).Cancel(toysLink)
	})
}

// dangerForm is a form whose submit asks first, or can't run.
func dangerForm(reason error) templ.Component {
	return open(func(context.Context) templ.Component {
		f := forms.New()
		f.Text("reason").Label(i18n.Static("Reason")).Required()
		return components.Form(actRetire.To(retire).Unless(reason), f).Cancel(toysLink)
	})
}

func searchForm() templ.Component {
	return open(func(context.Context) templ.Component {
		f := forms.New()
		f.Text("q").Label(i18n.Static("Toy"))
		return components.Form(actSearch.To(toysLink), f)
	})
}

func dialogForm() templ.Component {
	return open(func(ctx context.Context) templ.Component {
		return templ.Join(components.Form(actAddToy.To(addToy), toyForm(ctx, nil, false)).InDialog(true), shellParts())
	})
}

func shopOrders(ids ...int64) []toyshop.OrderListView {
	var out []toyshop.OrderListView
	for _, id := range ids {
		o, _ := shopStore.Order(id)
		out = append(out, o)
	}
	return out
}

// chosenRows is a form around a few rows with checkboxes.
func chosenRows() templ.Component {
	return open(func(context.Context) templ.Component {
		return tickForm(forms.New(), toyshop.ChosenView.Rows(shopOrders(1001, 1002, 1003)).Selectable("1001", "1003"))
	})
}

func rowsWithActions() templ.Component {
	return open(func(context.Context) templ.Component {
		return templ.Join(toyshop.OrdersView.Rows(shopOrders(1001, 1002)).Label(i18n.Static("Latest orders")), shellParts())
	})
}

func paragraphs() templ.Component {
	return templ.Join(
		elements.Paragraph(i18n.Static("Orders placed after noon ship the next day.")),
		elements.Paragraph(i18n.Static("The time is the shop's own.")).Muted(),
	)
}

// proses are texts somebody wrote, in the language they wrote them in.
func proses() templ.Component {
	return templ.Join(
		elements.Prose("Toys can be sent back within 14 days of the delivery.\nThe box has to be with them.\n\nWe pay the money back to the card it came from, within a week. <Batteries> are not returned.").Lang("en"),
		elements.Prose(testtext.Hebrew("Toys can be sent back within a week.\n\nWe pay the money back to the same card.")).Lang("he"),
	)
}

func linkList() templ.Component {
	return elements.List(
		elements.Link(ui.URL("/shop/orders/1001"), i18n.Static("Order 1001")),
		elements.Link(ui.URL("/shop/orders/1002"), i18n.Static("Order 1002")),
		elements.Text(i18n.Static("Two older orders")),
	)
}
