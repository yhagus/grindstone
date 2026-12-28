package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

func (s *WorkItemService) UpdateWorkItems(ctx context.Context, in *v1.UpdateWorkItemsRequest) (*v1.UpdateWorkItemsResponse, error) {
	c := in.Changes
	edits := biz.WorkItemEdits{Changes: biz.WorkItemPatch{StatusID: c.StatusId, Confirmed: c.GetConfirmed(),
		Labels:    biz.ReferenceChange{Add: c.AddLabelIds.GetValues(), Remove: c.RemoveLabelIds.GetValues()},
		Assignees: biz.ReferenceChange{Add: c.AddAssigneeIds.GetValues(), Remove: c.RemoveAssigneeIds.GetValues()},
		WorkItemValues: biz.WorkItemValues{Title: c.Title, TypeID: c.TypeId, PriorityID: c.PriorityId, EstimateID: c.EstimateId, Description: c.Description, LabelIDs: listOf(c.LabelIds), AssigneeIDs: listOf(c.Assignees),
			PrimaryAssigneeID: c.PrimaryAssigneeId, StartDate: c.StartDate, DueDate: c.DueDate, ReviewLink: c.ReviewLink, CustomFields: fieldValues(c.CustomFields)}}}
	for _, i := range in.Items {
		edits.Items = append(edits.Items, biz.EditedItem{ID: i.Id, From: i.UpdatedAt.AsTime(), ExpectedStatusID: i.GetExpectedStatusId()})
	}
	saved, changed, err := s.Items.UpdateSeveral(ctx, CurrentActor(ctx), in.WorkspaceId, edits)
	if err != nil {
		return nil, err
	}
	out := &v1.UpdateWorkItemsResponse{ChangedCount: int32(changed)}
	for _, i := range saved {
		view, err := workItemReply(i, nil)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, view)
	}
	return out, nil
}
