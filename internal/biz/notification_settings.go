package biz

import (
	"cmp"
	"context"
	"maps"
	"strings"
	"time"
)

// NotificationEvent is a group of events for which a member chooses how they hear of it.
type NotificationEvent string

const (
	// AssignmentEvents are those of work items and of comments.
	AssignmentEvents NotificationEvent = "assignments"
	MentionEvents    NotificationEvent = "mentions"
	ReplyEvents      NotificationEvent = "replies"
	StatusEvents     NotificationEvent = "status_changes"
	DueDateEvents    NotificationEvent = "due_dates"
	// ApprovalEvents are requests for a review, their results and their end by a later change.
	ApprovalEvents     NotificationEvent = "approvals"
	FollowedItemEvents NotificationEvent = "followed_items"
)

// NotificationEvents has every group in the order in which a client shows them.
//
// Another group needs its NotificationKind in eventOf, the checks of notification_choices in a
// migration, and the phrases of internal/notice.
var NotificationEvents = []NotificationEvent{AssignmentEvents, MentionEvents, ReplyEvents, StatusEvents, DueDateEvents, ApprovalEvents, FollowedItemEvents}

// eventOf has the group of every kind for which there is a choice. The others always arrive in
// the inbox and nowhere else: somebody who sets a reminder wants it, and who manages a rule chose
// whom it notifies.
var eventOf = map[NotificationKind]NotificationEvent{
	AssignedItemNotification:    AssignmentEvents,
	AssignedCommentNotification: AssignmentEvents,
	MentionNotification:         MentionEvents,
	ReplyNotification:           ReplyEvents,
	StatusNotification:          StatusEvents,
	DueNotification:             DueDateEvents,
	ReviewNotification:          ApprovalEvents,
	ReviewedNotification:        ApprovalEvents,
	OutdatedNotification:        ApprovalEvents,
	SubscribedNotification:      FollowedItemEvents,
}

// DeliveryPace says when an optional channel carries a notification.
type DeliveryPace string

const (
	NoDelivery        DeliveryPace = "off"
	ImmediateDelivery DeliveryPace = "immediate"
	// DailyDelivery collects notifications for the digest, which only mail has.
	DailyDelivery DeliveryPace = "daily"
)

// EventDelivery is how a member hears of a group of events. Mail and push carry what is in the
// inbox, so without it there is neither.
type EventDelivery struct {
	Inbox       bool
	Email, Push DeliveryPace
}

// DefaultDelivery keeps everything inside the application until a member asks for more.
var DefaultDelivery = EventDelivery{Inbox: true, Email: NoDelivery, Push: NoDelivery}

// EventChoices are the groups for which there is a choice.
type EventChoices map[NotificationEvent]EventDelivery

// QuietHours is the part of each day in which nothing interrupts the member, in minutes since
// midnight. It passes midnight when Until is before From. The two differ.
type QuietHours struct{ From, Until int }

// Locale is the time zone and the language of somebody. Either is empty while it is unknown.
type Locale struct {
	// TimeZone is an IANA name.
	TimeZone string
	Language Language
}

// NotificationSettings are how a member wants to hear in one workspace.
type NotificationSettings struct {
	// Events are the choices for the whole workspace, and Projects those for one project by its
	// ID, which come before them. What is missing has the default.
	Events   EventChoices
	Projects map[string]EventChoices
	// Quiet is nil without quiet hours.
	Quiet *QuietHours
	// DigestHour is the hour of the day at which the daily digest leaves. In Quiet it leaves at
	// their end instead.
	DigestHour int
	// Preferred is from the preferences of the user. While it is empty, Device counts, which
	// is that of the latest change.
	Preferred, Device Locale
}

// DefaultNotificationSettings returns the settings of a member who never saved any.
func DefaultNotificationSettings() NotificationSettings {
	return NotificationSettings{Events: EventChoices{}, Projects: map[string]EventChoices{}, DigestHour: 8}
}

// TimeZone returns the time zone in which the hours of s are, or fallback when nobody knows it.
func (s NotificationSettings) TimeZone(fallback string) string {
	return cmp.Or(s.Preferred.TimeZone, s.Device.TimeZone, fallback)
}

func (s NotificationSettings) language() Language {
	return cmp.Or(s.Preferred.Language, s.Device.Language).OrDefault()
}

// zoneOf returns the time zone with the name, or UTC for one that this build does not know.
func zoneOf(name string) *time.Location {
	zone, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return zone
}

