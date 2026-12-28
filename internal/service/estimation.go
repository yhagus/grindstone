package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// EstimationScaleService serves the estimation scales of a workspace.
type EstimationScaleService struct {
	v1.UnimplementedEstimationScaleServiceServer
	Scales biz.EstimationScaleUsecase
}

func (s *EstimationScaleService) ListEstimationScales(ctx context.Context, in *v1.ListEstimationScalesRequest) (*v1.EstimationScales, error) {
	scales, err := s.Scales.Scales(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	out := &v1.EstimationScales{}
	for _, scale := range scales {
		out.Items = append(out.Items, estimationScaleView(&scale))
	}
	return out, nil
}

func (s *EstimationScaleService) CreateEstimationScale(ctx context.Context, in *v1.CreateEstimationScaleRequest) (*v1.EstimationScaleView, error) {
	created, err := s.Scales.Create(ctx, CurrentActor(ctx), in.WorkspaceId,
		biz.EstimationScale{Name: in.Name, Kind: biz.EstimationKind(in.Kind), Values: estimationValues(in.Values)})
	if err != nil {
		return nil, err
	}
	return estimationScaleView(&created), nil
}

func (s *EstimationScaleService) UpdateEstimationScale(ctx context.Context, in *v1.UpdateEstimationScaleRequest) (*v1.EstimationScaleView, error) {
	patch := biz.EstimationScalePatch{From: in.UpdatedAt.AsTime(), Name: in.Name}
	if in.Values != nil {
		patch.Values = new(estimationValues(in.Values))
	}
	changed, err := s.Scales.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.ScaleId, patch)
	if err != nil {
		return nil, err
	}
	return estimationScaleView(&changed), nil
}

func (s *EstimationScaleService) DeleteEstimationScale(ctx context.Context, in *v1.DeleteEstimationScaleRequest) (*v1.DeleteEstimationScaleResponse, error) {
	if err := s.Scales.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.ScaleId); err != nil {
		return nil, err
	}
	return &v1.DeleteEstimationScaleResponse{}, nil
}

func estimationValues(in *v1.EstimationValues) []biz.EstimationValue {
	values := make([]biz.EstimationValue, len(in.GetValues()))
	for i, v := range in.GetValues() {
		values[i] = biz.EstimationValue{ID: v.GetId(), Label: v.Label, Amount: v.GetAmount()}
	}
	return values
}

// estimationScaleView returns nil for no scale.
func estimationScaleView(s *biz.EstimationScale) *v1.EstimationScaleView {
	if s == nil {
		return nil
	}
	view := &v1.EstimationScaleView{Id: s.ID, Name: s.Name, Kind: string(s.Kind), Unit: optional(string(s.Kind.Unit())),
		CreatedAt: timestamppb.New(s.CreatedAt), UpdatedAt: timestamppb.New(s.UpdatedAt)}
	for _, v := range s.Values {
		view.Values = append(view.Values, &v1.EstimationScaleView_Value{Id: v.ID, Label: v.Label, Amount: optional(v.Amount)})
	}
	return view
}
