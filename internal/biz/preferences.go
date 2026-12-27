package biz

import (
	"context"
	"time"
	_ "time/tzdata" // The time zones that a user can choose must not depend on the host.
)

// Preferences are how a user likes the application to look and to write dates.
// api/auth/v1/preferences.proto lists the values of each.
type Preferences struct {
	Theme, Accent, Density, FontSize, Motion, SidebarAppearance string
	// Language is empty while the device decides.
	Language Language
	// TimeZone is an IANA name, empty while the device decides.
	TimeZone                             string
	DateFormat, TimeFormat, FirstWeekday string
	SingleKeyShortcuts                   bool
}

// DefaultPreferences returns the preferences of a user who never saved any.
func DefaultPreferences() Preferences {
	return Preferences{
		Theme: "system", Accent: "indigo", Density: "standard", FontSize: "medium", Motion: "system", SidebarAppearance: "neutral",
		DateFormat: "medium", TimeFormat: "24h", FirstWeekday: "monday", SingleKeyShortcuts: true,
	}
}

// PreferencesPatch holds the changes of preferences. Nil leaves a field as it is.
type PreferencesPatch struct {
	Theme, Accent, Density, FontSize, Motion, SidebarAppearance *string
	Language                                                    *Language
	TimeZone, DateFormat, TimeFormat, FirstWeekday              *string
	SingleKeyShortcuts                                          *bool
}

func (patch PreferencesPatch) apply(p *Preferences) {
	replace(&p.Theme, patch.Theme)
	replace(&p.Accent, patch.Accent)
	replace(&p.Density, patch.Density)
	replace(&p.FontSize, patch.FontSize)
	replace(&p.Motion, patch.Motion)
	replace(&p.SidebarAppearance, patch.SidebarAppearance)
	replace(&p.Language, patch.Language)
	replace(&p.TimeZone, patch.TimeZone)
	replace(&p.DateFormat, patch.DateFormat)
	replace(&p.TimeFormat, patch.TimeFormat)
	replace(&p.FirstWeekday, patch.FirstWeekday)
	replace(&p.SingleKeyShortcuts, patch.SingleKeyShortcuts)
}

// replace sets field to value unless value is nil.
func replace[T any](field, value *T) {
	if value != nil {
		*field = *value
	}
}

// PreferencesRepo stores the preferences of users.
type PreferencesRepo interface {
	// Preferences returns what the user saved, DefaultPreferences when that is
	// nothing.
	Preferences(ctx context.Context, userID string) (Preferences, error)
	// ChangePreferences runs change on the preferences of the user, saves them
	// and returns them. Changes of one user wait for each other, so each starts
	// from the result of the previous one. It returns Unauthenticated when the
	// user is gone.
	ChangePreferences(ctx context.Context, userID string, change func(*Preferences)) (Preferences, error)
}

// PreferencesUsecase changes preferences. They are personal and affect nobody
// else, so the audit trail does not record them.
type PreferencesUsecase struct {
	Repo PreferencesRepo
}

// requireTimeZone returns UnknownTimeZone unless the time zone database has name.
func requireTimeZone(name string) error {
	if _, err := time.LoadLocation(name); err != nil {
		return UnknownTimeZone
	}
	return nil
}

// Update applies patch to the preferences of the user and returns them all. It
// returns UnknownTimeZone for a time zone that does not exist.
func (uc PreferencesUsecase) Update(ctx context.Context, userID string, patch PreferencesPatch) (Preferences, error) {
	if patch.TimeZone != nil {
		// It accepts the empty name too, which leaves the choice to the device.
		if err := requireTimeZone(*patch.TimeZone); err != nil {
			return Preferences{}, err
		}
	}
	return uc.Repo.ChangePreferences(ctx, userID, patch.apply)
}
