package biz

import (
	"cmp"
	"context"
	"math"
	"math/big"
	"slices"
	"time"
)

const (
	// maxTimesheetDays is how many days a report can have.
	maxTimesheetDays = 366
	// HoursPerDay is how many hours a day of an estimate counts.
	HoursPerDay = 8
)

// TimesheetPeriod is what a report is about: the days from From to To, both included, as
// YYYY-MM-DD in TimeZone. ProjectID and PersonID narrow it unless they are empty.
type TimesheetPeriod struct {
	From, To            string
	TimeZone            string
	FirstWeekday        string
	ProjectID, PersonID string
}

// Narrowed reports whether the report leaves out projects or people that were not chosen.
func (p TimesheetPeriod) Narrowed() bool { return p.ProjectID != "" || p.PersonID != "" }

// LocalDay is a day by the clocks of a time zone. It ends when the next one starts.
type LocalDay struct {
	Date       string
	Start, End time.Time
}

// days returns the days of p. It returns InvalidPeriodStart and InvalidPeriodEnd.
func (p TimesheetPeriod) days() ([]LocalDay, error) {
	from, err := time.Parse(time.DateOnly, p.From)
	if err != nil || !datable(from.AddDate(0, 0, -1)) {
		return nil, InvalidPeriodStart
	}
	to, err := time.Parse(time.DateOnly, p.To)
	if err != nil || !datable(to.AddDate(0, 0, 2)) || to.Before(from) || !to.Before(from.AddDate(0, 0, maxTimesheetDays)) {
		return nil, InvalidPeriodEnd
	}
	// The empty name is UTC.
	zone, err := time.LoadLocation(p.TimeZone)
	if err != nil {
		return nil, err
	}
	var days []LocalDay
	start := startOfDay(from, zone)
	for date := from; !date.After(to); date = date.AddDate(0, 0, 1) {
		end := startOfDay(date.AddDate(0, 0, 1), zone)
		days = append(days, LocalDay{Date: date.Format(time.DateOnly), Start: start, End: end})
		start = end
	}
	return days, nil
}

// weekOf returns the first day of the week with the date.
func (p TimesheetPeriod) weekOf(date string) (string, error) {
	day, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return "", err
	}
	since := (int(day.Weekday()) - int(weekdays[p.FirstWeekday]) + 7) % 7
	return day.AddDate(0, 0, -since).Format(time.DateOnly), nil
}

// DatedTime is recorded time of a day, or of the week that starts with it.
type DatedTime struct {
	Date    string
	Seconds int64
}

// WorkedTime is recorded time as a sum and by day and week, without those that have none.
type WorkedTime struct {
	Seconds     int64
	Days, Weeks []DatedTime
}

// WorkedDay is what one person recorded on a day in a project. Person is empty for the accounts
// that were deleted.
type WorkedDay struct {
	Person, Project NamedReference
	// Date is one of the days of the report.
	Date    string
	Seconds int64
}

// ItemEstimate is the estimate of a work item in the scale of its project.
type ItemEstimate struct {
	Label string
	Unit  EstimationUnit
	// Comparable reports whether the estimate is a time. Points, sizes and custom values never
	// are. Only then Seconds is that time and Difference what is recorded beyond it.
	Comparable          bool
	Seconds, Difference int64
}

// WorkedItem is a work item with the time recorded on it.
type WorkedItem struct {
	ItemReference
	Project NamedReference
	// Seconds is what the report counts, and Recorded everything that the viewer may view,
	// whatever the period and the person.
	Seconds, Recorded int64
	// Others reports whether Recorded has time of somebody else than the viewer.
	Others bool
	// Estimate is nil without one that the viewer may view.
	Estimate *ItemEstimate
}

// NewItemEstimate returns the estimate with the label and amount of a scale of the kind.
func NewItemEstimate(label, amount string, kind EstimationKind, recorded int64) *ItemEstimate {
	e := &ItemEstimate{Label: label, Unit: kind.Unit()}
	hours := int64(0)
	switch e.Unit {
	case "HOURS":
		hours = 1
	case "DAYS":
		hours = HoursPerDay
	default:
		return e
	}
	n, valid := new(big.Rat).SetString(amount)
	if !valid {
		return e
	}
	seconds := n.Mul(n, new(big.Rat).SetInt64(hours*int64(time.Hour/time.Second)))
	e.Comparable, e.Seconds = true, math.MaxInt32
	// An estimate beyond 68 years stays there, which is as far as replies count.
	if seconds.Cmp(new(big.Rat).SetInt64(math.MaxInt32)) < 0 {
		rounded := new(big.Int).Div(new(big.Int).Add(new(big.Int).Mul(seconds.Num(), big.NewInt(2)), seconds.Denom()), new(big.Int).Mul(seconds.Denom(), big.NewInt(2)))
		e.Seconds = rounded.Int64()
	}
	e.Difference = recorded - e.Seconds
	return e
}

// TimesheetRow is the time of one person in one project. Only one of them is set in a total of
// people or projects.
type TimesheetRow struct {
	Person, Project NamedReference
	WorkedTime
}

// Timesheet is the recorded time of a period as far as one viewer may view it.
type Timesheet struct {
	TimesheetPeriod
	GeneratedAt time.Time
	Total       WorkedTime
	// Rows are by person and project, and accounts that were deleted come last.
	Rows, People, Projects []TimesheetRow
	Items                  []WorkedItem
}

