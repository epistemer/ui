package stories

import "net/http"

// signOut is the account menu's address, as handlers would write it: a link
// that knows its method.
type signOut struct{}

func (signOut) URL() string    { return "/sign-out" }
func (signOut) Method() string { return http.MethodPost }
