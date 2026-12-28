package service

import (
	"context"
	"fmt"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// NotificationSettingsService serves how the caller wants to hear in a workspace.
type NotificationSettingsService struct {
	v1.UnimplementedNotificationSettingsServiceServer
	Settings biz.NotificationSettingsUsecase
}

func (s *NotificationSettingsService) GetNotificationSettings(ctx context.Context, in *v1.GetNotificationSettingsRequest) (*v1.NotificationSettings, error) {
	return notificationSettings(s.Settings.Settings(ctx, CurrentActor(ctx), in.WorkspaceId))
}

func (s *NotificationSettingsService) UpdateNotificationSettings(ctx context.Context, in *v1.UpdateNotificationSettingsRequest) (*v1.NotificationSettings, error) {
	patch := biz.NotificationSettingsPatch{Events: eventChoices(in.Events), Device: biz.Locale{TimeZone: in.GetTimeZone(), Language: requestedLanguage(ctx)}}
	if in.QuietHours != nil {
		patch.Quiet = &biz.QuietHoursPatch{}
		if hours := in.QuietHours.Hours; hours != nil {
			patch.Quiet.Hours = &biz.QuietHours{From: minuteOfDay(hours.From), Until: minuteOfDay(hours.Until)}
		}
	}
	if in.DigestHour != nil {
		patch.DigestHour = new(int(*in.DigestHour))
	}
	return notificationSettings(s.Settings.Update(ctx, CurrentActor(ctx), in.WorkspaceId, patch))
}

func (s *NotificationSettingsService) ReplaceProjectNotificationSettings(ctx context.Context, in *v1.ReplaceProjectNotificationSettingsRequest) (*v1.NotificationSettings, error) {
	return notificationSettings(s.Settings.ReplaceProject(ctx, CurrentActor(ctx), in.WorkspaceId, in.ProjectId, eventChoices(in.Events)))
}

// minuteOfDay reads HH:MM, which the rules of the request require.
func minuteOfDay(at string) int {
	digit := func(i int) int { return int(at[i] - '0') }
	return (digit(0)*10+digit(1))*60 + digit(3)*10 + digit(4)
}

func timeOfDay(minute int) string { return fmt.Sprintf("%02d:%02d", minute/60, minute%60) }

func eventChoices(in []*v1.EventDelivery) biz.EventChoices {
	choices := biz.EventChoices{}
	for _, d := range in {
		choices[biz.NotificationEvent(d.Event)] = biz.EventDelivery{Inbox: d.GetInbox(), Email: biz.DeliveryPace(d.Email), Push: biz.DeliveryPace(d.Push)}
	}
	return choices
}

func eventDelivery(event biz.NotificationEvent, d biz.EventDelivery) *v1.EventDelivery {
	return &v1.EventDelivery{Event: string(event), Inbox: &d.Inbox, Email: string(d.Email), Push: string(d.Push)}
}

func notificationSettings(s biz.ShownNotificationSettings, err error) (*v1.NotificationSettings, error) {
	if err != nil {
		return nil, err
	}
	out := &v1.NotificationSettings{DigestHour: int32(s.DigestHour), TimeZone: s.TimeZone("UTC"),
		Channels: &v1.NotificationSettings_Channels{Email: s.Channels.Email, Push: s.Channels.PushKey != "", PushPublicKey: optional(s.Channels.PushKey)}}
	for _, event := range biz.NotificationEvents {
		chosen, found := s.Events[event]
		if !found {
			chosen = biz.DefaultDelivery
		}
		out.Events = append(out.Events, eventDelivery(event, chosen))
	}
	for _, p := range s.Overrides {
		project := &v1.NotificationSettings_ProjectOverride{ProjectId: p.Project.ID, Name: p.Project.Name}
		for _, event := range biz.NotificationEvents {
			if chosen, found := p.Events[event]; found {
				project.Events = append(project.Events, eventDelivery(event, chosen))
			}
		}
		out.Projects = append(out.Projects, project)
	}
	if s.Quiet != nil {
		out.QuietHours = &v1.QuietHours{From: timeOfDay(s.Quiet.From), Until: timeOfDay(s.Quiet.Until)}
	}
	return out, nil
}
