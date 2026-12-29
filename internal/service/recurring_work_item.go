package service

import (
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// RecurringWorkItemService serves the schedules on which lists get new work items.
type RecurringWorkItemService struct {
	v1.UnimplementedRecurringWorkItemServiceServer
	Schedules   biz.RecurringItemUsecase
	Occurrences biz.OccurrenceUsecase
}

func (s *RecurringWorkItemService) ListRecurringWorkItems(ctx context.Context, in *v1.ListRecurringWorkItemsRequest) (*v1.ListRecurringWorkItemsResponse, error) {
	found, err := s.Schedules.List(ctx, CurrentActor(ctx), in.WorkspaceId, in.GetListId())
	if err != nil {
		return nil, err
	}
	out := &v1.ListRecurringWorkItemsResponse{}
	for _, i := range found {
		view, err := recurringItemReply(i, nil)
		if err != nil {
			return nil, err
		}
		out.Items = append(out.Items, view)
	}
	return out, nil
}

func (s *RecurringWorkItemService) GetRecurringWorkItem(ctx context.Context, in *v1.GetRecurringWorkItemRequest) (*v1.RecurringWorkItemView, error) {
	return recurringItemReply(s.Schedules.Schedule(ctx, CurrentActor(ctx), in.WorkspaceId, in.ScheduleId))
}

func (s *RecurringWorkItemService) PreviewRecurringWorkItem(ctx context.Context, in *v1.PreviewRecurringWorkItemRequest) (*v1.RecurringWorkItemPreview, error) {
	dates, err := s.Schedules.Preview(ctx, CurrentActor(ctx), in.WorkspaceId, biz.RecurrencePreview{ListID: in.ListId, Values: savedValues(in.Values),
		RecurrenceSchedule: biz.RecurrenceSchedule{Recurrence: recurrenceOf(in.Recurrence), TimeZone: in.TimeZone, StartDate: in.StartDate, EndDate: in.GetEndDate(), TimeOfDay: in.TimeOfDay}})
	if err != nil {
		return nil, err
	}
	out := &v1.RecurringWorkItemPreview{}
	for _, at := range dates {
		out.Dates = append(out.Dates, recurringDate(at))
	}
	return out, nil
}

func (s *RecurringWorkItemService) CreateRecurringWorkItem(ctx context.Context, in *v1.CreateRecurringWorkItemRequest) (*v1.RecurringWorkItemView, error) {
	i := biz.RecurringWorkItem{Name: in.Name, List: biz.Node{ID: in.ListId},
		RecurrenceSchedule: biz.RecurrenceSchedule{Recurrence: recurrenceOf(in.Recurrence), TimeZone: in.TimeZone, StartDate: in.StartDate, EndDate: in.GetEndDate(), TimeOfDay: in.TimeOfDay}}
	if values := savedValues(in.Values); values != nil {
		i.Values = *values
	}
	return recurringItemReply(s.Schedules.Create(ctx, CurrentActor(ctx), in.WorkspaceId, i))
}

func (s *RecurringWorkItemService) UpdateRecurringWorkItem(ctx context.Context, in *v1.UpdateRecurringWorkItemRequest) (*v1.RecurringWorkItemView, error) {
	patch := biz.RecurringItemPatch{From: in.UpdatedAt.AsTime(), ListID: in.ListId, Name: in.Name, TimeZone: in.TimeZone, StartDate: in.StartDate, EndDate: in.EndDate,
		TimeOfDay: in.TimeOfDay, Values: savedValues(in.Values)}
	if in.Recurrence != nil {
		patch.Recurrence = new(recurrenceOf(in.Recurrence))
	}
	return recurringItemReply(s.Schedules.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.ScheduleId, patch))
}

func (s *RecurringWorkItemService) PauseRecurringWorkItem(ctx context.Context, in *v1.PauseRecurringWorkItemRequest) (*v1.RecurringWorkItemView, error) {
	return recurringItemReply(s.Schedules.Pause(ctx, CurrentActor(ctx), in.WorkspaceId, in.ScheduleId, in.UpdatedAt.AsTime()))
}

func (s *RecurringWorkItemService) ResumeRecurringWorkItem(ctx context.Context, in *v1.ResumeRecurringWorkItemRequest) (*v1.RecurringWorkItemView, error) {
	return recurringItemReply(s.Schedules.Resume(ctx, CurrentActor(ctx), in.WorkspaceId, in.ScheduleId, in.UpdatedAt.AsTime()))
}

func (s *RecurringWorkItemService) DeleteRecurringWorkItem(ctx context.Context, in *v1.DeleteRecurringWorkItemRequest) (*v1.DeleteRecurringWorkItemResponse, error) {
	if err := s.Schedules.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.ScheduleId); err != nil {
		return nil, err
	}
	return &v1.DeleteRecurringWorkItemResponse{}, nil
}

