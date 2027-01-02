// Package nav is an app's side menu, made of its routes (amendment A37,
// nav-interface.md, ADR 0029). The app declares it once, from the builders that
// handlers generates:
//
//	var startingMenu = []nav.Entry{
//		nav.To(routes.Home()).Icon(icons.House()),
//		nav.Section(l10nSales,
//			nav.To(routes.Orders()),
//			nav.Section(l10nDelivery, nav.To(routes.Returns())),
//		).Icon(icons.Receipt()),
//	}
//
// and draws it with Menu, in layout.AppNav. Above the app's own entries stand
// the pages that the viewer bookmarked with Star, and the last ones they
// opened. Each page is named by its route's label and hidden where the
// request's gate refuses it.
//
// An app gives it two routes of its own, which call Bookmark and Visit:
//
//	//h:key menu.bookmark
//	//h:method POST
//	//h:path /menu/bookmark
//	//h:auth session
//	func (h *H) MenuBookmark(w http.ResponseWriter, r *http.Request) error {
//		return h.nav.Bookmark(w, r)
//	}
//
// It is a module of its own, as ui/palette is, so ui's root never requires
// handlers. Package navschema declares its settings for a cfgx app.
package nav
