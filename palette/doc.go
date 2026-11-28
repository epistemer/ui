// Package palette answers ui's command palette from handlers' route table
// (amendment A10, palette-interface.md §4, ADR 0015). It is a module of its
// own, the one ui module that requires handlers, so ui's root never does.
//
// An app gives it three routes of its own, so that auth, recovery and
// labels stay in handlers' table:
//
//	//h:key palette.search
//	//h:method GET
//	//h:path /palette
//	//h:auth session
//	func (h *H) PaletteSearch(w http.ResponseWriter, r *http.Request) error {
//		return h.Palette.Search(w, r)
//	}
//
// and palette.form (GET /palette/{key}/form) and palette.go (GET
// /palette/{key}/go), which call Form and Go with the key. Element is the
// box for layout.AppBar.
package palette
