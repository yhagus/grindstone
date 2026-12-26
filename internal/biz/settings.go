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
	AdmissionReader
	// SaveAdmission replaces the policy. It returns SignInProviderRequired
	// when p turns local sign-in off and no active Administrator could sign in
	// through another provider. requireVerified excludes Administrators with
	// an unverified email address.
	SaveAdmission(ctx context.Context, p AdmissionPolicy, requireVerified bool) error
}

// SettingsUsecase changes the settings of the installation.
type SettingsUsecase struct {
	Repo SettingsRepo
	// SendsMail and RequireVerified follow the configuration and limit the
	// registration modes to choose from.
	SendsMail, RequireVerified bool
	Audit                      *Auditor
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
	if !p.Mode.supported(uc.SendsMail, uc.RequireVerified) {
		return RegistrationModeUnavailable
	}
	return uc.Repo.SaveAdmission(ctx, p, uc.RequireVerified)
}
