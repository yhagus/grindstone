package service

import (
	"context"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// WorkItemDisplayService serves how the caller likes to see the work items of a workspace.
type WorkItemDisplayService struct {
	v1.UnimplementedWorkItemDisplayServiceServer
	Displays biz.WorkItemDisplayUsecase
}

func (s *WorkItemDisplayService) GetWorkItemDisplay(ctx context.Context, in *v1.GetWorkItemDisplayRequest) (*v1.WorkItemDisplay, error) {
	return workItemDisplayReply(s.Displays.Display(ctx, CurrentActor(ctx), in.WorkspaceId))
}

func (s *WorkItemDisplayService) ReplaceWorkItemDisplay(ctx context.Context, in *v1.ReplaceWorkItemDisplayRequest) (*v1.WorkItemDisplay, error) {
	// An empty list arrives as nil, which JSON would store as null.
	return workItemDisplayReply(s.Displays.Replace(ctx, CurrentActor(ctx), in.WorkspaceId, biz.WorkItemDisplay{Presentation: biz.Presentation(in.Presentation),
		PropertyOrder: append([]string{}, in.PropertyOrder.Values...), CollapsedSections: append([]string{}, in.CollapsedSections.Values...)}))
}

func workItemDisplayReply(d biz.WorkItemDisplay, err error) (*v1.WorkItemDisplay, error) {
	if err != nil {
		return nil, err
	}
	return &v1.WorkItemDisplay{Presentation: string(d.Presentation), PropertyOrder: d.PropertyOrder, CollapsedSections: d.CollapsedSections}, nil
}
