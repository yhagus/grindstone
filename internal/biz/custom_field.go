package biz

import (
	"context"
	"errors"
	"math/big"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/text/currency"
)

// maxCustomFields is how many custom fields a workspace can have.
const maxCustomFields = 200

// FieldType says what the values of a CustomField are.
type FieldType string

const (
	TextField       FieldType = "text"
	LongTextField   FieldType = "long_text"
	URLField        FieldType = "url"
	EmailField      FieldType = "email"
	NumberField     FieldType = "number"
	CurrencyField   FieldType = "currency"
	PercentageField FieldType = "percentage"
	DateField       FieldType = "date"
	// DateTimeField is a moment, whatever the time zone in which it was written.
	DateTimeField    FieldType = "date_time"
	CheckboxField    FieldType = "checkbox"
	SelectField      FieldType = "select"
	MultiSelectField FieldType = "multi_select"
	UserField        FieldType = "user"
	UsersField       FieldType = "users"
	// WorkItemsField refers to other work items of the workspace.
	WorkItemsField FieldType = "work_items"
)

func (t FieldType) hasOptions() bool { return t == SelectField || t == MultiSelectField }

func (t FieldType) isNumeric() bool {
	return t == NumberField || t == CurrencyField || t == PercentageField
}

// CustomField is a property of work items that a workspace defines. Its definition
// says nothing about values, so every member may read it.
type CustomField struct {
	ID, WorkspaceID string
	// Key names the field in grants, requirements and values. Like Type it never
	// changes.
	Key               string
	Name, Description string
	Type              FieldType
	Config            FieldConfig
	CreatedAt         time.Time
	// UpdatedAt is later after every change, so it tells two states apart.
	UpdatedAt time.Time
}

// FieldConfig is what a FieldType leaves open.
type FieldConfig struct {
	// Options are the values of a select in their order. Other types have none.
	Options []FieldOption
	// Currency is the ISO 4217 code of a CurrencyField, and empty otherwise.
	Currency string
	// Decimals is how many decimals a number can have. Nil allows maxDecimals.
	Decimals *int
	// Min and Max limit numbers as decimal strings. They are empty without a limit.
	Min, Max string
}

// FieldOption is a choice of a select. Values name it by its ID, which stays when the
// rest changes.
type FieldOption struct{ ID, Name, Color string }

// option returns the option with id.
func (c FieldConfig) option(id string) (_ FieldOption, found bool) {
	i := slices.IndexFunc(c.Options, func(o FieldOption) bool { return o.ID == id })
	if i < 0 {
		return FieldOption{}, false
	}
	return c.Options[i], true
}

// configured returns c in the form to store, for a field of type t that had before.
// It returns the failures InvalidFieldOptions, InvalidFieldCurrency,
// InvalidFieldDecimals, InvalidFieldMinimum and InvalidFieldMaximum, joined, for what
// does not fit the type, and a RefusedEntry for the first option that is wrong.
func (t FieldType) configured(c, before FieldConfig) (FieldConfig, error) {
	var refused error
	if t.hasOptions() != (len(c.Options) > 0) {
		refused = errors.Join(refused, InvalidFieldOptions)
	}
	if t == CurrencyField {
		if _, err := currency.ParseISO(c.Currency); err != nil {
			refused = errors.Join(refused, InvalidFieldCurrency)
		}
	} else if c.Currency != "" {
		refused = errors.Join(refused, InvalidFieldCurrency)
	}
	if c.Decimals != nil && !t.isNumeric() {
		refused = errors.Join(refused, InvalidFieldDecimals)
	}
	var fits bool
	if c.Min, fits = t.limit(c.Min, c.Decimals); !fits {
		refused = errors.Join(refused, InvalidFieldMinimum)
	}
	if c.Max, fits = t.limit(c.Max, c.Decimals); !fits || c.Min != "" && c.Max != "" && compareDecimals(c.Min, c.Max) > 0 {
		refused = errors.Join(refused, InvalidFieldMaximum)
	}
	if refused != nil {
		return FieldConfig{}, refused
	}
	var err error
	c.Options, err = identifiedOptions(c.Options, before)
	return c, err
}

