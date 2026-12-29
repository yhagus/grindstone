package timesheet

import (
	"bytes"
	"encoding/csv"
	"strings"
)

// byteOrderMark tells spreadsheet programs that a CSV file is UTF-8.
const byteOrderMark = "\ufeff"

// renderCSV writes the facts and then each table below its title, with an empty line before it.
func renderCSV(l layout) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString(byteOrderMark)
	w := csv.NewWriter(&out)
	// The first error stays, and Error returns it at the end.
	_ = w.Write([]string{l.title})
	for _, fact := range l.facts {
		_ = w.Write([]string{fact[0], harmless(fact[1])})
	}
	for _, t := range l.tables {
		w.Flush()
		out.WriteString("\n")
		_ = w.Write([]string{t.title})
		record := make([]string, len(t.columns))
		for i, c := range t.columns {
			record[i] = c.name
		}
		_ = w.Write(record)
		for _, row := range t.rows {
			for i, c := range row {
				if c.isHours {
					record[i] = decimalHours(c)
				} else {
					record[i] = harmless(c.text)
				}
			}
			_ = w.Write(record)
		}
	}
	w.Flush()
	return out.Bytes(), w.Error()
}

// harmless returns s as a text that no spreadsheet program takes for a formula. Some read the
// wide forms of the signs like the usual ones.
func harmless(s string) string {
	if strings.IndexAny(strings.TrimSpace(s), "=+-@＝＋－＠") == 0 {
		return "'" + s
	}
	return s
}
