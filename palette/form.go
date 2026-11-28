package palette

import (
	"context"
	"net/url"
	"strconv"

	"github.com/a-h/templ"
	"github.com/epistemer/handlers"

	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/forms/rule"
)

// paramForm is a route's parameters as a form (palette-interface.md §4.2):
// one field per parameter, named as it is, and a view's optional q.
type paramForm struct {
	form    *forms.Form
	get     []func() (name, value string)
	numeric map[string]bool // fields that hold a number as text
	q       *forms.Field[string]
}

// build declares the form of rt's parameters. A source the guard admits
// makes its field a remote select.
func (p *Palette) build(rt handlers.Route, admit func(handlers.Route) bool) *paramForm {
	pf := &paramForm{form: forms.New(), numeric: map[string]bool{}}
	hasQ := false
	for _, prm := range rt.Params {
		prm := prm
		if prm.Name == "q" {
			hasQ = true
		}
		bad := handlers.ErrBadParam.With(prm.Label)
		bits := prm.Bits
		if bits == 0 {
			bits = strconv.IntSize
		}
		var source handlers.Link
		if prm.From != "" && prm.Kind != handlers.KindBool {
			if src, ok := p.t.ByKey(prm.From); ok && admit(src) {
				if l, err := p.t.Link(prm.From, nil); err == nil {
					source = l
				}
			}
		}
		// check is the kind's own reading of a value, as Table.Link reads it.
		var check func(string) error
		switch prm.Kind {
		case handlers.KindInt:
			check = func(s string) error {
				if _, err := strconv.ParseInt(s, 10, bits); err != nil {
					return bad
				}
				return nil
			}
		case handlers.KindUint:
			check = func(s string) error {
				if _, err := strconv.ParseUint(s, 10, bits); err != nil {
					return bad
				}
				return nil
			}
		case handlers.KindText:
			check = func(s string) error {
				if prm.Canon == nil {
					return bad
				}
				if _, err := prm.Canon(s); err != nil {
					return bad
				}
				return nil
			}
		}
		switch {
		case prm.Kind == handlers.KindBool:
			f := pf.form.Checkbox(prm.Name).Label(prm.Label)
			pf.get = append(pf.get, func() (string, string) { return prm.Name, strconv.FormatBool(f.Value()) })
		case source.URL() == "" && (prm.Kind == handlers.KindInt && bits <= 32 || prm.Kind == handlers.KindUint && bits < 32):
			lo, hi := intRange(prm.Kind, bits)
			f := pf.form.Int(prm.Name).Label(prm.Label).Required().Is(rule.Between(lo, hi))
			pf.get = append(pf.get, func() (string, string) { return prm.Name, strconv.Itoa(f.Value()) })
		default:
			f := pf.form.Text(prm.Name).Label(prm.Label).Required()
			if check != nil {
				f = f.Is(rule.New(func(_ context.Context, s string) error { return check(s) }))
			}
			if source.URL() != "" {
				f = f.Remote(source, p.labeler(prm.From))
			} else if prm.Kind == handlers.KindInt || prm.Kind == handlers.KindUint {
				pf.numeric[prm.Name] = true
			}
			pf.get = append(pf.get, func() (string, string) { return prm.Name, f.Value() })
		}
	}
	if rt.View && !hasQ {
		pf.q = pf.form.Text("q").Label(searchFor)
	}
	return pf
}

// intRange is the range of a KindInt up to 32 bits or a KindUint under 32
// bits, which a 32-bit int holds.
func intRange(k handlers.ParamKind, bits int) (lo, hi int) {
	if k == handlers.KindUint {
		return 0, 1<<bits - 1
	}
	return -1 << (bits - 1), 1<<(bits-1) - 1
}

func (p *Palette) labeler(source string) interface {
	LabelOf(ctx context.Context, id string) (string, bool, error)
} {
	if l, ok := p.opts.labels[source]; ok {
		return l
	}
	return valueLabeler{}
}

// values are the bound fields as Table.Link reads them; the raw query is
// never passed on.
func (pf *paramForm) values() url.Values {
	v := url.Values{}
	for _, g := range pf.get {
		name, value := g()
		v.Set(name, value)
	}
	return v
}

// attrs are a control's extra attributes: a number held as text asks for
// the numeric keyboard.
func (pf *paramForm) attrs(c forms.Control) templ.Attributes {
	if pf.numeric[c.Path()] {
		return templ.Attributes{"inputmode": "numeric"}
	}
	return nil
}
