package timesheet

import (
	"bytes"
	"context"
	"fmt"

	"github.com/xuri/excelize/v2"
)

// ctxRows is how many rows are written between two looks at the context.
const ctxRows = 1000

// renderXLSX writes the facts and each table to a sheet of its own. A text is a text there and
// never a formula, and hours are numbers.
func renderXLSX(ctx context.Context, l layout) (_ []byte, err error) {
	f := excelize.NewFile()
	defer func() {
		if closed := f.Close(); err == nil {
			err = closed
		}
	}()
	bold, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return nil, err
	}
	number, err := f.NewStyle(&excelize.Style{CustomNumFmt: new("0.00##")})
	if err != nil {
		return nil, err
	}
	if err := f.SetSheetName(f.GetSheetName(0), l.title); err != nil {
		return nil, err
	}
	facts := make([][]any, len(l.facts))
	for i, fact := range l.facts {
		facts[i] = []any{excelize.Cell{StyleID: bold, Value: fact[0]}, fact[1]}
	}
	if err := writeSheet(ctx, f, l.title, []float64{24, 40}, facts); err != nil {
		return nil, err
	}
	for _, t := range l.tables {
		if _, err := f.NewSheet(t.title); err != nil {
			return nil, err
		}
		widths, header := make([]float64, len(t.columns)), make([]any, len(t.columns))
		for i, c := range t.columns {
			widths[i], header[i] = c.width+4, excelize.Cell{StyleID: bold, Value: c.name}
		}
		rows := make([][]any, 0, len(t.rows)+1)
		rows = append(rows, header)
		for _, row := range t.rows {
			values := make([]any, len(row))
			for i, c := range row {
				if c.isHours {
					values[i] = excelize.Cell{StyleID: number, Value: c.hours()}
				} else if c.number != nil {
					values[i] = *c.number
				} else {
					values[i] = c.text
				}
			}
			rows = append(rows, values)
		}
		if err := writeSheet(ctx, f, t.title, widths, rows); err != nil {
			return nil, err
		}
	}
	var out bytes.Buffer
	if err := f.Write(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func writeSheet(ctx context.Context, f *excelize.File, name string, widths []float64, rows [][]any) error {
	w, err := f.NewStreamWriter(name)
	if err != nil {
		return err
	}
	for i, width := range widths {
		if err := w.SetColWidth(i+1, i+1, width); err != nil {
			return err
		}
	}
	for i, row := range rows {
		if i%ctxRows == 0 && ctx.Err() != nil {
			return ctx.Err()
		}
		if err := w.SetRow(fmt.Sprintf("A%d", i+1), row); err != nil {
			return err
		}
	}
	return w.Flush()
}
