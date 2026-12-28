package biz

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"slices"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Session struct {
	ID, UserID                       string
	UserAgent, IP                    *string
	CreatedAt, LastUsedAt, ExpiresAt time.Time
	RevokedAt                        *time.Time
	RefreshDigest                    []byte
	// Provider verified the sign-in and limits the identities to choose from.
	Provider string
	// ActiveIdentity is empty until the user chooses between identities.
	ActiveIdentity IdentityType
	// IdentityGeneration grows with each change of ActiveIdentity. An access
	// token works only in the generation it was issued in.
	IdentityGeneration int
}

// UserSession is a session with the user it belongs to.
type UserSession struct {
	Session
	UserName, UserEmail string
}

type AuthRepo interface {
	AdmissionReader
	Sessions(context.Context, string) ([]Session, error)
	// AllSessions returns the live sessions of every user from offset on, the
	// newest first, and how many there are in total. The sessions carry no
	// refresh digest.
	AllSessions(ctx context.Context, offset, limit int) ([]UserSession, int64, error)
	// RotateRefresh replaces the refresh token with the given digest by what
	// rotate stores in the locked session. rotate also receives the available
	// identities and ends the session by setting its RevokedAt. Presenting a
	// spent digest revokes its session, whose ID is then returned.
	RotateRefresh(ctx context.Context, digest []byte, rotate func(s *Session, available []IdentityType) error) (revokedID string, err error)
	Credentials(context.Context, string) (User, error)
	Profile(context.Context, string) (Profile, error)
	CreateSession(context.Context, Session, User) (bool, error)
	// ActiveSession returns the user's session with ID sessionID. found is
	// false when it is revoked, expired or unknown.
	ActiveSession(ctx context.Context, userID, sessionID string) (s Session, found bool, err error)
	// AvailableIdentities lists the enabled identities of the user that
	// provider permits. It is empty when provider does not know the user.
	AvailableIdentities(ctx context.Context, userID, provider string) ([]IdentityType, error)
	// ChangeIdentity stores the identity and generation that change sets in the
	// user's locked session. change also receives the available identities.
	// found is false when the session is revoked, expired or unknown.
	ChangeIdentity(ctx context.Context, userID, sessionID string, change func(s *Session, available []IdentityType) error) (found bool, err error)
	// JoinedByInvitation reports whether the account was created by accepting
	// an invitation.
	JoinedByInvitation(ctx context.Context, userID string) (bool, error)
	RevokeSession(context.Context, string, string) (bool, error)
	RevokeOtherSessions(context.Context, string, string) ([]string, error)
}

type AuthUsecase struct {
	Repo                               AuthRepo
	Cache                              Cache
	Secret                             []byte
	AccessTTL, RefreshTTL, AbsoluteTTL time.Duration
	Verification                       VerificationRule
	Audit                              *Auditor
}

// VerificationRule decides who can sign in without a verified email address.
// Signing in and counting the active Administrators both follow it.
type VerificationRule struct {
	// Required says that signing in takes a verified address.
	Required bool
	// SendsMail says that mail leaves the installation.
	SendsMail bool
}

// ExemptsInvited reports whether users who joined by invitation need no
// verified address although Required is set: without mail nothing could verify
// them.
func (r VerificationRule) ExemptsInvited() bool { return !r.SendsMail }

type Tokens struct {
	Access, Refresh               string
	AccessSeconds, RefreshSeconds int
}

// Refreshed is a continued session: its new tokens and current identities.
type Refreshed struct {
	Tokens
	Active    IdentityType
	Available []IdentityType
}

func NewOpaqueToken() (string, []byte) {
	b := make([]byte, 32)
	rand.Read(b)
	token := base64.RawURLEncoding.EncodeToString(b)
	digest := sha256.Sum256([]byte(token))
	return token, digest[:]
}

