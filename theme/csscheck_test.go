package theme

import (
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The CSS checks of ADR 0004: outside the token layer, declarations read
// tokens, not literal colours, lengths or shadows; and nothing names a
// physical side. They rule out the two mistakes zp's templates show most;
// they don't prove a page looks right.

type decl struct {
	line      int
	block     int      // the number of the outermost block it is in, from 1
	selectors []string // enclosing preludes, outermost first
	prop      string
	value     string
	important bool
}

var propName = regexp.MustCompile(`^(--[a-zA-Z0-9_-]+|-?[a-zA-Z][a-zA-Z0-9-]*)$`)

// scanCSS lists the declarations of src, following nesting.
func scanCSS(src string) ([]decl, error) {
	var (
		out   []decl
		stack []string
		buf   strings.Builder
		line  = 1
		start = 1 // line where buf's statement began
		block int
		paren int
	)
	flush := func() {
		s := strings.TrimSpace(buf.String())
		buf.Reset()
		if s == "" {
			return
		}
		if strings.HasPrefix(s, "@") {
			// @import, @layer x; and friends: ui's files are wrapped in
			// their layer by the joiner and import nothing.
			out = append(out, decl{line: start, block: block, selectors: append([]string(nil), stack...), prop: "@", value: s})
			return
		}
		name, value, ok := strings.Cut(s, ":")
		name = strings.TrimSpace(name)
		if !ok || !propName.MatchString(name) {
			return
		}
		value = strings.TrimSpace(value)
		imp := false
		if m := important.FindStringIndex(value); m != nil {
			value, imp = strings.TrimSpace(value[:m[0]]), true
		}
		out = append(out, decl{line: start, block: block, selectors: append([]string(nil), stack...), prop: strings.ToLower(name), value: value, important: imp})
	}
	for i := 0; i < len(src); i++ {
		c := src[i]
		if strings.TrimSpace(buf.String()) == "" && strings.TrimSpace(string(c)) != "" {
			start = line
		}
		switch {
		case c == '\n':
			line++
			buf.WriteByte(c)
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return nil, fmt.Errorf("line %d: unclosed comment", line)
			}
			line += strings.Count(src[i:i+2+end+2], "\n")
			i += end + 3
			buf.WriteByte(' ') // a comment separates tokens: 1/**/px is not 1px
		case c == '"' || c == '\'':
			j := i + 1
			for j < len(src) && src[j] != c {
				if src[j] == '\\' {
					j++
				}
				j++
			}
			buf.WriteString(src[i:min(j+1, len(src))])
			i = j
		case c == '(':
			paren++
			buf.WriteByte(c)
		case c == ')':
			paren--
			buf.WriteByte(c)
		case paren > 0:
			buf.WriteByte(c)
		case c == '{':
			if len(stack) == 0 {
				block++
			}
			stack = append(stack, strings.TrimSpace(buf.String()))
			buf.Reset()
		case c == ';':
			flush()
		case c == '}':
			flush()
			if len(stack) == 0 {
				return nil, fmt.Errorf("line %d: unbalanced }", line)
			}
			stack = stack[:len(stack)-1]
		default:
			buf.WriteByte(c)
		}
	}
	if paren != 0 {
		return nil, fmt.Errorf("unbalanced parentheses")
	}
	if len(stack) != 0 {
		return nil, fmt.Errorf("unclosed block %q", stack[len(stack)-1])
	}
	if rest := strings.TrimSpace(buf.String()); rest != "" {
		return nil, fmt.Errorf("text after the last rule: %q", rest)
	}
	return out, nil
}

var important = regexp.MustCompile(`(?i)!\s*important\s*$`)

// topLevel splits v on white space outside parentheses.
func topLevel(v string) []string {
	var parts []string
	depth, from := 0, 0
	for i, r := range v {
		switch {
		case r == '(':
			depth++
		case r == ')':
			depth--
		case (r == ' ' || r == '\t' || r == '\n') && depth == 0:
			if from < i {
				parts = append(parts, v[from:i])
			}
			from = i + 1
		}
	}
	if from < len(v) {
		parts = append(parts, v[from:])
	}
	return parts
}

