// Package schema is a toy shop's configuration, to check that what cfgx
// generates from navschema's group satisfies nav.Config.
package schema

import (
	"github.com/epistemer/cfgx/dsl"

	"github.com/epistemer/ui/nav/navschema"
)

// Nav is ui/nav's fragment.
var Nav = navschema.Group()

var store = dsl.Path("store", "Settings store").Default("shop.db")

// App is the toy shop.
var App = dsl.App("shop", "A toy shop", Nav, dsl.Group("storage", "Storage", store)).Store(store)

// Serve runs the shop.
var Serve = dsl.Command("Serve").Uses(Nav)