// Login checks credentials and opens a session, auditing the outcome. The
// session acts under the user's only available identity, or under none until
// the user chooses. Login returns NoIdentity when there is none to choose and
// LocalSignInDisabled while the installation does not allow passwords.
func (uc *AuthUsecase) Login(ctx context.Context, email, password, agent, ip string) (_ Identity, _ Tokens, err error) {
	event := AuditEvent{Action: AuditLogin}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if len(uc.Secret) < 32 {
		return Identity{}, Tokens{}, Unavailable
	}
	if err := requireLocalSignIn(ctx, uc.Repo); errors.Is(err, LocalSignInDisabled) {
		return Identity{}, Tokens{}, err
	} else if err != nil {
		return Identity{}, Tokens{}, Unavailable
	}
	user, err := uc.Repo.Credentials(ctx, NormalizeEmail(email))
	if err != nil {
		return Identity{}, Tokens{}, Unavailable
	}
	if user.ID != "" {
		event.TargetType, event.TargetID = TargetUser, user.ID
	}
	// Spend the same Argon2id work for unknown accounts.
	var valid bool
	if user.ID == "" {
		_, err = argon2id.CreateHash(password, argon2id.DefaultParams)
	} else {
		valid, err = argon2id.ComparePasswordAndHash(password, user.PasswordDigest)
	}
	if err != nil {
		return Identity{}, Tokens{}, err
	}
	if !valid {
		return Identity{}, Tokens{}, InvalidCredentials
	}
	if uc.Verification.Required && !user.EmailVerified {
		if err := uc.exempt(ctx, user.ID); err != nil {
			return Identity{}, Tokens{}, err
		}
	}
	profile, err := uc.Repo.Profile(ctx, user.ID)
	if err != nil {
		return Identity{}, Tokens{}, Unavailable
	}
	available, err := uc.Repo.AvailableIdentities(ctx, user.ID, LocalProvider)
	if err != nil {
		return Identity{}, Tokens{}, Unavailable
	}
	if len(available) == 0 {
		return Identity{}, Tokens{}, NoIdentity
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Identity{}, Tokens{}, err
	}
	now := time.Now().UTC()
	ttl := min(uc.RefreshTTL, uc.AbsoluteTTL)
	token, digest := NewOpaqueToken()
	session := Session{ID: id.String(), UserID: user.ID, CreatedAt: now, LastUsedAt: now, ExpiresAt: now.Add(ttl), RefreshDigest: digest,
		Provider: LocalProvider, ActiveIdentity: soleIdentity(available)}
	if agent != "" {
		session.UserAgent = &agent
	}
	if ip != "" {
		session.IP = &ip
	}
	tokens, err := uc.IssueTokens(session, token, now)
	if err != nil {
		return Identity{}, Tokens{}, err
	}
	created, err := uc.Repo.CreateSession(ctx, session, user)
	if err != nil {
		return Identity{}, Tokens{}, Unavailable
	}
	if !created {
		return Identity{}, Tokens{}, InvalidCredentials
	}
	event.ActorID, event.SessionID = user.ID, session.ID
	return Identity{SessionID: session.ID, Profile: profile, Active: session.ActiveIdentity, Available: available}, tokens, nil
}

// exempt returns nil when the user may sign in without a verified address
// although the rule requires one, and EmailNotVerified when not.
func (uc *AuthUsecase) exempt(ctx context.Context, userID string) error {
	if !uc.Verification.ExemptsInvited() {
		return EmailNotVerified
	}
	invited, err := uc.Repo.JoinedByInvitation(ctx, userID)
	if err != nil {
		return Unavailable
	}
	if !invited {
		return EmailNotVerified
	}
	return nil
}

type accessClaims struct {
	jwt.RegisteredClaims
	SessionID string `json:"sid"`
	// Generation is the session's IdentityGeneration.
	Generation int `json:"gen"`
}

