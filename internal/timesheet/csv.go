package timesheet

import (
	"bytes"
	"encoding/csv"
	"regexp"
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

// formula finds the signs that begin a formula where a cell can begin: at the start of a text, and
// after a semicolon, which separates the cells where a comma marks decimals. Such a program does
// not take the quotes in the middle of a cell for the end of one, but can skip them at its start.
// Some read the wide forms of the signs like the usual ones.
var formula = regexp.MustCompile(`(^\pZ*|;[\pZ"]*)([=+\-@＝＋－＠])`)

// harmless returns s, a text of plain, with a ' before each sign that a spreadsheet program could
// take for the start of a formula, whether it separates cells by commas, semicolons or tabs. plain
// leaves no tab in a text, and a comma counts only outside the quotes of the file.
func harmless(s string) string {
	return formula.ReplaceAllString(s, "$1'$2")
}
