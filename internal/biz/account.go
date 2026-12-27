package biz

import (
	"context"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
)

// DefaultRole is the system role every self-registered account receives.
const DefaultRole = "user"

// AccountRepo runs self-service account changes in one transaction each.
type AccountRepo interface {
	AdmissionReader
	// Initialized reports whether a seed has created the first administrator.
	// Once true it stays true.
	Initialized(context.Context) (bool, error)
	WithAccountTransaction(context.Context, func(AccountWriter) error) error
}

// AccountWriter changes accounts, their single-use tokens and their mail
// inside one transaction.
type AccountWriter interface {
	OutboxWriter
	TokenWriter
	// LockAdmission returns the policy in force, which cannot change until the
	// transaction ends.
	LockAdmission(context.Context) (AdmissionPolicy, error)
	// InsertUser stores u as Staff with the role named role, whatever that
	// role grants, and lets it sign in locally. It returns
	// EmailTaken when the email is in use.
	InsertUser(ctx context.Context, u User, role string) error
	// LockUserByEmail returns the user with the normalized email, locked until
	// the transaction ends. found is false when there is none.
	LockUserByEmail(ctx context.Context, email string) (u User, found bool, err error)
	// LockUser returns the user with id, locked until the transaction ends.
	// found is false when there is none.
	LockUser(ctx context.Context, id string) (u User, found bool, err error)
	// MarkEmailVerified records that the user proved ownership of their email.
	MarkEmailVerified(ctx context.Context, userID string) error
	// SetPasswordDigest replaces the user's password digest.
	SetPasswordDigest(ctx context.Context, userID, digest string) error
	// RevokeSessions revokes the user's active sessions except the one with
	// ID except, which may be empty, and returns the revoked session IDs.
	RevokeSessions(ctx context.Context, userID, except string) ([]string, error)
	// ChosenLanguage returns the language in the user's preferences, empty when
	// they chose none.
	ChosenLanguage(ctx context.Context, userID string) (Language, error)
	// Profile returns the user's current profile.
	Profile(ctx context.Context, userID string) (Profile, error)
}

// AccountUsecase registers accounts, proves ownership of their email
// addresses and recovers or changes their passwords, using mailed
// single-use links.
type AccountUsecase struct {
	Repo   AccountRepo
	Outbox *Outbox
	// Auth denies revoked sessions' access tokens.
	Auth *AuthUsecase
	// SendsMail says that mail leaves the installation. Without it visitors
	// cannot register, whatever the admission policy says.
	SendsMail bool
	// VerifyOnRegister mails a verification link to every new account, and
	// login requires a verified address. Resending and verifying work either
	// way.
	VerifyOnRegister bool
	VerificationTTL  time.Duration
	ResetTTL         time.Duration
	Audit            *Auditor
}

// Admission returns how visitors can register now and whether users can sign
// in with email and password. A mode that the mail configuration does not
// support counts as ModeInvitationOnly.
func (uc AccountUsecase) Admission(ctx context.Context) (mode RegistrationMode, localSignIn bool, err error) {
	policy, err := uc.Repo.Admission(ctx)
	if err != nil {
		return "", false, err
	}
	initialized, err := uc.Repo.Initialized(ctx)
	if err != nil {
		return "", false, err
	}
	switch {
	case !initialized:
		mode = ModeClosed
	case !policy.Mode.supported(uc.SendsMail, uc.VerifyOnRegister):
		mode = ModeInvitationOnly
	default:
		mode = policy.Mode
	}
	return mode, policy.LocalSignInEnabled, nil
}

// admit returns why policy keeps a visitor with the normalized email from
// registering, nil when it does not.
func (uc AccountUsecase) admit(policy AdmissionPolicy, email string) error {
	switch {
	case !policy.LocalSignInEnabled:
		return LocalSignInDisabled
	case policy.Mode == ModeInvitationOnly || !policy.Mode.supported(uc.SendsMail, uc.VerifyOnRegister):
		return RegistrationClosed
	case policy.Mode == ModeApprovedDomains && !policy.approves(email):
		return EmailDomainNotAllowed
	}
	return nil
}

