package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// CommentService serves the discussions of the work items of a workspace.
type CommentService struct {
	v1.UnimplementedCommentServiceServer
	Comments biz.CommentUsecase
}

func (s *CommentService) ListCommentThreads(ctx context.Context, in *v1.ListCommentThreadsRequest) (*v1.ListCommentThreadsResponse, error) {
	return threadsReply(s.Comments.Threads(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.GetCursor(), int(in.GetLimit())))
}

func threadsReply(page biz.CommentThreads, err error) (*v1.ListCommentThreadsResponse, error) {
	if err != nil {
		return nil, err
	}
	out := &v1.ListCommentThreadsResponse{NextCursor: optional(page.Next), CanComment: page.Commentable}
	for _, thread := range page.Items {
		out.Items = append(out.Items, commentThread(thread))
	}
	return out, nil
}

func (s *CommentService) GetCommentThread(ctx context.Context, in *v1.GetCommentThreadRequest) (*v1.CommentThread, error) {
	return threadReply(s.Comments.Thread(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId))
}

func (s *CommentService) ListCommentReplies(ctx context.Context, in *v1.ListCommentRepliesRequest) (*v1.CommentReplies, error) {
	return repliesReply(s.Comments.Replies(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId, in.GetCursor(), int(in.GetLimit())))
}

func repliesReply(replies biz.CommentReplies, err error) (*v1.CommentReplies, error) {
	if err != nil {
		return nil, err
	}
	return commentReplies(replies), nil
}

func (s *CommentService) CreateComment(ctx context.Context, in *v1.CreateCommentRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.Create(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), biz.NewComment{Body: in.Body, ThreadID: in.GetThreadId()}))
}

func (s *CommentService) UpdateComment(ctx context.Context, in *v1.UpdateCommentRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.Edit(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId, in.UpdatedAt.AsTime(), in.Body))
}

func (s *CommentService) DeleteComment(ctx context.Context, in *v1.DeleteCommentRequest) (*v1.DeleteCommentResponse, error) {
	if err := s.Comments.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId); err != nil {
		return nil, err
	}
	return &v1.DeleteCommentResponse{}, nil
}

func (s *CommentService) AddCommentReaction(ctx context.Context, in *v1.AddCommentReactionRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.React(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId, in.Reaction, true))
}

func (s *CommentService) RemoveCommentReaction(ctx context.Context, in *v1.RemoveCommentReactionRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.React(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId, in.Reaction, false))
}

func (s *CommentService) PinCommentThread(ctx context.Context, in *v1.PinCommentThreadRequest) (*v1.CommentThread, error) {
	return threadReply(s.Comments.Pin(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId, true))
}

func (s *CommentService) UnpinCommentThread(ctx context.Context, in *v1.UnpinCommentThreadRequest) (*v1.CommentThread, error) {
	return threadReply(s.Comments.Pin(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId, false))
}

func (s *CommentService) ResolveCommentThread(ctx context.Context, in *v1.ResolveCommentThreadRequest) (*v1.CommentThread, error) {
	return threadReply(s.Comments.Resolve(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId, true))
}

func (s *CommentService) ReopenCommentThread(ctx context.Context, in *v1.ReopenCommentThreadRequest) (*v1.CommentThread, error) {
	return threadReply(s.Comments.Resolve(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId, false))
}

func (s *CommentService) AssignComment(ctx context.Context, in *v1.AssignCommentRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.Assign(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId, in.UserId))
}

func (s *CommentService) UnassignComment(ctx context.Context, in *v1.UnassignCommentRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.Unassign(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId))
}

func (s *CommentService) CompleteCommentAssignment(ctx context.Context, in *v1.CompleteCommentAssignmentRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.CompleteAssignment(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId, true))
}

func (s *CommentService) ReopenCommentAssignment(ctx context.Context, in *v1.ReopenCommentAssignmentRequest) (*v1.CommentView, error) {
	return commentReply(s.Comments.CompleteAssignment(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId, false))
}

func (s *CommentService) ConvertComment(ctx context.Context, in *v1.ConvertCommentRequest) (*v1.WorkItemView, error) {
	return workItemReply(s.Comments.Convert(ctx, CurrentActor(ctx), in.WorkspaceId, onItem(in.ItemId), in.CommentId, in.ConversionKey, plannedItem(in)))
}

