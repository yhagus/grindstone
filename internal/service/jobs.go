package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/settings/v1"
	"grindstone/internal/biz"
)

type JobService struct {
	v1.UnimplementedJobServiceServer
	Jobs biz.JobUsecase
}

func (s *JobService) ListJobs(ctx context.Context, in *v1.ListJobsRequest) (*v1.ListJobsResponse, error) {
	page, err := s.Jobs.Repo.ListJobs(ctx, in.GetState(), max(1, int(in.GetPage())))
	if err != nil {
		return nil, err
	}
	out := &v1.ListJobsResponse{Counts: page.Counts, HasMore: page.HasMore}
	for _, j := range page.Items {
		job := &v1.JobView{Id: j.ID, Kind: j.Kind, State: j.State, Outcome: jobResult(j.Outcome),
			CreatedAt: timestamppb.New(j.CreatedAt), UpdatedAt: timestamppb.New(j.UpdatedAt), AvailableAt: timestamppb.New(j.AvailableAt),
			PreviousAttempts: j.PreviousAttempts, CanCancel: j.CanCancel, CanRetry: j.CanRetry}
		for _, a := range page.Attempts[j.ID] {
			job.Attempts = append(job.Attempts, &v1.JobAttempt{StartedAt: timestamppb.New(a.StartedAt), DurationMs: a.DurationMs, Result: jobResult(a.Result), Manual: a.Manual})
		}
		out.Items = append(out.Items, job)
	}
	return out, nil
}

func (s *JobService) ChangeJob(ctx context.Context, in *v1.ChangeJobRequest) (*v1.ChangeJobResponse, error) {
	state, err := s.Jobs.Change(ctx, in.Id, in.Action)
	if err != nil {
		return nil, err
	}
	return &v1.ChangeJobResponse{State: state}, nil
}

// Never pass through provider text, even from a legacy row.
func jobResult(result string) string {
	switch result {
	case "", "maintenance_failed", "send_failed", "attempts_exhausted", "interrupted", "lost", "held", "processing", "completed", "expired", "superseded", "decrypt_failed", "undeliverable", "cancelled":
		return result
	default:
		return "unknown"
	}
}
