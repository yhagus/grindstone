package biz

// WorkItemChange names what one change of a work item touches.
type WorkItemChange struct {
	// Fields are the keys of the fields that get a value.
	Fields                  []string
	Relationships, SubItems bool
	// FromStatus is the status that the work item has now. The change moves it to
	// ToStatus unless both are the same.
	FromStatus, ToStatus string
}

// Actions returns every action that the change takes. Whoever makes it needs all
// of them, see RequireActions.
func (c WorkItemChange) Actions() []Action {
	var actions []Action
	for _, field := range c.Fields {
		actions = append(actions, Action{Permission: EditWorkItemField, Target: field})
	}
	if c.Relationships {
		actions = append(actions, Action{Permission: EditItemRelationships})
	}
	if c.SubItems {
		actions = append(actions, Action{Permission: EditSubItems})
	}
	if c.FromStatus != c.ToStatus {
		actions = append(actions, Action{Permission: TransitionWorkItem, Target: transitionTarget(c.FromStatus, c.ToStatus)})
	}
	return actions
}