var (
	// Logical properties only (ADR 0004): the inline sides for RTL, and the
	// block sides and sizes too, so the CSS reads one way throughout.
	// overflow-x and -y stay: their logical forms aren't Baseline.
	physicalProps = regexp.MustCompile(`^(left|right|top|bottom|width|height|(min|max)-(width|height)|(margin|padding|scroll-margin|scroll-padding)-(left|right|top|bottom)|border-(left|right|top|bottom)(-.*)?|border-(top|bottom)-(left|right)-radius)$`)
	physicalValue = map[string]*regexp.Regexp{
		"float":      regexp.MustCompile(`^(left|right)$`),
		"clear":      regexp.MustCompile(`^(left|right)$`),
		"text-align": regexp.MustCompile(`^(left|right)$`),
		"resize":     regexp.MustCompile(`^(horizontal)$`), // fine either way; listed to show the shape
	}
	fourSided     = regexp.MustCompile(`^(margin|padding|inset|scroll-margin|scroll-padding|border-width|border-style|border-color)$`)
	gradientSide  = regexp.MustCompile(`\bto\s+((top|bottom)\s+)?(left|right)\b`)
	translateX    = regexp.MustCompile(`\btranslate(X|3d)?\(`)
	hexLiteral    = regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)
	colorFunc     = regexp.MustCompile(`\b(rgba?|hsla?|hwb|lab|lch|oklab|oklch|color)\(`)
	namedColor    = regexp.MustCompile(`(?i)\b(black|white|red|green|blue|gray|grey|yellow|orange|purple|pink|brown|navy|teal|silver|maroon|olive|lime|aqua|fuchsia)\b`)
	lengthLiteral = regexp.MustCompile(`(-?\d*\.?\d+)(px|rem|pt|pc|cm|mm|in|q)\b`)
	varCall       = regexp.MustCompile(`var\(--[a-z0-9_-]+\)`)
	shadowValue   = regexp.MustCompile(`^(none|var\(--ui-shadow-[a-z0-9-]+\)(\s*,\s*var\(--ui-shadow-[a-z0-9-]+\))*)$`)
)

// Lengths relative to the font or the viewport (em, ch, lh, dvh, cqi …)
// are allowed, except as a height: they scale with the text or the screen,
// which is right for an icon and wrong for a control. A button in small text
// and an input in ordinary text, both 2.5em tall, stand side by side at 35
// and 40 px. A height reads a token (--ui-control-height, --ui-bar-height),
// whatever the text's size. Absolute lengths read a token too, but for the
// 1px box of what is hidden from sight only; a border's is
// --ui-border-width (ADR 0004).

var (
	heightProp = regexp.MustCompile(`^(min-|max-)?block-size$`)
	fontLength = regexp.MustCompile(`\d(em|ch|ex|ic|cap|lh)\b`)
	borderProp = regexp.MustCompile(`^(border|outline)(-|$)`)
)

// fontHeights are the only selectors whose height may follow the font: marks
// that are drawn beside a letter and grow with it, and never stand beside a
// button. Each says which.
var fontHeights = map[string]string{
	".ui-icon": "stands in a line of text",
	`.ui-spinner &[data-size="s"] .ui-spinner-ring`: "a mark in a line of text",
	`.ui-spinner &[data-size="l"] .ui-spinner-ring`: "a mark in a line of text",
	".ui-spinner-ring": "a mark in a line of text",
	`.ui-button[data-ui-busy]:is([aria-busy="true"], :disabled)::after`: "the busy ring after a button's text",
	`.ui-input &[type="checkbox"]:not(.ui-switch)`:                      "a tick box beside its label",
	".ui-switch":                      "a switch beside its label",
	".ui-switch &::before":            "the switch's knob",
	".ui-tristate-track":              "a switch of three beside its label",
	".ui-tristate-knob":               "that switch's knob",
	".ui-tristate-knob & > .ui-icon":  "the mark on that knob",
	".ui-table-sort-off & > .ui-icon": "the sort mark beside a head's text",
	".ui-combobox-chevron":            "the chevron beside a box's text",
	".ui-input &:is(textarea)":        "three lines of what is written in it",
}

// fontHeight is the key of d in fontHeights: its selectors without at-rules.
func fontHeight(d decl) string {
	var on []string
	for _, s := range d.selectors {
		if !strings.HasPrefix(s, "@") {
			on = append(on, s)
		}
	}
	return strings.Join(on, " ")
}

