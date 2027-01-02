// Package navschema declares ui/nav's settings for a cfgx app, so every app
// declares them the same way (nav-interface.md §5):
//
//	var Nav = navschema.Group()
//	var Serve = dsl.Command("Serve").Uses(Nav /* , … */)
//
// The generated settings then satisfy nav.Config. Each key is mutable, so an
// admin changes it in the running app, and its history says who did. The group is pinned with
// GoName("Nav").
//
// It is a module of its own, so cfgx never enters ui/nav's go.mod. Of ui/nav it
// takes package saved alone, which imports nothing of ui.
package navschema

import (
	"github.com/epistemer/cfgx/dsl"

	"github.com/epistemer/ui/nav/saved"
)

// Group returns the cfgx group "nav".
func Group() *dsl.GroupDef {
	return dsl.Group("nav", "Side menu",
		dsl.Text("menu", "The side menu as an admin arranged it; empty is the one that the app starts with", saved.Menu{}).Mutable(),
		dsl.Int("bookmarks", "Most pages that one person can bookmark").Default(20).Range(1, 100).Mutable(),
		dsl.Int("recent", "Recently visited pages shown; 0 shows none").Default(5).Range(0, 20).Mutable(),
	).GoName("Nav")
}
