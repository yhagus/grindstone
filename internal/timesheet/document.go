// Package timesheet writes the reports of recorded time as CSV, XLSX and PDF files.
package timesheet

import (
	"cmp"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"grindstone/internal/biz"
)

// Renderer implements biz.TimesheetRenderer.
type Renderer struct{}

// Render implements biz.TimesheetRenderer. A character without a shape in the fonts of this
// package is replaced in a PDF.
func (Renderer) Render(ctx context.Context, format biz.TimesheetFormat, d biz.TimesheetDocument) ([]byte, error) {
	l, err := newLayout(d)
	if err != nil {
		return nil, err
	}
	switch format {
	case biz.TimesheetCSV:
		return renderCSV(l)
	case biz.TimesheetXLSX:
		return renderXLSX(ctx, l)
	case biz.TimesheetPDF:
		return renderPDF(ctx, l)
	default:
		return nil, fmt.Errorf("unknown format %q of a timesheet", format)
	}
}

// layout is the content of a file in the order in which every format shows it.
type layout struct {
	title string
	at    time.Time
	facts [][2]string
	// tables hold everything else. One without rows is left out.
	tables []table
}

// momentLayout is how a file writes when it was generated.
const momentLayout = "2006-01-02 15:04:05 -07:00"

type table struct {
	title   string
	columns []column
	rows    [][]cell
}

type column struct {
	name string
	// width is the part of the page that the column takes, in relation to the others.
	width float64
}

// cell holds a text, or hours when isHours is set.
type cell struct {
	text    string
	seconds int64
	isHours bool
	number  *float64
}

func (c cell) hours() float64 { return float64(c.seconds) / time.Hour.Seconds() }

func text(s string) cell { return cell{text: plain(s)} }

func hours(seconds int64) cell { return cell{seconds: seconds, isHours: true} }

// plain returns s in one line, without the characters that control how a program reads it.
func plain(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsControl(r), unicode.In(r, unicode.Zl, unicode.Zp):
			return ' '
		case unicode.Is(unicode.Bidi_Control, r):
			return -1
		default:
			return r
		}
	}, s)
}

func newLayout(d biz.TimesheetDocument) (layout, error) {
	w := wordings[d.Language.OrDefault()]
	zone, err := time.LoadLocation(d.TimeZone)
	if err != nil {
		return layout{}, err
	}
	at := d.GeneratedAt.In(zone)
	l := layout{title: w.title, at: at, facts: [][2]string{
		{w.workspace, plain(d.Workspace)},
		{w.period, d.From + " – " + d.To},
		{w.timeZone, d.TimeZone},
		{w.weekStart, w.weekdays[d.FirstWeekday]},
		{w.generated, at.Format(momentLayout)},
		{w.total, decimalHours(hours(d.Total.Seconds))},
	}}
	if d.Narrowed() {
		l.facts = append(l.facts, [2]string{w.filter, w.filtered})
	}
	person := func(p biz.NamedReference) cell {
		if p.ID == "" {
			return text(w.deleted)
		}
		return text(p.Name)
	}
	date, week := column{w.date, 12}, column{w.week, 12}
	who, where, spent := column{w.person, 30}, column{w.project, 30}, column{w.hours, 10}

	byDay := table{title: w.byDay, columns: []column{date, who, where, spent}}
	byWeek := table{title: w.byWeek, columns: []column{week, who, where, spent}}
	for _, row := range d.Rows {
		for _, t := range row.Days {
			byDay.rows = append(byDay.rows, []cell{text(t.Date), person(row.Person), text(row.Project.Name), hours(t.Seconds)})
		}
		for _, t := range row.Weeks {
			byWeek.rows = append(byWeek.rows, []cell{text(t.Date), person(row.Person), text(row.Project.Name), hours(t.Seconds)})
		}
	}
	people := table{title: w.people, columns: []column{who, spent}}
	for _, row := range d.People {
		people.rows = append(people.rows, []cell{person(row.Person), hours(row.Seconds)})
	}
	projects := table{title: w.projects, columns: []column{where, spent}}
	for _, row := range d.Projects {
		projects.rows = append(projects.rows, []cell{text(row.Project.Name), hours(row.Seconds)})
	}
	dated := func(title string, first column, sums []biz.DatedTime) table {
		t := table{title: title, columns: []column{first, spent}}
		for _, sum := range sums {
			t.rows = append(t.rows, []cell{text(sum.Date), hours(sum.Seconds)})
		}
		return t
	}
	items := table{title: w.estimates, columns: []column{{w.item, 12}, {w.itemTitle, 34}, where, spent, {w.recorded, 12}, {w.estimate, 14}, {w.estimated, 12}, {w.difference, 12}}}
	for _, i := range d.Items {
		row := []cell{text(i.Key), text(i.Title), text(i.Project.Name), hours(i.Seconds), hours(i.Recorded), text(""), text(""), text("")}
		if e := i.Estimate; e != nil {
			row[5] = text(strings.TrimSpace(e.Label + " " + w.units[e.Unit]))
			if e.Comparable {
				row[6], row[7] = hours(e.Seconds), hours(e.Difference)
			}
		}
		items.rows = append(items.rows, row)
	}
	for _, t := range []table{dated(w.days, date, d.Total.Days), dated(w.weeks, week, d.Total.Weeks), people, projects, byDay, byWeek, items} {
		if len(t.rows) > 0 {
			l.tables = append(l.tables, t)
		}
	}
	return l, nil
}

