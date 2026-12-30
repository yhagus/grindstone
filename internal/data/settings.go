package data

import (
	"context"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

// Admission reads the policy of the installation.
func (s *Store) Admission(ctx context.Context) (biz.AdmissionPolicy, error) {
	return readAdmission(s.db.WithContext(ctx))
}

func readAdmission(db *gorm.DB) (biz.AdmissionPolicy, error) {
	var row struct {
		RegistrationMode   biz.RegistrationMode
		Domains            string
		LocalSignInEnabled bool
	}
	// A domain holds no comma, so text carries the array in both directions.
	err := db.Table("installation_settings").
		Select("registration_mode, array_to_string(approved_domains, ',') AS domains, local_sign_in_enabled").Take(&row).Error
	policy := biz.AdmissionPolicy{Mode: row.RegistrationMode, LocalSignInEnabled: row.LocalSignInEnabled}
	if row.Domains != "" {
		policy.ApprovedDomains = strings.Split(row.Domains, ",")
	}
	return policy, err
}

// LockAdmission reads the policy and keeps it unchanged until the transaction
// ends.
func (w accountWriter) LockAdmission(ctx context.Context) (biz.AdmissionPolicy, error) {
	return readAdmission(w.tx.WithContext(ctx).Clauses(clause.Locking{Strength: "SHARE"}))
}

// SaveAdmission replaces the policy of the installation.
func (s *Store) SaveAdmission(ctx context.Context, p biz.AdmissionPolicy, rule biz.VerificationRule) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		save := func() error {
			return tx.Exec("UPDATE installation_settings SET registration_mode = ?, approved_domains = string_to_array(?, ','), local_sign_in_enabled = ?",
				p.Mode, strings.Join(p.ApprovedDomains, ","), p.LocalSignInEnabled).Error
		}
		if p.LocalSignInEnabled {
			return save()
		}
		return keepAdministrator(tx, rule, biz.SignInProviderRequired, save)
	})
}

// lockSettings locks the row of installation settings until tx ends, before tx
// locks anything else. Lock rows in this order, so that no two transactions
// wait for each other:
//
//  1. the settings, "UPDATE" to change which roles grant something, who
//     administers or how users sign in, "SHARE" to create an account or to take
//     something from people without one
//  2. users
//  3. sessions
//  4. roles
//  5. workspaces, before their memberships, addresses, invitations, scopes,
//     roles, the assignments of those and navigations
//  6. invitations to the installation
//
// A transaction that locks several users locks them by ID. One that changes who
// takes part in a workspace or owns it locks the users it concerns first,
// because deleting a user changes their memberships and invitations without the
// workspace.
//
// Everything that assigns, changes or deletes a role of the installation locks
// the settings, so its locks on roles never wait. An acceptance may therefore
// lock its invitation before it inserts the account it is for.
func lockSettings(tx *gorm.DB, strength string) error {
	var singleton bool
	return tx.Table("installation_settings").Clauses(clause.Locking{Strength: strength}).Select("singleton").Take(&singleton).Error
}

// keepAdministrator runs change and returns refusal when it leaves nobody who
// can administer the installation. The caller must then roll tx back.
//
// Run every change that could remove the last active Administrator through
// this function, before tx locks anything else. They share the lock on the
// settings: two changes that each spare the Administrator the other removes
// would otherwise both pass.
//
// An active Administrator has an enabled administrator identity that holds the
// system role admin, and an enabled provider that permits this identity and
// knows the user. Local sign-in counts only while the policy allows it.
// rule decides whether they also need a verified email address, as at sign-in.
func keepAdministrator(tx *gorm.DB, rule biz.VerificationRule, refusal error, change func() error) error {
	if err := lockSettings(tx, "UPDATE"); err != nil {
		return err
	}
	if err := change(); err != nil {
		return err
	}
	var active int64
	err := tx.Table("users").
		Joins("JOIN user_identities ON user_identities.user_id = users.id AND user_identities.enabled").
		Joins("JOIN user_roles USING (user_id, identity_type)").
		Joins("JOIN roles ON roles.id = user_roles.role_id AND user_roles.workspace_id IS NULL AND roles.is_system AND roles.name = ?", biz.AdminRole).
		Joins("JOIN user_provider_links USING (user_id)").
		Joins("JOIN sign_in_providers USING (provider)").
		Joins("JOIN sign_in_provider_identities USING (provider, identity_type)").
		Joins("CROSS JOIN installation_settings").
		Where("identity_type = ? AND sign_in_providers.enabled", biz.AdministratorIdentity).
		Where("provider <> ? OR local_sign_in_enabled", biz.LocalProvider).
		Where("users.email_verified OR NOT ? OR (? AND EXISTS (SELECT FROM invitations WHERE accepted_user_id = users.id))", rule.Required, rule.ExemptsInvited()).
		Count(&active).Error
	if err != nil {
		return err
	}
	if active == 0 {
		return refusal
	}
	return nil
}

// GeneralSettings selects only product policy, including inside notification snapshots.
func (s *Store) GeneralSettings(ctx context.Context) (biz.GeneralSettings, error) {
	var p biz.GeneralSettings
	err := s.db.WithContext(ctx).Table("installation_settings").Select("email_notifications,push_notifications,trash_days,version_days").Take(&p).Error
	return p, err
}

func (s *Store) SaveGeneralSettings(ctx context.Context, p biz.GeneralSettings) error {
	return s.db.WithContext(ctx).Exec("UPDATE installation_settings SET email_notifications = ?, push_notifications = ?, trash_days = ?, version_days = ?",
		p.EmailNotifications, p.PushNotifications, p.TrashDays, p.VersionDays).Error
}
