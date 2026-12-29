package service

import (
	"context"
	"math"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// TimeEntryService serves the time that people spend on the work items of a workspace.
type TimeEntryService struct {
	v1.UnimplementedTimeEntryServiceServer
	Entries biz.TimeEntryUsecase
}

func (s *TimeEntryService) ListTimeEntries(ctx context.Context, in *v1.ListTimeEntriesRequest) (*v1.ListTimeEntriesResponse, error) {
	page, err := s.Entries.Entries(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.GetCursor(), int(in.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &v1.ListTimeEntriesResponse{NextCursor: optional(page.Next), RecordedSeconds: shownSeconds(page.Total), OwnRecordedSeconds: shownSeconds(page.Own),
		IsTracking: page.Tracking, CanTrack: page.Trackable}
	for _, e := range page.Items {
		out.Items = append(out.Items, timeEntryView(e))
	}
	return out, nil
}

func (s *TimeEntryService) ListOpenTimers(ctx context.Context, in *v1.ListOpenTimersRequest) (*v1.ListOpenTimersResponse, error) {
	timers, err := s.Entries.OpenTimers(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	out := &v1.ListOpenTimersResponse{}
	for _, t := range timers {
		out.Items = append(out.Items, &v1.OpenTimer{Item: &v1.OpenTimer_Item{Id: t.Item.ID, Key: t.Item.Key, Title: t.Item.Title}, Entry: timeEntryView(t.ReachedTimeEntry)})
	}
	return out, nil
}

func (s *TimeEntryService) CreateTimeEntry(ctx context.Context, in *v1.CreateTimeEntryRequest) (*v1.TimeEntryView, error) {
	return timeEntryReply(s.Entries.Create(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.Description, timeSpans(in.Intervals)))
}

func (s *TimeEntryService) StartTimer(ctx context.Context, in *v1.StartTimerRequest) (*v1.TimeEntryView, error) {
	return timeEntryReply(s.Entries.Start(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.GetDescription()))
}

func (s *TimeEntryService) PauseTimer(ctx context.Context, in *v1.PauseTimerRequest) (*v1.TimeEntryView, error) {
	return timeEntryReply(s.Entries.Pause(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.EntryId, in.UpdatedAt.AsTime()))
}

func (s *TimeEntryService) ResumeTimer(ctx context.Context, in *v1.ResumeTimerRequest) (*v1.TimeEntryView, error) {
	return timeEntryReply(s.Entries.Resume(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.EntryId, in.UpdatedAt.AsTime()))
}

func (s *TimeEntryService) StopTimer(ctx context.Context, in *v1.StopTimerRequest) (*v1.TimeEntryView, error) {
	return timeEntryReply(s.Entries.Stop(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.EntryId, in.UpdatedAt.AsTime(), in.Description))
}

func (s *TimeEntryService) UpdateTimeEntry(ctx context.Context, in *v1.UpdateTimeEntryRequest) (*v1.TimeEntryView, error) {
	patch := biz.TimeEntryPatch{From: in.UpdatedAt.AsTime(), Description: in.Description}
	if in.Intervals != nil {
		patch.Spans = new(timeSpans(in.Intervals.Values))
	}
	return timeEntryReply(s.Entries.Correct(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.EntryId, patch))
}

func (s *TimeEntryService) DeleteTimeEntry(ctx context.Context, in *v1.DeleteTimeEntryRequest) (*v1.DeleteTimeEntryResponse, error) {
	if err := s.Entries.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.ItemId, in.EntryId); err != nil {
		return nil, err
	}
	return &v1.DeleteTimeEntryResponse{}, nil
}

func timeSpans(spans []*v1.TimeSpan) []biz.TimeSpan {
	out := make([]biz.TimeSpan, len(spans))
	for n, s := range spans {
		out[n] = biz.TimeSpan{Start: s.StartedAt.AsTime(), End: s.EndedAt.AsTime()}
	}
	return out
}

func timeEntryReply(e biz.ReachedTimeEntry, err error) (*v1.TimeEntryView, error) {
	if err != nil {
		return nil, err
	}
	return timeEntryView(e), nil
}

func timeEntryView(e biz.ReachedTimeEntry) *v1.TimeEntryView {
	view := &v1.TimeEntryView{Id: e.ID, Person: knownPerson(e.Person), Description: e.Description, Source: string(e.Source), State: string(e.State),
		ElapsedSeconds: shownSeconds(e.ElapsedSeconds), CanEdit: e.Editable, CanPause: e.Pausable, CanResume: e.Resumable, CanStop: e.Stoppable,
		CreatedAt: timestamppb.New(e.CreatedAt), UpdatedAt: timestamppb.New(e.UpdatedAt)}
	for _, i := range e.Intervals {
		interval := &v1.TimeEntryView_Interval{StartedAt: timestamppb.New(i.Start)}
		if i.End != nil {
			interval.EndedAt = timestamppb.New(*i.End)
		}
		view.Intervals = append(view.Intervals, interval)
	}
	return view
}

// shownSeconds limits seconds to what a JSON number of the API holds, which is 68 years.
func shownSeconds(seconds int64) int32 { return int32(min(seconds, math.MaxInt32)) }
