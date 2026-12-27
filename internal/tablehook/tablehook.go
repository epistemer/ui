// Package tablehook lets ui/tables hand what isn't its API to ui/components.
// Not API.
package tablehook

import "github.com/epistemer/i18n"

// SearchLabels are the labels of the columns that a *tables.Table[R]'s search
// looks in, in the table's order. ui/tables sets it in init.
var SearchLabels func(table any) []i18n.Ter
