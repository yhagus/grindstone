package biz

import (
	"context"
	"net/mail"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

// The bounds of the values of custom fields. Lengths are in characters.
const (
	maxFieldText     = 1000
	maxFieldLongText = 50000
	maxFieldURL      = 2048
	maxFieldEmail    = 254
	// maxFieldIDs is how many options or users a value can name, and maxFieldItems how
	// many work items.
	maxFieldIDs   = 50
	maxFieldItems = 20
	// maxDecimals is how many decimals a number can have at most.
	maxDecimals = 6
)

// FieldValue is a value of a custom field, and nil is none. CustomField.value turns
// what encoding/json makes of a value into the form to store: a bool for a
// CheckboxField, a []string of IDs for a type with several, and a string otherwise.
type FieldValue any

// fieldReferences finds out whether a value can refer to all the users or work items
// with ids. Without a function no value can refer to any.
type fieldReferences struct {
	users, items func(ctx context.Context, ids []string) (bool, error)
	// kept are the IDs that are there already. A list that adds nothing to them can be longer
	// than the limit, which others can have passed with entries that they did not see.
	kept []string
}

// value returns raw in the form to store, which raw can be in already. A blank text and
// an empty list are none. It returns InvalidFieldValue for what the type, the options
// and limits of f or references do not allow. It is the only place that decides what a
// custom field can hold.
func (f CustomField) value(ctx context.Context, raw FieldValue, references fieldReferences) (FieldValue, error) {
	if ids, stored := raw.([]string); stored {
		entries := make([]any, len(ids))
		for i, id := range ids {
			entries[i] = id
		}
		raw = entries
	}
	switch raw := raw.(type) {
	case nil:
		return nil, nil
	case bool:
		if f.Type == CheckboxField {
			return raw, nil
		}
	case string:
		if f.Type == SelectField || f.Type == UserField {
			id, valid := canonicalID(raw)
			if !valid {
				return nil, InvalidFieldValue
			}
			return id, f.requireKnown(ctx, []string{id}, references)
		}
		if (f.Type == TextField || f.Type == LongTextField) && strings.TrimSpace(raw) == "" {
			return nil, nil
		}
		if text, valid := f.parse(raw); valid {
			return text, nil
		}
	case []any:
		ids, valid := f.parseIDs(raw, references.kept)
		if !valid {
			return nil, InvalidFieldValue
		}
		if len(ids) == 0 {
			return nil, nil
		}
		return ids, f.requireKnown(ctx, ids, references)
	}
	return nil, InvalidFieldValue
}

// parse returns the text of a value in the form to store. It is not valid for a type
// that holds no text.
func (f CustomField) parse(text string) (stored string, valid bool) {
	length := utf8.RuneCountInString(text)
	switch f.Type {
	case TextField:
		return text, length <= maxFieldText && storable(text)
	case LongTextField:
		return text, length <= maxFieldLongText && storable(text)
	case URLField:
		return text, length <= maxFieldURL && isWebLink(text)
	case EmailField:
		// Without a name and brackets around the address.
		address, err := mail.ParseAddress(text)
		return text, err == nil && address.Address == text && length <= maxFieldEmail
	case NumberField, CurrencyField, PercentageField:
		number, valid := parseDecimal(text, f.Config.Decimals)
		return number, valid && f.Config.permits(number)
	case DateField:
		date, err := time.Parse(time.DateOnly, text)
		return text, err == nil && datable(date)
	case DateTimeField:
		at, err := time.Parse(time.RFC3339, text)
		// PostgreSQL keeps microseconds.
		at = at.UTC().Truncate(time.Microsecond)
		return at.Format(time.RFC3339Nano), err == nil && datable(at)
	default:
		return "", false
	}
}

// parseIDs returns the IDs in raw as PostgreSQL writes them, each once. They are not
// valid for a type that holds no more than one, nor above its limit unless all are among
// kept.
func (f CustomField) parseIDs(raw []any, kept []string) (ids []string, valid bool) {
	most := maxFieldIDs
	switch f.Type {
	case MultiSelectField, UsersField:
	case WorkItemsField:
		most = maxFieldItems
	default:
		return nil, false
	}
	if len(raw) > max(most, len(kept)) {
		return nil, false
	}
	for _, entry := range raw {
		text, _ := entry.(string)
		id, valid := canonicalID(text)
		if !valid || slices.Contains(ids, id) {
			return nil, false
		}
		ids = append(ids, id)
	}
	adds := slices.ContainsFunc(ids, func(id string) bool { return !slices.Contains(kept, id) })
	return ids, len(ids) <= most || !adds
}

// requireBounded returns RefusedValues for the lists in values, which are by the key of a
// field, that have more entries than any type holds. Call it before their IDs reach a lock
// or a query, whatever fields they are for.
func requireBounded(values map[string]FieldValue) error {
	refused := RefusedValues{}
	for key, value := range values {
		if list, _ := value.([]any); len(list) > maxFieldIDs {
			refused[key] = InvalidFieldValue
		}
	}
	if len(refused) > 0 {
		return refused
	}
	return nil
}

// requireKnown returns InvalidFieldValue unless f can name everything with ids.
func (f CustomField) requireKnown(ctx context.Context, ids []string, references fieldReferences) error {
	known := references.items
	switch f.Type {
	case SelectField, MultiSelectField:
		for _, id := range ids {
			if _, found := f.Config.option(id); !found {
				return InvalidFieldValue
			}
		}
		return nil
	case UserField, UsersField:
		known = references.users
	}
	if known == nil {
		return InvalidFieldValue
	}
	all, err := known(ctx, ids)
	if err != nil {
		return err
	}
	if !all {
		return InvalidFieldValue
	}
	return nil
}

// permits reports whether a result of parseDecimal is within the limits.
func (c FieldConfig) permits(number string) bool {
	return (c.Min == "" || compareDecimals(number, c.Min) >= 0) && (c.Max == "" || compareDecimals(number, c.Max) <= 0)
}

// canonicalID returns the UUID in text as PostgreSQL writes it.
func canonicalID(text string) (id string, valid bool) {
	return strings.ToLower(text), len(text) == 36 && uuid.Validate(text) == nil
}

// storable reports whether PostgreSQL can keep text, which has no place for NUL.
func storable(text string) bool { return !strings.ContainsRune(text, 0) }

// datable reports whether at is in a year that both PostgreSQL and four digits can write.
func datable(at time.Time) bool { return at.Year() >= 1 && at.Year() <= 9999 }

// isWebLink reports whether text is an absolute http or https URL. Nobody opens it.
func isWebLink(text string) bool {
	link, err := url.Parse(text)
	return err == nil && (link.Scheme == "http" || link.Scheme == "https") && link.Hostname() != ""
}

var decimalNumber = regexp.MustCompile(`^-?[0-9]{1,15}(\.[0-9]{1,6})?$`)

// parseDecimal returns the decimal string s in the one form that is stored for its
// number, without zeros that say nothing. It is not valid with more than decimals
// that say something, or maxDecimals when that is nil.
func parseDecimal(s string, decimals *int) (canonical string, valid bool) {
	if !decimalNumber.MatchString(s) {
		return "", false
	}
	digits, negative := strings.CutPrefix(s, "-")
	whole, fraction, _ := strings.Cut(digits, ".")
	whole, fraction = strings.TrimLeft(whole, "0"), strings.TrimRight(fraction, "0")
	allowed := maxDecimals
	if decimals != nil {
		allowed = *decimals
	}
	if len(fraction) > allowed {
		return "", false
	}
	if whole == "" {
		whole = "0"
	}
	canonical = whole
	if fraction != "" {
		canonical += "." + fraction
	}
	if negative && canonical != "0" {
		canonical = "-" + canonical
	}
	return canonical, true
}
