package service

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/auth/v1"
	"grindstone/internal/biz"
)

// UserView shows p to an administrator, with the roles and permissions of
// every identity.
func UserView(p biz.Profile) *v1.UserView {
	out := &v1.UserView{Id: p.ID, Name: p.Name, Email: p.Email, EmailVerified: p.EmailVerified, CreatedAt: timestamppb.New(p.CreatedAt), UpdatedAt: timestamppb.New(p.UpdatedAt), Permissions: p.Permissions, Roles: roleNames(p.Roles)}
	for _, held := range p.Identities {
		out.Identities = append(out.Identities, &v1.UserView_Identity{IdentityType: string(held.Type), Enabled: held.Enabled, Roles: roleNames(held.Roles)})
	}
	return out
}

// callerView shows id to its own user, with the roles and permissions of the
// active identity only.
func callerView(id biz.Identity) *v1.UserView {
	out := UserView(id.Profile)
	out.Roles, out.Permissions = roleNames(id.Roles()), id.Permissions()
	out.ActiveIdentity, out.AvailableIdentities = string(id.Active), identityNames(id.Available)
	return out
}

func roleNames(roles []biz.Role) []*v1.UserView_Role {
	var out []*v1.UserView_Role
	for _, r := range roles {
		out = append(out, &v1.UserView_Role{Id: r.ID, Name: r.Name})
	}
	return out
}

func identityNames(identities []biz.IdentityType) []string {
	var out []string
	for _, identity := range identities {
		out = append(out, string(identity))
	}
	return out
}
