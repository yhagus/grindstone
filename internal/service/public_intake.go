package service

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/public/v1"
	"grindstone/internal/biz"
)

// PublicIntakeService serves published intake forms to people without an account and takes their requests.
type PublicIntakeService struct {
	v1.UnimplementedPublicIntakeServiceServer
	Intake biz.PublicIntakeUsecase
}

func (s *PublicIntakeService) ReadPublicIntakeForm(ctx context.Context, in *v1.ReadPublicIntakeFormRequest) (*v1.ReadPublicIntakeFormResponse, error) {
	f, err := s.Intake.Form(ctx, in.Token)
	if err != nil {
		return nil, err
	}
	out := &v1.ReadPublicIntakeFormResponse{Name: f.Name, Description: f.Description, Questions: make([]*v1.ReadPublicIntakeFormResponse_Question, len(f.Questions)), Attachments: string(f.Attachments)}
	for i, q := range f.Questions {
		value, err := fieldValueView(q.Default)
		if err != nil {
			return nil, err
		}
		view := &v1.ReadPublicIntakeFormResponse_Question{Id: q.ID, Type: string(q.Type), Label: q.Label, Help: q.Help, IsRequired: q.Required, Currency: optional(q.Config.Currency),
			Min: optional(q.Config.Min), Max: optional(q.Config.Max), DefaultValue: value}
		if q.Config.Decimals != nil {
			view.Decimals = new(int32(*q.Config.Decimals))
		}
		for _, o := range q.Config.Options {
			view.Options = append(view.Options, &v1.ReadPublicIntakeFormResponse_Option{Id: o.ID, Name: o.Name, Color: o.Color})
		}
		out.Questions[i] = view
	}
	if l := f.Files; l != nil {
		out.FileLimits = &v1.ReadPublicIntakeFormResponse_FileLimits{MaxFiles: int32(l.MaxFiles), MaxFileBytes: float64(l.MaxFileBytes), AllowedTypes: l.AllowedTypes}
	}
	return out, nil
}

func (s *PublicIntakeService) SubmitPublicIntakeForm(ctx context.Context, in *v1.SubmitPublicIntakeFormRequest) (*v1.SubmitPublicIntakeFormResponse, error) {
	receipt, err := s.Intake.Submit(ctx, in.Token, biz.NewIntakeRequest{Key: in.RequestKey, Title: in.Title, Answers: fieldValues(in.Answers), WithAttachments: in.GetWithAttachments()})
	if err != nil {
		return nil, err
	}
	return &v1.SubmitPublicIntakeFormResponse{IsSubmitted: receipt.Submitted, DraftToken: optional(receipt.DraftToken)}, nil
}

func (s *PublicIntakeService) CreatePublicIntakeUpload(ctx context.Context, in *v1.CreatePublicIntakeUploadRequest) (*v1.CreatePublicIntakeUploadResponse, error) {
	u, err := s.Intake.Reserve(ctx, in.Token, in.DraftToken, biz.NewAttachment{Name: in.Name, Content: biz.FileContent{Type: in.ContentType, Size: in.SizeBytes}})
	if err != nil {
		return nil, err
	}
	return &v1.CreatePublicIntakeUploadResponse{Id: u.ID, Url: u.URL, Headers: map[string]string{"Content-Type": u.File.Content.Type},
		LinkExpiresAt: timestamppb.New(u.LinkExpiresAt), ExpiresAt: timestamppb.New(u.File.ExpiresAt)}, nil
}

func (s *PublicIntakeService) ConfirmPublicIntakeUpload(ctx context.Context, in *v1.ConfirmPublicIntakeUploadRequest) (*v1.ConfirmPublicIntakeUploadResponse, error) {
	a, err := s.Intake.Confirm(ctx, in.Token, in.DraftToken, in.Id)
	if err != nil {
		return nil, err
	}
	return &v1.ConfirmPublicIntakeUploadResponse{Id: a.ID, Name: a.Name}, nil
}

func (s *PublicIntakeService) FinishPublicIntakeRequest(ctx context.Context, in *v1.FinishPublicIntakeRequestRequest) (*v1.FinishPublicIntakeRequestResponse, error) {
	receipt, err := s.Intake.Finish(ctx, in.Token, in.RequestKey, in.DraftToken)
	if err != nil {
		return nil, err
	}
	return &v1.FinishPublicIntakeRequestResponse{IsSubmitted: receipt.Submitted}, nil
}
