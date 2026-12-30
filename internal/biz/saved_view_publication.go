package biz

import (
	"context"
	"slices"
	"strings"
)

// publicFields are the standard fields that a published view can show, as far as its columns name them. Before another
// one comes in, note why the others are not here:
//
//   - assignees, primary_assignee and created_by name people, who did not agree to it.
//   - parent, cycles, modules, project and review_link lead to something else, which nobody published.
//   - description is what the team wrote for itself, with references and files.
//   - updated_at also moves when something changes that readers do not see.
//
// They do not see the key of a work item either, whose number tells how many there are. See publicFieldTypes for custom fields.
var publicFields = []string{titleField, StatusItemField, StatusEffectField, TypeItemField, PriorityItemField, EstimateField, LabelsField,
	StartDateField, DueDateField, ListField, "created_at"}

// publicFieldTypes are those of the custom fields that a published view can show. Free text, links and addresses can
// hold anything, and people and work items are left out like in the standard fields.
var publicFieldTypes = []FieldType{NumberField, CurrencyField, PercentageField, DateField, DateTimeField, CheckboxField, SelectField, MultiSelectField}

// publicStandardColumns are the columns of a view where nobody chose any.
var publicStandardColumns = []string{StatusItemField, TypeItemField, PriorityItemField, DueDateField, ListField}

// isPublic reports whether readers without an account can see the field at all.
func (f QueryField) isPublic() bool {
	if f.Custom != nil {
		return slices.Contains(publicFieldTypes, f.Custom.Type)
	}
	return slices.Contains(publicFields, f.Key)
}

func (v SavedView) published() PublishedResource { return PublishedResource{ViewPublication, v.ID} }

func (v SavedView) publishedShape() PublishedShape {
	v.Definition.Options = nil
	return PublishedShape{v.Layout, v.Definition}
}

// publicGroupBy returns the field that groups the work items for readers without an account. A board needs one.
func (v SavedView) publicGroupBy() string {
	if v.Definition.GroupBy == "" && v.Layout == BoardLayout {
		return StatusItemField
	}
	return v.Definition.GroupBy
}

// publicColumns returns the fields that v shows to readers without an account, the title first: those that the view
// shows to members, as far as isPublic allows them. That includes the field of the groups, whose headings show it, and
// the dates in a layout over time. fields has those that there are, by key.
func (v SavedView) publicColumns(fields map[string]QueryField) []QueryField {
	keys := []string{titleField}
	switch {
	case v.Definition.Properties != nil:
		keys = append(keys, v.Definition.Properties...)
	case v.Place.ListID != "":
		// All work items have the same list.
		keys = append(keys, slices.DeleteFunc(slices.Clone(publicStandardColumns), func(key string) bool { return key == ListField })...)
	default:
		keys = append(keys, publicStandardColumns...)
	}
	if slices.Contains([]ViewLayout{CalendarLayout, GanttLayout, TimelineLayout}, v.Layout) {
		keys = append(keys, StartDateField, DueDateField)
	}
	keys = append(keys, v.publicGroupBy())
	var columns []QueryField
	for _, key := range keys {
		f, known := fields[key]
		if known && f.isPublic() && !slices.ContainsFunc(columns, func(c QueryField) bool { return c.Key == key }) {
			columns = append(columns, f)
		}
	}
	return columns
}

// publicUse returns the fields by which v can find, order and group work items for readers without an account: the
// columns and nothing else. Otherwise the choice and the order of the rows would tell what no column shows.
func (v SavedView) publicUse(fields map[string]QueryField) map[string]QueryField {
	use := map[string]QueryField{}
	for _, c := range v.publicColumns(fields) {
		use[c.Key] = c
		if c.Key == StatusItemField {
			// Readers get it with the status.
			use[StatusEffectField] = fields[StatusEffectField]
		}
	}
	return use
}

