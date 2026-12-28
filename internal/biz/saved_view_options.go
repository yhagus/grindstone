package biz

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// ViewOptions are the settings that only one layout has. Each is nil until somebody chooses,
// and stays while the view has another layout.
type ViewOptions struct {
	Spreadsheet *SpreadsheetOptions `json:"spreadsheet,omitempty"`
	Calendar    *CalendarOptions    `json:"calendar,omitempty"`
	Gantt       *GanttOptions       `json:"gantt,omitempty"`
	Timeline    *TimelineOptions    `json:"timeline,omitempty"`
}

// SpreadsheetOptions are those of the layout spreadsheet.
type SpreadsheetOptions struct {
	// ColumnWidths are in pixels, by the key of the field. The others have the width that the
	// client gives them.
	ColumnWidths map[string]int `json:"columnWidths,omitempty"`
}

// ViewScale is the period that a layout shows, or that one of its columns stands for. It is
// empty until somebody chooses.
type ViewScale string

// CalendarOptions are those of the layout calendar.
type CalendarOptions struct {
	Scale ViewScale `json:"scale,omitempty"`
}

// GanttOptions are those of the layout gantt.
type GanttOptions struct {
	Scale ViewScale `json:"scale,omitempty"`
	// Links are the kinds to draw, each once. Nil leaves the choice to the client, and an
	// empty list draws none.
	Links []DrawnKind `json:"links,omitzero"`
}

// DrawnKind is a directional RelationshipKind whose links a view draws.
type DrawnKind struct {
	KindID string `json:"kindId"`
	// First is the end whose work item comes first in time.
	First RelationshipDirection `json:"first"`
}

// TimelineOptions are those of the layout timeline. Its rows are the groups of the definition.
type TimelineOptions struct {
	Scale ViewScale `json:"scale,omitempty"`
}

// The paths of problems in ViewOptions, before the key of a field and the position of a kind.
const (
	columnWidthsPath = "spreadsheet.columnWidths."
	drawnLinksPath   = "gantt.links."
)

// optionProblems returns everything in o that the viewer cannot use now.
func (v viewReader) optionProblems(o ViewOptions) RefusedQuery {
	var problems RefusedQuery
	if o.Spreadsheet != nil {
		for _, key := range slices.Sorted(maps.Keys(o.Spreadsheet.ColumnWidths)) {
			if _, known := v.fields[key]; !known {
				problems = append(problems, QueryProblem{OptionsPart, columnWidthsPath + key, UnknownQueryField})
			}
		}
	}
	if o.Gantt != nil {
		for i, drawn := range o.Gantt.Links {
			if !slices.ContainsFunc(v.kinds, func(k RelationshipKind) bool { return k.Directional && k.ID == strings.ToLower(drawn.KindID) }) {
				problems = append(problems, QueryProblem{OptionsPart, drawnLinksPath + strconv.Itoa(i) + ".kindId", UnknownRelationshipKind})
			}
		}
	}
	return problems
}

// brokenOption returns what the path of a problem in o is about, for
// SavedViewDefinition.brokenPart: a column with its width, or a kind with its first end.
func (o ViewOptions) brokenOption(path string) []any {
	if key, isColumn := strings.CutPrefix(path, columnWidthsPath); isColumn {
		return []any{columnWidthsPath, key, o.Spreadsheet.ColumnWidths[key]}
	}
	at, _, _ := strings.Cut(strings.TrimPrefix(path, drawnLinksPath), ".")
	return []any{drawnLinksPath, o.Gantt.Links[position(at)]}
}
