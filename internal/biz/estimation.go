package biz

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// EstimateField is the key of the estimate of a work item, in grants, requirements and
// histories.
const EstimateField = "estimate"

const (
	// maxEstimationScales is how many a workspace can have.
	maxEstimationScales = 50
	// customScale is the kind of a scale that a team makes up.
	customScale EstimationKind = "CUSTOM"
	sizeScale   EstimationKind = "T_SHIRT"
)

// EstimationKind says what the values of an EstimationScale are. Every kind is an ordered
// list of values.
type EstimationKind string

// EstimationUnit is what the amounts of a scale count.
type EstimationUnit string

// Unit returns what the amounts count, empty for sizes and custom values.
func (k EstimationKind) Unit() EstimationUnit {
	switch k {
	case "FIBONACCI", "LINEAR":
		return "POINTS"
	case "HOURS":
		return "HOURS"
	case "DAYS":
		return "DAYS"
	default:
		return ""
	}
}

// EstimationScale is what projects of a workspace can estimate work with.
type EstimationScale struct {
	ID, WorkspaceID, Name string
	// Kind never changes.
	Kind EstimationKind
	// Values are in their order, at least one.
	Values    []EstimationValue
	CreatedAt time.Time
	// UpdatedAt is later after every change, so it tells two states apart.
	UpdatedAt time.Time
}

// EstimationValue is a choice of a scale. Work items name it by its ID, which stays when the
// label changes.
type EstimationValue struct {
	ID, Label string
	// Amount is a decimal string as parseDecimal returns it. It is empty in every value of
	// a scale or in none.
	Amount string
}

// value returns the value with id. A nil scale has none.
func (s *EstimationScale) value(id string) (_ EstimationValue, found bool) {
	if s == nil {
		return EstimationValue{}, false
	}
	i := slices.IndexFunc(s.Values, func(v EstimationValue) bool { return v.ID == id })
	if i < 0 {
		return EstimationValue{}, false
	}
	return s.Values[i], true
}

// hasAmounts reports whether the estimates of the scale have a sum.
func (s EstimationScale) hasAmounts() bool { return len(s.Values) > 0 && s.Values[0].Amount != "" }

// valued returns s with values instead of its present ones. Those without an ID are new. It
// returns a RefusedEntry for the first one that is wrong: UnknownEstimationValue,
// EstimationLabelTaken or InvalidEstimationAmount.
func (s EstimationScale) valued(values []EstimationValue) (EstimationScale, error) {
	accepted := make([]EstimationValue, len(values))
	ids, labels := map[string]bool{}, map[string]bool{}
	for i, v := range values {
		refuse := func(failure Failure) (EstimationScale, error) {
			return EstimationScale{}, RefusedEntry{EstimationValueEntry, i, failure}
		}
		if v.ID == "" {
			id, err := uuid.NewV7()
			if err != nil {
				return EstimationScale{}, err
			}
			v.ID = id.String()
		} else {
			v.ID = strings.ToLower(v.ID)
			if _, known := s.value(v.ID); !known || ids[v.ID] {
				return refuse(UnknownEstimationValue)
			}
		}
		if labels[v.Label] {
			return refuse(EstimationLabelTaken)
		}
		// The first value of a custom scale decides about the others.
		needsAmount := s.Kind != sizeScale
		if s.Kind == customScale {
			needsAmount = values[0].Amount != ""
		}
		if needsAmount != (v.Amount != "") {
			return refuse(InvalidEstimationAmount)
		}
		if needsAmount {
			amount, valid := parseDecimal(v.Amount, nil)
			if !valid || strings.HasPrefix(amount, "-") {
				return refuse(InvalidEstimationAmount)
			}
			v.Amount = amount
		}
		ids[v.ID], labels[v.Label] = true, true
		accepted[i] = v
	}
	s.Values = accepted
	return s, nil
}