// Register creates an unverified account with the default role and, when
// VerifyOnRegister is set, its verification mail, all in one transaction. It
// returns RegistrationClosed before the seed and while visitors need an
// invitation, EmailDomainNotAllowed outside the approved domains and
// LocalSignInDisabled when the account could not sign in. language is what the
// request asks for, as in every operation here that sends mail. The language
// that the recipient chose in their preferences wins over it.
func (uc AccountUsecase) Register(ctx context.Context, email, password, name string, language Language) (Profile, error) {
	email = NormalizeEmail(email)
	initialized, err := uc.Repo.Initialized(ctx)
	if err != nil {
		return Profile{}, err
	}
	if !initialized {
		return Profile{}, RegistrationClosed
	}
	// Refuse before the expensive hash. The transaction decides.
	policy, err := uc.Repo.Admission(ctx)
	if err != nil {
		return Profile{}, err
	}
	if err := uc.admit(policy, email); err != nil {
		return Profile{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Profile{}, err
	}
	digest, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return Profile{}, err
	}
	u := User{ID: id.String(), Email: email, Name: name, PasswordDigest: digest}
	var profile Profile
	err = uc.Repo.WithAccountTransaction(ctx, func(w AccountWriter) error {
		policy, err := w.LockAdmission(ctx)
		if err != nil {
			return err
		}
		if err := uc.admit(policy, email); err != nil {
			return err
		}
		if err := w.InsertUser(ctx, u, DefaultRole); err != nil {
			return err
		}
		if uc.VerifyOnRegister {
			if err := uc.mailVerification(ctx, w, u, language); err != nil {
				return err
			}
		}
		profile, err = w.Profile(ctx, u.ID)
		return err
	})
	return profile, err
}

// ResendVerification mails a new verification link, voiding earlier ones,
// when email belongs to an unverified account, and silently does nothing
// otherwise so callers cannot probe for accounts.
func (uc AccountUsecase) ResendVerification(ctx context.Context, email string, language Language) error {
	return uc.Repo.WithAccountTransaction(ctx, func(w AccountWriter) error {
		u, found, err := w.LockUserByEmail(ctx, NormalizeEmail(email))
		if err != nil || !found || u.EmailVerified {
			return err
		}
		return uc.mailVerification(ctx, w, u, language)
	})
}

// VerifyEmail spends a verification token and marks its account verified.
// It returns InvalidToken for unknown, used or expired tokens.
func (uc AccountUsecase) VerifyEmail(ctx context.Context, token string) error {
	return uc.Repo.WithAccountTransaction(ctx, func(w AccountWriter) error {
		userID, err := RedeemToken(ctx, w, PurposeEmailVerification, token)
		if err != nil {
			return err
		}
		return w.MarkEmailVerified(ctx, userID)
	})
}

// ForgotPassword mails a password reset link, voiding earlier ones, when
// email belongs to an account, and silently does nothing otherwise so callers
// cannot probe for accounts. It returns LocalSignInDisabled for every address
// while a password lets nobody sign in.
func (uc AccountUsecase) ForgotPassword(ctx context.Context, email string, language Language) (err error) {
	event := AuditEvent{Action: AuditPasswordResetRequest}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if err := requireLocalSignIn(ctx, uc.Repo); err != nil {
		return err
	}
	return uc.Repo.WithAccountTransaction(ctx, func(w AccountWriter) error {
		u, found, err := w.LockUserByEmail(ctx, NormalizeEmail(email))
		if err != nil || !found {
			return err
		}
		event.TargetType, event.TargetID = TargetUser, u.ID
		token, expiresAt, err := IssueToken(ctx, w, u.ID, PurposePasswordReset, uc.ResetTTL)
		if err != nil {
			return err
		}
		return uc.recordMail(ctx, w, u, language, accountMail{kind: MailResetPassword, token: token, expiresAt: expiresAt})
	})
}

