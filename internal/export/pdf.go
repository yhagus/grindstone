package export

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"strconv"
	"time"
	"unicode/utf16"

	"codeberg.org/go-pdf/fpdf"

	"grindstone/internal/biz"
)

// PDF writes pages for paper of the size A4, with text that can be selected and searched.
type PDF struct {
	// WebAppURL is where links to the application lead, without a slash at its end.
	WebAppURL string
	// MaxImagePixels limits what one image can take in memory. One with more is named instead of shown.
	MaxImagePixels int64
}

// The sheet, in millimeters.
const (
	sheetWidth, sheetHeight = 210.0, 297.0
	margin                  = 20.0
	textWidth               = sheetWidth - 2*margin
	textHeight              = sheetHeight - 2*margin
	blockGap                = 2.6
	cellPadding             = 1.6
	// minTextWidth is the narrowest room for text. What would be narrower is arranged another way.
	minTextWidth = 14.0
)

// drawing arranges the blocks of one page.
type drawing struct {
	page
	// ctx is that of the one Render for which this exists.
	ctx       context.Context
	pdf       *fpdf.Fpdf
	fonts     *fontSet
	maxPixels int64
	pictures  map[string]picture
	// lacksGlyphs is set once a character had to be written as its code.
	lacksGlyphs bool
}

// Render implements biz.PageRenderer.
func (f PDF) Render(ctx context.Context, e biz.PageExport, w io.Writer) error {
	pdf := fpdf.New("P", "mm", "A4", "")
	fonts, err := newFontSet(pdf)
	if err != nil {
		return err
	}
	d := &drawing{page: newPage(e, f.WebAppURL), ctx: ctx, pdf: pdf, fonts: fonts, maxPixels: f.MaxImagePixels, pictures: map[string]picture{}}
	content, err := d.blocks(e.Content.Content, room{width: textWidth, height: textHeight})
	if err != nil {
		return err
	}
	title := d.text([]run{{text: singleLine(e.Title), bold: true}}, 20, room{width: textWidth})
	content = append(append(title, piece{height: 2 * blockGap}), content...)
	if d.lacksGlyphs {
		note := d.lines(d.shown(d.missingGlyphs, style{face: face{sans, "I"}, size: codeSize, color: faint}), codeSize, room{width: textWidth}, false)
		content = append(append(note, piece{height: 2 * blockGap}), content...)
	}
	pdf.SetTitle(textString(e.Title), false)
	pdf.SetCreationDate(time.Now().UTC())
	pdf.SetAutoPageBreak(false, 0)
	pdf.SetMargins(0, 0, 0)
	if err := d.fill(paginated(content)); err != nil {
		return err
	}
	if err := pdf.Output(w); err != nil {
		return fmt.Errorf("write PDF: %w", err)
	}
	return nil
}

// textString encodes text for the properties of the document, for which the library knows only characters of
// 16 bits.
func textString(text string) string {
	encoded := []byte{0xFE, 0xFF}
	for _, unit := range utf16.Encode([]rune(text)) {
		encoded = binary.BigEndian.AppendUint16(encoded, unit)
	}
	return string(encoded)
}

// paginated puts pieces on sheets.
func paginated(pieces []piece) [][]piece {
	sheets := [][]piece{nil}
	left := textHeight
	for i, p := range pieces {
		needed := p.height
		for j := i; pieces[j].leads && j+1 < len(pieces); j++ {
			needed += pieces[j+1].height
		}
		if needed > left && needed <= textHeight || p.height > left {
			sheets, left = append(sheets, nil), textHeight
		}
		last := len(sheets) - 1
		if p.draw == nil && len(sheets[last]) == 0 {
			continue
		}
		sheets[last] = append(sheets[last], p)
		left -= p.height
	}
	if last := len(sheets) - 1; last > 0 && len(sheets[last]) == 0 {
		sheets = sheets[:last]
	}
	return sheets
}

func (d *drawing) fill(sheets [][]piece) error {
	for i, pieces := range sheets {
		if err := d.ctx.Err(); err != nil {
			return err
		}
		d.pdf.AddPage()
		y := margin
		for _, p := range pieces {
			if p.draw != nil {
				p.draw(margin, y)
			}
			y += p.height
		}
		number := d.lines(d.shown(strconv.Itoa(i+1)+" / "+strconv.Itoa(len(sheets)), style{face: face{sans, ""}, size: 8, color: faint}), 8, room{width: textWidth, align: "center"}, false)
		number[0].draw(margin, sheetHeight-margin*0.7)
	}
	return nil
}

// room is where blocks go. Every piece stays below its height.
type room struct {
	width, height float64
	align         alignment
	// header makes all text bold.
	header bool
}

