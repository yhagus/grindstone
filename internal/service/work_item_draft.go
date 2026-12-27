package service

import (
	"context"

	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// WorkItemDraftService serves the drafts of the caller.
type WorkItemDraftService struct {
	v1.UnimplementedWorkItemDraftServiceServer
	Drafts biz.WorkItemDraftUsecase
}

func (s *WorkItemDraftService) ListWorkItemDrafts(ctx context.Context, in *v1.ListWorkItemDraftsRequest) (*v1.ListWorkItemDraftsResponse, error) {
	drafts, err := s.Drafts.Drafts(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	out := &v1.ListWorkItemDraftsResponse{}
	for _, d := range drafts {
		// Both can be long, and a list does not show them.
		d.Values.Description, d.Values.CustomFields = nil, nil
		view, err := workItemDraftReply(d, nil)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, view)
	}
	return out, nil
}

func (s *WorkItemDraftService) CreateWorkItemDraft(ctx context.Context, in *v1.CreateWorkItemDraftRequest) (*v1.WorkItemDraftView, error) {
	return workItemDraftReply(s.Drafts.Create(ctx, CurrentActor(ctx), in.WorkspaceId,
		biz.WorkItemDraftPatch{ListID: in.ListId, TemplateID: in.TemplateId, Values: savedValues(in.Values)}))
}

func (s *WorkItemDraftService) GetWorkItemDraft(ctx context.Context, in *v1.GetWorkItemDraftRequest) (*v1.WorkItemDraftView, error) {
	return workItemDraftReply(s.Drafts.Draft(ctx, CurrentActor(ctx), in.WorkspaceId, in.DraftId))
}

func (s *WorkItemDraftService) UpdateWorkItemDraft(ctx context.Context, in *v1.UpdateWorkItemDraftRequest) (*v1.WorkItemDraftView, error) {
	return workItemDraftReply(s.Drafts.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.DraftId,
		biz.WorkItemDraftPatch{From: in.UpdatedAt.AsTime(), ListID: in.ListId, TemplateID: in.TemplateId, Values: savedValues(in.Values)}))
}

func (s *WorkItemDraftService) DeleteWorkItemDraft(ctx context.Context, in *v1.DeleteWorkItemDraftRequest) (*v1.DeleteWorkItemDraftResponse, error) {
	if err := s.Drafts.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.DraftId); err != nil {
		return nil, err
	}
	return &v1.DeleteWorkItemDraftResponse{}, nil
}

func workItemDraftReply(d biz.WorkItemDraft, err error) (*v1.WorkItemDraftView, error) {
	if err != nil {
		return nil, err
	}
	values, err := savedValuesView(d.Values)
	if err != nil {
		return nil, err
	}
	return &v1.WorkItemDraftView{Id: d.ID, ListId: d.ListID, TemplateId: d.TemplateID, Values: values, UpdatedAt: timestamppb.New(d.UpdatedAt)}, nil
}

// savedValues returns nil when the request leaves the values out.
func savedValues(in *v1.SavedWorkItemValues) *biz.SavedItemValues {
	if in == nil {
		return nil
	}
	return &biz.SavedItemValues{StatusID: in.StatusId, ParentID: in.ParentId, WorkItemValues: biz.WorkItemValues{
		Title: in.Title, TypeID: in.TypeId, PriorityID: in.PriorityId, Description: in.Description, LabelIDs: listOf(in.LabelIds), AssigneeIDs: listOf(in.Assignees),
		PrimaryAssigneeID: in.PrimaryAssigneeId, StartDate: in.StartDate, DueDate: in.DueDate, ReviewLink: in.ReviewLink, CustomFields: fieldValues(in.CustomFields)}}
}

func savedValuesView(v biz.SavedItemValues) (*v1.SavedWorkItemValues, error) {
	out := &v1.SavedWorkItemValues{Title: v.Title, StatusId: v.StatusID, TypeId: v.TypeID, PriorityId: v.PriorityID, Description: v.Description,
		PrimaryAssigneeId: v.PrimaryAssigneeID, StartDate: v.StartDate, DueDate: v.DueDate, ReviewLink: v.ReviewLink, ParentId: v.ParentID, CustomFields: map[string]*structpb.Value{}}
	if v.LabelIDs != nil {
		out.LabelIds = &v1.WorkItemLabelIds{Values: *v.LabelIDs}
	}
	if v.AssigneeIDs != nil {
		out.Assignees = &v1.WorkItemAssigneeIds{Values: *v.AssigneeIDs}
	}
	var err error
	for key, value := range v.CustomFields {
		if out.CustomFields[key], err = fieldValueView(value); err != nil {
			return nil, err
		}
	}
	return out, nil
}
