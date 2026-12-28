package rule

import (
	"context"
	"time"

	"github.com/epistemer/i18n"
	"github.com/epistemer/ui/forms/internal/hook"
)

// NotBefore fails for a time before t. It reports ErrNotBefore with t's
// date, and implies min.
func NotBefore(t time.Time) Rule[time.Time] {
	return (&timeBound{t: t}).rule()
}

// NotAfter fails for a time after t. It reports ErrNotAfter with t's date,
// and implies max.
func NotAfter(t time.Time) Rule[time.Time] {
	return (&timeBound{t: t, after: true}).rule()
}

type timeBound struct {
	t        time.Time
	after    bool           // NotAfter; else NotBefore
	dateOnly bool           // compare calendar dates in UTC: a Date field
	loc      *time.Location // show the bound in loc: a TimeIn field; nil is UTC
}

func (b *timeBound) zone() *time.Location {
	if b.loc == nil {
		return time.UTC
	}
	return b.loc
}

func (b *timeBound) rule() Rule[time.Time] {
	name := "min"
	if b.after {
		name = "max"
	}
	r := Rule[time.Time]{
		check: func(_ context.Context, v time.Time) error { return b.check(v) },
		time:  b,
	}
	return r.with(name, b.attr(), b.err())
}

// attr is the bound as an <input> value: a date for a Date field, else a
// datetime-local value, whose minute is the first or the last whole one that the
// bound allows. With seconds, the browser would count its minutes from there, and
// call each whole one wrong.
func (b *timeBound) attr() string {
	u := b.t.In(b.zone())
	if b.dateOnly {
		return u.Format(time.DateOnly)
	}
	if !b.after && (u.Second() != 0 || u.Nanosecond() != 0) {
		u = u.Add(time.Minute)
	}
	return u.Format("2006-01-02T15:04")
}

func (b *timeBound) check(v time.Time) error {
	bound := b.bound()
	if b.dateOnly {
		v = date(v)
	}
	if b.after && v.After(bound) || !b.after && v.Before(bound) {
		return b.err()
	}
	return nil
}

// bound is the bound as a value is compared with it.
func (b *timeBound) bound() time.Time {
	if b.dateOnly {
		return date(b.t.In(b.zone()))
	}
	return b.t.In(b.zone())
}

func (b *timeBound) err() error {
	if b.after {
		return ErrNotAfter.With(i18n.StaticDate(b.bound()))
	}
	return ErrNotBefore.With(i18n.StaticDate(b.bound()))
}

func date(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// The hook is set here, so it is set wherever forms can see a rule: forms
// imports this package.
func init() {
	hook.DateOnly = func(r any) any {
		tr, ok := r.(Rule[time.Time])
		if !ok || tr.time == nil {
			return r
		}
		b := *tr.time
		b.dateOnly = true
		d := b.rule()
		d.err = tr.err
		return d
	}
	hook.In = func(r any, loc any) any {
		tr, ok := r.(Rule[time.Time])
		l, lok := loc.(*time.Location)
		if !ok || !lok || tr.time == nil {
			return r
		}
		b := *tr.time
		b.loc = l
		d := b.rule()
		d.err = tr.err
		return d
	}
}
