package server

import (
	"context"
	"slices"
	"strings"

	"github.com/go-kratos/kratos/v3/middleware"
	"github.com/go-kratos/kratos/v3/transport"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"

	policy "grindstone/api/policy/v1"
	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
	"grindstone/internal/service"
)

func operationPolicy(operation string) *policy.Access {
	name := strings.ReplaceAll(strings.TrimPrefix(operation, "/"), "/", ".")
	desc, err := protoregistry.GlobalFiles.FindDescriptorByName(protoreflect.FullName(name))
	if err != nil {
		return nil
	}
	access, _ := proto.GetExtension(desc.Options(), policy.E_Access).(*policy.Access)
	return access
}

func authorize(auth *biz.AuthUsecase, tokens biz.PersonalTokenUsecase) middleware.Middleware {
	return func(next middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			tr, _ := transport.FromServerContext(ctx)
			access := operationPolicy(tr.Operation())
			if access.GetPublic() {
				return next(ctx, req)
			}
			scheme, raw, ok := strings.Cut(tr.RequestHeader().Get("authorization"), " ")
			if !ok || !strings.EqualFold(scheme, "Bearer") || raw == "" {
				return nil, biz.Unauthenticated
			}
			if tr.Operation() == v1.OperationAutomationServiceReceiveIncomingWebhook && access.GetAuthenticated() {
				secret, ok := strings.CutPrefix(raw, biz.IncomingPrefix)
				if !ok || secret == "" {
					return nil, biz.Unauthenticated
				}
				return next(service.WithIncomingSecret(ctx, secret), req)
			}
			secret, personal := strings.CutPrefix(raw, biz.PersonalTokenPrefix)
			target := biz.PersonalTokenTarget
			if !personal {
				secret, _ = strings.CutPrefix(raw, biz.ServiceAccountPrefix)
				target = biz.ServiceAccountTarget
			}
			if secret != raw {
				token, err := tokens.Authenticate(ctx, secret, !personal)
				if err != nil {
					return nil, err
				}
				return credentialRequest(ctx, req, next, token, target, tr.Operation(), access, auth.Audit)
			}
			id, err := auth.Authenticate(ctx, raw)
			if err != nil {
				return nil, err
			}
			ctx = service.WithIdentity(ctx, id)
			if err := permit(access, id); err != nil {
				auth.Audit.Result(ctx, biz.AuditEvent{Action: biz.AuditAccessDenied, Details: map[string]any{"operation": tr.Operation()}}, err)
				return nil, err
			}
			return next(ctx, req)
		}
	}
}

// permit reports why access denies the operation to id, nil when it does not.
func permit(access *policy.Access, id biz.Identity) error {
	switch {
	case access.GetAuthenticated():
		return nil
	case !access.GetStaff() && access.GetPermission() == "":
		return biz.Forbidden
	case id.Active == "":
		return biz.IdentityRequired
	case access.GetStaff():
		if id.Active != biz.StaffIdentity {
			return biz.Forbidden
		}
		return nil
	case !slices.Contains(id.Permissions(), access.GetPermission()):
		return biz.Forbidden
	}
	return nil
}

// Only explicitly listed workspace operations can use a programmatic credential.
// Authentication for live connections and sign-in sessions remains separate.
var credentialActions = map[string]string{
	v1.OperationProjectServiceListProjects:            "projects.read",
	v1.OperationProjectServiceGetProject:              "projects.read",
	v1.OperationProjectServiceFindProject:             "projects.read",
	v1.OperationWorkItemServiceListWorkItems:          "items.read",
	v1.OperationWorkItemServiceQueryWorkItems:         "items.read",
	v1.OperationWorkItemServiceGetWorkItem:            "items.read",
	v1.OperationWorkItemServiceFindWorkItem:           "items.read",
	v1.OperationWorkItemServiceListSubItems:           "items.read",
	v1.OperationWorkItemServiceListWorkItemActivities: "items.read",
	v1.OperationWorkItemServiceCreateWorkItem:         "items.create",
	v1.OperationWorkItemServiceUpdateWorkItem:         "items.update",
	v1.OperationCommentServiceListCommentThreads:      "comments.read",
	v1.OperationCommentServiceGetCommentThread:        "comments.read",
	v1.OperationCommentServiceListCommentReplies:      "comments.read",
	v1.OperationCommentServiceCreateComment:           "comments.create",
}

func credentialRequest(ctx context.Context, req any, next middleware.Handler, token biz.APICredential, targetType, operation string, access *policy.Access, audit *biz.Auditor) (_ any, err error) {
	id := biz.Identity{Active: biz.StaffIdentity, Profile: biz.Profile{User: biz.User{ID: token.UserID}}}
	ctx = service.WithIdentity(ctx, id)
	event := biz.AuditEvent{Action: biz.AuditAction(targetType + ".use"), TargetType: targetType, TargetID: token.ID, Details: map[string]any{"operation": operation, "workspace_id": token.WorkspaceID}}
	defer func() { audit.Result(ctx, event, err) }()
	scoped, ok := req.(interface{ GetWorkspaceId() string })
	if !ok || !access.GetStaff() || !token.Allows(scoped.GetWorkspaceId(), credentialActions[operation]) {
		return nil, biz.Forbidden
	}
	return next(ctx, req)
}