// narrowed returns the room without dx at its side, and false when too little would be left.
func (r room) narrowed(dx float64) (room, bool) {
	r.width -= dx
	return r, r.width >= minTextWidth
}

func (d *drawing) styleOf(r run, size float64) style {
	s := style{face: face{family: sans}, size: size, color: ink, underline: r.underline, strike: r.strike, link: r.link}
	if r.bold {
		s.face.style += "B"
	}
	if r.code {
		s.face.family, s.size, s.shaded = mono, size*0.92, true
	} else if r.italic {
		s.face.style += "I"
	}
	if r.link != "" {
		s.color, s.underline = linkBlue, true
	}
	return s
}

// text returns runs as lines, or nothing when they show nothing.
func (d *drawing) text(runs []run, size float64, in room) []piece {
	var parts []part
	empty := true
	for _, r := range runs {
		if r.lineBreak {
			parts = append(parts, part{text: "\n"})
			continue
		}
		r.bold = r.bold || in.header
		shown := d.shown(r.text, d.styleOf(r, size))
		empty = empty && len(shown) == 0
		parts = append(parts, shown...)
	}
	if empty {
		return nil
	}
	return d.lines(parts, size, in, false)
}

// lines breaks parts and returns a piece for each line. size is that of the largest text.
func (d *drawing) lines(parts []part, size float64, in room, verbatim bool) []piece {
	measure := func(s style, r rune) float64 { return d.fonts.width(s.face, s.size, r) / pointsPerMillimeter }
	var out []piece
	for _, l := range arranged(parts, in.width, measure, verbatim) {
		out = append(out, piece{height: lineHeight(size), draw: func(x, y float64) {
			x += in.align.offset(in.width - l.width)
			// The letters stand in the middle of the height of the line.
			baseline := y + lineHeight(size)*0.5 + size*0.36/pointsPerMillimeter
			for _, p := range l.parts {
				d.put(p, x, y, baseline, lineHeight(size))
				x += p.width
			}
		}})
	}
	return out
}

func (d *drawing) put(p part, x, y, baseline, height float64) {
	if p.style.shaded {
		d.rectangle(x, y+height*0.1, p.width, height*0.8, codeShade)
	}
	d.fonts.use(p.style.face, p.style.size)
	d.pdf.SetTextColor(p.style.color.r, p.style.color.g, p.style.color.b)
	d.pdf.Text(x, baseline, p.text)
	thickness := p.style.size * 0.05 / pointsPerMillimeter
	if p.style.underline {
		d.rectangle(x, baseline+2*thickness, p.width, thickness, p.style.color)
	}
	if p.style.strike {
		d.rectangle(x, baseline-p.style.size*0.27/pointsPerMillimeter, p.width, thickness, p.style.color)
	}
	if p.style.link != "" {
		d.pdf.LinkString(x, y, p.width, height, p.style.link)
	}
}

func (d *drawing) rectangle(x, y, width, height float64, c tint) {
	d.pdf.SetFillColor(c.r, c.g, c.b)
	d.pdf.Rect(x, y, width, height, "F")
}

// gapAfter returns the room below pieces. Below a heading it leads to what follows, like the heading.
func gapAfter(pieces []piece, height float64) piece {
	return piece{height: height, leads: len(pieces) > 0 && pieces[len(pieces)-1].leads}
}

// blocks returns blocks with a gap between two.
func (d *drawing) blocks(nodes []biz.PageNode, in room) ([]piece, error) {
	var out []piece
	for _, n := range nodes {
		pieces, err := d.block(n, in)
		if err != nil {
			return nil, err
		}
		if len(pieces) == 0 {
			continue
		}
		if len(out) > 0 {
			out = append(out, gapAfter(out, blockGap))
		}
		out = append(out, pieces...)
	}
	return out, nil
}

// headingSizes are for the levels from 1 to 6.
var headingSizes = [...]float64{17, 14.5, 12.5, 11.5, 10.5, 10}

