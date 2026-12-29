package timesheet

import (
	"bytes"
	"compress/gzip"
	"context"
	_ "embed" // The fonts are files.
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"

	"codeberg.org/go-pdf/fpdf"
	"golang.org/x/image/font/sfnt"
)

// The fonts of the PDF files, whose licenses lie beside them. DejaVu Sans has the letters of
// most of Europe and the Middle East, and Unifont every other character below U+10000.
var (
	//go:embed fonts/DejaVuSans.ttf.gz
	mainFont []byte
	//go:embed fonts/Unifont.ttf.gz
	restFont []byte
)

// Millimetres on a page of A4 across, and points for the letters.
const (
	pageMargin   = 12.0
	lineHeight   = 4.6
	cellPadding  = 1.2
	footerHeight = 8.0
	titleSize    = 15.0
	headingSize  = 11.0
	textSize     = 8.0
)

// replacement stands for a character that neither font has.
const replacement = unicode.ReplacementChar

// renderPDF writes the facts and then each table, whose header repeats on every page. A text that
// is too long for its column goes on in the next line.
func renderPDF(ctx context.Context, l layout) ([]byte, error) {
	p := &page{Fpdf: fpdf.New("L", "mm", "A4", "")}
	p.SetCreationDate(l.at)
	p.SetModificationDate(l.at)
	p.SetTitle(l.title, true)
	p.SetMargins(pageMargin, pageMargin, pageMargin)
	p.SetCellMargin(0)
	p.SetAutoPageBreak(false, 0)
	p.SetFillColor(235, 235, 235)
	p.SetDrawColor(200, 200, 200)
	if err := p.addFont(mainFont); err != nil {
		return nil, err
	}
	if err := p.useRest(l); err != nil {
		return nil, err
	}
	p.SetFooterFunc(func() {
		p.SetY(-footerHeight)
		p.line(p.lineOf(fmt.Sprintf("%s · %d", l.at.Format(momentLayout), p.PageNo()), textSize), textSize, lineHeight)
	})
	p.AddPage()
	p.line(p.lineOf(l.title, titleSize), titleSize, 9)
	p.Ln(10)
	for _, fact := range l.facts {
		p.row([]float64{45, p.textWidth() - 45}, []cell{{text: fact[0]}, {text: fact[1]}}, false)
	}
	for _, t := range l.tables {
		if err := p.table(ctx, t); err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	err := p.Output(&out)
	return out.Bytes(), err
}

// page writes text with several fonts, which fpdf does not do.
type page struct {
	*fpdf.Fpdf
	fonts []*font
}

// font is an embedded font, which fpdf knows under name.
type font struct {
	name  string
	shape *sfnt.Font
	// widths holds the width of each character that was used, in the size 1.
	widths map[rune]float64
}

func (p *page) addFont(compressed []byte) error {
	r, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return err
	}
	ttf, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	shape, err := sfnt.Parse(ttf)
	if err != nil {
		return err
	}
	f := &font{name: fmt.Sprintf("font%d", len(p.fonts)), shape: shape, widths: map[rune]float64{}}
	p.AddUTF8FontFromBytes(f.name, "", ttf)
	p.fonts = append(p.fonts, f)
	return p.Error()
}

// useRest adds the font for the rest of the characters when l has one of them. Most reports have none, and it
// is large.
func (p *page) useRest(l layout) error {
	lacks := func(s string) bool {
		return strings.ContainsFunc(s, func(r rune) bool { return !p.fonts[0].has(r) })
	}
	for _, fact := range l.facts {
		if lacks(fact[1]) {
			return p.addFont(restFont)
		}
	}
	for _, t := range l.tables {
		for _, row := range t.rows {
			if slices.ContainsFunc(row, func(c cell) bool { return lacks(c.text) }) {
				return p.addFont(restFont)
			}
		}
	}
	return nil
}

func (f *font) has(r rune) bool {
	if r > 0xffff {
		return false // fpdf cannot write it.
	}
	if _, known := f.widths[r]; known {
		return true
	}
	glyph, err := f.shape.GlyphIndex(nil, r)
	return err == nil && glyph != 0
}

// glyph is a character with the font that has it and its width in the size 1.
type glyph struct {
	char  rune
	font  *font
	width float64
}

func (p *page) glyph(r rune) glyph {
	i := slices.IndexFunc(p.fonts, func(f *font) bool { return f.has(r) })
	if i < 0 {
		r, i = replacement, 0
	}
	f := p.fonts[i]
	width, known := f.widths[r]
	if !known {
		p.SetFont(f.name, "", 1)
		width = p.GetStringWidth(string(r))
		f.widths[r] = width
	}
	return glyph{r, f, width}
}

