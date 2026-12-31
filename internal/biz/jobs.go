package biz

import (
	"context"
	"time"
)

// Job is a public projection of an outbox event. No delivery inputs belong here.
type Job struct {
	ID, Kind, State                   string
	CreatedAt, UpdatedAt, AvailableAt time.Time
	Outcome                           string
	PreviousAttempts                  int32
	CanCancel, CanRetry               bool
}

type JobAttempt struct {
	EventID, Result string
	StartedAt       time.Time
	DurationMs      int32
	Manual          bool
}

// JobPage counts every state in the snapshot used to list a page.
type JobPage struct {
	Counts   map[string]int32
	Items    []Job
	HasMore  bool
	Attempts map[string][]JobAttempt
}

type JobRepo interface {
	ChangeJob(ctx context.Context, id, state string) error
	ListJobs(ctx context.Context, state string, page int) (JobPage, error)
}

// JobChanged also covers a job that is no longer retained.
const JobChanged Failure = "JOB_CHANGED"

type JobUsecase struct {
	Repo  JobRepo
	Audit *Auditor
}

// Change asks for one conditional transition. Only the winner can report it.
func (uc JobUsecase) Change(ctx context.Context, id, action string) (state string, err error) {
	event := AuditEvent{TargetType: "job", TargetID: id}
	switch action {
	case "retry":
		state, event.Action = "pending", "job.retry"
	case "cancel":
		state, event.Action = "cancelled", "job.cancel"
	default:
		return "", JobChanged
	}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return state, uc.Repo.ChangeJob(ctx, id, state)
}
