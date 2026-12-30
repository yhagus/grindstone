package biz

import (
	"maps"
	"slices"
	"time"
)

// QueryKind says what the values of a QueryField are, and with that how they compare.
type QueryKind string

const (
	QueriedText   QueryKind = "text"
	QueriedNumber QueryKind = "number"
	// QueriedDate is a day, and QueriedMoment a point in time.
	QueriedDate   QueryKind = "date"
	QueriedMoment QueryKind = "moment"
	QueriedFlag   QueryKind = "flag"
	// QueriedChoice is one of several things that have an ID, or one of a few words.
	QueriedChoice QueryKind = "choice"
	// QueriedPerson is a QueriedChoice among users, so it can be the viewer.
	QueriedPerson QueryKind = "person"
)

// kindOperators are those of each kind besides IsEmpty and IsNotEmpty.
var kindOperators = map[QueryKind][]ConditionOperator{
	QueriedText:   {Contains, DoesNotContain, Equals, DoesNotEqual},
	QueriedNumber: {Equals, DoesNotEqual, IsLessThan, IsLessThanOrEqual, IsGreaterThan, IsGreaterThanOrEqual, IsBetween},
	QueriedDate:   {Equals, DoesNotEqual, IsBefore, IsAfter, IsOnOrBefore, IsOnOrAfter, IsBetween},
	QueriedMoment: {Equals, DoesNotEqual, IsBefore, IsAfter, IsOnOrBefore, IsOnOrAfter, IsBetween},
	QueriedFlag:   {Equals, DoesNotEqual},
	QueriedChoice: {IsAnyOf, IsNoneOf},
	QueriedPerson: {IsAnyOf, IsNoneOf},
}

// QueryField is a field by which work items can be found.
type QueryField struct {
	// Key is that of a standard or custom field. No custom field has the key of a standard
	// one: isStandardFieldKey refuses it, or it has a character that no custom key can have.
	Key  string
	Kind QueryKind
	// Several is set when a work item can have more than one value.
	Several bool
	// Custom is nil for a standard field.
	Custom *CustomField
	// words are the values of a QueriedChoice without IDs.
	words []string
	open  bool
	// filled is set when no work item lacks a value.
	filled           bool
	sorts, groupable bool
}

// holdsIDs reports whether the values of f are IDs.
func (f QueryField) holdsIDs() bool { return f.Kind == QueriedChoice && f.words == nil }

// StatusEffectField is the CategoryEffect of the status of a work item. Workspaces can have a
// custom field with any key that was free before this one came, so it has a dot, which no
// custom key can have. Do the same for other standard fields to come, unless a migration gives
// such custom fields another key, as it did for EstimateField, CyclesField and ModulesField.
const StatusEffectField = "status.effect"

// standardQueryFields are the standard fields that a query can name. For another one add an
// entry here and its SQL to standardColumns in internal/data/work_item_query_column.go. Its
// order must not tell the viewer a name that they find nowhere else.
var standardQueryFields = []QueryField{
	{Key: titleField, Kind: QueriedText, open: true, filled: true, sorts: true},
	{Key: DescriptionField, Kind: QueriedText},
	{Key: StatusItemField, Kind: QueriedChoice, open: true, filled: true, sorts: true, groupable: true},
	{Key: StatusEffectField, Kind: QueriedChoice, open: true, filled: true, sorts: true, groupable: true,
		words: []string{string(EffectNotStarted), string(EffectInProgress), string(EffectCompleted), string(EffectCancelled)}},
	{Key: TypeItemField, Kind: QueriedChoice, sorts: true, groupable: true},
	{Key: PriorityItemField, Kind: QueriedChoice, sorts: true, groupable: true},
	{Key: EstimateField, Kind: QueriedChoice, sorts: true, groupable: true},
	{Key: LabelsField, Kind: QueriedChoice, Several: true, sorts: true, groupable: true},
	{Key: CyclesField, Kind: QueriedChoice, Several: true, sorts: true, groupable: true},
	{Key: ModulesField, Kind: QueriedChoice, Several: true, sorts: true, groupable: true},
	{Key: AssigneesField, Kind: QueriedPerson, Several: true, sorts: true, groupable: true},
	{Key: PrimaryField, Kind: QueriedPerson, sorts: true, groupable: true},
	{Key: StartDateField, Kind: QueriedDate, sorts: true, groupable: true},
	{Key: DueDateField, Kind: QueriedDate, sorts: true, groupable: true},
	{Key: ReviewLinkItemField, Kind: QueriedText},
	{Key: ProjectField, Kind: QueriedChoice, open: true, filled: true, sorts: true, groupable: true},
	{Key: ListField, Kind: QueriedChoice, open: true, filled: true, sorts: true, groupable: true},
	{Key: ParentField, Kind: QueriedChoice, open: true, sorts: true, groupable: true},
	{Key: "created_by", Kind: QueriedPerson, open: true, sorts: true, groupable: true},
	{Key: "created_at", Kind: QueriedMoment, open: true, filled: true, sorts: true},
	{Key: "updated_at", Kind: QueriedMoment, open: true, filled: true, sorts: true},
}