// delivery returns how the member hears of what is of the kind in the project.
func (s NotificationSettings) delivery(kind NotificationKind, projectID string) EventDelivery {
	event, optional := eventOf[kind]
	if !optional {
		return DefaultDelivery
	}
	chosen, found := s.Projects[projectID][event]
	if !found {
		chosen, found = s.Events[event]
	}
	if !found {
		return DefaultDelivery
	}
	if !chosen.Inbox {
		return EventDelivery{Email: NoDelivery, Push: NoDelivery}
	}
	return chosen
}

// covers reports whether the minute since midnight is in q.
func (q QuietHours) covers(minute int) bool {
	if q.From < q.Until {
		return q.From <= minute && minute < q.Until
	}
	return q.From <= minute || minute < q.Until
}

// quietUntil returns when the quiet hours end that are at now, and false outside them. The end is
// later than now.
func (s NotificationSettings) quietUntil(now time.Time) (time.Time, bool) {
	local := now.In(zoneOf(s.TimeZone("")))
	minute := local.Hour()*60 + local.Minute()
	if s.Quiet == nil || !s.Quiet.covers(minute) {
		return time.Time{}, false
	}
	day := 0
	if minute >= s.Quiet.Until {
		day = 1 // They began before midnight.
	}
	first, last := momentsOf(clockOn(local, day, s.Quiet.Until), local.Location())
	if first.After(now) {
		return first, true
	}
	return last, true
}

// clockOn returns the minute since midnight on the day that is days after that of local, as a time in
// UTC for momentsOf.
func clockOn(local time.Time, days, minute int) time.Time {
	return time.Date(local.Year(), local.Month(), local.Day()+days, 0, minute, 0, 0, time.UTC)
}

// digestMinute returns the minute since midnight at which the digest leaves: that of DigestHour, or
// the end of the quiet hours in which this is. So every local day has at most one.
func (s NotificationSettings) digestMinute() int {
	minute := s.DigestHour * 60
	if s.Quiet != nil && s.Quiet.covers(minute) {
		return s.Quiet.Until
	}
	return minute
}

// latestDigest returns the latest moment until now at which a digest leaves, and its local day
// as YYYY-MM-DD.
func (s NotificationSettings) latestDigest(now time.Time) (day string, at time.Time) {
	local := now.In(zoneOf(s.TimeZone("")))
	clock := clockOn(local, 0, s.digestMinute())
	at, _ = momentsOf(clock, local.Location())
	if at.After(now) {
		clock = clockOn(local, -1, s.digestMinute())
		at, _ = momentsOf(clock, local.Location())
	}
	return clock.Format(time.DateOnly), at
}

// NotificationSettingsPatch holds the changes of settings. Nil leaves a part as it is.
type NotificationSettingsPatch struct {
	// Events replace the choices for the whole workspace that they name.
	Events EventChoices
	Quiet  *QuietHoursPatch
	// DigestHour is from 0 to 23.
	DigestHour *int
	// Device is what the client says about itself.
	Device Locale
}

// QuietHoursPatch sets the quiet hours, or ends them when Hours is nil.
type QuietHoursPatch struct{ Hours *QuietHours }

func (patch NotificationSettingsPatch) apply(s *NotificationSettings) {
	maps.Copy(s.Events, patch.Events)
	if patch.Quiet != nil {
		s.Quiet = patch.Quiet.Hours
	}
	replace(&s.DigestHour, patch.DigestHour)
	s.Device = Locale{TimeZone: cmp.Or(patch.Device.TimeZone, s.Device.TimeZone), Language: cmp.Or(patch.Device.Language, s.Device.Language)}
}

// NotificationChannels are the channels besides the inbox that an installation offers.
type NotificationChannels struct {
	Email bool
	// PushKey is the public key for which a browser subscribes, and empty without push.
	PushKey string
}

func (c NotificationChannels) push() bool { return c.PushKey != "" }

// allowed limits the configured providers without changing personal preferences.
func (c NotificationChannels) allowed(ctx context.Context, r generalSettingsReader) (NotificationChannels, error) {
	p, err := r.GeneralSettings(ctx)
	if !p.EmailNotifications {
		c.Email = false
	}
	if !p.PushNotifications {
		c.PushKey = ""
	}
	return c, err
}

// notificationSettingsReader reads the settings of members.
type notificationSettingsReader interface {
	generalSettingsReader
	// NotificationSettings returns those of each of the users in the workspace, by user ID,
	// defaults included.
	NotificationSettings(ctx context.Context, workspaceID string, userIDs []string) (map[string]NotificationSettings, error)
}

// NotificationSettingsSnapshot reads the settings of a member and the projects that they reach.
type NotificationSettingsSnapshot interface {
	memberWorkspaceReader
	navigationReader
	notificationSettingsReader
	// AllProjects returns every project of the workspace, by name.
	AllProjects(ctx context.Context, workspaceID string) ([]Project, error)
}

