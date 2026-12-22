package stories

import (
	_ "embed"
	"fmt"

	"github.com/a-h/templ"

	"github.com/epistemer/ui/elements"
	"github.com/epistemer/ui/internal/testtext"
)

// The stories of a text written in Markdown (A21): the toy shop's API
// document, with everything Markdown shows, and a short one
// written right to left.

var (
	//go:embed markdown/orders.md
	ordersDocument            string
	ordersDocumentRightToLeft = fmt.Sprintf(testtext.Hebrew(`# Orders API

Every request needs a key in %s and answers JSON.

1. Read the code.
2. For %s, wait, then ask again.

%s

> Never send a key to anybody.
`), "`Authorization`", "`429`", "```json\n{\"id\": 1001, \"status\": \"open\"}\n```")
)

func markdownAll() templ.Component { return elements.Markdown(ordersDocument).Lang("en") }

func markdownRightToLeft() templ.Component {
	return elements.Markdown(ordersDocumentRightToLeft).Lang("he")
}
