// Package toys is a toy shop whose side menu is ui/nav's, for the module's
// tests: the routes as handlers would generate them, a page for each, and the
// menu that the shop declares. Not API.
package toys

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/epistemer/handlers"
	"github.com/epistemer/handlers/handlerstest"
	"github.com/epistemer/i18n"
)

// SeePayouts is the one permission that the shop's routes ask for.
var SeePayouts = handlerstest.Perm("payouts.see")

const prefix = "/shop"

func page(key, pattern string, label i18n.TKer, params ...handlers.Param) handlers.Route {
	return handlers.Route{Key: key, Method: http.MethodGet, Prefix: prefix, Pattern: pattern, Surface: handlers.HTML,
		Auth: handlers.Session, Label: label, Searchable: true, Params: params}
}

func post(key, pattern string, label i18n.TKer) handlers.Route {
	return handlers.Route{Key: key, Method: http.MethodPost, Prefix: prefix, Pattern: pattern, Surface: handlers.HTML, Auth: handlers.Session, Label: label}
}

func id(label i18n.TKer, from string) handlers.Param {
	return handlers.Param{Name: "id", Label: label, Kind: handlers.KindInt, Bits: 64, From: from}
}

func word(name string, rest bool) handlers.Param {
	return handlers.Param{Name: name, Label: i18n.Key("route_param.word", "Word"), Kind: handlers.KindString, Rest: rest}
}

// Routes is the shop's table.
var Routes = func() []handlers.Route {
	payouts := page("payouts.list", "/payouts", i18n.Key("route.payouts.list", "Payouts"))
	payouts.Auth, payouts.Permission = handlers.Permission, SeePayouts
	edit := page("toys.edit", "/toys/{id}/edit", i18n.Key("route.toys.edit", "Change a toy"), id(i18n.Key("route_param.toys.edit.id", "Toy"), "toys.list"))
	edit.Searchable = false
	return []handlers.Route{
		page("home", "/", i18n.Key("route.home", "Home")),
		page("orders.list", "/orders", i18n.Key("route.orders.list", "Orders")),
		page("orders.view", "/orders/{id}", i18n.Key("route.orders.view", "Order"), id(i18n.Key("route_param.orders.view.id", "Order"), "orders.list")),
		page("returns.list", "/returns", i18n.Key("route.returns.list", "Returned orders")),
		page("carriers.list", "/carriers", i18n.Key("route.carriers.list", "Carriers")),
		payouts,
		page("toys.list", "/toys", i18n.Key("route.toys.list", "Toys")),
		page("toys.view", "/toys/{id}", i18n.Key("route.toys.view", "Toy"), id(i18n.Key("route_param.toys.view.id", "Toy"), "toys.list")),
		edit,
		page("payslips.view", "/payslips/{id}", i18n.Key("route.payslips.view", "Payslip"), id(i18n.Key("route_param.payslips.view.id", "Payslip"), "payouts.list")),
		page("cards.view", "/cards/{id}/{word}", i18n.Key("route.cards.view", "Card"), id(i18n.Key("route_param.cards.view.id", "Card"), ""), word("word", false)),
		page("files.view", "/files/{path...}", i18n.Key("route.files.view", "File"), word("path", true)),
		page("stock.list", "/stock", i18n.Key("route.stock.list", "What the shop has in stock")),
		page("staff.list", "/staff", i18n.Key("route.staff.list", "Staff")),
		page("menu.show", "/menu", i18n.Key("route.menu.show", "Side menu")),
		page("menu.edit", "/menu/edit", i18n.Key("route.menu.edit", "Arrange the side menu")),
		post("menu.save", "/menu/edit", i18n.Key("route.menu.save", "Save the side menu")),
		post("menu.bookmark", "/menu/bookmark", i18n.Key("route.menu.bookmark", "Bookmark a page")),
		post("menu.visit", "/menu/visit", i18n.Key("route.menu.visit", "Tell that a page was opened")),
	}
}()

func to(key, path string) handlers.Link {
	for i := range Routes {
		if Routes[i].Key == key {
			return handlers.NewLink(&Routes[i], prefix+path)
		}
	}
	panic(fmt.Sprintf("toys: no route %s", key))
}

// The builders, one for each route.
func Home() handlers.Link          { return to("home", "/") }
func Orders() handlers.Link        { return to("orders.list", "/orders") }
func Order(id int64) handlers.Link { return to("orders.view", "/orders/"+strconv.FormatInt(id, 10)) }
func Returns() handlers.Link       { return to("returns.list", "/returns") }
func Carriers() handlers.Link      { return to("carriers.list", "/carriers") }
func Payouts() handlers.Link       { return to("payouts.list", "/payouts") }
func Toys() handlers.Link          { return to("toys.list", "/toys") }
func Toy(id int64) handlers.Link   { return to("toys.view", "/toys/"+strconv.FormatInt(id, 10)) }
func ToyChange(id int64) handlers.Link {
	return to("toys.edit", "/toys/"+strconv.FormatInt(id, 10)+"/edit")
}
func Stock() handlers.Link        { return to("stock.list", "/stock") }
func Staff() handlers.Link        { return to("staff.list", "/staff") }
func MenuShow() handlers.Link     { return to("menu.show", "/menu") }
func MenuEdit() handlers.Link     { return to("menu.edit", "/menu/edit") }
func MenuSave() handlers.Link     { return to("menu.save", "/menu/edit") }
func MenuBookmark() handlers.Link { return to("menu.bookmark", "/menu/bookmark") }
func MenuVisit() handlers.Link    { return to("menu.visit", "/menu/visit") }