func (s *RecurringWorkItemService) ListRecurringWorkItemOccurrences(ctx context.Context, in *v1.ListRecurringWorkItemOccurrencesRequest) (*v1.ListRecurringWorkItemOccurrencesResponse, error) {
	page, err := s.Occurrences.List(ctx, CurrentActor(ctx), in.WorkspaceId, in.ScheduleId, in.GetCursor(), int(in.GetLimit()))
	if err != nil {
		return nil, err
	}
	out := &v1.ListRecurringWorkItemOccurrencesResponse{NextCursor: optional(page.Next)}
	for _, o := range page.Items {
		out.Items = append(out.Items, occurrenceView(o))
	}
	return out, nil
}

func (s *RecurringWorkItemService) RetryRecurringWorkItemOccurrence(ctx context.Context, in *v1.RetryRecurringWorkItemOccurrenceRequest) (*v1.RecurringWorkItemOccurrence, error) {
	o, err := s.Occurrences.Retry(ctx, CurrentActor(ctx), in.WorkspaceId, in.ScheduleId, in.OccurrenceId)
	if err != nil {
		return nil, err
	}
	return occurrenceView(o), nil
}

func occurrenceView(o biz.ReachedOccurrence) *v1.RecurringWorkItemOccurrence {
	out := &v1.RecurringWorkItemOccurrence{Id: o.ID, Scheduled: recurringDate(o.LocalAt), State: "created", AttemptedAt: timestamppb.New(o.AttemptedAt)}
	if o.Item != nil {
		out.Item = &v1.RecurringWorkItemOccurrence_Item{Id: o.Item.ID, Key: o.Item.Key, Title: o.Item.Title}
	}
	if o.Failure == "" {
		return out
	}
	out.State, out.Failure = "failed", &v1.RecurringWorkItemOccurrence_Failure{Reason: string(o.Failure), HasHiddenFields: o.HidesFields}
	for _, f := range o.Refused {
		out.Failure.Fields = append(out.Failure.Fields, &v1.RecurringWorkItemOccurrence_RefusedField{Key: f.Key, Name: optional(o.FieldNames[f.Key]), IsMissing: f.Missing})
	}
	return out
}

func recurrenceOf(in *v1.Recurrence) biz.Recurrence {
	return biz.Recurrence{Pattern: biz.RecurrencePattern(in.GetPattern()), Weekdays: in.GetWeekdays(), Day: int(in.GetDay()), QuarterMonth: int(in.GetQuarterMonth()),
		Interval: int(in.GetInterval()), Unit: biz.DateUnit(in.GetUnit())}
}

func recurrenceView(r biz.Recurrence) *v1.Recurrence {
	out := &v1.Recurrence{Pattern: string(r.Pattern), Weekdays: r.Weekdays}
	for member, value := range map[**int32]int{&out.Day: r.Day, &out.QuarterMonth: r.QuarterMonth, &out.Interval: r.Interval} {
		if value != 0 {
			*member = new(int32(value))
		}
	}
	if r.Unit != "" {
		out.Unit = new(string(r.Unit))
	}
	return out
}

// recurringDate describes a moment in the location that it has.
func recurringDate(at time.Time) *v1.RecurringDate {
	return &v1.RecurringDate{LocalTime: at.Format(biz.LocalTimeLayout), UtcOffset: at.Format("-07:00"), At: timestamppb.New(at)}
}

func recurringItemReply(i biz.ReachedRecurringItem, err error) (*v1.RecurringWorkItemView, error) {
	if err != nil {
		return nil, err
	}
	values, err := savedValuesView(i.Values)
	if err != nil {
		return nil, err
	}
	out := &v1.RecurringWorkItemView{Id: i.ID, Name: i.Name,
		List:       &v1.RecurringWorkItemView_List{Id: i.List.ID, Name: i.List.Name, ProjectId: i.List.ProjectID, IsAvailable: !i.ListIsTrashed},
		Recurrence: recurrenceView(i.Recurrence), TimeZone: i.TimeZone, StartDate: i.StartDate, EndDate: i.EndDate, TimeOfDay: i.TimeOfDay,
		Values: values, HasHiddenValues: i.HidesValues, IsPaused: i.Paused, FailedOccurrences: int32(i.FailedOccurrences), CreatedAt: timestamppb.New(i.CreatedAt), UpdatedAt: timestamppb.New(i.UpdatedAt)}
	next, err := i.LocalNext()
	if err != nil {
		return nil, err
	}
	if next != nil {
		out.Next = recurringDate(*next)
	}
	if i.Responsible.ID != "" {
		out.Responsible = &v1.RecurringWorkItemView_Person{Id: i.Responsible.ID, Name: i.Responsible.Name}
	}
	return out, nil
}
