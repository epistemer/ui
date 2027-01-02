package nav

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/epistemer/handlers"
	bolt "go.etcd.io/bbolt"
)

// place is a page that somebody keeps: its route's key and its parameters, such
// as "toys.view?id=7". A record's name is never in it.
type place string

func placeOf(rt handlers.Route, r *http.Request) place {
	if len(rt.Params) == 0 {
		return place(rt.Key)
	}
	v := url.Values{}
	for _, p := range rt.Params {
		v.Set(p.Name, r.PathValue(p.Name))
	}
	return place(rt.Key + "?" + v.Encode())
}

// link is where the place leads today, with its parameters. It is false when
// the table has no such page any more, or when the page takes others.
func (p place) link(t *handlers.Table) (handlers.Link, url.Values, bool) {
	key, query, _ := strings.Cut(string(p), "?")
	v, err := url.ParseQuery(query)
	if err != nil {
		return handlers.Link{}, nil, false
	}
	rt, ok := t.ByKey(key)
	if !ok || !isPage(rt) || len(rt.Params) != len(v) {
		return handlers.Link{}, nil, false
	}
	l, err := t.Link(key, v)
	return l, v, err == nil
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
