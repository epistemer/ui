package nav

import "time"

// Later is the menu after the minute for which it keeps records' names.
func (n *Nav) Later() {
	n.names.mu.Lock()
	defer n.names.mu.Unlock()
	n.names.from = time.Time{}
}

// Names is how many records' names are kept.
func (n *Nav) Names() int {
	n.names.mu.Lock()
	defer n.names.mu.Unlock()
	return len(n.names.all)
}

const (
	MostNames    = mostNames
	LongestPlace = longestPlace
)