// plannedItem returns the work item that the request describes.
func plannedItem(in *v1.ConvertCommentRequest) biz.NewWorkItem {
	return biz.NewWorkItem{ListID: in.ListId, StatusID: in.StatusId, ParentID: in.GetParentId(), WorkItemValues: biz.WorkItemValues{
		Title: &in.Title, TypeID: in.TypeId, PriorityID: in.PriorityId, EstimateID: in.EstimateId, Description: in.Description, LabelIDs: listOf(in.LabelIds), AssigneeIDs: listOf(in.Assignees),
		PrimaryAssigneeID: in.PrimaryAssigneeId, StartDate: in.StartDate, DueDate: in.DueDate, ReviewLink: in.ReviewLink, CustomFields: fieldValues(in.CustomFields)}}
}

func onItem(id string) biz.Subject { return biz.Subject{ItemID: id} }

func commentReply(c biz.ReachedComment, err error) (*v1.CommentView, error) {
	if err != nil {
		return nil, err
	}
	return commentView(c), nil
}

func threadReply(t biz.ReachedThread, err error) (*v1.CommentThread, error) {
	if err != nil {
		return nil, err
	}
	return commentThread(t), nil
}

func commentView(c biz.ReachedComment) *v1.CommentView {
	view := &v1.CommentView{Id: c.ID, ThreadId: c.ThreadID, Author: knownPerson(c.Author), Automation: automationSource(c.Automation), Body: c.Body, Mentions: textMentions(c.Mentions), Attachments: textAttachments(c.Attachments),
		IsEdited: c.Edited(), IsDeleted: c.Deleted(), CanEdit: c.Editable, CanDelete: c.Deletable, CanReact: c.Reactable,
		Assignment: assignmentView(c.Assignment), CanAssign: c.Assignable, CanComplete: c.Completable, CanConvert: c.Convertible,
		CreatedAt: timestamppb.New(c.CreatedAt), UpdatedAt: timestamppb.New(c.UpdatedAt)}
	for _, r := range c.Reactions {
		view.Reactions = append(view.Reactions, &v1.CommentView_Reaction{Reaction: r.Reaction, Count: int32(r.Count), IsMine: r.Mine})
	}
	for _, i := range c.ConvertedItems {
		view.ConvertedItems = append(view.ConvertedItems, &v1.CommentView_ConvertedItem{Id: i.ID, Key: i.Key, Title: i.Title})
	}
	return view
}

func assignmentView(a *biz.CommentAssignment) *v1.CommentView_Assignment {
	if a == nil {
		return nil
	}
	view := &v1.CommentView_Assignment{Assignee: personView(a.Assignee), AssignedBy: knownPerson(a.AssignedBy), AssignedAt: timestamppb.New(a.AssignedAt)}
	if a.CompletedAt != nil {
		view.CompletedAt = timestamppb.New(*a.CompletedAt)
	}
	return view
}

func commentReplies(r biz.CommentReplies) *v1.CommentReplies {
	out := &v1.CommentReplies{PreviousCursor: optional(r.Previous), NextCursor: optional(r.Next)}
	for _, c := range r.Items {
		out.Items = append(out.Items, commentView(c))
	}
	return out
}

func commentThread(t biz.ReachedThread) *v1.CommentThread {
	view := &v1.CommentThread{Comment: commentView(t.ReachedComment), Replies: commentReplies(t.Replies), ReplyCount: int32(t.ReplyCount),
		IsPinned: t.PinnedAt != nil, ResolvedBy: knownPerson(t.ResolvedBy), CanPin: t.Pinnable, CanResolve: t.Resolvable}
	if t.ResolvedAt != nil {
		view.ResolvedAt = timestamppb.New(*t.ResolvedAt)
	}
	if t.Passage != nil {
		view.Passage = passageView(*t.Passage)
	}
	return view
}

func passageView(p biz.ReachedPassage) *v1.PagePassage {
	view := &v1.PagePassage{Id: p.ID, Quote: p.Quote}
	if at := p.Place; at != nil {
		view.Place = &v1.PagePassage_Whereabouts{Revision: int32(at.Revision), From: int32(at.From), To: int32(at.To), Start: at.Anchor.Start, End: at.Anchor.End, Text: at.Text}
	}
	return view
}

// knownPerson returns nil for nobody and for a deleted account.
func knownPerson(p biz.NamedReference) *v1.WorkItemView_Person {
	if p.ID == "" {
		return nil
	}
	return personView(p)
}

func textMentions(people []biz.NamedReference) []*v1.TextMention {
	views := make([]*v1.TextMention, len(people))
	for n, p := range people {
		views[n] = &v1.TextMention{UserId: p.ID, Name: p.Name}
	}
	return views
}

func textAttachments(files []biz.NamedReference) []*v1.TextAttachment {
	views := make([]*v1.TextAttachment, len(files))
	for n, f := range files {
		views[n] = &v1.TextAttachment{AttachmentId: f.ID, Name: f.Name}
	}
	return views
}
