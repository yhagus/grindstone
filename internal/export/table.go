package export

import "grindstone/internal/biz"

// maxSpannedColumns is the limit of HTML. A cell beyond it covers a single column.
const maxSpannedColumns = 1000

// tableCell is a cell at its place, with what it covers inside the table.
type tableCell struct {
	node             biz.PageNode
	row, column      int
	rowSpan, colSpan int
}

func (c tableCell) header() bool { return c.node.Type == "tableHeader" }

// tableGrid is a table whose cells have places, as a browser arranges them.
type tableGrid struct {
	// cells are in the order of the content.
	cells         []tableCell
	rows, columns int
}

// arrange returns the grid of a table. Merged cells that reach over the end are cut, and a column in which
// no cell begins is left out.
func arrange(table biz.PageNode) tableGrid {
	grid := tableGrid{rows: len(table.Content)}
	// covered has the number of rows, from the present one, that a cell above takes in each column.
	var covered []int
	for r, row := range table.Content {
		column := 0
		for _, node := range row.Content {
			for column < len(covered) && covered[column] > 0 {
				column++
			}
			span := number(node, "colspan", 1)
			if column+span > maxSpannedColumns {
				span = 1
			}
			cell := tableCell{node: node, row: r, column: column, rowSpan: min(number(node, "rowspan", 1), grid.rows-r)}
			for cell.colSpan < span && (column >= len(covered) || covered[column] == 0) {
				if column == len(covered) {
					covered = append(covered, 0)
				}
				covered[column] = cell.rowSpan
				cell.colSpan++
				column++
			}
			grid.cells = append(grid.cells, cell)
		}
		for i := range covered {
			covered[i] = max(covered[i]-1, 0)
		}
	}
	grid.dropEmptyColumns(len(covered))
	return grid
}

func (g *tableGrid) dropEmptyColumns(columns int) {
	begins := make([]bool, columns)
	for _, c := range g.cells {
		begins[c.column] = true
	}
	// kept counts the columns that stay before each.
	kept := make([]int, columns+1)
	for i, used := range begins {
		kept[i+1] = kept[i]
		if used {
			kept[i+1]++
		}
	}
	for i, c := range g.cells {
		g.cells[i].column, g.cells[i].colSpan = kept[c.column], kept[c.column+c.colSpan]-kept[c.column]
	}
	g.columns = kept[columns]
}