// startingScales returns what a workspace starts with, one scale of each kind but the custom
// one.
func startingScales() []EstimationScale {
	amounts := func(numbers ...string) []EstimationValue {
		values := make([]EstimationValue, len(numbers))
		for i, n := range numbers {
			values[i] = EstimationValue{Label: n, Amount: n}
		}
		return values
	}
	sizes := make([]EstimationValue, 0, 6)
	for _, size := range []string{"XS", "S", "M", "L", "XL", "XXL"} {
		sizes = append(sizes, EstimationValue{Label: size})
	}
	return []EstimationScale{
		{Name: "Fibonacci", Kind: "FIBONACCI", Values: amounts("1", "2", "3", "5", "8", "13", "21")},
		{Name: "Linear", Kind: "LINEAR", Values: amounts("1", "2", "3", "4", "5", "6", "7", "8", "9", "10")},
		{Name: "T-shirt sizes", Kind: sizeScale, Values: sizes},
		{Name: "Hours", Kind: "HOURS", Values: amounts("0.5", "1", "2", "4", "8", "16", "24", "40")},
		{Name: "Days", Kind: "DAYS", Values: amounts("0.5", "1", "2", "3", "5", "10")},
	}
}

// newEstimationScale returns s, to store in the workspace, with a new UUIDv7 and values as
// EstimationScale.valued accepts them.
func newEstimationScale(s EstimationScale, workspaceID string) (EstimationScale, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return EstimationScale{}, err
	}
	values := s.Values
	s.ID, s.WorkspaceID, s.Values = id.String(), workspaceID, nil
	return s.valued(values)
}

// estimationScaleReader reads the scales of a workspace.
type estimationScaleReader interface {
	// EstimationScales returns all scales of the workspace in their order.
	EstimationScales(ctx context.Context, workspaceID string) ([]EstimationScale, error)
	// EstimationScale returns the scale with id of the workspace, or NotFound.
	EstimationScale(ctx context.Context, workspaceID, id string) (EstimationScale, error)
}

// projectScale returns the scale with which the project estimates, or nil when it does not.
func projectScale(ctx context.Context, r estimationScaleReader, p Project) (*EstimationScale, error) {
	if p.EstimationScaleID == "" {
		return nil, nil
	}
	scale, err := r.EstimationScale(ctx, p.WorkspaceID, p.EstimationScaleID)
	if err != nil {
		return nil, err
	}
	return &scale, nil
}

// estimationScaleInserter adds a scale to a workspace.
type estimationScaleInserter interface {
	// InsertEstimationScale stores s as the last one of its workspace. It returns
	// EstimationScaleNameTaken when the workspace has one of that name.
	InsertEstimationScale(ctx context.Context, s EstimationScale) error
}

// scaleSeeder stores the scales that a workspace starts with.
type scaleSeeder interface {
	estimationScaleReader
	estimationScaleInserter
	// MarkEstimationScalesSeeded keeps later seeds away from the scales of the workspace.
	MarkEstimationScalesSeeded(ctx context.Context, workspaceID string) error
}

// seedEstimationScales adds the startingScales to the workspace, which is locked or new,
// except those whose name is there already.
func seedEstimationScales(ctx context.Context, w scaleSeeder, workspaceID string) error {
	existing, err := w.EstimationScales(ctx, workspaceID)
	if err != nil {
		return err
	}
	for _, s := range startingScales() {
		if slices.ContainsFunc(existing, func(e EstimationScale) bool { return e.Name == s.Name }) {
			continue
		}
		if s, err = newEstimationScale(s, workspaceID); err != nil {
			return err
		}
		if err := w.InsertEstimationScale(ctx, s); err != nil {
			return err
		}
	}
	return w.MarkEstimationScalesSeeded(ctx, workspaceID)
}

// EstimationScaleRepo stores the estimation scales of workspaces.
type EstimationScaleRepo interface {
	memberWorkspaceReader
	estimationScaleReader
	WithEstimationScaleTransaction(context.Context, func(EstimationScaleWriter) error) error
}

// EstimationScaleWriter changes scales inside one transaction, with the workspace locked.
type EstimationScaleWriter interface {
	workspaceLocker
	estimationScaleReader
	estimationScaleInserter
	// UpdateEstimationScale stores the name of s and makes its values the only ones, in
	// their order. It fails as InsertEstimationScale does. No work item may have a value
	// that goes.
	UpdateEstimationScale(ctx context.Context, s EstimationScale) error
	// UsedEstimationValues returns the IDs of the values of the scale that work items have,
	// also those in the Trash and those whose project has another scale now.
	UsedEstimationValues(ctx context.Context, workspaceID, scaleID string) ([]string, error)
	// IsEstimationScaleChosen reports whether a project has the scale, also one in the Trash.
	IsEstimationScaleChosen(ctx context.Context, workspaceID, scaleID string) (bool, error)
	// DeleteEstimationScale removes a scale that nothing needs, with its values.
	DeleteEstimationScale(ctx context.Context, workspaceID, id string) error
}