// NotificationSettingsRepo stores the settings of members until their membership ends.
type NotificationSettingsRepo interface {
	WithNotificationSettingsSnapshot(context.Context, func(NotificationSettingsSnapshot) error) error
	// ChangeNotificationSettings runs change on the settings of the member and saves them. The
	// changes of one member wait for each other. It returns NotFound once the membership or a
	// project in the settings is gone.
	ChangeNotificationSettings(ctx context.Context, workspaceID, userID string, change func(*NotificationSettings)) error
}

// NotificationSettingsUsecase shows and changes how members want to hear. It returns NotFound to
// anyone who is not a member. The settings are personal and affect nobody else, so the audit
// trail does not record them.
type NotificationSettingsUsecase struct {
	Repo     NotificationSettingsRepo
	Channels NotificationChannels
}

// ProjectChoices are the choices of a member for one project.
type ProjectChoices struct {
	Project NamedReference
	Events  EventChoices
}

// ShownNotificationSettings are the settings with what a client needs beside them.
type ShownNotificationSettings struct {
	NotificationSettings
	// Overrides are the choices for the projects that the member reaches now, by name.
	Overrides []ProjectChoices
	Channels  NotificationChannels
}

// Settings returns the settings of the actor in the workspace.
func (uc NotificationSettingsUsecase) Settings(ctx context.Context, actor Actor, workspaceID string) (ShownNotificationSettings, error) {
	shown := ShownNotificationSettings{Channels: uc.Channels}
	err := uc.Repo.WithNotificationSettingsSnapshot(ctx, func(r NotificationSettingsSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		all, err := r.NotificationSettings(ctx, workspace.ID, []string{actor.UserID})
		if err != nil {
			return err
		}
		shown.Channels, err = uc.Channels.allowed(ctx, r)
		if err != nil {
			return err
		}
		shown.NotificationSettings = all[actor.UserID]
		if len(shown.Projects) == 0 {
			return nil
		}
		state, err := r.ActorWorkspaceAccess(ctx, actor, workspace.ID)
		if err != nil {
			return err
		}
		projects, err := r.AllProjects(ctx, workspace.ID)
		if err != nil {
			return err
		}
		for _, p := range projects {
			if events, chosen := shown.Projects[p.ID]; chosen && state.reachesProject(actor.UserID, p.ID) {
				shown.Overrides = append(shown.Overrides, ProjectChoices{NamedReference{ID: p.ID, Name: p.Name}, events})
			}
		}
		return nil
	})
	if err != nil {
		return ShownNotificationSettings{}, err
	}
	return shown, nil
}

func (s AccessState) reachesProject(userID, id string) bool {
	return s.Scopes[id].Kind == ProjectScope && s.Decide(userID, id).Reaches()
}

// Update applies patch to the settings of the actor and returns them all. It returns
// UnknownTimeZone for a time zone of the device that does not exist.
func (uc NotificationSettingsUsecase) Update(ctx context.Context, actor Actor, workspaceID string, patch NotificationSettingsPatch) (ShownNotificationSettings, error) {
	if err := requireTimeZone(patch.Device.TimeZone); err != nil {
		return ShownNotificationSettings{}, err
	}
	if err := uc.Repo.ChangeNotificationSettings(ctx, workspaceID, actor.UserID, patch.apply); err != nil {
		return ShownNotificationSettings{}, err
	}
	return uc.Settings(ctx, actor, workspaceID)
}

// ReplaceProject makes events the only choices of the actor for the project. It returns NotFound
// for a project that they do not reach.
func (uc NotificationSettingsUsecase) ReplaceProject(ctx context.Context, actor Actor, workspaceID, projectID string, events EventChoices) (ShownNotificationSettings, error) {
	projectID = strings.ToLower(projectID)
	err := uc.Repo.WithNotificationSettingsSnapshot(ctx, func(r NotificationSettingsSnapshot) error {
		workspace, err := r.MemberWorkspace(ctx, workspaceID, actor.UserID)
		if err != nil {
			return err
		}
		state, err := r.ActorWorkspaceAccess(ctx, actor, workspace.ID)
		if err == nil && !state.reachesProject(actor.UserID, projectID) {
			return NotFound
		}
		return err
	})
	if err != nil {
		return ShownNotificationSettings{}, err
	}
	err = uc.Repo.ChangeNotificationSettings(ctx, workspaceID, actor.UserID, func(s *NotificationSettings) { s.Projects[projectID] = events })
	if err != nil {
		return ShownNotificationSettings{}, err
	}
	return uc.Settings(ctx, actor, workspaceID)
}
