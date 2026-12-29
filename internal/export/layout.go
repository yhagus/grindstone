package export

import (
	"fmt"
	"math"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// piece is a part of the document that stays on one page. Pieces follow each other from top to bottom.
type piece struct {
	// height is in millimeters.
	height float64
	// draw puts the piece on the present page. x and y are its upper left corner. It is nil for room
	// between blocks, which is left out at the top of a page.
	draw func(x, y float64)
	// leads is for a heading and the room below it, which stay with what follows.
	leads bool
}

// style is how a part of a line looks.
type style struct {
	face              face
	size              float64 // in points
	color             tint
	underline, strike bool
	shaded            bool
	link              string
}

type tint struct{ r, g, b int }

var (
	ink       = tint{33, 37, 41}
	faint     = tint{108, 117, 125}
	linkBlue  = tint{11, 87, 160}
	codeShade = tint{243, 244, 246}
	ruleGray  = tint{206, 212, 218}
)

const (
	bodySize = 10.5
	codeSize = 9.0
	// leading is the height of a line for each unit of the size of its font.
	leading = 1.45
	// pointsPerMillimeter converts the sizes of fonts.
	pointsPerMillimeter = 72 / 25.4
)

func lineHeight(size float64) float64 { return size * leading / pointsPerMillimeter }

// part is text in one style on one line.
type part struct {
	text  string
	style style
	// width is in millimeters.
	width float64
}

type line struct {
	parts []part
	width float64
}

func (l *line) add(p part) {
	l.width += p.width
	if last := len(l.parts) - 1; last >= 0 && l.parts[last].style == p.style {
		l.parts[last].text += p.text
		l.parts[last].width += p.width
		return
	}
	l.parts = append(l.parts, p)
}

// shown returns text in the faces that have its characters. A character that no font has becomes its code, so
// that nothing is lost in silence. Marks that only control the arrangement of letters are left out.
func (d *drawing) shown(text string, s style) []part {
	var parts []part
	var gathered strings.Builder
	current := part{style: s}
	flush := func() {
		if gathered.Len() > 0 {
			current.text = gathered.String()
			parts = append(parts, current)
			gathered.Reset()
		}
	}
	add := func(r rune, f face) {
		if gathered.Len() == 0 || f != current.style.face {
			flush()
			current = part{style: s}
			current.style.face = f
		}
		gathered.WriteRune(r)
		current.width += d.fonts.width(f, s.size, r) / pointsPerMillimeter
	}
	for _, r := range norm.NFC.String(text) {
		if unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Variation_Selector, r) {
			continue
		}
		f, found := d.fonts.faceFor(s.face, r)
		if found {
			add(r, f)
			continue
		}
		d.lacksGlyphs = true
		for _, c := range codeOf(r) {
			add(c, face{sans, ""})
		}
	}
	flush()
	return parts
}

// arranged breaks styled text into lines of at most width. verbatim keeps every space, as code needs it.
func arranged(parts []part, width float64, measure func(style, rune) float64, verbatim bool) []line {
	lines := []line{{}}
	// Sums of the same widths differ a little with their order.
	width += 0.01
	current := func() *line { return &lines[len(lines)-1] }
	// word gathers what no line break may separate, across styles.
	var word []part
	wordWidth := 0.0
	place := func() {
		if len(word) == 0 {
			return
		}
		if current().width+wordWidth > width && current().width > 0 && !verbatim {
			lines = append(lines, line{})
		}
		if current().width+wordWidth <= width {
			for _, p := range word {
				current().add(p)
			}
			word, wordWidth = nil, 0
			return
		}
		// Longer than a whole line: break it anywhere.
		for _, p := range word {
			var piece strings.Builder
			pieceWidth := 0.0
			flush := func() {
				if piece.Len() > 0 {
					current().add(part{piece.String(), p.style, pieceWidth})
					piece.Reset()
					pieceWidth = 0
				}
			}
			for _, r := range p.text {
				w := measure(p.style, r)
				if used := current().width + pieceWidth; used+w > width && used > 0 {
					flush()
					lines = append(lines, line{})
				}
				piece.WriteRune(r)
				pieceWidth += w
			}
			flush()
		}
		word, wordWidth = nil, 0
	}
	for _, p := range parts {
		if p.text == "\n" {
			place()
			lines = append(lines, line{})
			continue
		}
		if verbatim {
			word, wordWidth = append(word, p), wordWidth+p.width
			continue
		}
		for token := range strings.SplitAfterSeq(p.text, " ") {
			body, spaced := strings.CutSuffix(token, " ")
			if body != "" {
				w := 0.0
				for _, r := range body {
					w += measure(p.style, r)
				}
				word, wordWidth = append(word, part{body, p.style, w}), wordWidth+w
			}
			if !spaced {
				continue
			}
			place()
			if space := measure(p.style, ' '); current().width > 0 && current().width+space <= width {
				current().add(part{" ", p.style, space})
			}
		}
	}
	place()
	return lines
}

// alignment of a line inside its room.
type alignment string

func (a alignment) offset(room float64) float64 {
	switch a {
	case "right":
		return math.Max(room, 0)
	case "center":
		return math.Max(room/2, 0)
	}
	return 0
}

// inset moves pieces to the right by dx, and lets behind draw something first at the place of each.
func inset(pieces []piece, dx float64, behind func(x, y, height float64)) []piece {
	out := make([]piece, len(pieces))
	for i, p := range pieces {
		out[i] = p
		if p.draw == nil && behind == nil {
			continue
		}
		out[i].draw = func(x, y float64) {
			if behind != nil {
				behind(x, y, p.height)
			}
			if p.draw != nil {
				p.draw(x+dx, y)
			}
		}
	}
	return out
}

func heightOf(pieces []piece) float64 {
	sum := 0.0
	for _, p := range pieces {
		sum += p.height
	}
	return sum
}

// codeOf returns the code of a character as Unicode writes it.
func codeOf(r rune) string { return fmt.Sprintf("[%U]", r) }

// tabWidth is how many letters lie between two stops.
const tabWidth = 4

func expandTabs(text string) string {
	if !strings.Contains(text, "\t") {
		return text
	}
	var out strings.Builder
	column := 0
	for _, r := range text {
		if r != '\t' {
			out.WriteRune(r)
			column++
			continue
		}
		spaces := tabWidth - column%tabWidth
		out.WriteString(strings.Repeat(" ", spaces))
		column += spaces
	}
	return out.String()
}
