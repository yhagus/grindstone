package biz

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// The bounds of a WorkItemExpression.
const (
	// maxExpressionDepth is how many groups can be around a condition.
	maxExpressionDepth = 5
	maxConditions      = 100
	// maxOperands is how many values IsAnyOf and IsNoneOf can name.
	maxOperands    = 100
	maxOperandText = 1000
	// maxDateOffset is how far away a RelativeDate can be, in its unit.
	maxDateOffset = 10000
)

// WorkItemExpression selects work items by the values of their fields. It is a node of a
// tree: exactly one member is set. It says Me and next week instead of a user and a date, so
// everybody can use the same one, and it means something only for the viewer who runs it.
//
// Store it as encoding/json writes it, which is also how the API does. queryViewer.resolve
// checks it, for a request as well as for a stored one whose fields can be gone by now.
type WorkItemExpression struct {
	// All needs every one of its nodes to hold, and Any at least one.
	All       []WorkItemExpression `json:"all,omitempty"`
	Any       []WorkItemExpression `json:"any,omitempty"`
	Condition *WorkItemCondition   `json:"condition,omitempty"`
}

// WorkItemCondition compares one field, named by its key, with operands.
type WorkItemCondition struct {
	Field    string             `json:"field"`
	Operator ConditionOperator  `json:"operator"`
	Operands []ConditionOperand `json:"operands,omitempty"`
}

// ConditionOperator says how a condition compares. IsNoneOf, DoesNotContain and DoesNotEqual
// hold for a work item without a value, and of all others only IsEmpty does.
type ConditionOperator string

const (
	IsAnyOf              ConditionOperator = "is_any_of"
	IsNoneOf             ConditionOperator = "is_none_of"
	Contains             ConditionOperator = "contains"
	DoesNotContain       ConditionOperator = "does_not_contain"
	Equals               ConditionOperator = "equals"
	DoesNotEqual         ConditionOperator = "does_not_equal"
	IsLessThan           ConditionOperator = "less_than"
	IsLessThanOrEqual    ConditionOperator = "less_than_or_equal"
	IsGreaterThan        ConditionOperator = "greater_than"
	IsGreaterThanOrEqual ConditionOperator = "greater_than_or_equal"
	IsBefore             ConditionOperator = "before"
	IsAfter              ConditionOperator = "after"
	IsOnOrBefore         ConditionOperator = "on_or_before"
	IsOnOrAfter          ConditionOperator = "on_or_after"
	// IsBetween includes both of its operands.
	IsBetween  ConditionOperator = "between"
	IsEmpty    ConditionOperator = "is_empty"
	IsNotEmpty ConditionOperator = "is_not_empty"
)

// operands returns how many the operator needs.
func (o ConditionOperator) operands() (least, most int) {
	switch o {
	case IsEmpty, IsNotEmpty:
		return 0, 0
	case IsAnyOf, IsNoneOf:
		return 1, maxOperands
	case IsBetween:
		return 2, 2
	default:
		return 1, 1
	}
}

// ConditionOperand is what a field is compared with. Exactly one member is set.
type ConditionOperand struct {
	// Text is an ID, a text, a decimal number, a date as YYYY-MM-DD or a moment as RFC 3339
	// writes it, whatever the field holds.
	Text    *string `json:"text,omitempty"`
	Boolean *bool   `json:"boolean,omitempty"`
	// Me is the viewer.
	Me           bool          `json:"me,omitempty"`
	RelativeDate *RelativeDate `json:"relativeDate,omitempty"`
}

// DateUnit is the length of a RelativeDate.
type DateUnit string

const (
	DayUnit   DateUnit = "day"
	WeekUnit  DateUnit = "week"
	MonthUnit DateUnit = "month"
)

// RelativeDate is a whole period, Offset units after the one in which the viewer is.
type RelativeDate struct {
	Unit   DateUnit `json:"unit"`
	Offset int      `json:"offset"`
}

// days returns the first day of the period and the first one after it. today is a day as
// civilDay returns it.
func (d RelativeDate) days(today time.Time, firstWeekday time.Weekday) (from, to time.Time, valid bool) {
	if d.Offset < -maxDateOffset || d.Offset > maxDateOffset {
		return time.Time{}, time.Time{}, false
	}
	switch d.Unit {
	case DayUnit:
		from = today.AddDate(0, 0, d.Offset)
		return from, from.AddDate(0, 0, 1), true
	case WeekUnit:
		passed := (int(today.Weekday()) - int(firstWeekday) + 7) % 7
		from = today.AddDate(0, 0, 7*d.Offset-passed)
		return from, from.AddDate(0, 0, 7), true
	case MonthUnit:
		from = today.AddDate(0, d.Offset, 1-today.Day())
		return from, from.AddDate(0, 1, 0), true
	default:
		return time.Time{}, time.Time{}, false
	}
}

