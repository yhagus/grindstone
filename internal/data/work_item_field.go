package data

import (
	"context"
	"fmt"
	"slices"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// workItemFieldValue is a value of a work item in a custom field, or one entry of a list.
type workItemFieldValue struct {
	WorkspaceID, ItemID, FieldID string
	TextValue                    *string
	// The number is a decimal string and the date is written as YYYY-MM-DD.
	NumberValue, DateValue        *string
	TimeValue                     *time.Time
	BooleanValue                  *bool
	OptionID, UserID, OtherItemID *string
}

// newFieldValueRows returns what is stored of a value of i.
func newFieldValueRows(i biz.WorkItem, v biz.ItemFieldValue) ([]workItemFieldValue, error) {
	row := workItemFieldValue{WorkspaceID: i.WorkspaceID, ItemID: i.ID, FieldID: v.Field.ID}
	switch value := v.Value.(type) {
	case bool:
		row.BooleanValue = &value
	case []string:
		rows := make([]workItemFieldValue, len(value))
		for n, id := range value {
			rows[n] = row
			switch v.Field.Type {
			case biz.UsersField:
				rows[n].UserID = &id
			case biz.WorkItemsField:
				rows[n].OtherItemID = &id
			default:
				rows[n].OptionID = &id
			}
		}
		return rows, nil
	case string:
		switch v.Field.Type {
		case biz.NumberField, biz.CurrencyField, biz.PercentageField:
			row.NumberValue = &value
		case biz.DateField:
			row.DateValue = &value
		case biz.DateTimeField:
			at, err := time.Parse(time.RFC3339, value)
			if err != nil {
				return nil, err
			}
			row.TimeValue = &at
		case biz.SelectField:
			row.OptionID = &value
		case biz.UserField:
			row.UserID = &value
		default:
			row.TextValue = &value
		}
	default:
		return nil, fmt.Errorf("custom field %s cannot store %T", v.Field.Key, v.Value)
	}
	return []workItemFieldValue{row}, nil
}

// scalar returns the value of a type that holds no list.
func (row workItemFieldValue) scalar() biz.FieldValue {
	switch {
	case row.BooleanValue != nil:
		return *row.BooleanValue
	case row.TimeValue != nil:
		return row.TimeValue.UTC().Format(time.RFC3339Nano)
	}
	for _, text := range []*string{row.TextValue, row.NumberValue, row.DateValue, row.OptionID, row.UserID} {
		if text != nil {
			return *text
		}
	}
	return nil
}

// fillCustomFields gives items the values in their custom fields, or in fields alone unless
// that is nil.
func fillCustomFields(db *gorm.DB, items []biz.WorkItem, fields []biz.CustomField) error {
	ids, index := make([]string, len(items)), make(map[string]int, len(items))
	for n, i := range items {
		ids[n], index[i.ID] = i.ID, n
	}
	var rows []struct {
		Value                          workItemFieldValue `gorm:"embedded"`
		Field                          customField        `gorm:"embedded;embeddedPrefix:definition_"`
		UserName, OtherKey, OtherTitle string
	}
	query := db.Session(&gorm.Session{NewDB: true}).Table("work_item_field_values AS value").
		Select(`value.item_id, value.text_value, value.number_value::text AS number_value, to_char(value.date_value, 'YYYY-MM-DD') AS date_value, value.time_value,
			value.boolean_value, value.option_id, value.user_id, value.other_item_id,
			custom_fields.id AS definition_id, custom_fields.workspace_id AS definition_workspace_id, custom_fields.key AS definition_key, custom_fields.name AS definition_name,
			custom_fields.description AS definition_description, custom_fields.type AS definition_type, custom_fields.config AS definition_config,
			custom_fields.created_at AS definition_created_at, custom_fields.updated_at AS definition_updated_at,
			users.name AS user_name, other.key AS other_key, other.title AS other_title`).
		Joins("JOIN custom_fields ON custom_fields.id = value.field_id").
		Joins("LEFT JOIN users ON users.id = value.user_id").
		Joins("LEFT JOIN (?) AS other ON other.id = value.other_item_id", keyedWorkItems(db)).
		Where("value.item_id = ANY(?::uuid[])", anyOf(ids))
	if fields != nil {
		query = query.Where("value.field_id = ANY(?::uuid[])", anyOf(fieldIDs(fields)))
	}
	// The IDs are in order, as biz.ItemFieldValue has them.
	if err := query.Order("value.item_id, custom_fields.key, value.option_id, value.user_id, value.other_item_id").Scan(&rows).Error; err != nil {
		return err
	}
	for _, row := range rows {
		item := &items[index[row.Value.ItemID]]
		values := item.CustomFields
		if n := len(values); n == 0 || values[n-1].Field.ID != row.Field.ID {
			values = append(values, biz.ItemFieldValue{Field: row.Field.entity()})
		}
		v := &values[len(values)-1]
		var entry string
		switch v.Field.Type {
		case biz.MultiSelectField:
			entry = valueOf(row.Value.OptionID)
		case biz.UsersField:
			entry = valueOf(row.Value.UserID)
		case biz.WorkItemsField:
			entry = valueOf(row.Value.OtherItemID)
			v.Items = append(v.Items, biz.ItemReference{ID: entry, Key: row.OtherKey, Title: row.OtherTitle})
		default:
			v.Value = row.Value.scalar()
		}
		if row.Value.UserID != nil {
			v.Users = append(v.Users, biz.NamedReference{ID: *row.Value.UserID, Name: row.UserName})
		}
		if entry != "" {
			ids, _ := v.Value.([]string)
			v.Value = append(ids, entry)
		}
		item.CustomFields = values
	}
	return nil
}

func fieldIDs(fields []biz.CustomField) []string {
	ids := make([]string, len(fields))
	for i, f := range fields {
		ids[i] = f.ID
	}
	return ids
}

// keyedWorkItems selects the ID, title and current key of every work item, also in the
// Trash.
func keyedWorkItems(db *gorm.DB) *gorm.DB {
	return db.Session(&gorm.Session{NewDB: true}).Table("work_items").
		Select("work_items.id, work_items.title, work_items.deletion_id IS NOT NULL AS trashed, project_identifiers.identifier || '-' || work_item_keys.number AS key").
		Joins("JOIN work_item_keys ON work_item_keys.item_id = work_items.id AND work_item_keys.is_current").
		Joins("JOIN project_identifiers ON project_identifiers.project_id = work_items.project_id AND project_identifiers.is_current")
}

// ItemReferences implements biz.WorkItemSnapshot.
func (s *Store) ItemReferences(ctx context.Context, actor biz.Actor, workspaceID string, ids []string) ([]biz.ItemReference, error) {
	db := s.db.WithContext(ctx)
	// Only for these, or PostgreSQL decides about every work item of the workspace.
	access := workItemAccess
	access.Where, access.Args = "record.id = ANY(@ids ::uuid[])", map[string]any{"ids": anyOf(ids)}
	var found []biz.ItemReference
	err := db.Table("(?) AS other", keyedWorkItems(db)).Select("other.id, other.key, other.title").
		Joins("JOIN (?) AS visible ON visible.id = other.id", VisibleRecords(db, actor, workspaceID, access)).
		Where("other.id = ANY(?::uuid[])", anyOf(ids)).Order("other.id").Scan(&found).Error
	return found, err
}

func (w workspaceWriter) ItemReferences(ctx context.Context, actor biz.Actor, workspaceID string, ids []string) ([]biz.ItemReference, error) {
	return (&Store{db: w.tx}).ItemReferences(ctx, actor, workspaceID, ids)
}

func (w workspaceWriter) SaveFieldValues(ctx context.Context, workspaceID string, changes ...biz.ChangedValues) error {
	var ids, keys []string
	var rows []workItemFieldValue
	for _, c := range changes {
		for _, key := range c.Keys {
			ids, keys = append(ids, c.Item.ID), append(keys, key)
		}
		for _, v := range c.Item.CustomFields {
			if !slices.Contains(c.Keys, v.Field.Key) {
				continue
			}
			added, err := newFieldValueRows(c.Item, v)
			if err != nil {
				return err
			}
			rows = append(rows, added...)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteItems(ids...)
	err := tx.Exec(`DELETE FROM work_item_field_values USING unnest(?::uuid[], ?::text[]) AS replaced(item_id, key), custom_fields
		WHERE custom_fields.workspace_id = ? AND custom_fields.key = replaced.key
		AND work_item_field_values.item_id = replaced.item_id AND work_item_field_values.field_id = custom_fields.id`, anyOf(ids), anyOf(keys), workspaceID).Error
	if err != nil {
		return err
	}
	return tx.CreateInBatches(&rows, 1000).Error
}

func (w workspaceWriter) UsedFieldValues(ctx context.Context, f biz.CustomField) ([]biz.FieldValue, error) {
	query := "SELECT DISTINCT option_id::text FROM work_item_field_values WHERE workspace_id = @workspace AND field_id = @field AND option_id IS NOT NULL"
	if f.Type != biz.SelectField && f.Type != biz.MultiSelectField {
		query = `WITH used AS (SELECT number_value AS number FROM work_item_field_values WHERE workspace_id = @workspace AND field_id = @field AND number_value IS NOT NULL)
			SELECT number::text FROM (SELECT min(number) AS number FROM used UNION SELECT max(number) FROM used
				UNION SELECT * FROM (SELECT number FROM used ORDER BY scale(number) DESC LIMIT 1) AS longest) AS deciding
			WHERE number IS NOT NULL`
	}
	var used []string
	if err := w.tx.WithContext(ctx).Raw(query, map[string]any{"workspace": f.WorkspaceID, "field": f.ID}).Scan(&used).Error; err != nil {
		return nil, err
	}
	values := make([]biz.FieldValue, len(used))
	for i, value := range used {
		values[i] = value
		if f.Type == biz.MultiSelectField {
			values[i] = []string{value}
		}
	}
	return values, nil
}

func (w workspaceWriter) IsFieldFilled(ctx context.Context, f biz.CustomField) (bool, error) {
	var filled bool
	err := w.tx.WithContext(ctx).Raw("SELECT EXISTS (SELECT FROM work_item_field_values WHERE workspace_id = ? AND field_id = ?)", f.WorkspaceID, f.ID).Scan(&filled).Error
	return filled, err
}
