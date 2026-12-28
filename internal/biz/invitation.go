package biz

import (
	"context"
	"crypto/sha256"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
)

// InvitationStatus says what became of an invitation.
type InvitationStatus string

const (
	// InvitationOpen can still be accepted or revoked.
	InvitationOpen     InvitationStatus = "open"
	InvitationExpired  InvitationStatus = "expired"
	InvitationAccepted InvitationStatus = "accepted"
	InvitationRevoked  InvitationStatus = "revoked"
)

// Invitation lets whoever holds its token create one Staff account for Email.
type Invitation struct {
	ID, Email string
	// CreatedBy is the Administrator who issued it, empty once deleted.
	CreatedBy             string
	CreatedAt, ExpiresAt  time.Time
	AcceptedAt, RevokedAt *time.Time
}

// Status returns what became of i by now.
func (i Invitation) Status(now time.Time) InvitationStatus {
	return invitationStatus(i.AcceptedAt, i.RevokedAt, i.ExpiresAt, now)
}

func invitationStatus(acceptedAt, revokedAt *time.Time, expiresAt, now time.Time) InvitationStatus {
	switch {
	case acceptedAt != nil:
		return InvitationAccepted
	case revokedAt != nil:
		return InvitationRevoked
	case !now.Before(expiresAt):
		return InvitationExpired
	default:
		return InvitationOpen
	}
}

// InvitationRepo stores invitations with the SHA-256 digests of their tokens,
// never the tokens.
type InvitationRepo interface {
	AdmissionReader
	// Invitations returns limit invitations after offset, the newest first,
	// and how many there are.
	Invitations(ctx context.Context, offset, limit int) ([]Invitation, int64, error)
	// AddInvitation stores i and revokes the open invitations for its address,
	// whose number it returns. It returns EmailTaken when an account uses the
	// address and Unauthenticated when the issuer no longer exists.
	AddInvitation(ctx context.Context, i Invitation, digest []byte) (replaced int64, err error)
	// RevokeInvitation ends the open invitation with id. It returns NotFound
	// when there is none.
	RevokeInvitation(ctx context.Context, id string) error
	WithInvitationTransaction(context.Context, func(InvitationWriter) error) error
}

// InvitationWriter turns an invitation into an account inside one transaction.
// Call LockAdmission first: changes of the policy take that lock before others.
type InvitationWriter interface {
	// LockAdmission returns the policy in force, which cannot change until the
	// transaction ends.
	LockAdmission(context.Context) (AdmissionPolicy, error)
	// LockInvitation returns the invitation whose token has digest, whatever
	// its status, locked until the transaction ends.
	LockInvitation(ctx context.Context, digest []byte) (i Invitation, found bool, err error)
	// InsertUser stores u as Staff with the role named role. It returns
	// EmailTaken when the email is in use.
	InsertUser(ctx context.Context, u User, role string) error
	// MarkAccepted records that the user with userID joined through the
	// invitation with id.
	MarkAccepted(ctx context.Context, id, userID string) error
	Profile(ctx context.Context, userID string) (Profile, error)
}

// InvitationUsecase admits new Staff users to an installation without mail.
type InvitationUsecase struct {
	Repo InvitationRepo
	// SendsMail says that mail leaves the installation. Invitations exist only
	// without it.
	SendsMail bool
	// TTL is how long an invitation can be accepted.
	TTL   time.Duration
	Audit *Auditor
}

// Issue creates an invitation for email in the name of the Administrator
// issuerID and returns it with its token, which cannot be read again. It
// replaces an open invitation for the same address. Issue returns
// InvitationUnavailable outside local mode, LocalSignInDisabled when the
// invited user could not sign in, EmailTaken when an account uses the address
// and Unauthenticated when the issuer was deleted in the meantime.
func (uc InvitationUsecase) Issue(ctx context.Context, issuerID, email string) (_ Invitation, token string, err error) {
	event := AuditEvent{Action: AuditInvitationIssue, TargetType: TargetInvitation}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if uc.SendsMail {
		return Invitation{}, "", InvitationUnavailable
	}
	if err := requireLocalSignIn(ctx, uc.Repo); err != nil {
		return Invitation{}, "", err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Invitation{}, "", err
	}
	event.TargetID = id.String()
	now := time.Now().UTC().Truncate(time.Microsecond) // The answer has the times as they are stored.
	invitation := Invitation{ID: id.String(), Email: NormalizeEmail(email), CreatedBy: issuerID, CreatedAt: now, ExpiresAt: now.Add(uc.TTL)}
	token, digest := NewOpaqueToken()
	replaced, err := uc.Repo.AddInvitation(ctx, invitation, digest)
	if err != nil {
		return Invitation{}, "", err
	}
	event.Details = map[string]any{"replaced_invitations": replaced}
	return invitation, token, nil
}

// Revoke ends an open invitation. It returns NotFound for any other.
func (uc InvitationUsecase) Revoke(ctx context.Context, id string) (err error) {
	event := AuditEvent{Action: AuditInvitationRevoke, TargetType: TargetInvitation, TargetID: id}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	return uc.Repo.RevokeInvitation(ctx, id)
}

// Accept spends the invitation that token belongs to and creates its account:
// Staff with the default role and an unverified email address. It returns
// InvalidToken for an unknown, expired, revoked or used invitation, and
// EmailTaken, without changing that account, when the address got one in the
// meantime. InvitationUnavailable and LocalSignInDisabled are as for Issue.
func (uc InvitationUsecase) Accept(ctx context.Context, token, name, password string) (_ Profile, err error) {
	event := AuditEvent{Action: AuditInvitationAccept, TargetType: TargetInvitation}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if uc.SendsMail {
		return Profile{}, InvitationUnavailable
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Profile{}, err
	}
	// Hash before the transaction, which would hold its locks meanwhile.
	passwordDigest, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return Profile{}, err
	}
	digest := sha256.Sum256([]byte(token))
	var profile Profile
	err = uc.Repo.WithInvitationTransaction(ctx, func(w InvitationWriter) error {
		policy, err := w.LockAdmission(ctx)
		if err != nil {
			return err
		}
		if !policy.LocalSignInEnabled {
			return LocalSignInDisabled
		}
		invitation, found, err := w.LockInvitation(ctx, digest[:])
		if err != nil {
			return err
		}
		if !found {
			return InvalidToken
		}
		event.TargetID = invitation.ID
		if invitation.Status(time.Now()) != InvitationOpen {
			return InvalidToken
		}
		u := User{ID: id.String(), Email: invitation.Email, Name: name, PasswordDigest: passwordDigest}
		if err := w.InsertUser(ctx, u, DefaultRole); err != nil {
			return err
		}
		if err := w.MarkAccepted(ctx, invitation.ID, u.ID); err != nil {
			return err
		}
		profile, err = w.Profile(ctx, u.ID)
		return err
	})
	if err != nil {
		return Profile{}, err
	}
	event.Details = map[string]any{"user_id": profile.ID}
	return profile, nil
}
