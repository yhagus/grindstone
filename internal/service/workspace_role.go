package service

import (
	"context"
	"slices"
	"strings"

	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// WorkspaceRoleService serves the roles of a workspace and who holds them.
type WorkspaceRoleService struct {
	v1.UnimplementedWorkspaceRoleServiceServer
	Roles  biz.WorkspaceRoleUsecase
	Access biz.EffectiveAccessUsecase
}

func (s *WorkspaceRoleService) ListWorkspacePermissions(ctx context.Context, in *v1.ListWorkspacePermissionsRequest) (*v1.ListWorkspacePermissionsResponse, error) {
	catalog, err := s.Roles.Permissions(ctx, CurrentActor(ctx), in.WorkspaceId)
	if err != nil {
		return nil, err
	}
	out := &v1.ListWorkspacePermissionsResponse{}
	for _, p := range catalog {
		view := &v1.WorkspacePermissionView{Name: p.Name, Group: p.Group(), Target: string(p.Target), Available: p.Available}
		for _, c := range p.Conditions {
			view.Conditions = append(view.Conditions, string(c))
		}
		out.Items = append(out.Items, view)
	}
	return out, nil
}

func (s *WorkspaceRoleService) ListWorkspaceRoles(ctx context.Context, in *v1.ListWorkspaceRolesRequest) (*v1.ListWorkspaceRolesResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Roles.Roles(ctx, CurrentActor(ctx), in.WorkspaceId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListWorkspaceRolesResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, r := range items {
		out.Items = append(out.Items, workspaceRoleView(r))
	}
	return out, nil
}

func (s *WorkspaceRoleService) GetWorkspaceRole(ctx context.Context, in *v1.GetWorkspaceRoleRequest) (*v1.WorkspaceRoleView, error) {
	r, err := s.Roles.Role(ctx, CurrentActor(ctx), in.WorkspaceId, in.RoleId)
	if err != nil {
		return nil, err
	}
	return workspaceRoleView(r), nil
}

func (s *WorkspaceRoleService) CreateWorkspaceRole(ctx context.Context, in *v1.CreateWorkspaceRoleRequest) (*v1.WorkspaceRoleView, error) {
	r, err := s.Roles.Create(ctx, CurrentActor(ctx), in.WorkspaceId, in.Name, in.Description, workspaceGrants(in.Grants))
	if err != nil {
		return nil, err
	}
	return workspaceRoleView(r), nil
}

func (s *WorkspaceRoleService) DuplicateWorkspaceRole(ctx context.Context, in *v1.DuplicateWorkspaceRoleRequest) (*v1.WorkspaceRoleView, error) {
	r, err := s.Roles.Duplicate(ctx, CurrentActor(ctx), in.WorkspaceId, in.RoleId, in.Name)
	if err != nil {
		return nil, err
	}
	return workspaceRoleView(r), nil
}

func (s *WorkspaceRoleService) UpdateWorkspaceRole(ctx context.Context, in *v1.UpdateWorkspaceRoleRequest) (*v1.WorkspaceRoleView, error) {
	patch := biz.WorkspaceRolePatch{From: in.UpdatedAt.AsTime(), Name: in.Name, Description: in.Description}
	if in.Grants != nil {
		grants := workspaceGrants(in.Grants)
		patch.Grants = &grants
	}
	r, err := s.Roles.Update(ctx, CurrentActor(ctx), in.WorkspaceId, in.RoleId, patch)
	if err != nil {
		return nil, err
	}
	return workspaceRoleView(r), nil
}

func (s *WorkspaceRoleService) DeleteWorkspaceRole(ctx context.Context, in *v1.DeleteWorkspaceRoleRequest) (*v1.DeleteWorkspaceRoleResponse, error) {
	if err := s.Roles.Delete(ctx, CurrentActor(ctx), in.WorkspaceId, in.RoleId); err != nil {
		return nil, err
	}
	return &v1.DeleteWorkspaceRoleResponse{}, nil
}

func (s *WorkspaceRoleService) ListScopeAssignments(ctx context.Context, in *v1.ListScopeAssignmentsRequest) (*v1.ListScopeAssignmentsResponse, error) {
	page, limit := in.GetPage(), in.GetLimit()
	items, total, err := s.Roles.Assignments(ctx, CurrentActor(ctx), in.WorkspaceId, in.ScopeId, int(page-1)*int(limit), int(limit))
	if err != nil {
		return nil, err
	}
	out := &v1.ListScopeAssignmentsResponse{Page: page, Limit: limit, Total: int32(total)}
	for _, a := range items {
		out.Items = append(out.Items, scopeAssignmentView(a))
	}
	return out, nil
}

func (s *WorkspaceRoleService) ReplaceScopeAssignment(ctx context.Context, in *v1.ReplaceScopeAssignmentRequest) (*v1.ScopeAssignmentView, error) {
	to := biz.RoleHolder{UserID: in.UserId, ScopeID: in.ScopeId}
	a, err := s.Roles.ReplaceAssignment(ctx, CurrentActor(ctx), in.WorkspaceId, to, in.RoleIds.GetValues(), in.ExpectedRoleIds.GetValues())
	if err != nil {
		return nil, err
	}
	return scopeAssignmentView(a), nil
}

func (s *WorkspaceRoleService) GetEffectivePermissions(ctx context.Context, in *v1.GetEffectivePermissionsRequest) (*v1.EffectivePermissionsView, error) {
	query := biz.AccessQuery{UserID: in.UserId, Kind: biz.ResourceKind(in.ResourceKind), ResourceID: in.ResourceId}
	access, err := s.Access.Preview(ctx, CurrentActor(ctx), in.WorkspaceId, query)
	if err != nil {
		return nil, err
	}
	return effectivePermissionsView(access), nil
}

func (s *WorkspaceRoleService) PreviewAssignment(ctx context.Context, in *v1.PreviewAssignmentRequest) (*v1.EffectivePermissionsView, error) {
	query := biz.AccessQuery{UserID: in.UserId, Kind: biz.ResourceKind(in.ResourceKind), ResourceID: in.ResourceId}
	proposed := biz.ScopeRoles{ScopeID: in.Proposed.GetScopeId(), RoleIDs: in.Proposed.GetRoleIds().GetValues()}
	access, err := s.Access.PreviewAssignment(ctx, CurrentActor(ctx), in.WorkspaceId, query, proposed)
	if err != nil {
		return nil, err
	}
	return effectivePermissionsView(access), nil
}

func workspaceGrants(in *v1.WorkspaceGrants) []biz.Grant {
	grants := make([]biz.Grant, len(in.GetValues()))
	for i, g := range in.GetValues() {
		grants[i] = biz.Grant{Permission: g.GetPermission(), Condition: biz.GrantCondition(g.GetCondition()), Target: g.GetTarget()}
	}
	return grants
}

func workspaceRoleView(r biz.WorkspaceRole) *v1.WorkspaceRoleView {
	out := &v1.WorkspaceRoleView{Id: r.ID, Name: r.Name, Description: r.Description, Preset: string(r.Preset),
		CreatedAt: timestamppb.New(r.CreatedAt), UpdatedAt: timestamppb.New(r.UpdatedAt)}
	for _, g := range r.Grants {
		out.Grants = append(out.Grants, &v1.WorkspaceGrant{Permission: g.Permission, Condition: string(g.Condition), Target: g.Target})
	}
	return out
}

func scopeAssignmentView(a biz.ScopeAssignment) *v1.ScopeAssignmentView {
	out := &v1.ScopeAssignmentView{User: &v1.ScopeAssignmentView_User{Id: a.UserID, Name: a.Name, Email: a.Email}}
	for _, r := range a.Roles {
		out.Roles = append(out.Roles, &v1.ScopeAssignmentView_Role{Id: r.ID, Name: r.Name})
	}
	return out
}

func effectivePermissionsView(a biz.EffectiveAccess) *v1.EffectivePermissionsView {
	out := &v1.EffectivePermissionsView{UserId: a.UserID, ResourceKind: string(a.Resource.Kind), ResourceId: a.Resource.ID, Recovery: a.Decision.Recovery}
	if scope := a.Decision.Scope; scope.ID != "" {
		out.DecidingScope = &v1.EffectivePermissionsView_Scope{Id: scope.ID, Kind: string(scope.Kind)}
	}
	for _, r := range a.Decision.Roles {
		out.Roles = append(out.Roles, &v1.EffectivePermissionsView_Role{Id: r.ID, Name: r.Name})
	}
	slices.SortFunc(out.Roles, func(a, b *v1.EffectivePermissionsView_Role) int { return strings.Compare(a.Name, b.Name) })
	for _, p := range a.Permissions {
		view := &v1.EffectivePermissionsView_Permission{Name: p.Permission, Target: p.Target, State: string(p.State)}
		for _, c := range p.Conditions {
			view.Conditions = append(view.Conditions, string(c))
		}
		out.Permissions = append(out.Permissions, view)
	}
	return out
}
