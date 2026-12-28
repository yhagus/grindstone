package biz

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

// maxSavedValues is how many bytes the values of a draft or template can take as JSON.
const maxSavedValues = 256 << 10

// SavedItemValues are what a draft or a template holds for a new work item, as NewWorkItem
// takes it. Nil leaves a field out, and an empty text or list is the choice of no value.
type SavedItemValues struct {
	StatusID, ParentID *string
	WorkItemValues
}

// canonical returns v with its IDs as PostgreSQL writes them, except those in custom fields.
func (v SavedItemValues) canonical() SavedItemValues {
	return SavedItemValues{lowered(v.StatusID), lowered(v.ParentID), v.WorkItemValues.canonical()}
}

// validate returns UnstorableValues for more than a draft or template can hold and for text
// that PostgreSQL cannot keep. It asks for nothing else, so the values can be invalid.
func (v SavedItemValues) validate() error {
	fits, err := storableDocument(v, maxSavedValues)
	if err == nil && !fits {
		return UnstorableValues
	}
	return err
}

// storableDocument reports whether PostgreSQL can keep v as JSON that takes at most limit
// bytes.
func storableDocument(v any, limit int) (bool, error) {
	var written strings.Builder
	encoder := json.NewEncoder(&written)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(v); err != nil {
		return false, err
	}
	// Without the escaped backslashes, what is left of this escape is a real one.
	return written.Len() <= limit && !strings.Contains(strings.ReplaceAll(written.String(), `\\`, ""), `\u0000`), nil
}

// texts returns where v holds its texts, by the key of the field.
func (v *SavedItemValues) texts() map[string]**string {
	return map[string]**string{StatusItemField: &v.StatusID, ParentField: &v.ParentID, titleField: &v.Title, DescriptionField: &v.Description, TypeItemField: &v.TypeID,
		PriorityItemField: &v.PriorityID, EstimateField: &v.EstimateID, PrimaryField: &v.PrimaryAssigneeID, StartDateField: &v.StartDate, DueDateField: &v.DueDate, ReviewLinkItemField: &v.ReviewLink}
}

// lists returns where v holds its lists, by the key of the field.
func (v *SavedItemValues) lists() map[string]**[]string {
	return map[string]**[]string{LabelsField: &v.LabelIDs, AssigneesField: &v.AssigneeIDs}
}

// keeping returns v with only the fields whose key keeps names.
func (v SavedItemValues) keeping(keeps func(key string) bool) SavedItemValues {
	for key, text := range v.texts() {
		if !keeps(key) {
			*text = nil
		}
	}
	for key, list := range v.lists() {
		if !keeps(key) {
			*list = nil
		}
	}
	custom := map[string]FieldValue{}
	for key, value := range v.CustomFields {
		if keeps(key) {
			custom[key] = value
		}
	}
	v.CustomFields = custom
	return v
}

// only returns v with nothing but the fields with keys.
func (v SavedItemValues) only(keys ...string) SavedItemValues {
	return v.keeping(func(key string) bool { return slices.Contains(keys, key) })
}

// completed returns v with the values of other in the fields that v leaves out.
func (v SavedItemValues) completed(other SavedItemValues) SavedItemValues {
	texts := other.texts()
	for key, text := range v.texts() {
		if *text == nil {
			*text = *texts[key]
		}
	}
	lists := other.lists()
	for key, list := range v.lists() {
		if *list == nil {
			*list = *lists[key]
		}
	}
	custom := map[string]FieldValue{}
	maps.Copy(custom, other.CustomFields)
	maps.Copy(custom, v.CustomFields)
	v.CustomFields = custom
	return v
}

// savedValueViewer returns whether the user may know that a template has a value in the field
// with a key, for a work item or scope on. defined are the custom fields of the workspace,
// and nobody knows of another one. s has to hold the scope of the whole workspace.
func (s AccessState) savedValueViewer(userID string, on Resource, defined []CustomField) func(key string) bool {
	decision, views := s.DecideOn(userID, on), s.fieldViewer(userID, on, ManageFields)
	return func(key string) bool {
		if isStandardFieldKey(key) {
			return decision.viewsItemField(key)
		}
		return slices.ContainsFunc(defined, func(f CustomField) bool { return f.Key == key }) && views(key)
	}
}