// civilDay returns the day of at, wherever that is, as midnight in UTC.
func civilDay(at time.Time) time.Time {
	return time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, time.UTC)
}

// ResolvedExpression is a WorkItemExpression that was checked, as it is for one viewer at one
// moment.
type ResolvedExpression struct {
	All, Any  []ResolvedExpression
	Condition *ResolvedCondition
}

// ResolvedCondition has either Values or Periods, one for each operand.
type ResolvedCondition struct {
	Field    QueryField
	Operator ConditionOperator
	// Values are in the form in which the field is stored, and true or false for a QueriedFlag.
	Values []string
	// Periods are what a QueriedDate or QueriedMoment is compared with.
	Periods []Period
}

// Period begins with From and ends before To. Both are days as YYYY-MM-DD for a QueriedDate,
// and moments as RFC 3339 writes them for a QueriedMoment.
type Period struct{ From, To string }

// QueryPart is a member of a WorkItemQuery or SavedViewDefinition that can be refused, by its
// name in the API.
type QueryPart string

const (
	FilterPart QueryPart = "filter"
	// SchedulePart has the paths from and to.
	SchedulePart QueryPart = "schedule"
	SortsPart    QueryPart = "sorts"
	GroupByPart  QueryPart = "groupBy"
	GroupPart    QueryPart = "group"
	FieldsPart   QueryPart = "fields"
	// PropertiesPart and OptionsPart are only in a SavedViewDefinition.
	PropertiesPart QueryPart = "properties"
	OptionsPart    QueryPart = "options"
)

// QueryProblem is one thing that is wrong with a query.
type QueryProblem struct {
	Part QueryPart
	// Path leads to it within the part as the JSON of a WorkItemExpression does, such as
	// all.0.any.1.condition.operator. It is empty for the part itself.
	Path    string
	Failure Failure
}

// Position leads to the problem from the query, such as filter.all.0.condition.field.
func (p QueryProblem) Position() string { return below(string(p.Part), p.Path) }

// RefusedQuery is everything that is wrong with a query. UnknownQueryField among it says the
// same about a field that is not there, that is gone and that the viewer may view nowhere.
type RefusedQuery []QueryProblem

func (r RefusedQuery) Error() string {
	problems := make([]string, len(r))
	for i, p := range r {
		problems[i] = p.Position() + ": " + p.Failure.Error()
	}
	return strings.Join(problems, ", ")
}

// queryViewer is for whom and when a query runs.
type queryViewer struct {
	userID string
	// access covers the workspace without the Trash.
	access AccessState
	// fields are those that the viewer may use, by key.
	fields map[string]QueryField
	// now is in the time zone of the viewer.
	now          time.Time
	firstWeekday time.Weekday
}

// resolve returns what e means for the viewer. problems are all of those in it, and the
// result is of no use when there are any.
func (v queryViewer) resolve(e WorkItemExpression) (_ ResolvedExpression, problems RefusedQuery) {
	r := expressionResolver{viewer: v}
	resolved := r.node(e, "", 0)
	if r.leaves > maxConditions {
		return ResolvedExpression{}, RefusedQuery{{FilterPart, "", ExpressionTooLarge}}
	}
	return resolved, r.problems
}

type expressionResolver struct {
	viewer   queryViewer
	problems RefusedQuery
	// leaves counts the conditions and what is in the place of one.
	leaves int
}

func (r *expressionResolver) refuse(path string, failure Failure) {
	r.problems = append(r.problems, QueryProblem{FilterPart, path, failure})
}

// below returns the path of a member of what is at path. Either can be empty.
func below(path string, members ...string) string {
	return strings.Trim(path+"."+strings.Join(members, "."), ".")
}

// node resolves e, which has as many groups around it as groups says.
func (r *expressionResolver) node(e WorkItemExpression, path string, groups int) ResolvedExpression {
	if r.leaves > maxConditions {
		return ResolvedExpression{}
	}
	members := 0
	for _, set := range []bool{e.All != nil, e.Any != nil, e.Condition != nil} {
		if set {
			members++
		}
	}
	refused := Failure("")
	switch {
	case members != 1, e.Condition == nil && len(e.All)+len(e.Any) == 0:
		refused = MalformedExpression
	case e.Condition == nil && groups == maxExpressionDepth:
		refused = ExpressionTooDeep
	}
	switch {
	case refused != "":
		r.leaves++
		r.refuse(path, refused)
		return ResolvedExpression{}
	case e.Condition != nil:
		r.leaves++
		return ResolvedExpression{Condition: r.condition(*e.Condition, below(path, "condition"))}
	case e.All != nil:
		return ResolvedExpression{All: r.nodes(e.All, below(path, "all"), groups+1)}
	default:
		return ResolvedExpression{Any: r.nodes(e.Any, below(path, "any"), groups+1)}
	}
}