// cssProblems reports what the checks reject in one file.
func cssProblems(file, src string) []string {
	decls, err := scanCSS(src)
	if err != nil {
		return []string{file + ": " + err.Error()}
	}
	var probs []string
	report := func(d decl, format string, args ...any) {
		probs = append(probs, fmt.Sprintf("%s:%d: %s: %s", file, d.line, d.prop, fmt.Sprintf(format, args...)))
	}
	for _, d := range decls {
		if d.prop == "@" {
			probs = append(probs, fmt.Sprintf("%s:%d: %s: at-rule statements don't belong in ui's files", file, d.line, d.value))
			continue
		}
		if strings.HasPrefix(d.prop, "--") {
			// A component may alias tokens privately (--_fill: var(--ui-…)),
			// so a tone is one block of aliases rather than a copy of every
			// variant; anything else belongs in the token layer.
			if !strings.HasPrefix(d.prop, "--_") || strings.TrimSpace(varCall.ReplaceAllString(d.value, "")) != "" {
				report(d, "custom properties belong in the token layer; a component may only alias tokens as --_name: var(--ui-…)")
			}
			continue
		}
		inDir := false
		for _, s := range d.selectors {
			if strings.Contains(s, ":dir(") {
				inDir = true
			}
		}
		if d.important && !(file == "reset.css" && d.prop == "display" && d.value == "none" && len(d.selectors) == 1 && d.selectors[0] == "[hidden]") {
			report(d, "!important is only for [hidden] in reset.css")
		}
		if physicalProps.MatchString(d.prop) {
			report(d, "a physical side; use the logical property")
		}
		if re, ok := physicalValue[d.prop]; ok && d.prop != "resize" && re.MatchString(d.value) {
			report(d, "a physical value %q; use start or end", d.value)
		}
		parts := topLevel(d.value)
		if fourSided.MatchString(d.prop) && len(parts) == 4 && parts[1] != parts[3] {
			report(d, "different left and right values; use the logical longhands")
		}
		if d.prop == "border-radius" && (len(parts) > 1 || strings.Contains(d.value, "/")) {
			report(d, "a multi-value radius names physical corners; use border-start-start-radius and friends")
		}
		if (translateX.MatchString(d.value) || d.prop == "translate") && !inDir {
			report(d, "a horizontal translation outside a :dir() rule")
		}
		if gradientSide.MatchString(d.value) {
			report(d, "a gradient towards a physical side")
		}
		if (d.prop == "box-shadow" || d.prop == "text-shadow") && !shadowValue.MatchString(d.value) {
			report(d, "a shadow that isn't a --ui-shadow token or none")
		}
		v := varCall.ReplaceAllString(d.value, "")
		if hexLiteral.MatchString(v) || colorFunc.MatchString(v) || namedColor.MatchString(v) {
			report(d, "a literal colour; read a token")
		}
		if heightProp.MatchString(d.prop) && fontLength.MatchString(v) && fontHeights[fontHeight(d)] == "" {
			report(d, "%s: a height in the font's size, so two of them side by side differ with their text; read a token", fontHeight(d))
		}
		for _, m := range lengthLiteral.FindAllStringSubmatch(v, -1) {
			if m[0] == "1px" && !borderProp.MatchString(d.prop) {
				continue // the box of what is hidden from sight only
			}
			report(d, "a literal length %s; read a token", m[0])
		}
	}
	return probs
}

func TestCSSChecksOnUIStylesheets(t *testing.T) {
	files, err := fs.Glob(assetFS, "css/*.css")
	if err != nil || len(files) == 0 {
		t.Fatalf("no stylesheets: %v", err)
	}
	used := map[string]bool{}
	for _, f := range files {
		b, _ := assetFS.ReadFile(f)
		for _, p := range cssProblems(strings.TrimPrefix(f, "css/"), string(b)) {
			t.Error(p)
		}
		decls, _ := scanCSS(string(b))
		for _, d := range decls {
			if heightProp.MatchString(d.prop) && fontLength.MatchString(d.value) {
				used[fontHeight(d)] = true
			}
		}
	}
	for sel := range fontHeights {
		if !used[sel] {
			t.Errorf("fontHeights excuses %q, which has no height in the font's size", sel)
		}
	}
}

