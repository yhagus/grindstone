package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// IntakeFormService serves the forms through which projects take requests.
type IntakeFormService struct {
	v1.UnimplementedIntakeFormServiceServer
	Forms biz.IntakeFormUsecase
}

func (s *IntakeFormService) ListIntakeForms(ctx context.Context, in *v1.ListIntakeFormsRequest) (*v1.IntakeForms, error) {
	found, err := s.Forms.Forms(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.GetArchived())
	if err != nil {
		return nil, err
	}
	out := &v1.IntakeForms{Items: make([]*v1.IntakeFormView, len(found))}
	for i, f := range found {
		if out.Items[i], err = intakeFormView(f); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *IntakeFormService) CreateIntakeForm(ctx context.Context, in *v1.CreateIntakeFormRequest) (*v1.IntakeFormView, error) {
	n := biz.NewIntakeForm{Name: in.Name, Description: in.GetDescription(), ListID: in.ListId, Attachments: biz.AttachmentRule(in.GetAttachments())}
	if in.Questions != nil {
		n.Questions = *intakeQuestions(in.Questions)
	}
	return intakeFormReply(s.Forms.Create(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, n))
}

func (s *IntakeFormService) GetIntakeForm(ctx context.Context, in *v1.GetIntakeFormRequest) (*v1.IntakeFormView, error) {
	return intakeFormReply(s.Forms.Form(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.FormId))
}

func (s *IntakeFormService) UpdateIntakeForm(ctx context.Context, in *v1.UpdateIntakeFormRequest) (*v1.IntakeFormView, error) {
	return intakeFormReply(s.Forms.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.FormId, biz.IntakeFormPatch{From: in.UpdatedAt.AsTime(),
		Name: in.Name, Description: in.Description, ListID: in.ListId, Questions: intakeQuestions(in.Questions), Attachments: (*biz.AttachmentRule)(in.Attachments)}))
}

func (s *IntakeFormService) ArchiveIntakeForm(ctx context.Context, in *v1.ArchiveIntakeFormRequest) (*v1.IntakeFormView, error) {
	return intakeFormReply(s.Forms.Archive(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.FormId, in.UpdatedAt.AsTime()))
}

func (s *IntakeFormService) UnarchiveIntakeForm(ctx context.Context, in *v1.UnarchiveIntakeFormRequest) (*v1.IntakeFormView, error) {
	return intakeFormReply(s.Forms.Unarchive(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.FormId, in.UpdatedAt.AsTime()))
}

func (s *IntakeFormService) PublishIntakeForm(ctx context.Context, in *v1.PublishIntakeFormRequest) (*v1.IntakeFormView, error) {
	return intakeFormReply(s.Forms.Publish(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.FormId))
}

func (s *IntakeFormService) WithdrawIntakeForm(ctx context.Context, in *v1.WithdrawIntakeFormRequest) (*v1.IntakeFormView, error) {
	return intakeFormReply(s.Forms.Withdraw(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.FormId))
}

func (s *IntakeFormService) ListIntakeFormPublications(ctx context.Context, in *v1.ListIntakeFormPublicationsRequest) (*v1.ListIntakeFormPublicationsResponse, error) {
	history, err := s.Forms.Publications(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, in.FormId)
	if err != nil {
		return nil, err
	}
	return &v1.ListIntakeFormPublicationsResponse{Items: publicationEntries(history)}, nil
}

// intakeQuestions returns nil for questions that the request leaves out.
func intakeQuestions(in *v1.IntakeQuestions) *[]biz.IntakeQuestion {
	if in == nil {
		return nil
	}
	questions := make([]biz.IntakeQuestion, len(in.Values))
	for i, q := range in.Values {
		questions[i] = biz.IntakeQuestion{ID: q.GetId(), FieldID: q.GetFieldId(), Type: biz.FieldType(q.GetType()), Config: fieldConfig(q.Config), Label: q.Label, Help: q.GetHelp(),
			Required: q.GetIsRequired(), Default: q.DefaultValue.AsInterface()}
	}
	return &questions
}

func intakeFormReply(f biz.ReachedIntakeForm, err error) (*v1.IntakeFormView, error) {
	if err != nil {
		return nil, err
	}
	return intakeFormView(f)
}

func intakeFormView(f biz.ReachedIntakeForm) (*v1.IntakeFormView, error) {
	view := &v1.IntakeFormView{Id: f.ID, Name: f.Name, Description: f.Description, Destination: intakeDestination(f.Destination), Questions: make([]*v1.IntakeQuestionView, len(f.Shown)),
		Attachments: string(f.Attachments), IsOpen: f.Open, CreatedAt: timestamppb.New(f.CreatedAt), UpdatedAt: timestamppb.New(f.UpdatedAt), Publication: publicationState(f.Publication)}
	if f.ArchivedAt != nil {
		view.ArchivedAt = timestamppb.New(*f.ArchivedAt)
	}
	for i, q := range f.Shown {
		value, err := fieldValueView(q.Default)
		if err != nil {
			return nil, err
		}
		view.Questions[i] = &v1.IntakeQuestionView{Id: q.ID, FieldId: optional(q.FieldID), Type: string(q.Type), Config: fieldConfigView(q.Config), Label: q.Label, Help: q.Help,
			IsRequired: q.Required, DefaultValue: value, IsAsked: q.Asked}
	}
	return view, nil
}

// intakeDestination returns nil for a list that the caller may not know.
func intakeDestination(list biz.NamedReference) *v1.IntakeDestination {
	if list.Name == "" {
		return nil
	}
	return &v1.IntakeDestination{Id: optional(list.ID), Name: list.Name}
}