// limit returns a limit of numbers in the form to store. An empty one fits every type.
func (t FieldType) limit(limit string, decimals *int) (_ string, fits bool) {
	if limit == "" {
		return "", true
	}
	canonical, valid := parseDecimal(limit, decimals)
	return canonical, valid && t.isNumeric()
}

// identifiedOptions gives the options without an ID one. The others have to be options
// of before.
func identifiedOptions(options []FieldOption, before FieldConfig) ([]FieldOption, error) {
	identified := make([]FieldOption, len(options))
	ids, names := map[string]bool{}, map[string]bool{}
	for i, o := range options {
		if o.ID == "" {
			id, err := uuid.NewV7()
			if err != nil {
				return nil, err
			}
			o.ID = id.String()
		} else {
			o.ID = strings.ToLower(o.ID)
			if _, known := before.option(o.ID); !known || ids[o.ID] {
				return nil, RefusedEntry{OptionEntry, i, UnknownFieldOption}
			}
		}
		if names[o.Name] {
			return nil, RefusedEntry{OptionEntry, i, FieldOptionNameTaken}
		}
		ids[o.ID], names[o.Name] = true, true
		identified[i] = o
	}
	return identified, nil
}

// compareDecimals compares two results of parseDecimal as cmp.Compare does.
func compareDecimals(a, b string) int {
	x, _ := new(big.Rat).SetString(a)
	y, _ := new(big.Rat).SetString(b)
	return x.Cmp(y)
}

// customFieldReader reads the definitions of a workspace.
type customFieldReader interface {
	// CustomFields returns all custom fields of the workspace by name.
	CustomFields(ctx context.Context, workspaceID string) ([]CustomField, error)
	// CustomField returns the field with id of the workspace, or NotFound.
	CustomField(ctx context.Context, workspaceID, id string) (CustomField, error)
}

// CustomFieldRepo stores the custom fields of workspaces.
type CustomFieldRepo interface {
	memberWorkspaceReader
	customFieldReader
	WithCustomFieldTransaction(context.Context, func(CustomFieldWriter) error) error
}

// CustomFieldWriter changes definitions inside one transaction, with the workspace
// locked.
type CustomFieldWriter interface {
	workspaceLocker
	customFieldReader
	// InsertCustomField stores f. It returns CustomFieldKeyTaken when the workspace has
	// a field with that key. Templates lose what they still hold for a deleted one with that
	// key, or f would disclose it.
	InsertCustomField(ctx context.Context, f CustomField) error
	// UpdateCustomField stores the name, description and config of f.
	UpdateCustomField(ctx context.Context, f CustomField) error
	// FieldDefaults returns every stored default of the field, also those of a disabled
	// entry and in the Trash.
	FieldDefaults(ctx context.Context, f CustomField) ([]FieldValue, error)
	// IsFieldEnabled reports whether a project or list enables the field, also one in
	// the Trash.
	IsFieldEnabled(ctx context.Context, f CustomField) (bool, error)
	// UsedFieldValues returns values of the field in work items, also in the Trash, such that
	// a configuration that fits them fits all others: every option in use, and of numbers the
	// smallest, the largest and the one with the most decimals. The type of the field has to
	// have options or be numeric.
	UsedFieldValues(ctx context.Context, f CustomField) ([]FieldValue, error)
	// IsFieldFilled reports whether a work item has a value in the field, also one in the
	// Trash.
	IsFieldFilled(ctx context.Context, f CustomField) (bool, error)
	// IsFieldRequired reports whether a transition of any workflow requires the field.
	IsFieldRequired(ctx context.Context, f CustomField) (bool, error)
	// IsFieldAsked reports whether an intake form asks for the field, also an archived one and
	// one in the Trash.
	IsFieldAsked(ctx context.Context, f CustomField) (bool, error)
	// RevokeField removes every grant to view or edit the field by its key from the roles of
	// the workspace, whose UpdatedAt becomes later, and returns what it removed by role.
	// It takes them from the automation rules too. Without it a role would have the grant for a later field with the same key.
	RevokeField(ctx context.Context, f CustomField) ([]RoleGrant, error)
	// DeleteCustomField removes a field that nothing needs, with the entries that
	// disable it. Call RevokeField as well.
	DeleteCustomField(ctx context.Context, f CustomField) error
}