// TimesheetSnapshot reads what a report tells at one moment.
type TimesheetSnapshot interface {
	memberWorkspaceReader
	accessReader
	preferencesReader
	clockReader
	// WorkedDays returns the recorded time of the period that the actor may view, by person,
	// project and day, and at most limit of these.
	WorkedDays(ctx context.Context, actor Actor, workspaceID string, p TimesheetPeriod, days []LocalDay, limit int) ([]WorkedDay, error)
	// WorkedItems returns up to limit work items with time in WorkedDays, by project and key.
	WorkedItems(ctx context.Context, actor Actor, workspaceID string, p TimesheetPeriod, days []LocalDay, limit int) ([]WorkedItem, error)
	timesheetExportReader
}

type preferencesReader interface {
	// Preferences returns those of the user, as PreferencesRepo does.
	Preferences(ctx context.Context, userID string) (Preferences, error)
}

// inCalendarOf returns p with the time zone and the first weekday that the user prefers, and with
// deviceZone while they leave the time zone to the device. It returns UnknownTimeZone for a
// deviceZone that does not exist.
func (p TimesheetPeriod) inCalendarOf(preferences Preferences, deviceZone string) (TimesheetPeriod, error) {
	if err := requireTimeZone(deviceZone); err != nil {
		return TimesheetPeriod{}, err
	}
	p.TimeZone, p.FirstWeekday = cmp.Or(preferences.TimeZone, deviceZone, "UTC"), preferences.FirstWeekday
	return p, nil
}

// readTimesheet returns the report about p for the actor, a member of the workspace. It returns
// TimesheetTooLarge when it has more than maxRows days of people in projects and work items, and
// fails as TimesheetPeriod.days does.
func readTimesheet(ctx context.Context, r TimesheetSnapshot, actor Actor, workspaceID string, p TimesheetPeriod, maxRows int) (Timesheet, error) {
	days, err := p.days()
	if err != nil {
		return Timesheet{}, err
	}
	sheet := Timesheet{TimesheetPeriod: p}
	if sheet.GeneratedAt, err = r.Now(ctx); err != nil {
		return Timesheet{}, err
	}
	worked, err := r.WorkedDays(ctx, actor, workspaceID, p, days, maxRows+1)
	if err != nil {
		return Timesheet{}, err
	}
	if len(worked) > maxRows {
		return Timesheet{}, TimesheetTooLarge
	}
	left := maxRows - len(worked)
	if sheet.Items, err = r.WorkedItems(ctx, actor, workspaceID, p, days, left+1); err != nil {
		return Timesheet{}, err
	}
	if len(sheet.Items) > left {
		return Timesheet{}, TimesheetTooLarge
	}
	return sheet, sheet.add(worked)
}

// add fills the sums of s from worked, whose order the rows keep.
func (s *Timesheet) add(worked []WorkedDay) error {
	total, rows, people, projects := newTally(), tallies{}, tallies{}, tallies{}
	for _, w := range worked {
		week, err := s.weekOf(w.Date)
		if err != nil {
			return err
		}
		for _, t := range []*timeTally{total, rows.of(w.Person, w.Project), people.of(w.Person, NamedReference{}), projects.of(NamedReference{}, w.Project)} {
			t.seconds += w.Seconds
			t.days[w.Date] += w.Seconds
			t.weeks[week] += w.Seconds
		}
	}
	s.Total, s.Rows, s.People, s.Projects = total.worked(), rows.ordered(), people.ordered(), projects.ordered()
	slices.SortFunc(s.Projects, func(a, b TimesheetRow) int {
		return cmp.Or(cmp.Compare(a.Project.Name, b.Project.Name), cmp.Compare(a.Project.ID, b.Project.ID))
	})
	return nil
}

// timeTally adds up recorded time.
type timeTally struct {
	place       int
	seconds     int64
	days, weeks map[string]int64
}

func newTally() *timeTally { return &timeTally{days: map[string]int64{}, weeks: map[string]int64{}} }

func (t timeTally) worked() WorkedTime {
	dated := func(sums map[string]int64) []DatedTime {
		out := make([]DatedTime, 0, len(sums))
		for date, seconds := range sums {
			out = append(out, DatedTime{Date: date, Seconds: seconds})
		}
		slices.SortFunc(out, func(a, b DatedTime) int { return cmp.Compare(a.Date, b.Date) })
		return out
	}
	return WorkedTime{Seconds: t.seconds, Days: dated(t.days), Weeks: dated(t.weeks)}
}

// tallies holds a tally for each combination of a person and a project.
type tallies map[[2]NamedReference]*timeTally

func (t tallies) of(person, project NamedReference) *timeTally {
	key := [2]NamedReference{person, project}
	if t[key] == nil {
		t[key] = newTally()
		t[key].place = len(t)
	}
	return t[key]
}

// ordered returns the sums in the order in which their combinations came.
func (t tallies) ordered() []TimesheetRow {
	rows := make([]TimesheetRow, len(t))
	for key, tally := range t {
		rows[tally.place-1] = TimesheetRow{Person: key[0], Project: key[1], WorkedTime: tally.worked()}
	}
	return rows
}