func (d *drawing) block(n biz.PageNode, in room) ([]piece, error) {
	if err := d.ctx.Err(); err != nil {
		return nil, err
	}
	switch n.Type {
	case "paragraph":
		return d.text(d.runs(n.Content), bodySize, in), nil
	case "heading":
		in.header = true
		lines := d.text(d.runs(n.Content), headingSizes[min(max(number(n, "level", 1), 1), len(headingSizes))-1], in)
		for i := range lines {
			lines[i].leads = true
		}
		if len(lines) > 0 {
			// The gap after the heading belongs to it, or the two could part there.
			lines[len(lines)-1].height += blockGap / 2
		}
		return lines, nil
	case "blockquote":
		return d.beside(n.Content, in, ruleGray, nil)
	case "callout":
		return d.callout(n, in)
	case "bulletList", "orderedList", "taskList":
		return d.list(n, in)
	case "codeBlock":
		return d.code(source(n), in), nil
	case "diagram":
		caption := d.text([]run{{text: d.diagram + ":", italic: true}}, codeSize, in)
		return append(caption, d.code(source(n), in)...), nil
	case "horizontalRule":
		return []piece{{height: 3, draw: func(x, y float64) { d.rectangle(x, y+1.4, in.width, 0.25, ruleGray) }}}, nil
	case "details":
		return d.blocks(n.Content, in)
	case "detailsSummary":
		return d.text(summary(d.runs(n.Content)), bodySize, in), nil
	case "detailsContent":
		return d.beside(n.Content, in, codeShade, nil)
	case "table":
		return d.table(n, in)
	case "image":
		return d.shownImage(n, in), nil
	case "video", "file":
		return d.text(d.named(n, ""), bodySize, in), nil
	}
	return nil, nil
}

// beside returns blocks to the right of a bar, on shade unless that is nil.
func (d *drawing) beside(nodes []biz.PageNode, in room, bar tint, shade *tint) ([]piece, error) {
	const dx = 4.5
	inner, fits := in.narrowed(dx)
	if !fits {
		return d.blocks(nodes, in)
	}
	pieces, err := d.blocks(nodes, inner)
	return inset(pieces, dx, func(x, y, height float64) {
		if shade != nil {
			d.rectangle(x, y, in.width, height, *shade)
		}
		d.rectangle(x, y, 0.9, height, bar)
	}), err
}

// calloutColors are the bar and the background of each kind.
var calloutColors = map[string][2]tint{
	"info": {{37, 99, 235}, {239, 246, 255}}, "success": {{22, 163, 74}, {240, 253, 244}},
	"warning": {{217, 119, 6}, {255, 251, 235}}, "danger": {{220, 38, 38}, {254, 242, 242}},
}

func (d *drawing) callout(n biz.PageNode, in room) ([]piece, error) {
	kind := text(n, "kind")
	if _, known := calloutColors[kind]; !known {
		kind = "info"
	}
	colors := calloutColors[kind]
	label := biz.PageNode{Type: "paragraph", Content: []biz.PageNode{{Type: "text", Text: d.callouts[kind], Marks: []biz.PageMark{{Type: "bold"}}}}}
	return d.beside(append([]biz.PageNode{label}, n.Content...), in, colors[0], &colors[1])
}

func (d *drawing) list(n biz.PageNode, in room) ([]piece, error) {
	var out []piece
	for i, item := range n.Content {
		sign := "•"
		switch {
		case n.Type == "orderedList":
			sign = strconv.Itoa(number(n, "start", 1)+i) + "."
		case n.Type == "taskList" && checked(item):
			sign = "☑"
		case n.Type == "taskList":
			sign = "☐"
		}
		if i > 0 {
			out = append(out, gapAfter(out, blockGap/3))
		}
		signs := d.shown(sign+" ", d.styleOf(run{}, bodySize))
		dx := 6.0
		if width := widthOf(signs); width > dx {
			dx = width
		}
		inner, fits := in.narrowed(dx)
		if !fits {
			// The sign goes above the item.
			dx, inner = 0, in
		}
		pieces, err := d.blocks(item.Content, inner)
		if err != nil {
			return nil, err
		}
		marker := d.lines(signs, bodySize, room{width: max(in.width, dx)}, false)
		if !fits || len(pieces) == 0 {
			out = append(append(out, marker...), pieces...)
			continue
		}
		pieces = inset(pieces, dx, nil)
		content := pieces[0]
		pieces[0].draw = func(x, y float64) {
			marker[0].draw(x, y)
			content.draw(x, y)
		}
		out = append(out, pieces...)
	}
	return out, nil
}

func widthOf(parts []part) float64 {
	sum := 0.0
	for _, p := range parts {
		sum += p.width
	}
	return sum
}

// code returns lines with their spaces on a shade.
func (d *drawing) code(source []string, in room) []piece {
	const padding = 2.0
	inner, fits := in.narrowed(2 * padding)
	if !fits {
		inner = in
	}
	var out []piece
	for _, text := range source {
		// The width of a tab varies between programs. Four spaces are common.
		text = expandTabs(text)
		parts := d.shown(text, style{face: face{mono, ""}, size: codeSize, color: ink})
		out = append(out, d.lines(parts, codeSize, inner, true)...)
	}
	return inset(out, (in.width-inner.width)/2, func(x, y, height float64) { d.rectangle(x, y, in.width, height, codeShade) })
}
