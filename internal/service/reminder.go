package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// ReminderService serves the reminders of the caller.
type ReminderService struct {
	v1.UnimplementedReminderServiceServer
	Reminders biz.ReminderUsecase
}

func (s *ReminderService) ListReminders(ctx context.Context, in *v1.ListRemindersRequest) (*v1.ListRemindersResponse, error) {
	reminders, next, err := s.Reminders.Pending(ctx, CurrentActor(ctx), in.WorkspaceId, in.GetCursor(), int(in.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &v1.ListRemindersResponse{NextCursor: optional(next)}
	for _, r := range reminders {
		out.Items = append(out.Items, reminderView(r))
	}
	return out, nil
}

func (s *ReminderService) CreateReminder(ctx context.Context, in *v1.CreateReminderRequest) (*v1.Reminder, error) {
	return reminderReply(s.Reminders.Create(ctx, CurrentActor(ctx), in.WorkspaceId,
		biz.ReminderPatch{Note: in.Note, LocalTime: &in.LocalTime, TimeZone: &in.TimeZone, Source: reminderTarget(in.Source)}))
}

func (s *ReminderService) UpdateReminder(ctx context.Context, in *v1.UpdateReminderRequest) (*v1.Reminder, error) {
	return reminderReply(s.Reminders.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.ReminderId,
		biz.ReminderPatch{Note: in.Note, LocalTime: in.LocalTime, TimeZone: in.TimeZone, Source: reminderTarget(in.Source)}))
}

func (s *ReminderService) CancelReminder(ctx context.Context, in *v1.CancelReminderRequest) (*v1.CancelReminderResponse, error) {
	if err := s.Reminders.Cancel(ctx, CurrentActor(ctx), in.WorkspaceId, in.ReminderId); err != nil {
		return nil, err
	}
	return &v1.CancelReminderResponse{}, nil
}

// reminderTarget returns nil when the request leaves the source out.
func reminderTarget(in *v1.ReminderTarget) *biz.ReminderTarget {
	if in == nil {
		return nil
	}
	return &biz.ReminderTarget{Subject: biz.Subject{ItemID: in.GetItemId(), PageID: in.GetPageId()}, CommentID: in.GetCommentId()}
}

func reminderReply(r biz.ShownReminder, err error) (*v1.Reminder, error) {
	if err != nil {
		return nil, err
	}
	return reminderView(r), nil
}

func reminderView(r biz.ShownReminder) *v1.Reminder {
	view := &v1.Reminder{Id: r.ID, Note: r.Note, LocalTime: r.LocalTime, TimeZone: r.TimeZone, RemindAt: timestamppb.New(r.DueAt), CreatedAt: timestamppb.New(r.CreatedAt)}
	if r.SourceKind == "" {
		return view
	}
	view.Source = &v1.Reminder_Source{Kind: string(r.SourceKind), IsAvailable: r.Reachable()}
	if !r.Reachable() {
		return view
	}
	if r.Page.ID != "" {
		view.Source.Page = &v1.Reminder_Source_RemindedPage{Id: r.Page.ID, Title: r.Page.Name}
	} else {
		view.Source.Item = &v1.Reminder_Source_Item{Id: r.Item.ID, Key: r.Item.Key, Title: r.Item.Title}
	}
	if r.SourceKind == biz.CommentReminder {
		view.Source.Comment = &v1.Reminder_Source_Comment{Id: r.CommentID, ThreadId: r.ThreadID, Excerpt: r.Excerpt}
	}
	return view
}
