// Package stories holds ui's own stories, one file per package; the
// catalogue serves them and the tests check them.
package stories

import (
	"context"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"

	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/catalog"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/internal/toyshop"
	"github.com/epistemer/ui/layout"
)

func variant(name string, c templ.Component) catalog.Variant {
	return catalog.Variant{Name: name, Render: func(context.Context) templ.Component { return c }}
}

// All returns every story.
func All() []catalog.Story {
	return []catalog.Story{
		{Name: "elements/button", Variants: []catalog.Variant{
			variant("solid", buttonTones(elements.Solid)),
			variant("outline", buttonTones(elements.Outline)),
			variant("ghost", buttonTones(elements.Ghost)),
			variant("sizes", buttonSizes()),
			variant("states", buttonStates()),
			variant("busy", busyButtons()),
		}},
		{Name: "icons/all", Variants: []catalog.Variant{
			variant("set", allIcons()),
			variant("options", iconOptions()),
		}},
		{Name: "elements/badge", Variants: []catalog.Variant{variant("tones", badges())}},
		{Name: "elements/alert", Variants: []catalog.Variant{variant("levels", alerts())}},
		{Name: "elements/card", Variants: []catalog.Variant{variant("regions", cards()), variant("tiles", tileCards())}},
		{Name: "elements/id", Variants: []catalog.Variant{variant("badge", idBadges())}},
		{Name: "elements/code", Variants: []catalog.Variant{variant("inline", codes())}},
		{Name: "elements/image", Variants: []catalog.Variant{variant("zoom", zoomImages())}},
		{Name: "elements/avatar", Variants: []catalog.Variant{variant("kinds", avatars())}},
		{Name: "elements/logo", Variants: []catalog.Variant{variant("kinds", logos())}},
		{Name: "elements/spinner", Variants: []catalog.Variant{variant("sizes", spinners())}},
		{Name: "elements/tooltip", Variants: []catalog.Variant{variant("icon-button", tooltips())}},
		{Name: "elements/separator", Variants: []catalog.Variant{variant("both", separators())}},
		{Name: "elements/heading", Variants: []catalog.Variant{variant("sizes", headings())}},
		{Name: "elements/paragraph", Variants: []catalog.Variant{variant("tones", paragraphs())}},
		{Name: "elements/prose", Variants: []catalog.Variant{variant("languages", proses())}},
		{Name: "elements/markdown", Variants: []catalog.Variant{variant("all", markdownAll()), variant("right-to-left", markdownRightToLeft())}},
		{Name: "elements/list", Variants: []catalog.Variant{variant("links", linkList())}},
		{Name: "elements/values", Variants: []catalog.Variant{variant("kinds", valueList()), variant("empty", valueEmpties())}},
		{Name: "inputs/field", Variants: []catalog.Variant{
			variant("fresh", promotionForm(promotionFresh())),
			variant("filled", promotionForm(promotionFilled())),
			variant("errors", promotionForm(promotionErrors())),
			variant("kinds", promotionForm(shippingFresh())),
			variant("kinds-gift", promotionForm(shippingGift())),
			variant("sign-in", promotionForm(signInFresh())),
			variant("sign-in-errors", promotionForm(signInErrors())),
			variant("remote", withGate(promotionForm(remoteForm()))),
			variant("dates", promotionForm(datesForm())),
			variant("upload", withGate(promotionForm(uploadForm()))),
			variant("list", promotionForm(listForm())),
			variant("list-nested", withGate(promotionForm(nestedListForm()))),
			variant("switches", promotionForm(switchesForm())),
			variant("choices", promotionForm(choicesForm())),
			variant("same-as", promotionForm(sameForm(false))),
			variant("same-as-errors", promotionForm(sameForm(true))),
		}},
		{Name: "components/palette", Variants: []catalog.Variant{
			variant("box", components.Palette(ui.URL("/demo/palette"))),
			variant("no-script-answer", components.PaletteLinks(
				components.PaletteItem{Label: i18n.Static("Orders"), Go: ui.URL("/shop/orders")},
				components.PaletteItem{Label: i18n.Static("Reassign an order"), Form: ui.URL("/shop/orders")},
			)),
		}},
		{Name: "components/dialog", Variants: []catalog.Variant{
			variant("basic", dialogBasic()),
			variant("custom-trigger", dialogCustomTrigger()),
			variant("confirm", confirmForm()),
			variant("confirm-htmx", confirmHtmx()),
		}},
		{Name: "components/menu", Variants: []catalog.Variant{
			variant("basic", menuBasic()),
			variant("icon-trigger", menuIcon()),
			variant("in-a-table", menuInTable()),
		}},
		{Name: "components/tabs", Variants: []catalog.Variant{variant("navigation", tabsStory()), variant("disabled", tabsDisabled()), variant("actions", withGate(storeTabs()))}},
		{Name: "components/empty-state", Variants: []catalog.Variant{variant("action", emptyStates())}},
		{Name: "components/next", Variants: []catalog.Variant{variant("list", moreList())}},
		{Name: "components/row-form", Variants: []catalog.Variant{variant("row", rowFormStory())}},
		{Name: "components/toast", Variants: []catalog.Variant{variant("levels", toastsStory())}},
		{Name: "components/actions", Variants: []catalog.Variant{
			variant("buttons", withItems(false, func(it []actions.Item) templ.Component { return actionButtonsStory(it) })),
			variant("menu", withItems(false, func(it []actions.Item) templ.Component { return actionMenuStory(it) })),
			variant("in-a-card", actionCard()),
			variant("htmx", withItems(true, func(it []actions.Item) templ.Component { return actionsHtmx(it) })),
		}},
		{Name: "components/table", Variants: []catalog.Variant{
			variant("orders", ordersTable("")),
			variant("filtered", ordersTable("q=layla&status=paid&sort=-total&size=25")),
			variant("no-match", ordersTable("q=nobody")),
			variant("past-end", ordersTable("page=9")),
			variant("totals", stockTable()),
			variant("export-action", toysTable()),
			variant("rejected", ordersTable("placed_at.from=2026-11-15&placed_at.to=2026-11-02")),
		}},
		{Name: "components/form", Variants: []catalog.Variant{
			variant("plain", formStory(nil, false, nil)),
			variant("field-errors", formStory(url.Values{"name": {"B"}, "stock": {"-1"}}, false, nil)),
			variant("form-error", formStory(url.Values{"name": {"Bear"}}, false, errTaken)),
			variant("with-a-file", formStory(nil, true, nil)),
			variant("danger", dangerForm(nil)),
			variant("unavailable", dangerForm(errRetired)),
			variant("get", searchForm()),
			variant("in-dialog", dialogForm()),
		}},
		{Name: "components/rows", Variants: []catalog.Variant{
			variant("actions", rowsWithActions()),
			variant("in-a-form", chosenRows()),
			variant("empty", toyshop.ChosenView.Rows(nil)),
		}},
		{Name: "components/pagination", Variants: []catalog.Variant{variant("middle", pager("page=3"))}},
		{Name: "components/qr", Variants: []catalog.Variant{
			variant("with-key", components.QR("otpauth://totp/Bricks:ada@example.org?secret=JBSWY3DPEHPK3PXP&issuer=Bricks").
				Label(i18n.Static("QR code for your authenticator app")).
				Secret(i18n.Static("Or enter this key"), "JBSWY3DPEHPK3PXP")),
			variant("code-only", components.QR("otpauth://totp/Bricks:ada@example.org?secret=JBSWY3DPEHPK3PXP&issuer=Bricks").
				Label(i18n.Static("QR code for your authenticator app"))),
		}},
		{Name: "components/secret", Variants: []catalog.Variant{
			variant("key", components.Secret(i18n.Static("New store key"), "toy-9QmZ4tVb7Xw2")),
			variant("long", components.Secret(i18n.Static("Signing key"), strings.Repeat("k3y<&>", 24))),
		}},
		{Name: "components/facts", Variants: []catalog.Variant{
			variant("store", withGate(storeFactsStory())),
			variant("more", withGate(storeFactsMore())),
		}},
		{Name: "layout/app", Variants: []catalog.Variant{
			variant("shell", withGate(appShell(layout.SystemScheme, true))),
			variant("dark-picked", withGate(appShell(layout.DarkScheme, true))),
			variant("no-nav", appShell(layout.LightScheme, false)),
			variant("toast", withGate(toastInApp())),
			variant("gaps", withGate(inLocale(appGaps()))),
			variant("menu", withGate(appMenu())),
			variant("menu-arranged", menuArranged()),
		}},
		{Name: "layout/auth", Variants: []catalog.Variant{
			variant("sign-in", authShell(signInFresh())),
			variant("sign-in-errors", authShell(signInErrors())),
			variant("locale", inLocale(authLocale())),
		}},
		{Name: "layout/page-header", Variants: []catalog.Variant{
			variant("full", ordersHeader()),
			variant("title-only", titleOnlyHeader()),
		}},
	}
}
