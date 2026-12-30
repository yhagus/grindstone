package service

import (
	"context"

	v1 "grindstone/api/settings/v1"
	"grindstone/internal/biz"
)

// SettingsService serves the settings of the installation.
type SettingsService struct {
	v1.UnimplementedSettingsServiceServer
	Settings biz.SettingsUsecase
}

func (s *SettingsService) GetAdmissionSettings(ctx context.Context, _ *v1.GetAdmissionSettingsRequest) (*v1.AdmissionSettings, error) {
	policy, err := s.Settings.Repo.Admission(ctx)
	if err != nil {
		return nil, err
	}
	return admissionSettings(policy), nil
}

func (s *SettingsService) UpdateAdmissionSettings(ctx context.Context, in *v1.UpdateAdmissionSettingsRequest) (*v1.AdmissionSettings, error) {
	policy := biz.AdmissionPolicy{Mode: biz.RegistrationMode(in.RegistrationMode), ApprovedDomains: in.ApprovedDomains.GetValues(), LocalSignInEnabled: in.GetLocalSignInEnabled()}
	if err := s.Settings.UpdateAdmission(ctx, policy); err != nil {
		return nil, err
	}
	return admissionSettings(policy), nil
}

func admissionSettings(p biz.AdmissionPolicy) *v1.AdmissionSettings {
	return &v1.AdmissionSettings{RegistrationMode: string(p.Mode), ApprovedDomains: p.ApprovedDomains, LocalSignInEnabled: p.LocalSignInEnabled}
}

func (s *SettingsService) GetPublicSharing(ctx context.Context, _ *v1.GetPublicSharingRequest) (*v1.PublicSharing, error) {
	return publicSharing(s.Settings.PublicSharing(ctx))
}

func (s *SettingsService) UpdatePublicSharing(ctx context.Context, in *v1.UpdatePublicSharingRequest) (*v1.PublicSharing, error) {
	return publicSharing(s.Settings.UpdatePublicSharing(ctx, in.GetEnabled()))
}

func publicSharing(p biz.PublicSharing, err error) (*v1.PublicSharing, error) {
	if err != nil {
		return nil, err
	}
	return &v1.PublicSharing{Enabled: p.Enabled, PublicationCount: int32(p.Publications)}, nil
}

func (s *SettingsService) GetGeneralSettings(ctx context.Context, _ *v1.GetGeneralSettingsRequest) (*v1.GeneralSettings, error) {
	p, err := s.Settings.Repo.GeneralSettings(ctx)
	if err != nil {
		return nil, err
	}
	return generalSettings(p), nil
}

func (s *SettingsService) UpdateGeneralSettings(ctx context.Context, in *v1.UpdateGeneralSettingsRequest) (*v1.GeneralSettings, error) {
	p := biz.GeneralSettings{EmailNotifications: in.GetEmailNotifications(), PushNotifications: in.GetPushNotifications(), TrashDays: in.TrashDays, VersionDays: in.VersionDays}
	if err := s.Settings.UpdateGeneral(ctx, p); err != nil {
		return nil, err
	}
	return generalSettings(p), nil
}

func generalSettings(p biz.GeneralSettings) *v1.GeneralSettings {
	return &v1.GeneralSettings{EmailNotifications: p.EmailNotifications, PushNotifications: p.PushNotifications, TrashDays: p.TrashDays, VersionDays: p.VersionDays}
}
