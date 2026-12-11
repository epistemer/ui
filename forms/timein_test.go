package forms_test

import (
	"errors"
	"testing"
	"time"

	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/forms/rule"
)

// A fixed zone keeps these tests independent of the machine's tzdata.
var cairo = time.FixedZone("EET", 2*60*60)

func TestTimeInParsesAndShowsInLocation(t *testing.T) {
	f := forms.New()
	at := f.TimeIn("at", "2006-01-02T15:04", cairo)
	bind(f, "at=2026-12-11T09:00")
	if !f.Validate(bg) {
		t.Fatalf("TimeIn: %v", at.Err())
	}
	if want := time.Date(2026, 12, 11, 7, 0, 0, 0, time.UTC); !at.Value().Equal(want) {
		t.Errorf("value %v, want %v", at.Value(), want)
	}
	if got := at.Control().Text(); len(got) != 1 || got[0] != "2026-12-11T09:00" {
		t.Errorf("text %q, want the wall time back", got)
	}
}

func TestTimeInSetShowsInLocation(t *testing.T) {
	f := forms.New()
	at := f.TimeIn("at", "2006-01-02T15:04", cairo).Set(time.Date(2026, 12, 11, 7, 0, 0, 0, time.UTC))
	if got := at.Control().Text(); len(got) != 1 || got[0] != "2026-12-11T09:00" {
		t.Errorf("text %q, want 2026-12-11T09:00", got)
	}
}

func TestTimeInRulesUseLocation(t *testing.T) {
	f := forms.New()
	open := time.Date(2026, 12, 11, 6, 0, 0, 0, time.UTC) // 08:00 in cairo
	at := f.TimeIn("at", "2006-01-02T15:04", cairo).Is(rule.NotBefore(open))
	if got := collectAttrs(at.Control())["min"]; got != "2026-12-11T08:00" {
		t.Errorf("min %q, want the bound in the field's location", got)
	}
	bind(f, "at=2026-12-11T07:59")
	f.Validate(bg)
	if !errors.Is(at.Err(), rule.ErrNotBefore) {
		t.Errorf("07:59 in cairo is before 08:00: %v", at.Err())
	}
}

func TestTimeIsTimeInUTC(t *testing.T) {
	f := forms.New()
	a := f.Time("a", "2006-01-02T15:04")
	b := f.TimeIn("b", "2006-01-02T15:04", time.UTC)
	bind(f, "a=2026-12-11T09:00&b=2026-12-11T09:00")
	f.Validate(bg)
	if !a.Value().Equal(b.Value()) || b.Value().Location() != time.UTC {
		t.Errorf("Time %v, TimeIn UTC %v", a.Value(), b.Value())
	}
}

func TestTimeInPanics(t *testing.T) {
	for name, fn := range map[string]func(){
		"nil location": func() { forms.New().TimeIn("a", "2006-01-02T15:04", nil) },
		"no layout":    func() { forms.New().TimeIn("a", "", cairo) },
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("did not panic")
				}
			}()
			fn()
		})
	}
}
