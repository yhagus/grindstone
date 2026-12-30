package service

import (
	"context"

	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// WorkItemService serves the work items of a workspace.
type WorkItemService struct {
	v1.UnimplementedWorkItemServiceServer
	Items biz.WorkItemUsecase
}

func (s *WorkItemService) GetWorkItemForm(ctx context.Context, in *v1.GetWorkItemFormRequest) (*v1.WorkItemForm, error) {
	form, err := s.Items.Form(ctx, CurrentActor(ctx), in.WorkspaceId, in.ListId, biz.FormStart{TemplateID: in.GetTemplateId(), DraftID: in.GetDraftId()})
	if err != nil {
		return nil, err
	}
	out := &v1.WorkItemForm{StatusId: form.StatusID, TypeId: form.TypeID, PriorityId: form.PriorityID, Types: workItemTypeViews(form.Types).Items,
		Priorities: priorityViews(form.Priorities), EditableFields: form.EditableFields, EstimationScale: estimationScaleView(form.Scale)}
	for _, status := range form.Statuses {
		out.Statuses = append(out.Statuses, &v1.WorkItemForm_Status{Id: status.ID, Name: status.Name, Color: status.Color, Effect: string(status.Effect)})
	}
	for _, l := range form.Labels {
		out.Labels = append(out.Labels, labelView(l))
	}
	if form.Assignee.ID != "" {
		out.DefaultAssignee = &v1.WorkItemView_Person{Id: form.Assignee.ID, Name: form.Assignee.Name}
	}
	if out.Fields, err = configuredFieldViews(form.Fields); err != nil {
		return nil, err
	}
	if form.Start == nil {
		return out, nil
	}
	out.HasHiddenDropped = form.Start.HiddenDropped
	for _, d := range form.Start.Dropped {
		out.Dropped = append(out.Dropped, &v1.WorkItemForm_Dropped{Key: d.Key, Name: d.Name})
	}
	for _, p := range form.Start.People {
		out.People = append(out.People, &v1.WorkItemView_Person{Id: p.ID, Name: p.Name})
	}
	for _, i := range form.Start.Items {
		out.Items = append(out.Items, &v1.WorkItemForm_Item{Id: i.ID, Key: i.Key, Title: i.Title})
	}
	out.Values, err = savedValuesView(form.Start.Values)
	return out, err
}

func (s *WorkItemService) ListAssignableMembers(ctx context.Context, in *v1.ListAssignableMembersRequest) (*v1.ListAssignableMembersResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	members, total, err := s.Items.AssignableMembers(ctx, CurrentActor(ctx), in.WorkspaceId, in.ListId, in.GetQuery(), int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListAssignableMembersResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, m := range members {
		out.Items = append(out.Items, &v1.ListAssignableMembersResponse_Member{Id: m.UserID, Name: m.Name, Email: m.Email})
	}
	return out, nil
}

func (s *WorkItemService) ListWorkItems(ctx context.Context, in *v1.ListWorkItemsRequest) (*v1.ListWorkItemsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	matching := biz.WorkItemFilter{ProjectID: in.GetProjectId(), FolderID: in.GetFolderId(), ListID: in.GetListId(), Query: in.GetQuery(), Archived: in.GetArchived()}
	found, err := s.Items.WorkItems(ctx, CurrentActor(ctx), in.WorkspaceId, matching, in.GetCursor(), int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	return &v1.ListWorkItemsResponse{Items: listedWorkItems(found.Items), Page: page, Limit: limit, Total: int32(found.Total), NextCursor: optional(found.Cursor)}, nil
}

func (s *WorkItemService) QueryWorkItems(ctx context.Context, in *v1.QueryWorkItemsRequest) (*v1.QueryWorkItemsResponse, error) {
	q := biz.WorkItemQuery{WorkItemFilter: biz.WorkItemFilter{ProjectID: in.GetProjectId(), FolderID: in.GetFolderId(), ListID: in.GetListId(), Query: in.GetQuery(), Archived: in.GetArchived()},
		Sorts: workItemSorts(in.Sorts), GroupBy: in.GetGroupBy(), Group: in.Group, TimeZone: in.GetTimeZone(), Fields: in.Fields, GroupLimit: int(in.GetGroupLimit()), MyWork: biz.MyWorkGroup(in.GetMyWork())}
	if in.ItemIds != nil {
		q.ItemIDs = in.ItemIds.Values
	}
	if in.Schedule != nil {
		q.Schedule = &biz.WorkItemSchedule{From: in.Schedule.GetFrom(), To: in.Schedule.GetTo(), Undated: in.Schedule.GetUndated()}
	}
	if in.Filter != nil {
		q.Expression = new(workItemExpression(in.Filter))
	}
	found, err := s.Items.Query(ctx, CurrentActor(ctx), in.WorkspaceId, q, in.GetCursor(), int(in.GetLimit()))
	if err != nil {
		return nil, err
	}
	views := func(items []biz.ReachedWorkItem) ([]*v1.WorkItemView, error) {
		views := listedWorkItems(items)
		if len(in.Fields) == 0 {
			return views, nil
		}
		for n, i := range items {
			var err error
			if views[n].CustomFields, err = customFieldViews(i); err != nil {
				return nil, err
			}
		}
		return views, nil
	}
	out := &v1.QueryWorkItemsResponse{Total: int32(found.Total)}
	if out.Items, err = views(found.Items); err != nil {
		return nil, err
	}
	for _, g := range found.Groups {
		view := &v1.QueryWorkItemsResponse_Group{Value: g.Value, Count: int32(g.Count)}
		if start, filled := found.Starts[g.Value]; filled {
			items, err := views(start.Items)
			if err != nil {
				return nil, err
			}
			view.Items, view.NextCursor = &v1.QueryWorkItemsResponse_Items{Values: items}, optional(start.Cursor)
		}
		out.Groups = append(out.Groups, view)
	}
	if len(in.Fields) > 0 {
		out.References = &v1.QueryWorkItemsResponse_References{}
		for _, r := range found.References {
			out.References.Values = append(out.References.Values, &v1.QueryWorkItemsResponse_Reference{Id: r.ID, Key: r.Key, Title: r.Title})
		}
	}
	if found.Cursor != "" {
		out.NextCursor = &found.Cursor
	}
	return out, nil
}

func (s *WorkItemService) GetMyWorkCounts(ctx context.Context, in *v1.GetMyWorkCountsRequest) (*v1.MyWorkCounts, error) {
	counts, err := s.Items.MyWorkCounts(ctx, CurrentActor(ctx), in.WorkspaceId, in.GetTimeZone())
	if err != nil {
		return nil, err
	}
	of := func(g biz.MyWorkGroup) int32 { return int32(counts[g]) }
	return &v1.MyWorkCounts{Today: of(biz.DueToday), Overdue: of(biz.Overdue), Upcoming: of(biz.Upcoming), NoDueDate: of(biz.WithoutDueDate),
		Created: of(biz.CreatedByMe), Subscribed: of(biz.FollowedByMe), Delegated: of(biz.DelegatedByMe), Completed: of(biz.CompletedWork)}, nil
}

// listedWorkItems returns the replies for work items in a list.
func listedWorkItems(items []biz.ReachedWorkItem) []*v1.WorkItemView {
	views := make([]*v1.WorkItemView, len(items))
	for n, i := range items {
		views[n] = workItemView(i)
		views[n].Description, views[n].DescriptionMentions, views[n].DescriptionAttachments = nil, nil, nil
	}
	return views
}

func (s *WorkItemService) CreateWorkItem(ctx context.Context, in *v1.CreateWorkItemRequest) (*v1.WorkItemView, error) {
	created, err := s.Items.Create(ctx, CurrentActor(ctx), in.WorkspaceId, biz.NewWorkItem{ListID: in.ListId, StatusID: in.StatusId, ParentID: in.GetParentId(), DraftID: in.GetDraftId(), WorkItemValues: biz.WorkItemValues{
		Title: &in.Title, TypeID: in.TypeId, PriorityID: in.PriorityId, EstimateID: in.EstimateId, Description: in.Description, LabelIDs: listOf(in.LabelIds), AssigneeIDs: listOf(in.Assignees),
		PrimaryAssigneeID: in.PrimaryAssigneeId, StartDate: in.StartDate, DueDate: in.DueDate, ReviewLink: in.ReviewLink, CustomFields: fieldValues(in.CustomFields)}})
	return workItemReply(created, err)
}

func (s *WorkItemService) GetWorkItem(ctx context.Context, in *v1.GetWorkItemRequest) (*v1.WorkItemView, error) {
	return workItemReply(s.Items.WorkItem(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId))
}

func (s *WorkItemService) FindWorkItem(ctx context.Context, in *v1.FindWorkItemRequest) (*v1.WorkItemView, error) {
	return workItemReply(s.Items.WorkItemAt(ctx, CurrentActor(ctx), in.WorkspaceId, in.Key))
}

func (s *WorkItemService) UpdateWorkItem(ctx context.Context, in *v1.UpdateWorkItemRequest) (*v1.WorkItemView, error) {
	patch := biz.WorkItemPatch{From: in.UpdatedAt.AsTime(), StatusID: in.StatusId, ExpectedStatusID: in.GetExpectedStatusId(), Confirmed: in.GetConfirmed(), WorkItemValues: biz.WorkItemValues{
		Title: in.Title, TypeID: in.TypeId, PriorityID: in.PriorityId, EstimateID: in.EstimateId, Description: in.Description, LabelIDs: listOf(in.LabelIds), AssigneeIDs: listOf(in.Assignees),
		PrimaryAssigneeID: in.PrimaryAssigneeId, StartDate: in.StartDate, DueDate: in.DueDate, ReviewLink: in.ReviewLink, CustomFields: fieldValues(in.CustomFields)}}
	return workItemReply(s.Items.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, patch))
}

func (s *WorkItemService) ChangeWorkItemParent(ctx context.Context, in *v1.ChangeWorkItemParentRequest) (*v1.WorkItemView, error) {
	return workItemReply(s.Items.ChangeParent(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.UpdatedAt.AsTime(), in.GetParentId()))
}

func (s *WorkItemService) ArchiveWorkItem(ctx context.Context, in *v1.ArchiveWorkItemRequest) (*v1.WorkItemView, error) {
	return workItemReply(s.Items.Archive(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.UpdatedAt.AsTime()))
}

func (s *WorkItemService) UnarchiveWorkItem(ctx context.Context, in *v1.UnarchiveWorkItemRequest) (*v1.WorkItemView, error) {
	return workItemReply(s.Items.Unarchive(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.UpdatedAt.AsTime()))
}

func (s *WorkItemService) ListSubItems(ctx context.Context, in *v1.ListSubItemsRequest) (*v1.ListSubItemsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	found, err := s.Items.SubItems(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	return &v1.ListSubItemsResponse{Items: listedWorkItems(found.Items), Page: page, Limit: limit, Total: int32(found.Total),
		HiddenCount: int32(found.Hidden), FinishedCount: int32(found.Finished)}, nil
}

func (s *WorkItemService) ListWorkItemActivities(ctx context.Context, in *v1.ListWorkItemActivitiesRequest) (*v1.ListWorkItemActivitiesResponse, error) {
	entries, more, err := s.Items.Activities(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.GetCursor(), int(in.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &v1.ListWorkItemActivitiesResponse{}
	for _, e := range entries {
		view := &v1.WorkItemActivity{Id: e.ID, Kind: string(e.Kind), At: timestamppb.New(e.At), Actor: activityActor(e), Automation: automationSource(e.Automation)}
		for _, c := range e.Changes {
			before, err := structpb.NewValue(c.Before)
			if err != nil {
				return nil, err
			}
			after, err := structpb.NewValue(c.After)
			if err != nil {
				return nil, err
			}
			view.Changes = append(view.Changes, &v1.WorkItemActivity_FieldChange{Field: c.Field, Before: before, After: after})
		}
		out.Items = append(out.Items, view)
	}
	if more {
		out.NextCursor = &entries[len(entries)-1].ID
	}
	return out, nil
}

func activityActor(e biz.WorkItemActivity) *v1.WorkItemActivity_Actor {
	if e.Automation.RunID != "" {
		return &v1.WorkItemActivity_Actor{Kind: "automation", Id: optional(e.Automation.IdentityID), Name: optional(e.Automation.RuleName)}
	}
	return &v1.WorkItemActivity_Actor{Kind: "user", Id: optional(e.Actor.ID), Name: optional(e.Actor.Name)}
}

// automationSource returns nil for what no rule did.
func automationSource(a biz.AutomationSource) *v1.AutomationSource {
	if a.RunID == "" {
		return nil
	}
	return &v1.AutomationSource{IdentityId: optional(a.IdentityID), RuleId: optional(a.RuleID), RuleName: optional(a.RuleName), RunId: a.RunID, IsHidden: a.Hidden, Initiator: knownPerson(a.Initiator)}
}

func (s *WorkItemService) FollowWorkItem(ctx context.Context, in *v1.FollowWorkItemRequest) (*v1.WorkItemSubscription, error) {
	return subscriptionReply(s.Items.Follow(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, true))
}

func (s *WorkItemService) UnfollowWorkItem(ctx context.Context, in *v1.UnfollowWorkItemRequest) (*v1.WorkItemSubscription, error) {
	return subscriptionReply(s.Items.Follow(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, false))
}

func subscriptionReply(following bool, err error) (*v1.WorkItemSubscription, error) {
	if err != nil {
		return nil, err
	}
	return &v1.WorkItemSubscription{IsFollowing: following}, nil
}

// idList is a message that holds a list, so that a request can leave the list out.
type idList interface {
	comparable
	GetValues() []string
}

// listOf returns nil for a list that the request leaves out.
func listOf[L idList](in L) *[]string {
	var absent L
	if in == absent {
		return nil
	}
	return new(in.GetValues())
}

// fieldValues returns the values that a request names by the keys of custom fields.
func fieldValues(in map[string]*structpb.Value) map[string]biz.FieldValue {
	values := make(map[string]biz.FieldValue, len(in))
	for key, value := range in {
		values[key] = value.AsInterface()
	}
	return values
}

func workItemReply(i biz.ReachedWorkItem, err error) (*v1.WorkItemView, error) {
	if err != nil {
		return nil, err
	}
	if !i.Viewable() {
		return blindWorkItemView(i), nil
	}
	view := workItemView(i)
	view.IsFollowing = new(i.Following())
	switch source, passage := i.Source(), i.SourcePassage(); {
	case passage != nil:
		view.SourcePage = &v1.WorkItemView_SourcePage{Id: passage.Page.ID, Title: passage.Page.Name, Passage: &v1.WorkItemView_SourcePage_Passage{Id: passage.ID, Quote: passage.Quote}}
	case source != nil && source.Page.ID != "":
		view.SourcePage = &v1.WorkItemView_SourcePage{Id: source.Page.ID, Title: source.Page.Name, Comment: &v1.WorkItemView_SourcePage_Comment{Id: source.ID, ThreadId: source.ThreadID}}
	case source != nil:
		view.SourceComment = &v1.WorkItemView_SourceComment{Id: source.ID, ThreadId: source.ThreadID, ItemId: source.Item.ID, ItemKey: source.Item.Key, ItemTitle: source.Item.Title}
	}
	if source := i.Schedule(); source != nil {
		at := recurringDate(source.At)
		view.SourceSchedule = &v1.WorkItemView_SourceSchedule{Id: optional(source.ID), Name: source.Name, LocalTime: at.LocalTime, UtcOffset: at.UtcOffset, At: at.At}
	}
	if source := i.SourceRequest(); source.ID != "" {
		view.SourceRequest = &v1.WorkItemView_SourceRequest{Id: source.ID, ProjectId: source.ProjectID, Title: source.Title}
	}
	if view.CustomFields, err = customFieldViews(i); err != nil {
		return nil, err
	}
	return view, nil
}

// customFieldViews returns the custom fields of a work item that the caller may view.
func customFieldViews(i biz.ReachedWorkItem) (*structpb.Struct, error) {
	view := &structpb.Struct{Fields: map[string]*structpb.Value{}}
	for key, value := range i.VisibleValues() {
		var err error
		if view.Fields[key], err = fieldValueView(value); err != nil {
			return nil, err
		}
	}
	return view, nil
}

// blindWorkItemView is for whoever changed a work item that they may not view.
func blindWorkItemView(i biz.ReachedWorkItem) *v1.WorkItemView {
	return &v1.WorkItemView{Id: i.ID, UpdatedAt: timestamppb.New(i.UpdatedAt)}
}

// workItemView leaves out every field that the caller may not view, and all custom fields.
func workItemView(i biz.ReachedWorkItem) *v1.WorkItemView {
	out := &v1.WorkItemView{Id: i.ID, Key: &i.Key, Title: &i.Title, ListId: &i.ListID, ProjectId: &i.ProjectID, StatusId: &i.Status.ID,
		Status:         &v1.WorkItemView_Status{Name: i.Status.Name, Color: i.Status.Color, Effect: string(i.Status.Effect)},
		EditableFields: &v1.WorkItemView_FieldKeys{Values: i.EditableFields()}, Transitions: &v1.WorkItemView_Transitions{}, CreatedAt: timestamppb.New(i.CreatedAt), UpdatedAt: timestamppb.New(i.UpdatedAt)}
	for _, t := range i.GrantedTransitions() {
		out.Transitions.Values = append(out.Transitions.Values, &v1.WorkItemView_Transition{Id: t.ID, ToStatusId: t.ToStatusID})
	}
	if parent, hidden := i.VisibleParent(); parent != nil {
		out.Parent = &v1.WorkItemView_Parent{Id: &parent.ID, Key: &parent.Key, Title: &parent.Title}
	} else if hidden {
		out.Parent = &v1.WorkItemView_Parent{IsHidden: true}
	}
	if i.CreatedBy.ID != "" {
		out.CreatedBy = &v1.WorkItemView_Person{Id: i.CreatedBy.ID, Name: i.CreatedBy.Name}
	}
	if i.ArchivedAt != nil {
		out.ArchivedAt = timestamppb.New(*i.ArchivedAt)
	}
	for key, field := range map[string]struct {
		view  **string
		value string
	}{
		biz.TypeItemField: {&out.TypeId, i.Type.ID}, biz.PriorityItemField: {&out.PriorityId, i.Priority.ID}, biz.DescriptionField: {&out.Description, i.Description},
		biz.StartDateField: {&out.StartDate, i.StartDate}, biz.DueDateField: {&out.DueDate, i.DueDate}, biz.ReviewLinkItemField: {&out.ReviewLink, i.ReviewLink},
	} {
		if i.Views(key) {
			*field.view = &field.value
		}
	}
	if i.Views(biz.DescriptionField) {
		out.DescriptionMentions = &v1.TextMentions{Values: textMentions(i.DescribedPeople())}
		out.DescriptionAttachments = &v1.TextAttachments{Values: textAttachments(i.DescribedFiles())}
	}
	if i.Estimates() {
		out.EstimateId, out.EstimateLabel = &i.Estimate.ID, &i.Estimate.Name
	}
	if i.Views(biz.LabelsField) {
		out.LabelIds = &v1.WorkItemView_LabelIds{}
		for _, l := range i.Labels {
			out.LabelIds.Values = append(out.LabelIds.Values, l.ID)
		}
	}
	if i.Views(biz.CyclesField) {
		out.Cycles = &v1.WorkItemView_Cycles{}
		for _, c := range i.Cycles {
			out.Cycles.Values = append(out.Cycles.Values, &v1.WorkItemView_Cycle{Id: c.ID, Name: c.Name, State: string(c.State)})
		}
	}
	if i.Views(biz.ModulesField) {
		out.Modules = &v1.WorkItemView_Modules{}
		for _, m := range i.Modules {
			if !m.Archived {
				out.Modules.Values = append(out.Modules.Values, &v1.WorkItemView_Module{Id: m.ID, Name: m.Name})
			}
		}
	}
	if i.Views(biz.AssigneesField) {
		out.Assignees = &v1.WorkItemView_Assignees{}
		for _, a := range i.Assignees {
			view := &v1.WorkItemView_Assignee{Id: a.ID, Name: a.Name}
			if i.Views(biz.PrimaryField) {
				view.IsPrimary = &a.Primary
			}
			out.Assignees.Values = append(out.Assignees.Values, view)
		}
	}
	return out
}
