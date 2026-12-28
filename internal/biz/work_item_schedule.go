package biz

import "time"

// maxScheduleDays is how many days a WorkItemSchedule can cover.
const maxScheduleDays = 400

// WorkItemSchedule chooses work items by their place in the calendar. One with a start and a
// due date is on all days from the first to the second, and one with a single date on that
// day. A date that the viewer may not view on a work item does not count there.
type WorkItemSchedule struct {
	// From and To are the first and the last of some days, as YYYY-MM-DD. They choose what is
	// on any of these.
	From, To string
	// Undated chooses the work items without a date instead. From and To are empty then.
	Undated bool
}

// problems returns everything that is wrong with s.
func (s WorkItemSchedule) problems() RefusedQuery {
	if s.Undated == (s.From != "" || s.To != "") {
		return RefusedQuery{{SchedulePart, "", MalformedSchedule}}
	}
	if s.Undated {
		return nil
	}
	var refused RefusedQuery
	days := map[string]time.Time{}
	for path, text := range map[string]string{"from": s.From, "to": s.To} {
		day, err := time.Parse(time.DateOnly, text)
		if err != nil || !datable(day) {
			refused = append(refused, QueryProblem{SchedulePart, path, InvalidScheduleDay})
		}
		days[path] = day
	}
	switch from, to := days["from"], days["to"]; {
	case refused != nil:
		return refused
	case to.Before(from):
		return RefusedQuery{{SchedulePart, "to", ReversedSchedule}}
	case to.After(from.AddDate(0, 0, maxScheduleDays-1)):
		return RefusedQuery{{SchedulePart, "to", ScheduleTooLong}}
	default:
		return nil
	}
}
