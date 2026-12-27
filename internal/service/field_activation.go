package service

import (
	"context"

	"google.golang.org/protobuf/types/known/structpb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// FieldActivationService serves which custom fields the work items of projects and lists
// have.
type FieldActivationService struct {
	v1.UnimplementedFieldActivationServiceServer
	Activations biz.FieldActivationUsecase
}

func (s *FieldActivationService) GetProjectFields(ctx context.Context, in *v1.GetProjectFieldsRequest) (*v1.FieldConfiguration, error) {
	return s.fields(ctx, in.WorkspaceId, biz.FieldOfProject, in.ProjectId)
}

func (s *FieldActivationService) GetListFields(ctx context.Context, in *v1.GetListFieldsRequest) (*v1.FieldConfiguration, error) {
	return s.fields(ctx, in.WorkspaceId, biz.FieldOfList, in.ListId)
}

func (s *FieldActivationService) ReplaceProjectFields(ctx context.Context, in *v1.ReplaceProjectFieldsRequest) (*v1.FieldConfiguration, error) {
	return s.replace(ctx, in.WorkspaceId, biz.FieldOfProject, in.ProjectId, in.Revision, in.Fields.Values)
}

func (s *FieldActivationService) ReplaceListFields(ctx context.Context, in *v1.ReplaceListFieldsRequest) (*v1.FieldConfiguration, error) {
	return s.replace(ctx, in.WorkspaceId, biz.FieldOfList, in.ListId, in.Revision, in.Fields.Values)
}

func (s *FieldActivationService) fields(ctx context.Context, workspaceID string, of biz.FieldSource, id string) (*v1.FieldConfiguration, error) {
	configuration, err := s.Activations.Fields(ctx, CurrentActor(ctx), workspaceID, of, id)
	if err != nil {
		return nil, err
	}
	return fieldConfigurationView(configuration)
}

func (s *FieldActivationService) replace(ctx context.Context, workspaceID string, of biz.FieldSource, id, revision string, in []*v1.FieldActivation) (*v1.FieldConfiguration, error) {
	entries := make([]biz.FieldActivation, len(in))
	for i, e := range in {
		entries[i] = biz.FieldActivation{FieldID: e.FieldId, Enabled: e.GetIsEnabled(), Required: e.GetIsRequired(), Default: e.DefaultValue.AsInterface()}
	}
	configuration, err := s.Activations.Replace(ctx, CurrentActor(ctx), workspaceID, of, id, revision, entries)
	if err != nil {
		return nil, err
	}
	return fieldConfigurationView(configuration)
}

func fieldConfigurationView(c biz.FieldConfiguration) (*v1.FieldConfiguration, error) {
	fields, err := configuredFieldViews(c.Fields)
	return &v1.FieldConfiguration{Revision: c.Revision, Fields: fields}, err
}

func configuredFieldViews(fields []biz.ConfiguredField) ([]*v1.FieldConfiguration_Field, error) {
	views := make([]*v1.FieldConfiguration_Field, len(fields))
	for i, f := range fields {
		value, err := fieldValueView(f.Default)
		if err != nil {
			return nil, err
		}
		views[i] = &v1.FieldConfiguration_Field{Field: customFieldView(f.Field), Source: string(f.Source),
			IsEnabled: f.Enabled, IsRequired: f.Required, DefaultValue: value}
	}
	return views, nil
}

func fieldValueView(value biz.FieldValue) (*structpb.Value, error) {
	ids, several := value.([]string)
	if !several {
		return structpb.NewValue(value)
	}
	list := make([]any, len(ids))
	for i, id := range ids {
		list[i] = id
	}
	return structpb.NewValue(list)
}
