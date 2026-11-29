package components

import (
	"github.com/a-h/templ"
	"github.com/epistemer/i18n"

	"github.com/epistemer/ui"
	"github.com/epistemer/ui/internal/links"
)

// Suggestion is one answer of a search: an id and its name (R5).
type Suggestion struct {
	Value string
	Label i18n.Ter
}

// SuggestionLimit is how many suggestions a page of an answer shows.
const SuggestionLimit = 20

// Suggestions renders a search's answer, which the combobox hx-selects:
// <ul data-ui-suggestions> of <li role="option" aria-selected="false"
// data-value> with the label as text, the first SuggestionLimit. No ids:
// the script gives them, unique per combobox, after the swap. A handler
// that pages answers SuggestionPage.
func Suggestions(s ...Suggestion) templ.Component {
	return suggestions(s, "")
}

// SuggestionPage is Suggestions for a handler that pages (amendment A11
// §4, W17): when next isn't nil, the list ends with a hidden item, <li
// hidden data-ui-next="<link>">, which the combobox reads and removes, and
// loads when its list scrolls to the end. Like Suggestions it renders the
// first SuggestionLimit. With a nil next it is Suggestions.
func SuggestionPage(next ui.Link, s ...Suggestion) templ.Component {
	return suggestions(s, string(links.Href(next)))
}
