package biz

import (
	"slices"
	"strings"
	"time"
)

// IdentityType names a dashboard identity a user can act under. The empty
// value means none, as in a session whose user has yet to choose.
type IdentityType string

const (
	// AdministratorIdentity manages the installation.
	AdministratorIdentity IdentityType = "administrator"
	// StaffIdentity takes part in workspaces and projects.
	StaffIdentity IdentityType = "staff"
	// AutomationIdentity carries out the actions of an automation rule. No user holds it, and
	// nobody can sign in under it.
	AutomationIdentity IdentityType = "automation"
)

// LocalProvider is the sign-in provider that checks passwords stored here.
const LocalProvider = "local"

// UserIdentity is an identity a user holds, with the roles assigned to it.
type UserIdentity struct {
	Type IdentityType
	// Enabled is false for an identity that no session may use.
	Enabled bool
	Roles   []Role
	// Permissions are what the roles grant and the identity may exercise.
	Permissions []string
}

// Identity is the caller of a protected operation.
type Identity struct {
	SessionID string
	// Generation is the session's IdentityGeneration when it was authenticated.
	Generation int
	// Profile combines the roles and permissions of every identity. Use
	// Roles and Permissions for what the caller may do now.
	Profile Profile
	// Active is the identity the session acts under, empty before a choice.
	Active IdentityType
	// Available lists the identities the session can act under.
	Available []IdentityType
	// TokenExpiresAt is when the access token ends that identified the caller. It is zero
	// for a caller whom a sign-in identified.
	TokenExpiresAt time.Time
}

// Roles returns the roles assigned to the active identity.
func (id Identity) Roles() []Role { return id.active().Roles }

// Permissions returns the permissions of the active identity, none before a
// choice.
func (id Identity) Permissions() []string { return id.active().Permissions }

func (id Identity) active() UserIdentity {
	for _, held := range id.Profile.Identities {
		if held.Type == id.Active {
			return held
		}
	}
	return UserIdentity{}
}

// NewProfile returns the profile of u holding identities. It drops the
// permissions an identity may not exercise.
func NewProfile(u User, identities []UserIdentity) Profile {
	p := Profile{User: u, Identities: identities}
	for i := range identities {
		held := &identities[i]
		held.Permissions = slices.DeleteFunc(held.Permissions, func(name string) bool {
			return !permissionWorksUnder(name, held.Type)
		})
		p.Permissions = append(p.Permissions, held.Permissions...)
		for _, role := range held.Roles {
			if !slices.ContainsFunc(p.Roles, func(r Role) bool { return r.ID == role.ID }) {
				p.Roles = append(p.Roles, role)
			}
		}
	}
	slices.Sort(p.Permissions)
	p.Permissions = slices.Compact(p.Permissions)
	slices.SortFunc(p.Roles, func(a, b Role) int { return strings.Compare(a.Name, b.Name) })
	return p
}

// soleIdentity returns the identity to activate without asking: the only
// available one, or none when the user has to choose.
func soleIdentity(available []IdentityType) IdentityType {
	if len(available) == 1 {
		return available[0]
	}
	return ""
}

// selectIdentity makes next the active identity. A change voids the access
// tokens issued before. Selecting the active identity again changes nothing,
// so other tabs keep working.
func (s *Session) selectIdentity(next IdentityType, available []IdentityType) error {
	if !slices.Contains(available, next) {
		return IdentityUnavailable
	}
	if s.ActiveIdentity != next {
		s.ActiveIdentity = next
		s.IdentityGeneration++
	}
	return nil
}

// settleIdentity replaces an active identity that is no longer available and
// activates a sole choice. Each change voids the access tokens issued before.
func (s *Session) settleIdentity(available []IdentityType) {
	if slices.Contains(available, s.ActiveIdentity) {
		return
	}
	if next := soleIdentity(available); next != s.ActiveIdentity {
		s.ActiveIdentity = next
		s.IdentityGeneration++
	}
}
