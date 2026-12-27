package service

import (
	"context"

	v1 "grindstone/api/auth/v1"
	"grindstone/internal/biz"
)

// PreferencesService serves the caller's own preferences.
type PreferencesService struct {
	v1.UnimplementedPreferencesServiceServer
	Preferences biz.PreferencesUsecase
}

func (s *PreferencesService) GetPreferences(ctx context.Context, _ *v1.GetPreferencesRequest) (*v1.Preferences, error) {
	p, err := s.Preferences.Repo.Preferences(ctx, Current(ctx).Profile.ID)
	if err != nil {
		return nil, err
	}
	return preferences(p), nil
}

func (s *PreferencesService) UpdatePreferences(ctx context.Context, in *v1.UpdatePreferencesRequest) (*v1.Preferences, error) {
	p, err := s.Preferences.Update(ctx, Current(ctx).Profile.ID, biz.PreferencesPatch{
		Theme: in.Theme, Accent: in.Accent, Density: in.Density, FontSize: in.FontSize, Motion: in.Motion,
		SidebarAppearance: in.SidebarAppearance, Language: (*biz.Language)(in.Language), TimeZone: in.TimeZone,
		DateFormat: in.DateFormat, TimeFormat: in.TimeFormat, FirstWeekday: in.FirstWeekday,
		SingleKeyShortcuts: in.SingleKeyShortcuts,
	})
	if err != nil {
		return nil, err
	}
	return preferences(p), nil
}

func preferences(p biz.Preferences) *v1.Preferences {
	return &v1.Preferences{
		Theme: p.Theme, Accent: p.Accent, Density: p.Density, FontSize: p.FontSize, Motion: p.Motion,
		SidebarAppearance: p.SidebarAppearance, Language: string(p.Language), TimeZone: p.TimeZone,
		DateFormat: p.DateFormat, TimeFormat: p.TimeFormat, FirstWeekday: p.FirstWeekday,
		SingleKeyShortcuts: p.SingleKeyShortcuts,
	}
}
