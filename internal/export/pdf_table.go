package export

import (
	"strconv"

	"grindstone/internal/biz"
)

// table returns a table with its rules. One with more columns than have room goes below each other, cell by
// cell.
func (d *drawing) table(n biz.PageNode, in room) ([]piece, error) {
	grid := arrange(n)
	if grid.columns == 0 {
		return nil, nil
	}
	if float64(grid.columns)*(minTextWidth+2*cellPadding) > in.width {
		return d.stacked(grid, in)
	}
	cells, err := d.cells(grid, d.columnEdges(grid, in.width), in)
	if err != nil {
		return nil, err
	}
	var out []piece
	for from := 0; from < grid.rows; {
		// Rows that a merged cell connects stay together.
		to := from + 1
		for _, c := range cells {
			if c.row < to && c.row+c.rowSpan > to {
				to = c.row + c.rowSpan
			}
		}
		out = append(out, d.band(cells, from, to, in.height)...)
		for len(cells) > 0 && cells[0].row < to {
			cells = cells[1:]
		}
		from = to
	}
	return out, nil
}

func (d *drawing) stacked(grid tableGrid, in room) ([]piece, error) {
	var out []piece
	for _, c := range grid.cells {
		if len(out) > 0 {
			out = append(out, piece{height: blockGap / 2})
		}
		place := d.row + " " + strconv.Itoa(c.row+1) + ", " + d.column + " " + strconv.Itoa(c.column+1)
		label := d.lines(d.shown(place, style{face: face{sans, ""}, size: 8, color: faint}), 8, in, false)
		for i := range label {
			label[i].leads = true
		}
		content, err := d.blocks(c.node.Content, room{width: in.width, height: in.height, header: c.header()})
		if err != nil {
			return nil, err
		}
		out = append(append(out, label...), content...)
	}
	return out, nil
}

// laidCell is a cell with its content.
type laidCell struct {
	tableCell
	// x and width include the padding.
	x, width float64
	pieces   []piece
}

// cells arranges the content of all cells between the edges of their columns.
func (d *drawing) cells(grid tableGrid, edges []float64, in room) ([]laidCell, error) {
	out := make([]laidCell, len(grid.cells))
	for i, c := range grid.cells {
		x := edges[c.column]
		width := edges[c.column+c.colSpan] - x
		pieces, err := d.blocks(c.node.Content, room{width: width - 2*cellPadding, height: in.height - 2*cellPadding,
			align: alignment(text(c.node, "align")), header: c.header()})
		if err != nil {
			return nil, err
		}
		out[i] = laidCell{c, x, width, pieces}
	}
	return out, nil
}

// columnEdges returns where each column begins, and the end of the last. A column gets room as its texts need
// it, but at least minTextWidth.
func (d *drawing) columnEdges(grid tableGrid, width float64) []float64 {
	const (
		narrowest = minTextWidth + 2*cellPadding
		// widest keeps one long text from squeezing the others.
		widest = 80.0
		// sampled is enough of a text to tell that it is long.
		sampled = 100
	)
	wanted := make([]float64, grid.columns)
	for i := range wanted {
		wanted[i] = narrowest
	}
	for _, c := range grid.cells {
		if c.colSpan > 1 {
			continue
		}
		lineWidth, letters := 0.0, 0
		for _, r := range c.node.PlainText() {
			if letters++; letters > sampled {
				break
			}
			if r == '\n' {
				lineWidth = 0
				continue
			}
			lineWidth += d.fonts.width(face{sans, "B"}, bodySize, r) / pointsPerMillimeter
			wanted[c.column] = max(wanted[c.column], min(lineWidth+2*cellPadding, widest))
		}
	}
	sum := 0.0
	for _, w := range wanted {
		sum += w - narrowest
	}
	// The narrowest widths fit always. What is left goes to the columns in proportion to what they want.
	spare := width - narrowest*float64(grid.columns)
	edges := make([]float64, grid.columns+1)
	for i, w := range wanted {
		share := 1 / float64(grid.columns)
		if sum > 0 {
			share = (w - narrowest) / sum
		}
		edges[i+1] = edges[i] + narrowest + spare*share
	}
	return edges
}

// band returns the rows from from until before to. It is one piece when it fits in the height of a page.
// Otherwise its rows are cut where their text allows it.
func (d *drawing) band(cells []laidCell, from, to int, height float64) []piece {
	heights := make([]float64, to-from)
	for i := range heights {
		heights[i] = lineHeight(bodySize) + 2*cellPadding
	}
	needs := func(c laidCell) float64 { return heightOf(c.pieces) + 2*cellPadding }
	var band []laidCell
	for _, c := range cells {
		if c.row >= to {
			break
		}
		band = append(band, c)
		if c.rowSpan == 1 {
			heights[c.row-from] = max(heights[c.row-from], needs(c))
		}
	}
	for _, c := range band {
		if c.rowSpan == 1 {
			continue
		}
		covered := heights[c.row-from : c.row-from+c.rowSpan]
		if missing := needs(c) - sum(covered); missing > 0 {
			covered[len(covered)-1] += missing
		}
	}
	if total := sum(heights); total <= height {
		return []piece{{height: total, draw: func(x, y float64) {
			for _, c := range band {
				top := y + sum(heights[:c.row-from])
				d.cell(c, c.pieces, x, top, sum(heights[c.row-from:c.row-from+c.rowSpan]))
			}
		}}}
	}
	var out []piece
	for row := from; row < to; row++ {
		out = append(out, d.cutRow(band, row, height)...)
	}
	return out
}

// cutRow returns a row in slices no higher than height. A merged cell has all its text in its first row, and
// goes on empty in the others.
func (d *drawing) cutRow(band []laidCell, row int, height float64) []piece {
	var left []laidCell
	for _, c := range band {
		if c.row <= row && row < c.row+c.rowSpan {
			if c.row < row {
				c.pieces = nil
			}
			left = append(left, c)
		}
	}
	var out []piece
	for {
		slice := make([]laidCell, len(left))
		highest := lineHeight(bodySize)
		more := false
		for i, c := range left {
			taken, used := 0, 0.0
			for taken < len(c.pieces) && (taken == 0 || used+c.pieces[taken].height <= height-2*cellPadding) {
				used += c.pieces[taken].height
				taken++
			}
			slice[i] = c
			slice[i].pieces, left[i].pieces = c.pieces[:taken], c.pieces[taken:]
			highest = max(highest, used)
			more = more || len(left[i].pieces) > 0
		}
		highest += 2 * cellPadding
		out = append(out, piece{height: highest, draw: func(x, y float64) {
			for _, c := range slice {
				d.cell(c, c.pieces, x, y, highest)
			}
		}})
		if !more {
			return out
		}
	}
}

// cell draws the background, the rules and the content of a cell.
func (d *drawing) cell(c laidCell, pieces []piece, x, y, height float64) {
	x += c.x
	if c.header() {
		d.rectangle(x, y, c.width, height, codeShade)
	}
	d.pdf.SetDrawColor(ruleGray.r, ruleGray.g, ruleGray.b)
	d.pdf.SetLineWidth(0.2)
	d.pdf.Rect(x, y, c.width, height, "D")
	top := y + cellPadding
	for _, p := range pieces {
		if p.draw != nil {
			p.draw(x+cellPadding, top)
		}
		top += p.height
	}
}

func sum(values []float64) float64 {
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total
}
