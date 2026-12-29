package biz

import (
	"context"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
)

type User struct {
	ID, Email, Name, PasswordDigest string
	EmailVerified                   bool
	CreatedAt, UpdatedAt            time.Time
}

func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// Profile is a user with their identities. Roles and Permissions combine
// those of every identity.
type Profile struct {
	User
	Identities  []UserIdentity
	Roles       []Role
	Permissions []string
}

// SessionDenier ends sessions, as AuthUsecase does.
type SessionDenier interface {
	Deny(ctx context.Context, sessionID string) error
}

type UserRepo interface {
	Profile(context.Context, string) (Profile, error)
	// ListUsers returns the users matching filter from offset on, ordered by
	// email, and how many match in total.
	ListUsers(ctx context.Context, filter UserFilter, offset, limit int) ([]Profile, int64, error)
	CreateUser(context.Context, User, []string) (Profile, error)
	// UpdateUser, DeleteUser and SetIdentity return LastAdministrator, and
	// change nothing, when the change would leave no active Administrator.
	// An active one has the verified email address that rule requires.
	//
	// DeleteUser, and SetIdentity when it disables the Staff identity, return
	// WorkspaceOwnerProtected and change nothing while the user owns a workspace.
	//
	// UpdateUser returns the IDs of the sessions a new password revoked.
	UpdateUser(ctx context.Context, id string, patch UserPatch, rule VerificationRule) (Profile, []string, error)
	// DeleteUser returns the IDs of the sessions it ended. It locks every workspace in which the
	// deletion changes what others work with, and calls follow for each of them, in the transaction
	// and after the deletion.
	DeleteUser(ctx context.Context, id string, rule VerificationRule, follow func(ctx context.Context, w ReferenceKeeper, workspaceID string) error) ([]string, error)
	// SetIdentity enables or disables an identity of the user and adds it when
	// they lack it. Disabling voids the access tokens issued for it.
	SetIdentity(ctx context.Context, userID string, kind IdentityType, enabled bool, rule VerificationRule) (Profile, error)
}

// UserFilter selects users. Its zero value selects everyone.
type UserFilter struct {
	// Search matches part of an email or name in any case.
	Search string
	// Identity selects users who hold it, enabled or not.
	Identity IdentityType
}

type UserPatch struct {
	Email, Name    *string
	EmailVerified  *bool
	RoleIDs        *[]string
	PasswordDigest string
}

// newUser prepares u for storage under a new UUIDv7 with its email
// normalized and password hashed. Once the ID exists the result carries
// it, even when hashing fails, so the audit trail can name the target.
func newUser(u User, password string) (User, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return u, err
	}
	u.ID = id.String()
	u.Email = NormalizeEmail(u.Email)
	u.PasswordDigest, err = argon2id.CreateHash(password, argon2id.DefaultParams)
	return u, err
}

// hashPatchPassword stores the digest of password in patch when a new
// password is given.
func hashPatchPassword(patch *UserPatch, password *string) error {
	if password == nil {
		return nil
	}
	digest, err := argon2id.CreateHash(*password, argon2id.DefaultParams)
	if err != nil {
		return err
	}
	patch.PasswordDigest = digest
	return nil
}

// denySessions ends the sessions with the given IDs, as after a user's
// password or roles change or the user is deleted.
func denySessions(ctx context.Context, sessions SessionDenier, ids []string) error {
	for _, id := range ids {
		if err := sessions.Deny(ctx, id); err != nil {
			return err
		}
	}
	return nil
}

// userPatchDetails names the fields patch changes for the audit trail,
// with the assigned role IDs but no other values.
func userPatchDetails(patch UserPatch, password bool) map[string]any {
	var changed []string
	for _, f := range []struct {
		name string
		set  bool
	}{{"email", patch.Email != nil}, {"name", patch.Name != nil}, {"email_verified", patch.EmailVerified != nil}, {"roles", patch.RoleIDs != nil}, {"password", password}} {
		if f.set {
			changed = append(changed, f.name)
		}
	}
	details := map[string]any{"changed": changed}
	if patch.RoleIDs != nil {
		details["role_ids"] = append([]string{}, *patch.RoleIDs...)
	}
	return details
}
