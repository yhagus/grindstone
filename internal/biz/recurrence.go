package biz

import (
	"errors"
	"slices"
	"strings"
	"time"
)

// RecurrencePattern says how the dates of a schedule repeat.
type RecurrencePattern string

const (
	Daily   RecurrencePattern = "daily"
	Weekly  RecurrencePattern = "weekly"
	Monthly RecurrencePattern = "monthly"
	// Quarterly is on one day of one month of each quarter of the calendar.
	Quarterly RecurrencePattern = "quarterly"
	// Custom counts every so many units from the start date.
	Custom RecurrencePattern = "custom"
)

// everyWeekday holds the names of the days in the order in which clients see them.
var everyWeekday = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

// Recurrence is a pattern of dates. What the pattern does not use has its zero value.
type Recurrence struct {
	Pattern RecurrencePattern
	// Weekdays are names of everyWeekday, for Weekly and WeekUnit.
	Weekdays []string
	// Day is a day of the month, for Monthly, Quarterly and MonthUnit. In a month that is
	// shorter its last day counts.
	Day int
	// QuarterMonth is the first, second or third month of each quarter, for Quarterly.
	QuarterMonth int
	// Interval and Unit are for Custom, which recurs every Interval units. The first WeekUnit
	// begins on the start date, whatever weekday that is, and the first MonthUnit is the month of
	// the calendar with it.
	Interval int
	Unit     DateUnit
}

// canonical returns r with its weekdays in order.
func (r Recurrence) canonical() Recurrence {
	var ordered []string
	for _, name := range everyWeekday {
		if slices.Contains(r.Weekdays, name) {
			ordered = append(ordered, name)
		}
	}
	r.Weekdays = ordered
	return r
}

// validate returns, joined, a failure for each member that the pattern needs and r lacks, or
// the other way round. The members themselves have to be possible.
func (r Recurrence) validate() error {
	var refused error
	require := func(needed, present bool, failure Failure) {
		if needed != present {
			refused = errors.Join(refused, failure)
		}
	}
	custom := r.Pattern == Custom
	require(r.Pattern == Weekly || custom && r.Unit == WeekUnit, len(r.Weekdays) > 0, InvalidRecurrenceWeekdays)
	require(r.Pattern == Monthly || r.Pattern == Quarterly || custom && r.Unit == MonthUnit, r.Day != 0, InvalidRecurrenceDay)
	require(r.Pattern == Quarterly, r.QuarterMonth != 0, InvalidRecurrenceMonth)
	require(custom, r.Interval != 0, InvalidRecurrenceInterval)
	require(custom, r.Unit != "", InvalidRecurrenceUnit)
	return refused
}

// includes reports whether r falls on date when it starts on start. Both are midnights in UTC,
// and date is not before start.
func (r Recurrence) includes(date, start time.Time) bool {
	days := int(date.Sub(start) / (24 * time.Hour))
	switch r.Pattern {
	case Daily:
		return true
	case Weekly:
		return r.onWeekday(date)
	case Monthly:
		return r.onDayOfMonth(date)
	case Quarterly:
		return (int(date.Month())-1)%3 == r.QuarterMonth-1 && r.onDayOfMonth(date)
	case Custom:
		switch r.Unit {
		case DayUnit:
			return days%r.Interval == 0
		case WeekUnit:
			return days/7%r.Interval == 0 && r.onWeekday(date)
		case MonthUnit:
			months := 12*(date.Year()-start.Year()) + int(date.Month()) - int(start.Month())
			return months%r.Interval == 0 && r.onDayOfMonth(date)
		}
	}
	return false
}

func (r Recurrence) onWeekday(date time.Time) bool {
	return slices.Contains(r.Weekdays, strings.ToLower(date.Weekday().String()))
}

func (r Recurrence) onDayOfMonth(date time.Time) bool {
	last := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	return date.Day() == min(r.Day, last)
}

// timeOfDayLayout writes RecurrenceSchedule.TimeOfDay.
const timeOfDayLayout = "15:04"

// RecurrenceSchedule says when something recurs. Its dates and its time count in its time zone,
// whatever the preferences of anybody are.
type RecurrenceSchedule struct {
	Recurrence
	// TimeZone is an IANA name.
	TimeZone string
	// StartDate and EndDate are the first and the last day on which it can recur, as YYYY-MM-DD.
	// Without an end the latter is empty.
	StartDate, EndDate string
	// TimeOfDay is written as HH:MM.
	TimeOfDay string
}

// validate returns everything that is wrong with s joined: UnknownTimeZone, InvalidStartDate,
// InvalidEndDate, InvalidTimeOfDay and what Recurrence.validate does.
func (s RecurrenceSchedule) validate() error {
	refused := errors.Join(s.Recurrence.validate(), requireTimeZone(s.TimeZone))
	if s.StartDate == "" || !isDate(s.StartDate) {
		refused = errors.Join(refused, InvalidStartDate)
	}
	// Dates in this form have the order of their texts.
	if !isDate(s.EndDate) || s.EndDate != "" && s.EndDate < s.StartDate {
		refused = errors.Join(refused, InvalidEndDate)
	}
	if _, err := time.Parse(timeOfDayLayout, s.TimeOfDay); err != nil {
		refused = errors.Join(refused, InvalidTimeOfDay)
	}
	return refused
}

// dates returns up to limit moments at which s, which is valid, recurs after the moment, the
// earliest first. Each is in the location of the time zone. momentsOf decides what a clock
// change does to them, and of a time that comes twice the first one counts.
func (s RecurrenceSchedule) dates(after time.Time, limit int) ([]time.Time, error) {
	zone, err := time.LoadLocation(s.TimeZone)
	if err != nil {
		return nil, err
	}
	start, err := time.Parse(time.DateOnly, s.StartDate)
	if err != nil {
		return nil, err
	}
	clock, err := time.Parse(timeOfDayLayout, s.TimeOfDay)
	if err != nil {
		return nil, err
	}
	sinceMidnight := time.Duration(clock.Hour())*time.Hour + time.Duration(clock.Minute())*time.Minute
	date := start
	// No place is more than a day away from UTC.
	if near := after.UTC().Truncate(24*time.Hour).AddDate(0, 0, -1); near.After(start) {
		date = near
	}
	var found []time.Time
	for ; len(found) < limit && datable(date) && (s.EndDate == "" || date.Format(time.DateOnly) <= s.EndDate); date = date.AddDate(0, 0, 1) {
		if !s.includes(date, start) {
			continue
		}
		// Where a whole day is skipped, two dates have the same moment.
		if moment, _ := momentsOf(date.Add(sinceMidnight), zone); moment.After(after) {
			found = append(found, moment.In(zone))
			after = moment
		}
	}
	return found, nil
}

// next returns the first moment at which s recurs after the given one, or nil when it is over.
func (s RecurrenceSchedule) next(after time.Time) (*time.Time, error) {
	found, err := s.dates(after, 1)
	if err != nil || len(found) == 0 {
		return nil, err
	}
	return &found[0], nil
}