// ResetPassword spends a password reset token, sets its account's password,
// marks the email verified, since the link proves ownership of the mailbox,
// and revokes every session. It returns InvalidToken for unknown, used or
// expired tokens and, without spending one, LocalSignInDisabled while a
// password lets nobody sign in.
func (uc AccountUsecase) ResetPassword(ctx context.Context, token, password string) (err error) {
	event := AuditEvent{Action: AuditPasswordReset}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if err := requireLocalSignIn(ctx, uc.Repo); err != nil {
		return err
	}
	digest, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return err
	}
	var revoked []string
	err = uc.Repo.WithAccountTransaction(ctx, func(w AccountWriter) error {
		userID, err := RedeemToken(ctx, w, PurposePasswordReset, token)
		if err != nil {
			return err
		}
		event.TargetType, event.TargetID = TargetUser, userID
		// RedeemToken locked the user row, which serializes with a concurrent
		// login, so the revocation below also covers a session it just created.
		if err := w.SetPasswordDigest(ctx, userID, digest); err != nil {
			return err
		}
		if err := w.MarkEmailVerified(ctx, userID); err != nil {
			return err
		}
		revoked, err = w.RevokeSessions(ctx, userID, "")
		event.Details = map[string]any{"revoked_sessions": len(revoked)}
		return err
	})
	if err != nil {
		return err
	}
	return uc.deny(ctx, revoked)
}

// ChangePassword replaces the signed-in user's password after checking the
// current one, revokes their other sessions and mails them a notice. It
// returns InvalidCurrentPassword when current is wrong.
func (uc AccountUsecase) ChangePassword(ctx context.Context, id Identity, current, next string, language Language) (err error) {
	event := AuditEvent{Action: AuditPasswordChange, TargetType: TargetUser, TargetID: id.Profile.ID}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	digest, err := argon2id.CreateHash(next, argon2id.DefaultParams)
	if err != nil {
		return err
	}
	var revoked []string
	err = uc.Repo.WithAccountTransaction(ctx, func(w AccountWriter) error {
		// Holding the lock while comparing keeps a concurrent change or login
		// from acting on the password being replaced.
		u, found, err := w.LockUser(ctx, id.Profile.ID)
		if err != nil {
			return err
		}
		if !found {
			return Unauthenticated
		}
		valid, err := argon2id.ComparePasswordAndHash(current, u.PasswordDigest)
		if err != nil {
			return err
		}
		if !valid {
			return InvalidCurrentPassword
		}
		if err := w.SetPasswordDigest(ctx, u.ID, digest); err != nil {
			return err
		}
		revoked, err = w.RevokeSessions(ctx, u.ID, id.SessionID)
		if err != nil {
			return err
		}
		event.Details = map[string]any{"revoked_sessions": len(revoked)}
		return uc.recordMail(ctx, w, u, language, accountMail{kind: MailPasswordChanged})
	})
	if err != nil {
		return err
	}
	return uc.deny(ctx, revoked)
}

// deny stops the access tokens of revoked sessions at once.
func (uc AccountUsecase) deny(ctx context.Context, sessions []string) error {
	for _, sid := range sessions {
		if err := uc.Auth.Deny(ctx, sid); err != nil {
			return err
		}
	}
	return nil
}

// mailVerification issues a verification token for u and records its mail.
func (uc AccountUsecase) mailVerification(ctx context.Context, w AccountWriter, u User, language Language) error {
	token, expiresAt, err := IssueToken(ctx, w, u.ID, PurposeEmailVerification, uc.VerificationTTL)
	if err != nil {
		return err
	}
	return uc.recordMail(ctx, w, u, language, accountMail{kind: MailVerifyEmail, token: token, expiresAt: expiresAt})
}

// accountMail is a mail to the owner of an account. One without a link has
// neither token nor expiresAt.
type accountMail struct {
	kind, token string
	// expiresAt is when the token stops working.
	expiresAt time.Time
}

// recordMail records one mail to u within w's transaction. It is the only
// place that decides the language of a mail: the one u chose or, without a
// choice, the requested one.
func (uc AccountUsecase) recordMail(ctx context.Context, w AccountWriter, u User, requested Language, mail accountMail) error {
	language, err := w.ChosenLanguage(ctx, u.ID)
	if err != nil {
		return err
	}
	if language == "" {
		language = requested
	}
	payload := MailPayload{To: u.Email, Name: u.Name, Token: mail.token, Language: language}
	_, err = uc.Outbox.Record(ctx, w, NewMail(mail.kind, payload, mail.expiresAt))
	return err
}
