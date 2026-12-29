package timesheet

import (
	"slices"
	"unicode"

	"golang.org/x/text/unicode/bidi"
)

// mirrored are the characters that look the other way in a text from right to left.
var mirrored = map[rune]rune{'(': ')', ')': '(', '[': ']', ']': '[', '{': '}', '}': '{', '<': '>', '>': '<', '«': '»', '»': '«'}

// leftward reports whether the character belongs to a script that is written from right to left.
// strong is false for one of neither direction, such as a digit.
func leftward(r rune) (rtl, strong bool) {
	properties, _ := bidi.LookupRune(r)
	switch properties.Class() {
	case bidi.R, bidi.AL:
		return true, true
	case bidi.L:
		return false, true
	default:
		return false, false
	}
}

// visual returns the line in the order in which its characters stand from left to right. The
// letters of Arabic stay unconnected.
func visual(line []glyph) []glyph {
	first := slices.IndexFunc(line, func(g glyph) bool { _, strong := leftward(g.char); return strong })
	if !slices.ContainsFunc(line, func(g glyph) bool { rtl, _ := leftward(g.char); return rtl }) {
		return line
	}
	chars := make([]rune, len(line))
	for i, g := range line {
		chars[i] = g.char
	}
	var paragraph bidi.Paragraph
	if _, err := paragraph.SetString(string(chars)); err != nil {
		return line
	}
	order, err := paragraph.Order()
	if err != nil {
		return line
	}
	// The runs come in the order of the text, and their positions count characters.
	runs := make([][]glyph, order.NumRuns())
	for i := range runs {
		run := order.Run(i)
		from, to := run.Pos()
		runs[i] = line[from : to+1]
		if run.Direction() == bidi.RightToLeft {
			runs[i] = reversed(runs[i])
		}
	}
	if rtl, _ := leftward(line[first].char); rtl {
		slices.Reverse(runs)
	}
	return slices.Concat(runs...)
}

// reversed returns the run from right to left. A mark stays behind the letter that it is on.
func reversed(run []glyph) []glyph {
	out := make([]glyph, 0, len(run))
	for end := len(run); end > 0; {
		start := end - 1
		for start > 0 && unicode.Is(unicode.Mn, run[start].char) {
			start--
		}
		for _, g := range run[start:end] {
			if other, found := mirrored[g.char]; found {
				g.char = other
			}
			out = append(out, g)
		}
		end = start
	}
	return out
}