// A name that no token has reads as nothing: the declaration is dropped, and
// the page only looks a little wrong.
func TestCSSReadsTokensThatExist(t *testing.T) {
	tokens := renderTokens(Defaults{})
	files, _ := fs.Glob(assetFS, "css/*.css")
	for _, f := range files {
		b, _ := assetFS.ReadFile(f)
		for _, m := range uiToken.FindAllStringSubmatch(string(b), -1) {
			if !strings.Contains(tokens, "\t"+m[1]+": ") {
				t.Errorf("%s reads %s, which no token has", f, m[1])
			}
		}
	}
}

var uiToken = regexp.MustCompile(`var\((--ui-[a-z0-9-]+)`)

var ownClass = regexp.MustCompile(`^\.ui-[a-z0-9-]+$`)

// sharedClasses finds a class with a rule of its own (its name is the whole
// selector) in more than one stylesheet, or alone in more than one rule of
// one: two components took the same name, and each changes how the other
// looks. Rules inside an at-rule don't count: a media query's are the same
// component's.
func sharedClasses(files map[string]string) []string {
	alone, all := map[string][]string{}, map[string][]string{} // by class, where
	for _, file := range slices.Sorted(maps.Keys(files)) {
		decls, err := scanCSS(files[file])
		if err != nil {
			return []string{file + ": " + err.Error()}
		}
		block := 0
		for _, d := range decls {
			if d.block == block || len(d.selectors) == 0 || strings.HasPrefix(d.selectors[0], "@") {
				continue
			}
			block = d.block
			names := selectorList(d.selectors[0])
			for _, n := range names {
				if !ownClass.MatchString(n) {
					continue
				}
				if !slices.Contains(all[n], file) {
					all[n] = append(all[n], file)
				}
				if len(names) == 1 {
					alone[n] = append(alone[n], fmt.Sprintf("%s:%d", file, d.line))
				}
			}
		}
	}
	var out []string
	for _, n := range slices.Sorted(maps.Keys(all)) {
		if len(all[n]) > 1 || len(alone[n]) > 1 {
			out = append(out, fmt.Sprintf("%s has rules of its own in two places: %v %v. Two components share the name; give the newer one another", n, all[n], alone[n]))
		}
	}
	return out
}

// selectorList splits a rule's selector at its commas, but not those inside
// :is() and the like.
func selectorList(s string) []string {
	var out []string
	depth, from := 0, 0
	for i, r := range s {
		switch {
		case r == '(':
			depth++
		case r == ')':
			depth--
		case r == ',' && depth == 0:
			out, from = append(out, strings.TrimSpace(s[from:i])), i+1
		}
	}
	return append(out, strings.TrimSpace(s[from:]))
}