// lineOf returns s as one line.
func (p *page) lineOf(s string, size float64) []glyph {
	return slices.Concat(p.lines(s, size, 1000)...)
}

// lines breaks s after a space where it can, so that no line is wider than width.
func (p *page) lines(s string, size, width float64) [][]glyph {
	var lines [][]glyph
	var line []glyph
	taken, space := 0.0, -1
	for _, r := range s {
		if unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Variation_Selector, r) {
			continue // It has no shape of its own.
		}
		g := p.glyph(r)
		if taken+g.width*size > width && len(line) > 0 {
			end := len(line)
			if space >= 0 {
				end = space + 1
			}
			lines = append(lines, line[:end:end])
			line = slices.Clone(line[end:])
			taken, space = widthOf(line, size), -1
		}
		if r == ' ' {
			space = len(line)
		}
		line = append(line, g)
		taken += g.width * size
	}
	return append(lines, line)
}

func widthOf(line []glyph, size float64) float64 {
	width := 0.0
	for _, g := range line {
		width += g.width * size
	}
	return width
}

// line writes the line at the present place.
func (p *page) line(line []glyph, size, height float64) {
	line = visual(line)
	for start := 0; start < len(line); {
		end := start + 1
		for end < len(line) && line[end].font == line[start].font {
			end++
		}
		run := line[start:end]
		chars := make([]rune, len(run))
		for i, g := range run {
			chars[i] = g.char
		}
		p.SetFont(run[0].font.name, "", size)
		p.CellFormat(widthOf(run, size), height, string(chars), "", 0, "L", false, 0, "")
		start = end
	}
}

// textWidth is the width between the margins.
func (p *page) textWidth() float64 {
	width, _ := p.GetPageSize()
	return width - 2*pageMargin
}

// fits reports whether height is left above the footer.
func (p *page) fits(height float64) bool {
	_, page := p.GetPageSize()
	return p.GetY()+height <= page-pageMargin-footerHeight
}

func (p *page) table(ctx context.Context, t table) error {
	all := 0.0
	for _, c := range t.columns {
		all += c.width
	}
	// A table with few columns does not stretch over the page.
	scale := min(p.textWidth()/all, 3)
	widths, header := make([]float64, len(t.columns)), make([]cell, len(t.columns))
	for i, c := range t.columns {
		widths[i], header[i] = c.width*scale, cell{text: c.name}
	}
	// Leave no heading alone at the end of a page.
	if !p.fits(8 * lineHeight) {
		p.AddPage()
	} else {
		p.Ln(lineHeight)
	}
	p.line(p.lineOf(t.title, headingSize), headingSize, 7)
	p.Ln(7)
	p.row(widths, header, true)
	for i, row := range t.rows {
		if i%ctxRows == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		cells, height := p.broken(widths, row)
		if !p.fits(height) {
			p.AddPage()
			p.row(widths, header, true)
		}
		p.place(widths, row, cells, height, false)
	}
	return p.Error()
}

// written returns the text of c in a PDF.
func (c cell) written() string {
	if c.isHours {
		return fmt.Sprintf("%.2f", c.hours())
	}
	return c.text
}

// broken returns the lines of each cell and the height that a row needs for them.
func (p *page) broken(widths []float64, row []cell) (cells [][][]glyph, height float64) {
	cells, lines := make([][][]glyph, len(row)), 1
	for i, c := range row {
		cells[i] = p.lines(c.written(), textSize, widths[i]-2*cellPadding)
		lines = max(lines, len(cells[i]))
	}
	return cells, float64(lines)*lineHeight + cellPadding
}

// row writes the cells and goes to the next row.
func (p *page) row(widths []float64, row []cell, header bool) {
	cells, height := p.broken(widths, row)
	p.place(widths, row, cells, height, header)
}

// place writes a row of the height, whose cells have the lines, and goes to the next one. Hours
// stand on the right.
func (p *page) place(widths []float64, row []cell, cells [][][]glyph, height float64, header bool) {
	x, y, style := pageMargin, p.GetY(), "D"
	if header {
		style = "FD"
	}
	for i, c := range row {
		p.Rect(x, y, widths[i], height, style)
		for n, line := range cells[i] {
			left := x + cellPadding
			if c.isHours {
				left = x + widths[i] - cellPadding - widthOf(line, textSize)
			}
			p.SetXY(left, y+cellPadding/2+float64(n)*lineHeight)
			p.line(line, textSize, lineHeight)
		}
		x += widths[i]
	}
	p.SetXY(pageMargin, y+height)
}
