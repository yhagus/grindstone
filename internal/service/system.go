package service

import (
	"context"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/settings/v1"
	"grindstone/internal/biz"
	"grindstone/internal/version"
)

// SystemService reports aggregate operational data without hostnames or job inputs.
type SystemService struct {
	v1.UnimplementedSystemServiceServer
	Redis     func(context.Context) error
	Consumers func() ([]string, error)
	Repo      biz.SystemReader
}

func (s *SystemService) GetSystemHealth(ctx context.Context, _ *v1.GetSystemHealthRequest) (*v1.GetSystemHealthResponse, error) {
	now := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	// The backlog query itself checks PostgreSQL. A failed query must never look like an idle queue.
	backlog, err := s.Repo.OutboxBacklog(ctx, now)
	if err != nil {
		return nil, biz.Unavailable
	}
	out := &v1.GetSystemHealthResponse{
		Version: version.Application, CheckedAt: timestamppb.New(now),
		Database: true, Redis: s.Redis(ctx) == nil,
		Pending: int32(backlog.Due + backlog.Queued), Processing: int32(backlog.Processing),
		Scheduled: int32(backlog.Retrying), Failed: int32(backlog.Failed),
	}
	if out.Redis {
		if hosts, err := s.Consumers(); err == nil {
			out.Consumers = new(int32(len(hosts)))
		}
	}
	return out, nil
}

func (s *SystemService) ListAuditEvents(ctx context.Context, _ *v1.ListAuditEventsRequest) (*v1.ListAuditEventsResponse, error) {
	events, err := s.Repo.RecentAuditEvents(ctx)
	if err != nil {
		return nil, err
	}
	out := &v1.ListAuditEventsResponse{}
	for _, e := range events {
		out.Items = append(out.Items, &v1.AuditEventSummary{
			OccurredAt: timestamppb.New(e.OccurredAt), Action: string(e.Action), Outcome: string(e.Outcome),
			ActorId: e.ActorID, RequestId: e.RequestID,
		})
	}
	return out, nil
}