func TestNoTwoComponentsShareAClass(t *testing.T) {
	files, err := fs.Glob(assetFS, "css/*.css")
	if err != nil || len(files) == 0 {
		t.Fatalf("no stylesheets: %v", err)
	}
	src := map[string]string{}
	for _, f := range files {
		b, _ := assetFS.ReadFile(f)
		src[strings.TrimPrefix(f, "css/")] = string(b)
	}
	for _, p := range sharedClasses(src) {
		t.Error(p)
	}

	rule := ".ui-a { color: inherit; } "
	for name, tc := range map[string]struct {
		files map[string]string
		want  int
	}{
		"in two files":          {map[string]string{"x.css": rule, "y.css": rule}, 1},
		"in a group, elsewhere": {map[string]string{"x.css": rule, "y.css": ".ui-a, .ui-b { margin: 0; }"}, 1},
		"twice in one":          {map[string]string{"x.css": rule + ".ui-b { margin: 0; } " + rule}, 1},
		"one after the other":   {map[string]string{"x.css": rule + rule}, 1},
		"a media query between": {map[string]string{"x.css": rule + "@media print { .ui-b { margin: 0; } } " + rule}, 1},
		"inside :is()":          {map[string]string{"x.css": rule, "y.css": ".ui-b:is(.ui-c, .ui-a, .ui-d) { margin: 0; }"}, 0},
		"a group and its own":   {map[string]string{"x.css": ".ui-a, .ui-b { margin: 0; } " + rule}, 0},
		"inside another":        {map[string]string{"x.css": rule, "y.css": ".ui-b .ui-a { margin: 0; }"}, 0},
		"in a media query":      {map[string]string{"x.css": rule + "@media print { " + rule + "}"}, 0},
		"nested rules":          {map[string]string{"x.css": ".ui-a { color: inherit; &:hover { color: inherit; } gap: 0; }"}, 0},
	} {
		if got := sharedClasses(tc.files); len(got) != tc.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestCSSChecksCatchMistakes(t *testing.T) {
	bad := map[string]string{
		"physical property":     ".a { margin-left: var(--ui-space-1); }",
		"physical value":        ".a { text-align: left; }",
		"float":                 ".a { float: right; }",
		"asymmetric shorthand":  ".a { padding: 0 var(--ui-space-2) 0 var(--ui-space-4); }",
		"multi-value radius":    ".a { border-radius: var(--ui-radius-s) 0; }",
		"translateX":            ".a { transform: translateX(100%); }",
		"translate property":    ".a { translate: 100% 0; }",
		"gradient side":         ".a { background-image: linear-gradient(to right, var(--ui-color-brand), transparent); }",
		"hex":                   ".a { color: #fff; }",
		"rgb":                   ".a { color: rgb(0 0 0); }",
		"named":                 ".a { border-color: white; }",
		"rem":                   ".a { gap: 0.5rem; }",
		"px":                    ".a { inline-size: 12px; }",
		"nested":                ".a { &:hover { margin-right: 0; } }",
		"important":             ".a { display: none !important; }",
		"custom property":       ".a { --x: 1; }",
		"private literal":       ".a { --_x: 4px; }",
		"colour inside a shade": ".a { background: color-mix(in oklab, var(--ui-color-brand) 88%, black); }",
		"comment hides nothing": ".a { color:/* x */white; }",
		"spaced important":      ".a { color: inherit ! IMPORTANT; }",
		"block side":            ".a { margin-top: var(--ui-space-1); }",
		"width":                 ".a { width: 100%; }",
		"literal shadow":        ".a { box-shadow: 0 1px 1px currentColor; }",
		"import":                "@import url(\"x.css\");",
		"layer statement":       "@layer elsewhere;",
		"unbalanced parens":     ".a { color: var(--ui-color-text; }",
		"font height":           ".a { min-block-size: 2.5em; }",
		"font height in a calc": ".a { block-size: calc(100% - 3.5em); }",
		"font height, nested":   ".a { @media (min-width: 40rem) { &:hover { max-block-size: 10lh; } } }",
		"literal border":        ".a { border: 1px solid var(--ui-color-border); }",
		"literal border side":   ".a { border-block-end: 1px solid var(--ui-color-border); }",
		"trailing text":         ".a { color: inherit; } stray",
	}
	for name, css := range bad {
		if len(cssProblems("x.css", css)) == 0 {
			t.Errorf("%s: %q passed the checks", name, css)
		}
	}
	good := map[string]string{
		"logical":              ".a { margin-inline-start: var(--ui-space-1); padding-block: var(--ui-space-2); }",
		"symmetric shorthand":  ".a { padding: var(--ui-space-1) var(--ui-space-2); margin: 0 auto 0 auto; }",
		"border":               ".a { border: var(--ui-border-width) solid var(--ui-color-border); }",
		"hidden box":           ".a { inline-size: 1px; block-size: 1px; }",
		"font height, excused": ".ui-icon { block-size: 1.25em; }",
		"relative units":       ".a { inline-size: 1em; max-inline-size: 60ch; max-block-size: 90dvh; flex: 1 1 0%; }",
		"comment between":      ".a { color: /* why */ inherit; }",
		"translate in dir":     ".a { &:dir(rtl) { transform: scaleX(-1) translateX(0); } }",
		"vertical translate":   ".a { transform: translateY(var(--ui-space-1)); }",
		"mix of tokens":        ".a { background: color-mix(in oklab, var(--ui-color-brand) 88%, var(--ui-color-text)); }",
		"media query literals": "@media (min-width: 40rem) { .a { gap: var(--ui-space-2); } }",
		"hidden":               "[hidden] { display: none !important; }",
		"private alias":        ".a { --_fill: var(--ui-color-brand); }",
		"shadow token":         ".a { box-shadow: var(--ui-shadow-2); text-shadow: none; }",
		"overflow axes":        ".a { overflow-x: auto; }",
	}
	for name, css := range good {
		file := "x.css"
		if name == "hidden" {
			file = "reset.css"
		}
		if p := cssProblems(file, css); len(p) != 0 {
			t.Errorf("%s: %q rejected: %v", name, css, p)
		}
	}
}
