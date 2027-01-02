package nav

import (
	"time"

	"github.com/epistemer/ui/nav/saved"
)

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

// Section is the key that the next section of an admin's own gets in m.
func (n *Nav) Section(m saved.Menu) string { return n.section(m) }

const (
	MostNames    = mostNames
	LongestPlace = longestPlace
)