// decimalHours writes the hours of c with up to four decimals, which tells every second apart.
func decimalHours(c cell) string {
	return cmp.Or(strings.TrimRight(strings.TrimRight(strconv.FormatFloat(c.hours(), 'f', 4, 64), "0"), "."), "0")
}

// wording holds the words of a file in one language.
type wording struct {
	title, workspace, period, timeZone, weekStart, generated, total, filter, filtered string
	days, weeks, people, projects, byDay, byWeek, estimates                           string
	date, week, person, project, hours, deleted                                       string
	item, itemTitle, recorded, estimate, estimated, difference                        string
	weekdays                                                                          map[string]string
	units                                                                             map[biz.EstimationUnit]string
}

var wordings = map[biz.Language]wording{
	biz.English: {
		title: "Timesheet", workspace: "Workspace", period: "Period", timeZone: "Time zone", weekStart: "Weeks start on", generated: "Generated at",
		total: "Total hours", filter: "Selection", filtered: "Only the chosen project or person",
		days: "Total by day", weeks: "Total by week", people: "Total by person", projects: "Total by project",
		byDay: "Days", byWeek: "Weeks", estimates: "Estimates",
		date: "Date", week: "Week of", person: "Person", project: "Project", hours: "Hours", deleted: "Deleted account",
		item: "Work item", itemTitle: "Title", recorded: "Recorded hours", estimate: "Estimate", estimated: "Estimated hours", difference: "Difference in hours",
		weekdays: map[string]string{"monday": "Monday", "saturday": "Saturday", "sunday": "Sunday"},
		units:    map[biz.EstimationUnit]string{"POINTS": "points", "HOURS": "hours", "DAYS": fmt.Sprintf("days of %d hours", biz.HoursPerDay)},
	},
	biz.Indonesian: {
		title: "Lembar waktu", workspace: "Ruang kerja", period: "Periode", timeZone: "Zona waktu", weekStart: "Minggu dimulai pada", generated: "Dibuat pada",
		total: "Total jam", filter: "Pilihan", filtered: "Hanya proyek atau orang yang dipilih",
		days: "Total per hari", weeks: "Total per minggu", people: "Total per orang", projects: "Total per proyek",
		byDay: "Harian", byWeek: "Mingguan", estimates: "Estimasi",
		date: "Tanggal", week: "Minggu mulai", person: "Orang", project: "Proyek", hours: "Jam", deleted: "Akun yang dihapus",
		item: "Item kerja", itemTitle: "Judul", recorded: "Jam tercatat", estimate: "Estimasi", estimated: "Jam estimasi", difference: "Selisih jam",
		weekdays: map[string]string{"monday": "Senin", "saturday": "Sabtu", "sunday": "Minggu"},
		units:    map[biz.EstimationUnit]string{"POINTS": "poin", "HOURS": "jam", "DAYS": fmt.Sprintf("hari berisi %d jam", biz.HoursPerDay)},
	},
}
