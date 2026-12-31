package biz

import (
	"context"
	"slices"
	"strings"
)

// RegistrationMode says how visitors get an account.
type RegistrationMode string

const (
	// ModeClosed admits nobody. It applies until the seed created the
	// first Administrator and cannot be chosen.
	ModeClosed RegistrationMode = "closed"
	// ModeInvitationOnly is the default of an installation.
	ModeInvitationOnly RegistrationMode = "invitation_only"
	// ModeOpen admits every email address.
	ModeOpen RegistrationMode = "open"
	// ModeApprovedDomains admits addresses of the approved domains.
	ModeApprovedDomains RegistrationMode = "approved_domains"
)

// supported reports whether an installation can offer m to visitors. Open
// registration needs mail to reach their addresses. A domain also needs
// verification, because an unproven address proves no membership. Both follow
// the configuration, so a mail server that is down changes nothing.
func (m RegistrationMode) supported(sendsMail, verifiesEmail bool) bool {
	switch m {
	case ModeOpen:
		return sendsMail
	case ModeApprovedDomains:
		return sendsMail && verifiesEmail
	default:
		return true
	}
}

// AdmissionPolicy decides who joins the installation and how users sign in.
type AdmissionPolicy struct {
	Mode RegistrationMode
	// ApprovedDomains are lowercase and apply in ModeApprovedDomains
	// only.
	ApprovedDomains []string
	// LocalSignInEnabled allows new sign-ins with email and password.
	// Sessions that exist go on without it.
	LocalSignInEnabled bool
}

// approves reports whether the normalized email belongs to an approved
// domain. A subdomain needs an entry of its own.
func (p AdmissionPolicy) approves(email string) bool {
	return slices.Contains(p.ApprovedDomains, email[strings.LastIndex(email, "@")+1:])
}

// AdmissionReader reads the policy in force.
type AdmissionReader interface {
	Admission(context.Context) (AdmissionPolicy, error)
}

// requireLocalSignIn returns LocalSignInDisabled while the policy does not
// allow signing in with email and password.
func requireLocalSignIn(ctx context.Context, admission AdmissionReader) error {
	policy, err := admission.Admission(ctx)
	if err != nil {
		return err
	}
	if !policy.LocalSignInEnabled {
		return LocalSignInDisabled
	}
	return nil
}

// SettingsRepo keeps the settings of the installation.
type SettingsRepo interface {
	generalSettingsReader
	SaveGeneralSettings(context.Context, GeneralSettings) error
	AdmissionReader
	sharingReader
	SavePublicSharing(ctx context.Context, enabled bool) error
	// CountPublications returns how many publications let readers in while public sharing is on.
	CountPublications(ctx context.Context) (int, error)
	// SaveAdmission replaces the policy. It returns SignInProviderRequired
	// when p turns local sign-in off and no active Administrator could sign in
	// through another provider. An active one has the verified address that
	// rule requires.
	SaveAdmission(ctx context.Context, p AdmissionPolicy, rule VerificationRule) error
}

// SettingsUsecase changes the settings of the installation.
type SettingsUsecase struct {
	Repo SettingsRepo
	// Verification limits the registration modes to choose from.
	Verification VerificationRule
	Audit        *Auditor
}

// UpdateAdmission replaces the admission policy, auditing the outcome. It
// returns ApprovedDomainsRequired for a restriction to no domain,
// RegistrationModeUnavailable for a mode the mail configuration does not
// support, and SignInProviderRequired when nobody could administer the
// installation without local sign-in.
func (uc SettingsUsecase) UpdateAdmission(ctx context.Context, p AdmissionPolicy) (err error) {
	event := AuditEvent{Action: AuditAdmissionUpdate, TargetType: TargetSettings, TargetID: "admission", Details: map[string]any{
		"registration_mode": p.Mode, "approved_domains": append([]string{}, p.ApprovedDomains...), "local_sign_in_enabled": p.LocalSignInEnabled}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if p.Mode == ModeApprovedDomains && len(p.ApprovedDomains) == 0 {
		return ApprovedDomainsRequired
	}
	if !p.Mode.supported(uc.Verification.SendsMail, uc.Verification.Required) {
		return RegistrationModeUnavailable
	}
	return uc.Repo.SaveAdmission(ctx, p, uc.Verification)
}

// PublicSharing says whether anybody can read what members published.
type PublicSharing struct {
	Enabled bool
	// Publications is how many links work while it is on.
	Publications int
}

// PublicSharing returns the switch and what depends on it.
func (uc SettingsUsecase) PublicSharing(ctx context.Context) (PublicSharing, error) {
	enabled, err := uc.Repo.PublicSharing(ctx)
	if err != nil {
		return PublicSharing{}, err
	}
	publications, err := uc.Repo.CountPublications(ctx)
	return PublicSharing{Enabled: enabled, Publications: publications}, err
}

// UpdatePublicSharing turns public sharing on or off, auditing the outcome. It publishes and withdraws nothing: the
// links that were there before work again once it is back on.
func (uc SettingsUsecase) UpdatePublicSharing(ctx context.Context, enabled bool) (_ PublicSharing, err error) {
	event := AuditEvent{Action: AuditPublicSharingUpdate, TargetType: TargetSettings, TargetID: "public_sharing", Details: map[string]any{"enabled": enabled}}
	err = uc.Repo.SavePublicSharing(ctx, enabled)
	uc.Audit.Result(ctx, event, err)
	if err != nil {
		return PublicSharing{}, err
	}
	return uc.PublicSharing(ctx)
}

// GeneralSettings limits outbound notifications and sets retention for new workspaces.
type GeneralSettings struct {
	EmailNotifications, PushNotifications bool
	TrashDays, VersionDays                int32
}

type generalSettingsReader interface {
	GeneralSettings(context.Context) (GeneralSettings, error)
}

// UpdateGeneral replaces the installation defaults in one write.
func (uc SettingsUsecase) UpdateGeneral(ctx context.Context, p GeneralSettings) error {
	err := uc.Repo.SaveGeneralSettings(ctx, p)
	uc.Audit.Result(ctx, AuditEvent{Action: AuditGeneralUpdate, TargetType: TargetSettings, TargetID: "general",
		Details: map[string]any{"email_notifications": p.EmailNotifications, "push_notifications": p.PushNotifications,
			"trash_days": p.TrashDays, "version_days": p.VersionDays}}, err)
	return err
}