// standardQueryField returns the one of standardQueryFields with key.
func standardQueryField(key string) QueryField {
	return standardQueryFields[slices.IndexFunc(standardQueryFields, func(f QueryField) bool { return f.Key == key })]
}

// customQueryFields are the traits of custom fields by their type.
var customQueryFields = map[FieldType]QueryField{
	TextField:        {Kind: QueriedText, sorts: true},
	LongTextField:    {Kind: QueriedText},
	URLField:         {Kind: QueriedText},
	EmailField:       {Kind: QueriedText, sorts: true},
	NumberField:      {Kind: QueriedNumber, sorts: true},
	CurrencyField:    {Kind: QueriedNumber, sorts: true},
	PercentageField:  {Kind: QueriedNumber, sorts: true},
	DateField:        {Kind: QueriedDate, sorts: true, groupable: true},
	DateTimeField:    {Kind: QueriedMoment, sorts: true},
	CheckboxField:    {Kind: QueriedFlag, sorts: true, groupable: true},
	SelectField:      {Kind: QueriedChoice, sorts: true, groupable: true},
	MultiSelectField: {Kind: QueriedChoice, Several: true, sorts: true, groupable: true},
	UserField:        {Kind: QueriedPerson, sorts: true, groupable: true},
	UsersField:       {Kind: QueriedPerson, Several: true, sorts: true, groupable: true},
	WorkItemsField:   {Kind: QueriedChoice, Several: true, sorts: true, groupable: true},
}

// Open reports whether everybody sees the field who may view the work item. Any other one
// needs ViewWorkItemField.
func (f QueryField) Open() bool { return f.open }

func (f QueryField) operators() []ConditionOperator {
	operators := kindOperators[f.Kind]
	if f.filled {
		return operators
	}
	return append(slices.Clone(operators), IsEmpty, IsNotEmpty)
}

// parseChoice returns a value of a QueriedChoice or QueriedPerson in the form to compare. An
// ID can belong to nothing, which no work item has then. Only the options of a custom field
// and words are known to everybody, so an unknown one of these is not valid.
func (f QueryField) parseChoice(text string) (value string, valid bool) {
	if f.words != nil {
		return text, slices.Contains(f.words, text)
	}
	id, valid := canonicalID(text)
	if valid && f.Custom != nil && f.Custom.Type.hasOptions() {
		_, valid = f.Custom.Config.option(id)
	}
	return id, valid
}

// parseGroup returns the value of a group in the form to compare. The empty one is that of
// the work items without a value.
func (f QueryField) parseGroup(text string) (value string, valid bool) {
	switch {
	case text == "":
		return "", true
	case f.Kind == QueriedDate:
		day, err := time.Parse(time.DateOnly, text)
		return text, err == nil && datable(day)
	case f.Kind == QueriedFlag:
		return text, text == "true" || text == "false"
	default:
		return f.parseChoice(text)
	}
}

// usableFields returns the fields that the user may view on some work item, by key. custom
// are all of the workspace. state has to cover the workspace without the Trash.
func usableFields(state AccessState, userID string, custom []CustomField) map[string]QueryField {
	// The scope with an assignment decides for itself and for those below without one. A work
	// item there can meet every condition.
	var decisions []Decision
	for holder := range state.Assignments {
		if holder.UserID == userID {
			decisions = append(decisions, state.DecideOn(userID, Resource{Kind: WorkItemResource, ScopeID: holder.ScopeID, ListID: state.ListID, CreatorID: userID, AssigneeIDs: []string{userID}}))
		}
	}
	usable := allQueryFields(custom)
	maps.DeleteFunc(usable, func(key string, f QueryField) bool {
		return !f.open && !slices.ContainsFunc(decisions, func(d Decision) bool {
			return d.Allows(ViewWorkItem) && d.Permits(Action{Permission: ViewWorkItemField, Target: key})
		})
	})
	return usable
}

// allQueryFields returns every field by key, whoever may view it. custom are all of the
// workspace.
func allQueryFields(custom []CustomField) map[string]QueryField {
	all := map[string]QueryField{}
	for _, c := range custom {
		f := customQueryFields[c.Type]
		f.Key, f.Custom = c.Key, &c
		all[c.Key] = f
	}
	for _, f := range standardQueryFields {
		all[f.Key] = f
	}
	return all
}
