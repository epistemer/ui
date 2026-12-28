package inputs

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/epistemer/errors"
	"github.com/epistemer/i18n"
	"github.com/epistemer/models/option"

	"github.com/epistemer/ui/forms"
	"github.com/epistemer/ui/forms/rule"
	"github.com/epistemer/ui/uitest"
)

type colour string

func (c colour) Value() string    { return strings.ToLower(string(c)) }
func (c colour) Label() i18n.TKer { return colourName(c) }

// colourName is a label that is its own text: these colours have no keys.
type colourName string

func (c colourName) T(context.Context, ...any) string { return string(c) }
func (c colourName) K() string                        { return "t.colour" }

func colours(n int) *forms.Form {
	f := forms.New()
	field := f.Texts("colours").Label(i18n.Static("Colours")).Required()
	switch n {
	case 3:
		field.Options(colour("Red"), colour("Green"), colour("Blue"))
	default:
		var many []colour
		for i := range n {
			many = append(many, colour(fmt.Sprintf("Shade %d", i)))
		}
		field.Options(options(many)...)
	}
	return f
}

var tickBox = regexp.MustCompile(`<input[^>]*type="checkbox"[^>]*>`)

// A plain click in a <select multiple> forgets every other choice.
func TestSeveralChoicesAreCheckboxes(t *testing.T) {
	f := colours(3)
	f.Bind(forms.FromValues(url.Values{"colours": {"red", "blue"}}))
	got := render(t, Field(control(f, "colours")))
	uitest.CheckNames(t, got)
	if strings.Contains(got, "<select") || !strings.Contains(got, "<fieldset") || !strings.Contains(got, "Colours") {
		t.Errorf("want a fieldset named by its label, and no select:\n%s", got)
	}
	boxes := tickBox.FindAllString(got, -1)
	if len(boxes) != 3 {
		t.Fatalf("%d boxes, want 3:\n%s", len(boxes), got)
	}
	for i, want := range []struct {
		value string
		on    bool
	}{{"red", true}, {"green", false}, {"blue", true}} {
		if b := boxes[i]; !strings.Contains(b, `name="colours"`) || !strings.Contains(b, `value="`+want.value+`"`) || strings.Contains(b, " checked") != want.on {
			t.Errorf("box %d is %s, want %+v", i, b, want)
		}
	}
	if strings.Contains(got, `type="search"`) {
		t.Errorf("three choices need no search:\n%s", got)
	}

	// Above a dozen: a search box that is no part of the form, and a count.
	f = colours(26)
	f.Bind(forms.FromValues(url.Values{"colours": {"shade 1", "shade 25"}}))
	got = render(t, Field(control(f, "colours")))
	uitest.CheckNames(t, got)
	for _, want := range []string{`type="search"`, `aria-label="Search Colours"`, "2 of 26 chosen", `%s of 26 chosen`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if s := regexp.MustCompile(`<input[^>]*type="search"[^>]*>`).FindString(got); strings.Contains(s, " name=") {
		t.Errorf("the search box is sent with the form: %s", s)
	}
	if got := render(t, Field(control(colours(12), "colours"))); strings.Contains(got, `type="search"`) {
		t.Error("twelve choices need no search")
	}
}

// Without step a browser refuses 12.5 as no whole number.
func TestNumbersTakeDecimals(t *testing.T) {
	f := forms.New()
	f.Float("weight").Is(rule.Min(0.5))
	f.Int("count")
	f.Number[float32]("height")
	f.Number[int64]("parts")
	for name, want := range map[string]bool{"weight": true, "height": true, "count": false, "parts": false} {
		if got := render(t, Field(control(f, name))); strings.Contains(got, `step="any"`) != want {
			t.Errorf("%s: step=any is %t, want %t: %s", name, !want, want, got)
		}
	}
}

// A field carries what the server would say of each value that the browser
// can tell is wrong: its rules' own errors, those the app gave them too.
func TestFieldsCarryTheServersWords(t *testing.T) {
	taken := errors.Key("test.short", "is too short a name", errors.Invalid)
	day := time.Date(2026, 5, 4, 0, 0, 0, 0, time.UTC)
	f := forms.New()
	f.Text("name").Required().Is(rule.MinLen(3).Err(taken), rule.MaxLen(20))
	f.Int("seats").Is(rule.Between(2, 9)).InvalidWith(errors.Key("test.seats", "must be a number of seats", errors.Invalid))
	f.Text("email").Is(rule.Email()).RequiredWith(errors.Key("test.email", "is where the toy's news goes", errors.Invalid))
	f.Text("code").Is(rule.Matches(regexp.MustCompile("[A-Z]{3}")))
	f.Date("from").Is(rule.NotBefore(day))
	f.Text("note")
	f.Checkbox("agree").Required()
	for name, want := range map[string]map[string]string{
		"name":  {"error": "Error:", "required": "is required", "minlength": "is too short a name", "maxlength": "must be at most 20 characters", "left": "Characters left: %d", "cut": "The text was too long. Characters left out: %d"},
		"seats": {"error": "Error:", "invalid": "must be a number of seats", "min": "must be between 2 and 9", "max": "must be between 2 and 9"},
		"email": {"error": "Error:", "required": "is where the toy's news goes", "type": "must be an email address"},
		"code":  {"error": "Error:", "pattern": "is not in the expected format"},
		"from":  {"error": "Error:", "invalid": "is not a date that can be read. Write it as yyyy-mm-dd.", "min": dayError(t, day)},
		"note":  nil,
		"agree": nil,
	} {
		got := render(t, Field(control(f, name)))
		if want == nil {
			if strings.Contains(got, "data-ui-texts") {
				t.Errorf("%s carries texts: %s", name, got)
			}
			continue
		}
		if _, input, ok := strings.Cut(got, "<input"); ok {
			got = input // a date's calendar has words of its own
		}
		if s := texts(t, got); !maps.Equal(s, want) {
			t.Errorf("%s: %v, want %v", name, s, want)
		}
	}
}

// A list of values has no box around each, and Add and Remove are quiet, with
// whole names for a screen reader.
func TestAListOfValuesHasNoBoxes(t *testing.T) {
	type row struct{ x any }
	one := forms.New()
	one.List("mails", func(g *forms.Form) row { return row{g.Text("mail").Label(i18n.Static("Mail"))} }).Label(i18n.Static("Mails")).Add()
	got := render(t, Field(control(one, "mails")))
	uitest.CheckNames(t, got)
	for _, want := range []string{"ui-list-plain", "Add to Mails", "Remove item 1", `<span aria-hidden="true">Add</span>`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	if n := strings.Count(got, `data-variant="ghost"`); n != 4 { // Add, Clear, a row's Remove and the template's
		t.Errorf("%d quiet buttons, want 4:\n%s", n, got)
	}
	two := forms.New()
	two.List("lines", func(g *forms.Form) row {
		return row{[]any{g.Text("toy"), g.Int("count")}}
	}).Label(i18n.Static("Lines"))
	if got := render(t, Field(control(two, "lines"))); strings.Contains(got, "ui-list-plain") {
		t.Errorf("rows of two fields lost their boxes:\n%s", got)
	}
}

func options(cs []colour) []option.SelectOption {
	var out []option.SelectOption
	for _, c := range cs {
		out = append(out, c)
	}
	return out
}

func control(f *forms.Form, name string) forms.Control {
	for c := range f.Controls() {
		if c.Path() == name {
			return c
		}
	}
	panic("no field " + name)
}

var textsAttr = regexp.MustCompile(`data-ui-texts="([^"]*)"`)

func texts(t *testing.T, s string) map[string]string {
	t.Helper()
	m := textsAttr.FindStringSubmatch(s)
	if m == nil {
		t.Fatalf("no texts in %s", s)
	}
	var out map[string]string
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// dayError is the server's own answer to a day before day.
func dayError(t *testing.T, day time.Time) string {
	t.Helper()
	err := rule.Check(t.Context(), day.AddDate(0, 0, -1), rule.NotBefore(day))
	return errors.T(t.Context(), err)
}
