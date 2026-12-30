package timesheet

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"maps"
	"slices"

	"github.com/xuri/excelize/v2"
)

// Records writes a flat file with stable column names. A column with no visible
// values on any row is absent. A CSV uses the same defenses as a timesheet.
func (Renderer) Records(ctx context.Context, format string, columns []string, rows []map[string]any) ([]byte, error) {
	if format == "json" {
		return json.Marshal(rows)
	}
	known := map[string]bool{}
	for _, row := range rows {
		for name := range row {
			known[name] = true
		}
	}
	for _, name := range columns {
		delete(known, name)
	}
	columns = append(columns, slices.Sorted(maps.Keys(known))...)
	if format == "csv" {
		var out bytes.Buffer
		out.WriteString(byteOrderMark)
		w := csv.NewWriter(&out)
		_ = w.Write(columns)
		record := make([]string, len(columns))
		for n, row := range rows {
			if n%ctxRows == 0 && ctx.Err() != nil {
				return nil, ctx.Err()
			}
			for i, name := range columns {
				text, plainText := row[name].(string)
				if !plainText && row[name] != nil {
					data, err := json.Marshal(row[name])
					if err != nil {
						return nil, err
					}
					text = string(data)
				}
				record[i] = harmless(plain(text))
			}
			_ = w.Write(record)
		}
		w.Flush()
		return out.Bytes(), w.Error()
	}
	if format != "xlsx" {
		return nil, errors.New("unknown file format")
	}
	f := excelize.NewFile()
	defer f.Close()
	widths, header := make([]float64, len(columns)), make([]any, len(columns))
	for i, name := range columns {
		widths[i], header[i] = 24, name
	}
	cells := make([][]any, 1, len(rows)+1)
	cells[0] = header
	for _, row := range rows {
		values := make([]any, len(columns))
		for i, name := range columns {
			values[i] = row[name]
		}
		cells = append(cells, values)
	}
	if err := writeSheet(ctx, f, f.GetSheetName(0), widths, cells); err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := f.Write(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
