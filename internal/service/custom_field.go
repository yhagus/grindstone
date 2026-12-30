package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// CustomFieldService serves the custom fields that a workspace defines.
type CustomFieldService struct {
	v1.UnimplementedCustomFieldServiceServer
	Fields biz.CustomFieldUsecase
}

func (s *CustomFieldService) ListCustomFields(ctx context.Context, in *v1.ListCustomFieldsRequest) (*v1.CustomFields, error) {
	fields, err := s.Fields.Fields(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	out := &v1.CustomFields{}
	for _, f := range fields {
		out.Items = append(out.Items, customFieldView(f))
	}
	return out, nil
}

func (s *CustomFieldService) GetCustomField(ctx context.Context, in *v1.GetCustomFieldRequest) (*v1.CustomFieldView, error) {
	f, err := s.Fields.Field(ctx, CurrentActor(ctx), in.WorkspaceId, in.FieldId)
	if err != nil {
		return nil, err
	}
	return customFieldView(f), nil
}

func (s *CustomFieldService) CreateCustomField(ctx context.Context, in *v1.CreateCustomFieldRequest) (*v1.CustomFieldView, error) {
	f, err := s.Fields.Create(ctx, CurrentActor(ctx), in.WorkspaceId,
		biz.CustomField{Key: in.Key, Name: in.Name, Description: in.GetDescription(), Type: biz.FieldType(in.Type), Config: fieldConfig(in.Config)})
	if err != nil {
		return nil, err
	}
	return customFieldView(f), nil
}

func (s *CustomFieldService) UpdateCustomField(ctx context.Context, in *v1.UpdateCustomFieldRequest) (*v1.CustomFieldView, error) {
	patch := biz.CustomFieldPatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Description: in.Description}
	if in.Config != nil {
		patch.Config = new(fieldConfig(in.Config))
	}
	f, err := s.Fields.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.FieldId, patch)
	if err != nil {
		return nil, err
	}
	return customFieldView(f), nil
}

func (s *CustomFieldService) DeleteCustomField(ctx context.Context, in *v1.DeleteCustomFieldRequest) (*v1.DeleteCustomFieldResponse, error) {
	if err := s.Fields.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.FieldId); err != nil {
		return nil, err
	}
	return &v1.DeleteCustomFieldResponse{}, nil
}

// fieldConfig returns what in asks for. A nil in asks for nothing.
func fieldConfig(in *v1.CustomFieldConfig) biz.FieldConfig {
	c := biz.FieldConfig{Currency: in.GetCurrency(), Min: in.GetMin(), Max: in.GetMax()}
	if in != nil && in.Decimals != nil {
		c.Decimals = new(int(*in.Decimals))
	}
	for _, o := range in.GetOptions() {
		c.Options = append(c.Options, biz.FieldOption{ID: o.GetId(), Name: o.Name, Color: o.Color})
	}
	return c
}

func fieldConfigView(c biz.FieldConfig) *v1.CustomFieldView_Config {
	config := &v1.CustomFieldView_Config{Currency: optional(c.Currency), Min: optional(c.Min), Max: optional(c.Max)}
	if c.Decimals != nil {
		config.Decimals = new(int32(*c.Decimals))
	}
	for _, o := range c.Options {
		config.Options = append(config.Options, &v1.CustomFieldView_Option{Id: o.ID, Name: o.Name, Color: o.Color})
	}
	return config
}

func customFieldView(f biz.CustomField) *v1.CustomFieldView {
	return &v1.CustomFieldView{Id: f.ID, Key: f.Key, Name: f.Name, Description: f.Description, Type: string(f.Type), Config: fieldConfigView(f.Config),
		CreatedAt: timestamppb.New(f.CreatedAt), UpdatedAt: timestamppb.New(f.UpdatedAt)}
}
