// Package hook lets forms reach behaviour of its subpackages that is not
// part of their public API.
package hook

// DateOnly, set by package rule, returns a copy of a rule.Rule[time.Time]
// that compares calendar dates in UTC rather than instants, and leaves any
// other value unchanged. forms applies it to the rules of a Date field
// (interface §9.4).
var DateOnly func(r any) any

// In, set by package rule, returns a copy of a rule.Rule[time.Time] whose
// attribute and message show its bound as a wall time in loc, and leaves
// any other value unchanged. forms applies it to the rules of a TimeIn
// field. loc is a *time.Location; hook imports nothing.
var In func(r any, loc any) any

// LabelSet, set by package forms, reports whether a forms.Control's label
// was set rather than defaulted, for formstest.AssertLabelled.
var LabelSet func(c any) bool
