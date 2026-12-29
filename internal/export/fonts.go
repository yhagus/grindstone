package export

import (
	"fmt"
	"sync"
	"unicode"

	"codeberg.org/go-pdf/fpdf"
	"github.com/go-fonts/dejavu/dejavusans"
	"github.com/go-fonts/dejavu/dejavusansbold"
	"github.com/go-fonts/dejavu/dejavusansboldoblique"
	"github.com/go-fonts/dejavu/dejavusansmono"
	"github.com/go-fonts/dejavu/dejavusansmonobold"
	"github.com/go-fonts/dejavu/dejavusansoblique"
	"golang.org/x/image/font/sfnt"
)

// The families of DejaVu that the files use. It has Latin, Greek, Cyrillic, Armenian, Georgian and many
// symbols. LICENSE-DejaVu beside this file has its license.
const (
	sans = "sans"
	mono = "mono"
)

// face is a font in one weight and slope.
type face struct{ family, style string }

var faces = map[face][]byte{
	{sans, ""}: dejavusans.TTF, {sans, "B"}: dejavusansbold.TTF, {sans, "I"}: dejavusansoblique.TTF, {sans, "BI"}: dejavusansboldoblique.TTF,
	{mono, ""}: dejavusansmono.TTF, {mono, "B"}: dejavusansmonobold.TTF,
}

// glyphs tells which characters each face has. Reading them once is enough for all exports.
var glyphs = sync.OnceValues(func() (map[face]*sfnt.Font, error) {
	parsed := map[face]*sfnt.Font{}
	for f, data := range faces {
		font, err := sfnt.Parse(data)
		if err != nil {
			return nil, fmt.Errorf("read font %s%s: %w", f.family, f.style, err)
		}
		parsed[f] = font
	}
	return parsed, nil
})

// fontSet measures text and chooses the faces for one document.
type fontSet struct {
	pdf    *fpdf.Fpdf
	parsed map[face]*sfnt.Font
	buffer sfnt.Buffer
	has    map[face]map[rune]bool
	// widths are in thousandths of the size of the font.
	widths map[face]map[rune]float64
}

func newFontSet(pdf *fpdf.Fpdf) (*fontSet, error) {
	parsed, err := glyphs()
	if err != nil {
		return nil, err
	}
	return &fontSet{pdf: pdf, parsed: parsed, has: map[face]map[rune]bool{}, widths: map[face]map[rune]float64{}}, nil
}

// use selects a face, which becomes a part of the document the first time.
func (s *fontSet) use(f face, size float64) {
	if s.widths[f] == nil {
		s.pdf.AddUTF8FontFromBytes(f.family, f.style, faces[f])
		s.widths[f] = map[rune]float64{}
	}
	s.pdf.SetFont(f.family, f.style, size)
}

// covers reports whether the face can show r.
func (s *fontSet) covers(f face, r rune) bool {
	known, asked := s.has[f][r]
	if asked {
		return known
	}
	// The document holds characters of 16 bits, and joins and turns no letters as these scripts need it.
	if r <= 0xFFFF && !unicode.In(r, unicode.Arabic, unicode.Hebrew, unicode.Nko, unicode.Lao) {
		index, err := s.parsed[f].GlyphIndex(&s.buffer, r)
		known = err == nil && index != 0
	}
	if s.has[f] == nil {
		s.has[f] = map[rune]bool{}
	}
	s.has[f][r] = known
	return known
}

// faceFor returns the face nearest to f that can show r.
func (s *fontSet) faceFor(f face, r rune) (_ face, found bool) {
	for _, candidate := range []face{f, {f.family, ""}, {sans, f.style}, {sans, ""}} {
		if s.covers(candidate, r) {
			return candidate, true
		}
	}
	return f, false
}

// width returns the width of r in points.
func (s *fontSet) width(f face, size float64, r rune) float64 {
	width, known := s.widths[f][r]
	if !known {
		s.use(f, size)
		width = float64(s.pdf.GetStringSymbolWidth(string(r)))
		s.widths[f][r] = width
	}
	return width * size / 1000
}
