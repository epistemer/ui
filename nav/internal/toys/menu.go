package toys

import (
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui/icons"
	"github.com/epistemer/ui/nav"
)

// The sections of the menu, and a shorter name for a page.
var (
	Sales    = i18n.Key("shop.menu.sales", "Sales")
	Delivery = i18n.Key("shop.menu.delivery", "Delivery")
	Shop     = i18n.Key("shop.menu.shop", "Shop")
	InStock  = i18n.Key("shop.menu.stock", "Stock")
)

// Menu is what everybody at the shop starts with.
var Menu = []nav.Entry{
	nav.To(Home()).Icon(icons.House()),
	nav.Section(Sales,
		nav.To(Orders()),
		nav.Section(Delivery,
			nav.To(Returns()),
			nav.To(Carriers()),
		).Icon(icons.Truck()),
		nav.To(Payouts()),
	).Icon(icons.Receipt()),
	nav.Section(Shop,
		nav.To(Toys()),
		nav.To(Stock()).Label(InStock),
		nav.To(Staff()),
	).Icon(icons.Store()),
}
