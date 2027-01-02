package nav

import (
	"encoding/json"
	"net/url"
	"slices"
	"strings"

	"github.com/epistemer/handlers"
	bolt "go.etcd.io/bbolt"
)

// place is a page that somebody keeps: its route's key and its parameters, such
// as "toys.view?id=7". A record's name is never in it. One page is one place,
// however its address was typed: placeOf writes them all.
type place string

// longestPlace is more than any page's own address needs, so that nobody fills
// the file with one.
const longestPlace = 1 << 10

// placeOf is where a link of the table leads, its parameters as the route's
// builder writes them.
func placeOf(page handlers.Link) place {
	rt := page.Route()
	if len(rt.Params) == 0 {
		return place(rt.Key)
	}
	return place(rt.Key + "?" + values(page).Encode())
}

// values are the parameters in a link's address, each whole segment of it or,
// for the last one, all the rest.
func values(page handlers.Link) url.Values {
	rt, v := page.Route(), url.Values{}
	in := strings.Split(strings.TrimPrefix(page.URL(), rt.Prefix), "/")
	for i, part := range strings.Split(rt.Pattern, "/") {
		name, ok := strings.CutPrefix(part, "{")
		if !ok || part == "{$}" || i >= len(in) {
			continue
		}
		name, text := strings.TrimSuffix(name, "}"), in[i]
		if rest, ok := strings.CutSuffix(name, "..."); ok {
			name, text = rest, strings.Join(in[i:], "/")
		}
		if text, err := url.PathUnescape(text); err == nil {
			v.Set(name, text)
		}
	}
	return v
}

// pageAt is the page of the table with this key and these parameters. It is
// false when there is none, or when the page takes others.
func pageAt(t *handlers.Table, key string, v url.Values) (place, handlers.Link, bool) {
	rt, ok := t.ByKey(key)
	if !ok || !isPage(rt) || len(rt.Params) != len(v) {
		return "", handlers.Link{}, false
	}
	page, err := t.Link(key, v)
	if err != nil {
		return "", handlers.Link{}, false
	}
	at := placeOf(page)
	return at, page, len(at) <= longestPlace
}

// link is where the place leads today, with its parameters.
func (p place) link(t *handlers.Table) (handlers.Link, url.Values, bool) {
	key, query, _ := strings.Cut(string(p), "?")
	v, err := url.ParseQuery(query)
	if err != nil {
		return handlers.Link{}, nil, false
	}
	_, page, ok := pageAt(t, key, v)
	if !ok {
		return handlers.Link{}, nil, false
	}
	return page, values(page), true
}

// person is what one person keeps: bookmarks in the order they were made, and
// the pages they opened, the last one first.
type person struct {
	Bookmarks []place `json:"bookmarks,omitempty"`
	Recent    []place `json:"recent,omitempty"`
}

// people keeps a record for each person, in the app's bolt file.
type people struct{ db *bolt.DB }

var bucket = []byte("neozp.nav.people")

func (p people) load(who string) (out person, err error) {
	if who == "" {
		return person{}, nil
	}
	err = p.db.View(func(tx *bolt.Tx) error {
		if b := tx.Bucket(bucket); b != nil {
			if raw := b.Get([]byte(who)); raw != nil {
				return json.Unmarshal(raw, &out)
			}
		}
		return nil
	})
	return out, err
}

// change writes what do left of who's record. An error of do writes nothing.
func (p people) change(who string, do func(*person) error) error {
	return p.db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucketIfNotExists(bucket)
		if err != nil {
			return err
		}
		var it person
		if raw := b.Get([]byte(who)); raw != nil {
			if err := json.Unmarshal(raw, &it); err != nil {
				return err
			}
		}
		if err := do(&it); err != nil {
			return err
		}
		raw, err := json.Marshal(it)
		if err != nil {
			return err
		}
		return b.Put([]byte(who), raw)
	})
}

func (p people) forget(who string) error {
	return p.db.Update(func(tx *bolt.Tx) error {
		if b := tx.Bucket(bucket); b != nil {
			return b.Delete([]byte(who))
		}
		return nil
	})
}

// visit puts at first, and keeps most pages.
func (it *person) visit(at place, most int) {
	it.Recent = slices.DeleteFunc(it.Recent, func(p place) bool { return p == at })
	it.Recent = slices.Insert(it.Recent, 0, at)
	it.Recent = it.Recent[:min(len(it.Recent), most)]
}