func (r *expressionResolver) nodes(nodes []WorkItemExpression, path string, groups int) []ResolvedExpression {
	var resolved []ResolvedExpression
	for i, e := range nodes {
		resolved = append(resolved, r.node(e, below(path, strconv.Itoa(i)), groups))
	}
	return resolved
}

func (r *expressionResolver) condition(c WorkItemCondition, path string) *ResolvedCondition {
	field, known := r.viewer.fields[c.Field]
	if !known {
		r.refuse(below(path, "field"), UnknownQueryField)
		return nil
	}
	if !slices.Contains(field.operators(), c.Operator) {
		r.refuse(below(path, "operator"), UnsupportedOperator)
		return nil
	}
	if least, most := c.Operator.operands(); len(c.Operands) < least || len(c.Operands) > most {
		r.refuse(below(path, "operands"), WrongOperandCount)
		return nil
	}
	resolved := &ResolvedCondition{Field: field, Operator: c.Operator}
	for i, o := range c.Operands {
		var valid bool
		if field.Kind == QueriedDate || field.Kind == QueriedMoment {
			var period Period
			period, valid = r.viewer.period(field, o)
			resolved.Periods = append(resolved.Periods, period)
		} else {
			var value string
			value, valid = r.viewer.value(field, o)
			resolved.Values = append(resolved.Values, value)
		}
		if !valid {
			r.refuse(below(path, "operands", strconv.Itoa(i)), InvalidOperand)
		}
	}
	return resolved
}

// value returns what a field that holds no dates is compared with.
func (v queryViewer) value(f QueryField, o ConditionOperand) (_ string, valid bool) {
	switch {
	case o.RelativeDate != nil:
		return "", false
	case o.Boolean != nil:
		return strconv.FormatBool(*o.Boolean), f.Kind == QueriedFlag && o.Text == nil && !o.Me
	case o.Me:
		return v.userID, f.Kind == QueriedPerson && o.Text == nil
	case o.Text == nil:
		return "", false
	}
	switch text := *o.Text; f.Kind {
	case QueriedText:
		return text, strings.TrimSpace(text) != "" && utf8.RuneCountInString(text) <= maxOperandText && storable(text)
	case QueriedNumber:
		return parseDecimal(text, nil)
	case QueriedChoice, QueriedPerson:
		return f.parseChoice(text)
	default:
		return "", false
	}
}

// period returns what a field that holds dates is compared with. A moment is a period too,
// of the microsecond that PostgreSQL keeps.
func (v queryViewer) period(f QueryField, o ConditionOperand) (_ Period, valid bool) {
	if o.Me || o.Boolean != nil || (o.Text == nil) == (o.RelativeDate == nil) {
		return Period{}, false
	}
	var from, to time.Time
	if o.RelativeDate != nil {
		if from, to, valid = o.RelativeDate.days(civilDay(v.now), v.firstWeekday); !valid {
			return Period{}, false
		}
	} else if day, err := time.Parse(time.DateOnly, *o.Text); err == nil {
		from, to = day, day.AddDate(0, 0, 1)
	} else {
		at, err := time.Parse(time.RFC3339, *o.Text)
		if err != nil || f.Kind != QueriedMoment {
			return Period{}, false
		}
		at = at.Truncate(time.Microsecond)
		return momentPeriod(at, at.Add(time.Microsecond))
	}
	if f.Kind == QueriedDate {
		return Period{from.Format(time.DateOnly), to.Format(time.DateOnly)}, datable(from) && datable(to)
	}
	return momentPeriod(startOfDay(from, v.now.Location()), startOfDay(to, v.now.Location()))
}

// startOfDay returns the first moment in zone of day, which is one as civilDay returns it. That is not always midnight: some time
// zones change their clocks then, so that a day has no midnight or two.
func startOfDay(day time.Time, zone *time.Location) time.Time {
	at := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, zone)
	changed, next := at.ZoneBounds()
	if civilDay(at).Before(day) {
		// There is no midnight, and time.Date returned a moment of the day before.
		return next
	}
	if changed.IsZero() {
		return at
	}
	_, offset := at.Zone()
	_, former := changed.Add(-time.Second).Zone()
	if first := at.Add(time.Duration(offset-former) * time.Second); first.Before(changed) && first.Before(at) {
		return first
	}
	return at
}

func momentPeriod(from, to time.Time) (_ Period, valid bool) {
	from, to = from.UTC(), to.UTC()
	return Period{from.Format(time.RFC3339Nano), to.Format(time.RFC3339Nano)}, datable(from) && datable(to)
}
