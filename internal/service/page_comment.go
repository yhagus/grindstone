package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// PageCommentService serves the discussions of the pages of a workspace, and what leads from their text
// to work items and to news.
type PageCommentService struct {
	v1.UnimplementedPageCommentServiceServer
	Comments  biz.CommentUsecase
	FollowUps biz.PageFollowUpUsecase
}

func onPage(id string) biz.Subject { return biz.Subject{PageID: id} }

func selected(in *v1.PageSelection) biz.PageAnchor {
	return biz.PageAnchor{Start: in.Start, End: in.End}
}

func (s *PageCommentService) ListPageCommentThreads(ctx context.Context, in *v1.ListPageCommentThreadsRequest) (*v1.ListCommentThreadsResponse, error) {
	return threadsReply(s.Comments.Threads(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.GetCursor(), int(in.GetLimit())))
}

func (s *PageCommentService) GetPageCommentThread(ctx context.Context, in *v1.GetPageCommentThreadRequest) (*v1.CommentThread, error) {
	return threadReply(s.Comments.Thread(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId))
}

func (s *PageCommentService) ListPageCommentReplies(ctx context.Context, in *v1.ListPageCommentRepliesRequest) (*v1.CommentReplies, error) {
	return repliesReply(s.Comments.Replies(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId, in.GetCursor(), int(in.GetLimit())))
}

func (s *PageCommentService) CreatePageComment(ctx context.Context, in *v1.CreatePageCommentRequest) (*v1.CommentView, error) {
	var selection *biz.PageAnchor
	if in.Passage != nil {
		selection = new(selected(in.Passage))
	}
	return commentReply(s.Comments.Create(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), biz.NewComment{Body: in.Body, ThreadID: in.GetThreadId(), Selection: selection}))
}

func (s *PageCommentService) UpdatePageComment(ctx context.Context, in *v1.UpdatePageCommentRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.Edit(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId, in.UpdatedAt.AsTime(), in.Body))
}

func (s *PageCommentService) DeletePageComment(ctx context.Context, in *v1.DeletePageCommentRequest) (*v1.DeletePageCommentResponse, error) {
	if err := s.Comments.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId); err != nil {
		return nil, err
	}
	return &v1.DeletePageCommentResponse{}, nil
}

func (s *PageCommentService) AddPageCommentReaction(ctx context.Context, in *v1.AddPageCommentReactionRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.React(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId, in.Reaction, true))
}

func (s *PageCommentService) RemovePageCommentReaction(ctx context.Context, in *v1.RemovePageCommentReactionRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.React(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId, in.Reaction, false))
}

func (s *PageCommentService) PinPageCommentThread(ctx context.Context, in *v1.PinPageCommentThreadRequest) (*v1.CommentThread, error) {
	return threadReply(s.Comments.Pin(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId, true))
}

func (s *PageCommentService) UnpinPageCommentThread(ctx context.Context, in *v1.UnpinPageCommentThreadRequest) (*v1.CommentThread, error) {
	return threadReply(s.Comments.Pin(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId, false))
}

func (s *PageCommentService) ResolvePageCommentThread(ctx context.Context, in *v1.ResolvePageCommentThreadRequest) (*v1.CommentThread, error) {
	return threadReply(s.Comments.Resolve(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId, true))
}

func (s *PageCommentService) ReopenPageCommentThread(ctx context.Context, in *v1.ReopenPageCommentThreadRequest) (*v1.CommentThread, error) {
	return threadReply(s.Comments.Resolve(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId, false))
}

func (s *PageCommentService) AssignPageComment(ctx context.Context, in *v1.AssignPageCommentRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.Assign(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId, in.UserId))
}

func (s *PageCommentService) UnassignPageComment(ctx context.Context, in *v1.UnassignPageCommentRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.Unassign(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId))
}

func (s *PageCommentService) CompletePageCommentAssignment(ctx context.Context, in *v1.CompletePageCommentAssignmentRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.CompleteAssignment(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId, true))
}

func (s *PageCommentService) ReopenPageCommentAssignment(ctx context.Context, in *v1.ReopenPageCommentAssignmentRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.CompleteAssignment(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId, false))
}

func (s *PageCommentService) ConvertPageComment(ctx context.Context, in *v1.ConvertPageCommentRequest) (*v1.WorkItemView, error) {
	planned := plannedItem(&v1.ConvertCommentRequest{ListId: in.ListId, Title: in.Title, StatusId: in.StatusId, TypeId: in.TypeId, PriorityId: in.PriorityId, Description: in.Description,
		LabelIds: in.LabelIds, Assignees: in.Assignees, PrimaryAssigneeId: in.PrimaryAssigneeId, StartDate: in.StartDate, DueDate: in.DueDate, ReviewLink: in.ReviewLink,
		CustomFields: in.CustomFields, ParentId: in.ParentId, EstimateId: in.EstimateId})
	return workItemReply(s.Comments.Convert(ctx, CurrentActor(ctx), in.WorkspaceId, onPage(in.PageId), in.CommentId, in.ConversionKey, planned))
}

func (s *PageCommentService) CreatePageWorkItem(ctx context.Context, in *v1.CreatePageWorkItemRequest) (*v1.WorkItemView, error) {
	planned := plannedItem(&v1.ConvertCommentRequest{ListId: in.ListId, Title: in.Title, StatusId: in.StatusId, TypeId: in.TypeId, PriorityId: in.PriorityId, Description: in.Description,
		LabelIds: in.LabelIds, Assignees: in.Assignees, PrimaryAssigneeId: in.PrimaryAssigneeId, StartDate: in.StartDate, DueDate: in.DueDate, ReviewLink: in.ReviewLink,
		CustomFields: in.CustomFields, ParentId: in.ParentId, EstimateId: in.EstimateId})
	return workItemReply(s.FollowUps.CreateItem(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, in.ConversionKey, selected(in.Passage), planned))
}

func (s *PageCommentService) GetPagePassage(ctx context.Context, in *v1.GetPagePassageRequest) (*v1.PagePassage, error) {
	passage, err := s.FollowUps.Passage(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, in.PassageId)
	if err != nil {
		return nil, err
	}
	return passageView(passage), nil
}

func (s *PageCommentService) GetPageSubscription(ctx context.Context, in *v1.GetPageSubscriptionRequest) (*v1.PageSubscription, error) {
	return pageSubscriptionReply(s.FollowUps.Following(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId))
}

func (s *PageCommentService) FollowPage(ctx context.Context, in *v1.FollowPageRequest) (*v1.PageSubscription, error) {
	return pageSubscriptionReply(s.FollowUps.Follow(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, true))
}

func (s *PageCommentService) UnfollowPage(ctx context.Context, in *v1.UnfollowPageRequest) (*v1.PageSubscription, error) {
	return pageSubscriptionReply(s.FollowUps.Follow(ctx, CurrentActor(ctx), in.WorkspaceId, in.PageId, false))
}

func pageSubscriptionReply(following bool, err error) (*v1.PageSubscription, error) {
	if err != nil {
		return nil, err
	}
	return &v1.PageSubscription{IsFollowing: following}, nil
}
