package stories

import (
	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/column"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/actions"
	"github.com/epistemer/ui/components"
	"github.com/epistemer/ui/icons"
)

// storeView is a row of store_view: one store, for its own page.
type storeView struct {
	City, Manager string
	Open          bool
	Notes         string
}

// storeViewColumns is what models would generate for the view.
var storeViewColumns = struct {
	City, Manager, Open, Kind, Takings, Notes column.Column[storeView]
}{
	City:    column.Column[storeView]{Name: "city", Label: i18n.Key("table.store_view.City", "City"), Kind: column.Text, Get: func(s storeView) column.Value { return column.Value{Text: s.City} }},
	Manager: column.Column[storeView]{Name: "manager", Label: i18n.Key("table.store_view.Manager", "Manager"), Kind: column.Text, Get: func(s storeView) column.Value { return column.Value{Text: s.Manager} }},
	Open:    column.Column[storeView]{Name: "open", Label: i18n.Key("table.store_view.Open", "Open"), Kind: column.Bool, Get: func(s storeView) column.Value { return column.Value{Bool: s.Open} }},
	Kind:    column.Column[storeView]{Name: "kind", Label: i18n.Key("table.store_view.Kind", "Kind"), Kind: column.Enum, Get: func(storeView) column.Value { return column.Value{Enum: fixedChoice} }},
	Takings: column.Column[storeView]{Name: "takings", Label: i18n.Key("table.store_view.Takings", "Takings"), Kind: column.Integer, Get: func(storeView) column.Value { return column.Value{Int: 1240000} }},
	Notes:   column.Column[storeView]{Name: "notes", Label: i18n.Key("table.store_view.Notes", "Notes"), Kind: column.Text, Get: func(s storeView) column.Value { return column.Value{Text: s.Notes} }},
}

var (
	sc         = storeViewColumns
	storeFacts = components.FactsOf(i18n.Static("Bricks & Co"),
		components.FactCol(sc.City),
		components.FactCol(sc.Manager).Link(func(storeView) ui.Link { return ui.URL("/staff/7") }),
		components.FactCol(sc.Open),
		components.FactCol(sc.Kind),
		components.FactCol(sc.Takings).Amount(func(storeView) i18n.Ter { return i18n.Static("EGP 12,400.00") }),
		components.FactCol(sc.Notes),
	)
	aStore = storeView{City: "Alexandria", Manager: "Layla Adel", Open: true}

	tabDetails     = actions.New(i18n.Static("Details")).Icon(icons.Store())
	tabOrders      = actions.New(i18n.Static("Orders"))
	tabPayouts     = actions.New(i18n.Static("Payouts"))
	errNotVerified = errors.Key("errors.demo.not_verified", "payouts open once the store is verified", errors.Conflict)
)
