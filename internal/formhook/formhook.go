// Package formhook lets ui/forms hand what isn't its API to ui/inputs. Not
// API.
package formhook

// Checks are what a forms.Control's field would answer to a value that the
// browser can tell is wrong, by what is wrong: "required" for none, "invalid"
// for one that doesn't convert, and the HTML attribute that a rule implies
// (min, max, minlength, maxlength, pattern, type). ui/forms sets it in init.
var Checks func(control any) map[string]error

// AddLink is the link that a remote field's Add was given, or nil. ui/forms sets
// it in init.
var AddLink func(control any) interface{ URL() string }

// HelpFrom is the link that a field's HelpFrom was given, or nil, and the names of
// the fields whose values it gets. ui/forms sets it in init.
var HelpFrom func(control any) (link interface{ URL() string }, names []string)
