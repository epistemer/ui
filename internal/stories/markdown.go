package stories

import (
	_ "embed"

	"github.com/a-h/templ"

	"github.com/epistemer/ui/elements"
)

// The stories of a text written in Markdown (A21): the toy shop's API
// document, with everything Markdown shows, and a short one in Arabic.

var (
	//go:embed markdown/orders.md
	ordersDocument string
	//go:embed markdown/orders-ar.md
	ordersDocumentArabic string
)

func markdownAll() templ.Component { return elements.Markdown(ordersDocument).Lang("en") }

func markdownArabic() templ.Component { return elements.Markdown(ordersDocumentArabic).Lang("ar") }
