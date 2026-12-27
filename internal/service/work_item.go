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
	form, err := s.Items.Form(ctx, CurrentActor(ctx), in.WorkspaceId, in.ListId)
	if err != nil {
		return nil, err
	}
	out := &v1.WorkItemForm{StatusId: form.StatusID, TypeId: form.TypeID, PriorityId: form.PriorityID, Types: workItemTypeViews(form.Types).Items,
		Priorities: priorityViews(form.Priorities), EditableFields: form.EditableFields}
	for _, status := range form.Statuses {
		out.Statuses = append(out.Statuses, &v1.WorkItemForm_Status{Id: status.ID, Name: status.Name, Color: status.Color, Effect: string(status.Effect)})
	}
	for _, l := range form.Labels {
		out.Labels = append(out.Labels, labelView(l))
	}
	if out.Fields, err = configuredFieldViews(form.Fields); err != nil {
		return nil, err
	}
	return out, nil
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
	matching := biz.WorkItemFilter{ProjectID: in.GetProjectId(), ListID: in.GetListId(), Query: in.GetQuery()}
	items, total, err := s.Items.WorkItems(ctx, CurrentActor(ctx), in.WorkspaceId, matching, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListWorkItemsResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, i := range items {
		view := workItemView(i)
		view.Description = nil
		out.Items = append(out.Items, view)
	}
	return out, nil
}

func (s *WorkItemService) CreateWorkItem(ctx context.Context, in *v1.CreateWorkItemRequest) (*v1.WorkItemView, error) {
	return workItemReply(s.Items.Create(ctx, CurrentActor(ctx), in.WorkspaceId, biz.NewWorkItem{ListID: in.ListId, StatusID: in.StatusId, WorkItemValues: biz.WorkItemValues{
		Title: &in.Title, TypeID: in.TypeId, PriorityID: in.PriorityId, Description: in.Description, LabelIDs: listOf(in.LabelIds), AssigneeIDs: listOf(in.Assignees),
		PrimaryAssigneeID: in.PrimaryAssigneeId, StartDate: in.StartDate, DueDate: in.DueDate, ReviewLink: in.ReviewLink}}))
}

func (s *WorkItemService) GetWorkItem(ctx context.Context, in *v1.GetWorkItemRequest) (*v1.WorkItemView, error) {
	return workItemReply(s.Items.WorkItem(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId))
}

func (s *WorkItemService) FindWorkItem(ctx context.Context, in *v1.FindWorkItemRequest) (*v1.WorkItemView, error) {
	return workItemReply(s.Items.WorkItemAt(ctx, CurrentActor(ctx), in.WorkspaceId, in.Key))
}

func (s *WorkItemService) UpdateWorkItem(ctx context.Context, in *v1.UpdateWorkItemRequest) (*v1.WorkItemView, error) {
	return workItemReply(s.Items.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, biz.WorkItemPatch{From: in.UpdatedAt.AsTime(), WorkItemValues: biz.WorkItemValues{
		Title: in.Title, TypeID: in.TypeId, PriorityID: in.PriorityId, Description: in.Description, LabelIDs: listOf(in.LabelIds), AssigneeIDs: listOf(in.Assignees),
		PrimaryAssigneeID: in.PrimaryAssigneeId, StartDate: in.StartDate, DueDate: in.DueDate, ReviewLink: in.ReviewLink}}))
}

func (s *WorkItemService) ListWorkItemActivities(ctx context.Context, in *v1.ListWorkItemActivitiesRequest) (*v1.ListWorkItemActivitiesResponse, error) {
	entries, more, err := s.Items.Activities(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.GetCursor(), int(in.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &v1.ListWorkItemActivitiesResponse{}
	for _, e := range entries {
		// Every actor is a user until automations exist.
		view := &v1.ListWorkItemActivitiesResponse_Activity{Id: e.ID, Kind: string(e.Kind), At: timestamppb.New(e.At),
			Actor: &v1.ListWorkItemActivitiesResponse_Actor{Kind: "user", Id: optional(e.Actor.ID), Name: optional(e.Actor.Name)}}
		for _, c := range e.Changes {
			before, err := structpb.NewValue(c.Before)
			if err != nil {
				return nil, err
			}
			after, err := structpb.NewValue(c.After)
			if err != nil {
				return nil, err
			}
			view.Changes = append(view.Changes, &v1.ListWorkItemActivitiesResponse_Change{Field: c.Field, Before: before, After: after})
		}
		out.Items = append(out.Items, view)
	}
	if more {
		out.NextCursor = &entries[len(entries)-1].ID
	}
	return out, nil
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

func workItemReply(i biz.ReachedWorkItem, err error) (*v1.WorkItemView, error) {
	if err != nil {
		return nil, err
	}
	return workItemView(i), nil
}

// workItemView leaves out every field that the caller may not view.
func workItemView(i biz.ReachedWorkItem) *v1.WorkItemView {
	out := &v1.WorkItemView{Id: i.ID, Key: i.Key, Title: i.Title, ListId: i.ListID, ProjectId: i.ProjectID, StatusId: i.Status.ID,
		Status:         &v1.WorkItemView_Status{Name: i.Status.Name, Color: i.Status.Color, Effect: string(i.Status.Effect)},
		EditableFields: i.EditableFields(), CreatedAt: timestamppb.New(i.CreatedAt), UpdatedAt: timestamppb.New(i.UpdatedAt)}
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
	if i.Views(biz.LabelsField) {
		out.LabelIds = &v1.WorkItemView_LabelIds{}
		for _, l := range i.Labels {
			out.LabelIds.Values = append(out.LabelIds.Values, l.ID)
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