func (uc *AuthUsecase) IssueTokens(s Session, refresh string, now time.Time) (Tokens, error) {
	if len(uc.Secret) < 32 {
		return Tokens{}, Unavailable
	}
	claims := accessClaims{SessionID: s.ID, Generation: s.IdentityGeneration, RegisteredClaims: jwt.RegisteredClaims{Subject: s.UserID, IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(uc.AccessTTL))}}
	access, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(uc.Secret)
	return Tokens{Access: access, Refresh: refresh, AccessSeconds: int(uc.AccessTTL / time.Second), RefreshSeconds: int(s.ExpiresAt.Sub(now) / time.Second)}, err
}

const revokedPrefix = "auth:revoked-session:"

// Authenticate returns the caller an access token belongs to. It returns
// Unauthenticated when the session has ended, changed its identity since the
// token was issued, or can no longer act under it. A refresh settles the last
// two.
func (uc *AuthUsecase) Authenticate(ctx context.Context, raw string) (Identity, error) {
	if len(uc.Secret) < 32 {
		return Identity{}, Unavailable
	}
	var claims accessClaims
	token, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return uc.Secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || !token.Valid || uuid.Validate(claims.Subject) != nil || uuid.Validate(claims.SessionID) != nil {
		return Identity{}, Unauthenticated
	}
	_, revoked, err := uc.Cache.Get(ctx, revokedPrefix+claims.SessionID)
	if err != nil {
		return Identity{}, Unavailable
	}
	if revoked {
		return Identity{}, Unauthenticated
	}
	session, found, err := uc.Repo.ActiveSession(ctx, claims.Subject, claims.SessionID)
	if err != nil {
		return Identity{}, Unavailable
	}
	if !found || session.IdentityGeneration != claims.Generation {
		return Identity{}, Unauthenticated
	}
	available, err := uc.Repo.AvailableIdentities(ctx, session.UserID, session.Provider)
	if err != nil {
		return Identity{}, Unavailable
	}
	lost := session.ActiveIdentity != "" && !slices.Contains(available, session.ActiveIdentity)
	if lost || len(available) == 0 {
		return Identity{}, Unauthenticated
	}
	profile, err := uc.Repo.Profile(ctx, claims.Subject)
	if err != nil {
		return Identity{}, Unavailable
	}
	return Identity{SessionID: session.ID, Generation: session.IdentityGeneration, Profile: profile, Active: session.ActiveIdentity, Available: available,
		TokenExpiresAt: claims.ExpiresAt.Time}, nil
}

