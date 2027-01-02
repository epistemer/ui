package nav

import (
	"context"
	"log/slog"
	"maps"
	"sync"
	"time"

	"github.com/epistemer/i18n"
	"github.com/epistemer/models/listing"
)

// namesFor is how long a record's name is kept in memory: a menu is drawn with
// each page, and its names seldom change.
const namesFor = time.Minute

// mostNames is how many are kept at most, so that nobody fills the memory by
// asking for many.
const mostNames = 10_000

// names keeps records' names for a minute, each for who read it, since two
// people may see two things, and in their language.
type names struct {
	mu   sync.Mutex
	from time.Time
	all  map[nameKey]name
}

type nameKey struct{ who, lang, source, id string }

type name struct {
	text string
	ok   bool // false: there is no such record
}

// of is the name that l gives the record id of source. A source that fails is
// logged, and its record goes by its id: a menu is on every page, so one table
// that can't be read would otherwise take all of them down. It is asked again
// after a minute, as any other: a table that answers slowly with an error would
// hold up each page otherwise, once for each bookmark.
func (n *names) of(ctx context.Context, who, source, id string, l listing.Labeler) (name, error) {
	key := nameKey{who, i18n.Code(ctx).Code, source, id}
	n.mu.Lock()
	if n.all == nil || time.Since(n.from) > namesFor || len(n.all) >= mostNames {
		n.all, n.from = map[nameKey]name{}, time.Now()
	}
	got, kept := n.all[key]
	n.mu.Unlock()
	if kept {
		return got, nil
	}
	text, ok, err := l.LabelOf(ctx, id)
	if err != nil {
		if ctx.Err() != nil {
			return name{}, err // whoever asked has left
		}
		slog.ErrorContext(ctx, "nav: a record's name can't be read", "source", source, "err", err)
		text, ok = id, true
	}
	got = name{text, ok}
	n.mu.Lock()
	n.all[key] = got
	n.mu.Unlock()
	return got, nil
}

func (n *names) forget(who string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	maps.DeleteFunc(n.all, func(k nameKey, _ name) bool { return k.who == who })
}
