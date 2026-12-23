// Package testtext makes text in Arabic and in Hebrew letters for tests and
// stories, so that none holds a translation that somebody wrote. Both scripts
// are written right to left. No file in git may hold an Arabic letter or a
// reference to one, so a story, whose golden file is one, uses Hebrew.
package testtext

import (
	"regexp"
	"strings"
	"unicode"
)

// verb is a formatting verb with its flags, width, precision and argument
// index, or the %% that stands for a percent sign. The space flag isn't one
// here: "50% off" is text.
var verb = regexp.MustCompile(`%[-+#0]*(?:\[\d+\])?(?:\d+|\*)?(?:\.(?:\[\d+\])?(?:\d+|\*)?)?(?:\[\d+\])?[A-Za-z%]`)

// Arabic returns text with each letter from A to Z replaced by an Arabic one.
// The same text always gives the same result, and texts that differ in more
// than their capitals give different ones. Formatting verbs and all other
// characters stay as they are. The result means nothing: it stands for the
// translation of what the text says, two bytes to a letter and written right
// to left.
func Arabic(text string) string { return write(text, letters) }

// Hebrew is Arabic in Hebrew letters.
func Hebrew(text string) string { return write(text, hebrew) }

func write(text string, letters []rune) string {
	letter := func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z':
			return letters[r-'a']
		case r >= 'A' && r <= 'Z':
			return letters[r-'A']
		}
		return r
	}
	var out strings.Builder
	end := 0
	for _, v := range verb.FindAllStringIndex(text, -1) {
		out.WriteString(strings.Map(letter, text[end:v[0]]))
		out.WriteString(text[v[0]:v[1]])
		end = v[1]
	}
	out.WriteString(strings.Map(letter, text[end:]))
	return out.String()
}

// Digits returns text with each digit from 0 to 9 replaced by the Arabic-Indic
// one.
func Digits(text string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return digits[r-'0']
		}
		return r
	}, text)
}

var (
	letters = first(26, unicode.Arabic, unicode.Syriac, unicode.IsLetter)
	digits  = first(10, unicode.Arabic, unicode.Syriac, unicode.IsDigit)
	hebrew  = first(26, unicode.Hebrew, unicode.Arabic, unicode.IsLetter)
)

// first returns the first n characters of a script's block that is accepts.
// The block ends where the next script's begins.
func first(n int, script, next *unicode.RangeTable, is func(rune) bool) []rune {
	var out []rune
	for r := rune(script.R16[0].Lo); r < rune(next.R16[0].Lo) && len(out) < n; r++ {
		if is(r) {
			out = append(out, r)
		}
	}
	return out
}