// publicProblems returns the positions in v that keep it from being public, whoever asks. The definition must not
// depend on a field that is no column for readers, see publicUse. Columns that they cannot have are no
// problem, because they are only left out. fields are those that there are, or that a member may view.
func (v SavedView) publicProblems(fields map[string]QueryField) []string {
	problems := []string{}
	if !v.Shared {
		problems = append(problems, "visibility")
	}
	if v.Place.ProjectID == "" && v.Place.FolderID == "" && v.Place.ListID == "" {
		problems = append(problems, "place")
	}
	if v.Definition.Archived {
		problems = append(problems, "definition.archived")
	}
	if v.Definition.MyWork != "" {
		problems = append(problems, "definition.myWork")
	}
	_, refused := queryViewer{fields: v.publicUse(fields)}.resolveFields(WorkItemQuery{Expression: v.Definition.Filter, Sorts: v.Definition.Sorts, GroupBy: v.publicGroupBy()})
	for _, p := range refused {
		problems = append(problems, "definition."+p.Position())
	}
	return problems
}

// anonymousReader returns whoever follows a link, as an actor who is no member. Their grants say what they get: the work
// items in the scope, or in the list alone unless listID is empty, with the columns. They hold them in that scope and not
// above, so a private project or restricted folder below stays closed, and nobody else's rights matter. id is any UUID
// that belongs to no user.
func anonymousReader(id, scopeID, listID string, columns []QueryField) Actor {
	grants := []Grant{{Permission: ViewWorkItem, Condition: ConditionAll}}
	for _, c := range columns {
		if !c.Open() {
			grants = append(grants, Grant{Permission: ViewWorkItemField, Condition: ConditionAll, Target: c.Key})
		}
	}
	return Actor{UserID: id, Identity: AutomationIdentity, Draft: &AutomationAuthority{ScopeID: scopeID, ListID: listID, Grants: grants}}
}

// mayPublish reports whether the actor may publish v, which is in p. They need PublishView there besides the right to
// change the view, and may give nobody more than they have: every work item and field that readers get, wherever
// below the place that is.
func (p foundPlace) mayPublish(v SavedView) bool {
	if !p.permits(v) || !p.publishes {
		return false
	}
	given := anonymousReader("", p.scopeID, "", v.publicColumns(allQueryFields(p.custom))).Draft
	reached := []string{p.scopeID}
	if v.Place.ListID == "" {
		reached = p.viewer.access.inheriting(p.scopeID)
	}
	for _, scopeID := range reached {
		held := p.viewer.access.Decide(p.viewer.userID, scopeID)
		for _, g := range given.Grants {
			if !held.Permits(Action{Permission: g.Permission, Target: g.Target}) {
				return false
			}
		}
	}
	return true
}

// mayWithdraw reports whether the actor may end the publication of v, which is in p. That only takes readers away, so
// either right is enough.
func (p foundPlace) mayWithdraw(v SavedView) bool { return p.permits(v) || v.Shared && p.publishes }

// inheriting returns the scope with scopeID and those below it that a role there reaches.
func (s AccessState) inheriting(scopeID string) []string {
	holder := RoleHolder{ScopeID: scopeID}
	s.Assignments = map[RoleHolder][]string{holder: {""}}
	var reached []string
	for id := range s.Scopes {
		if s.decidingScope(holder.UserID, id).ID == scopeID {
			reached = append(reached, id)
		}
	}
	return reached
}

// audienceOf returns the nearest scope at or above the one with scopeID that ends inheritance, empty for none.
func (s AccessState) audienceOf(scopeID string) string {
	for range s.Scopes {
		scope := s.Scopes[scopeID]
		if scope.Restricted {
			return scope.ID
		}
		scopeID = scope.ParentID
	}
	return ""
}

// publications returns what the actor knows about the publications of views, which are in p, by the ID of the view.
func (p foundPlace) publications(ctx context.Context, r publicationReader, views []SavedView) (map[string]PublicationState, error) {
	enabled, err := r.PublicSharing(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(views))
	for i, v := range views {
		ids[i] = v.ID
	}
	published, err := r.Publications(ctx, p.viewer.access.WorkspaceID, ViewPublication, ids)
	if err != nil {
		return nil, err
	}
	fields := allQueryFields(p.custom)
	states := make(map[string]PublicationState, len(views))
	for _, v := range views {
		var current *Publication
		if found, is := published[v.ID]; is {
			found.Holds = found.Holds && len(v.publicProblems(fields)) == 0
			current = &found
		}
		states[v.ID] = newPublicationState(enabled, current, p.mayPublish(v), p.mayWithdraw(v))
	}
	return states, nil
}