// Revoke ends the user's session sid, auditing the outcome.
func (uc *AuthUsecase) Revoke(ctx context.Context, userID, sid string) (err error) {
	event := AuditEvent{Action: AuditSessionRevoke, TargetType: TargetSession, TargetID: sid, Details: map[string]any{"user_id": userID}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	found, err := uc.Repo.RevokeSession(ctx, userID, sid)
	if err != nil {
		return Unavailable
	}
	if !found {
		return NotFound
	}
	return uc.Deny(ctx, sid)
}

func (uc *AuthUsecase) Deny(ctx context.Context, sid string) error {
	if err := uc.Cache.Set(ctx, revokedPrefix+sid, []byte("1"), uc.AccessTTL); err != nil {
		return Unavailable
	}
	return nil
}

// Refresh rotates a refresh token and settles the identity of its session,
// which ends when no identity is available any more. Reusing a spent token
// revokes its session. The outcome is audited, reuse as AuditRefreshReuse.
func (uc *AuthUsecase) Refresh(ctx context.Context, raw string) (_ Refreshed, err error) {
	event := AuditEvent{Action: AuditRefresh}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if raw == "" {
		return Refreshed{}, InvalidRefresh
	}
	digest := sha256.Sum256([]byte(raw))
	var issued Refreshed
	var ended string
	revoked, err := uc.Repo.RotateRefresh(ctx, digest[:], func(s *Session, available []IdentityType) error {
		now := time.Now().UTC()
		capAt := s.CreatedAt.Add(uc.AbsoluteTTL)
		if !now.Before(s.ExpiresAt) || !now.Before(capAt) {
			return InvalidRefresh
		}
		event.ActorID, event.SessionID = s.UserID, s.ID
		if len(available) == 0 {
			ended = s.ID
			s.RevokedAt, s.RefreshDigest = &now, nil
			return nil
		}
		s.settleIdentity(available)
		s.LastUsedAt = now
		s.ExpiresAt = now.Add(uc.RefreshTTL)
		if capAt.Before(s.ExpiresAt) {
			s.ExpiresAt = capAt
		}
		token, next := NewOpaqueToken()
		s.RefreshDigest = next
		tokens, err := uc.IssueTokens(*s, token, now)
		issued = Refreshed{Tokens: tokens, Active: s.ActiveIdentity, Available: available}
		return err
	})
	if err == InvalidRefresh {
		return Refreshed{}, InvalidRefresh
	}
	if err != nil {
		return Refreshed{}, Unavailable
	}
	if revoked != "" {
		event = AuditEvent{Action: AuditRefreshReuse, TargetType: TargetSession, TargetID: revoked}
		if err := uc.Deny(ctx, revoked); err != nil {
			return Refreshed{}, err
		}
	}
	if ended != "" {
		event.Details = map[string]any{"session_revoked": true}
		if err := uc.Deny(ctx, ended); err != nil {
			return Refreshed{}, err
		}
	}
	if issued.Refresh == "" {
		return Refreshed{}, InvalidRefresh
	}
	return issued, nil
}

// SelectIdentity makes next the active identity of the caller's session and
// returns the caller under it with a new access token, auditing the outcome.
// The refresh token stays valid: replacing it would make a refresh already
// under way look like reuse and end the session. SelectIdentity returns
// IdentityUnavailable when the session cannot act under next, and
// Unauthenticated when it ended or changed its identity since the caller was
// authenticated.
func (uc *AuthUsecase) SelectIdentity(ctx context.Context, caller Identity, next IdentityType) (_ Identity, _ Tokens, err error) {
	event := AuditEvent{Action: AuditIdentitySelect, Details: map[string]any{"from": caller.Active, "to": next}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var tokens Tokens
	found, err := uc.Repo.ChangeIdentity(ctx, caller.Profile.ID, caller.SessionID, func(s *Session, available []IdentityType) error {
		// Another tab may have switched while this request waited. Its token is
		// void now and must not undo that switch.
		if s.IdentityGeneration != caller.Generation {
			return Unauthenticated
		}
		if err := s.selectIdentity(next, available); err != nil {
			return err
		}
		caller.Active, caller.Available, caller.Generation = s.ActiveIdentity, available, s.IdentityGeneration
		var err error
		tokens, err = uc.IssueTokens(*s, "", time.Now().UTC())
		return err
	})
	if _, refused := errors.AsType[Failure](err); refused {
		return Identity{}, Tokens{}, err
	}
	if err != nil {
		return Identity{}, Tokens{}, Unavailable
	}
	if !found {
		return Identity{}, Tokens{}, Unauthenticated
	}
	return caller, tokens, nil
}

func (uc *AuthUsecase) Sessions(ctx context.Context, userID string) ([]Session, error) {
	sessions, err := uc.Repo.Sessions(ctx, userID)
	if err != nil {
		return nil, Unavailable
	}
	return sessions, nil
}

// RevokeOthers ends every session of the current user but the current one,
// auditing the outcome.
func (uc *AuthUsecase) RevokeOthers(ctx context.Context, current Identity) (err error) {
	event := AuditEvent{Action: AuditSessionRevokeOthers, TargetType: TargetUser, TargetID: current.Profile.ID}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	ids, err := uc.Repo.RevokeOtherSessions(ctx, current.Profile.ID, current.SessionID)
	if err != nil {
		return Unavailable
	}
	event.Details = map[string]any{"revoked_sessions": len(ids)}
	for _, id := range ids {
		if err := uc.Deny(ctx, id); err != nil {
			return err
		}
	}
	return nil
}
