package nav

import (
	"slices"

	"github.com/epistemer/ui/nav/saved"
)

// starting is the app's own menu in the form of a saved one, which the first
// arrangement begins with.
func starting(entries []Entry) []saved.Line {
	var out []saved.Line // nil for none, as a saved one reads
	for _, e := range entries {
		if e.section {
			out = append(out, saved.Line{Section: e.id(), Lines: starting(e.entries)})
		} else {
			out = append(out, saved.Line{Page: e.id()})
		}
	}
	return out
}

// every calls do for each of lines and all that they hold, from the top.
func every(lines []saved.Line, do func(saved.Line)) {
	for _, l := range lines {
		do(l)
		every(l.Lines, do)
	}
}

// fresh are the pages of the app's own menu that m has neither placed nor taken
// out: what a release brought since m was saved.
func (n *Nav) fresh(m saved.Menu) []saved.Line {
	if m.IsZero() {
		return nil
	}
	known := map[string]bool{}
	for _, key := range m.Out {
		known[key] = true
	}
	every(m.Lines, func(l saved.Line) { known[l.Page] = true })
	var out []saved.Line
	every(starting(n.entries), func(l saved.Line) {
		if l.Page != "" && !known[l.Page] {
			out = append(out, l)
		}
	})
	return out
}

// find is where the line with id stands among lines, at any depth: the lines
// that hold it, and its place there.
func find(lines *[]saved.Line, id string) (in *[]saved.Line, at int, ok bool) {
	for i := range *lines {
		l := &(*lines)[i]
		if l.ID() == id {
			return lines, i, true
		}
		if in, at, ok := find(&l.Lines, id); ok {
			return in, at, true
		}
	}
	return nil, 0, false
}

// move takes the line id by places among its neighbours.
func move(m *saved.Menu, id string, by int) {
	in, at, ok := find(&m.Lines, id)
	if to := at + by; ok && to >= 0 && to < len(*in) {
		(*in)[at], (*in)[to] = (*in)[to], (*in)[at]
	}
}

// place puts the line id last in a section, or at the end of the menu for "". A
// page that isn't in the menu joins it. A section doesn't go into itself.
func (n *Nav) place(m *saved.Menu, id, section string) {
	l := saved.Line{Page: id}
	in, at, ok := find(&m.Lines, id)
	if ok {
		l = (*in)[at]
		if _, _, within := find(&[]saved.Line{l}, section); within && section != "" {
			return
		}
	} else if rt, is := n.table.ByKey(id); !is || !inMenu(rt) {
		return
	}
	if section != "" {
		to, i, ok := find(&m.Lines, section)
		if !ok || (*to)[i].Section == "" {
			return
		}
	}
	if ok {
		*in = slices.Delete(*in, at, at+1)
	}
	m.Out = slices.DeleteFunc(m.Out, func(key string) bool { return key == id })
	if section == "" {
		m.Lines = append(m.Lines, l)
		return
	}
	to, i, _ := find(&m.Lines, section) // again: what was taken out may have stood before it
	(*to)[i].Lines = append((*to)[i].Lines, l)
}

// takeOut takes the line id out of the menu. What a section holds stays, where
// the section was.
func (n *Nav) takeOut(m *saved.Menu, id string) {
	in, at, ok := find(&m.Lines, id)
	if ok {
		held := (*in)[at].Lines
		*in = slices.Replace(*in, at, at+1, held...)
	}
	// Only a page of the app's own menu: another isn't taken for a new one.
	if e, is := n.declared[id]; is && !e.section && !slices.Contains(m.Out, id) {
		m.Out = append(m.Out, id)
	}
}