// republish decides what the change of v, which is stored already, means for its publication. A view that becomes personal
// is withdrawn, because nobody but its owner could do that later. The link of former, which is nil without one, goes on
// if it worked until now and the actor could publish the view as it is now. Otherwise a change of its PublishedShape closes
// it, until the view is as it was or somebody publishes it again.
func (p foundPlace) republish(ctx context.Context, w SavedViewWriter, actor Actor, v SavedView, former *Publication) error {
	switch {
	case former == nil:
		return nil
	case !v.Shared:
		return withdraw(ctx, w, actor, v.WorkspaceID, v.published())
	case !former.Holds || !p.mayPublish(v) || len(v.publicProblems(p.viewer.fields)) > 0:
		return nil
	}
	former.View = new(v.publishedShape())
	return w.AcceptPublishedShape(ctx, *former)
}

// Publish lets everybody who has the link read the work items of the view with id. foundPlace.mayPublish says
// who may. A view whose link works keeps it. Publish returns SavedViewNotPublishable for a view with
// PublicProblems, and PublicSharingDisabled while the installation lets nobody in.
func (uc SavedViewUsecase) Publish(ctx context.Context, actor Actor, workspaceID, id string) (ReachedView, error) {
	return uc.changeAudience(ctx, actor, workspaceID, id, AuditSavedViewPublish, viewChange{permits: foundPlace.mayPublish, apply: func(w SavedViewWriter, p foundPlace, v SavedView) error {
		if len(v.publicProblems(p.viewer.fields)) > 0 {
			return SavedViewNotPublishable
		}
		return publish(ctx, w, actor, Publication{WorkspaceID: v.WorkspaceID, Of: v.published(), AudienceID: p.viewer.access.audienceOf(p.scopeID),
			View: new(v.publishedShape())})
	}})
}

// Withdraw ends the link to the view with id for good, also in an archived project and while public sharing is off.
// foundPlace.mayWithdraw says who may. A view that is not published stays as it is.
func (uc SavedViewUsecase) Withdraw(ctx context.Context, actor Actor, workspaceID, id string) (ReachedView, error) {
	return uc.changeAudience(ctx, actor, workspaceID, id, AuditSavedViewWithdraw, viewChange{permits: foundPlace.mayWithdraw, whenArchived: true, apply: func(w SavedViewWriter, _ foundPlace, v SavedView) error {
		return withdraw(ctx, w, actor, v.WorkspaceID, v.published())
	}})
}

// changeAudience makes c, which leaves the view itself alone, and returns the view.
func (uc SavedViewUsecase) changeAudience(ctx context.Context, actor Actor, workspaceID, id string, action AuditAction, c viewChange) (saved ReachedView, err error) {
	id = strings.ToLower(id)
	event := AuditEvent{Action: action, TargetType: TargetWorkspace, TargetID: workspaceID, Details: map[string]any{"view_id": id}}
	shared, apply := false, c.apply
	defer func() {
		if shared {
			uc.Audit.Result(ctx, event, err)
		}
	}()
	c.shared = &shared
	c.apply = func(w SavedViewWriter, p foundPlace, v SavedView) (err error) {
		if err := apply(w, p, v); err != nil {
			return err
		}
		saved, err = p.reached(ctx, w, v)
		return err
	}
	if err := uc.change(ctx, actor, workspaceID, id, c); err != nil {
		return ReachedView{}, err
	}
	return saved, nil
}

// Publications returns who published and withdrew the view with id, the latest first. Whoever finds the view may
// know.
func (uc SavedViewUsecase) Publications(ctx context.Context, actor Actor, workspaceID, id string) (history []PublicationEntry, err error) {
	err = uc.Repo.WithSavedViewSnapshot(ctx, func(r SavedViewSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		v, err := r.SavedView(ctx, workspace.ID, actor.UserID, id)
		if err != nil {
			return err
		}
		if _, err := findPlace(ctx, r, actor, workspace.ID, v.Place); err != nil {
			return err
		}
		publications, err := r.PublicationsOf(ctx, workspace.ID, v.published())
		history = publicationHistory(publications)
		return err
	})
	return history, err
}
