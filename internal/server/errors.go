package server

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"grindstone/internal/biz"
)

type problem struct {
	Details []detail `json:"details,omitempty"`
	Status  int      `json:"statusCode"`
	Code    string   `json:"errorCode"`
	Message string   `json:"message"`
}

func describe(err error) problem {
	if errors.Is(err, biz.UnknownRole) {
		err = violations{"roleIds": {"Unknown role"}}
	}
	if _, ok := errors.AsType[biz.UnknownGrant](err); ok {
		err = violations{"grants": {"Unknown permission, condition or target"}}
	}
	if errors.Is(err, biz.UnknownPermission) {
		err = violations{"permissions": {"Unknown permission"}}
	}
	if errors.Is(err, biz.ApprovedDomainsRequired) {
		err = violations{"approvedDomains": {"Add at least one domain"}}
	}
	if errors.Is(err, biz.WorkspaceOwnerRequired) {
		err = violations{"ownerEmail": {"Name the owner"}}
	}
	if errors.Is(err, biz.UnknownFavorite) {
		err = violations{"favorites": {"Unknown favorite"}}
	}
	if errors.Is(err, biz.UnknownTimeZone) {
		err = violations{"timeZone": {"Unknown time zone"}}
	}
	if errors.Is(err, biz.ProjectLeadIneligible) {
		err = violations{"leadId": {"Name a member who can see the project"}}
	}
	if errors.Is(err, biz.ProjectAssigneeIneligible) {
		err = violations{"defaultAssigneeId": {"Name a member who can see the project"}}
	}
	if errors.Is(err, biz.UnknownFeatures) {
		err = violations{"features": {"Name every feature once"}}
	}
	if errors.Is(err, biz.UnknownParent) {
		err = violations{"parentId": {"Name a folder of the project that you can open"}}
	}
	var fields violations
	if errors.As(err, &fields) {
		return problem{fields.details(), 400, "VALIDATION_FAILED", fields.Error()}
	}
	var failure biz.Failure
	errors.As(err, &failure)
	p := problem{Code: string(failure)}
	switch failure {
	case badRequest, biz.InvalidToken, biz.InvalidCurrentPassword:
		p.Status, p.Message = 400, "Bad request"
	case biz.Unauthenticated, biz.InvalidCredentials, biz.InvalidRefresh:
		p.Status, p.Message = 401, "Unauthorized"
	case biz.Forbidden, biz.NoIdentity, biz.IdentityRequired, biz.IdentityUnavailable, biz.EmailNotVerified, biz.RegistrationClosed,
		biz.EmailDomainNotAllowed, biz.LocalSignInDisabled, biz.DelegationExceeded:
		p.Status, p.Message = 403, "Forbidden"
	case biz.NotFound:
		p.Status, p.Message = 404, "Not found"
	case biz.EmailTaken, biz.RoleNameTaken, biz.CannotDeleteSelf, biz.LastAdministrator, biz.RoleProtected,
		biz.RegistrationModeUnavailable, biz.SignInProviderRequired, biz.InvitationUnavailable,
		biz.WorkspaceChanged, biz.WorkspaceOwnerIneligible, biz.WorkspaceSlugReserved, biz.WorkspaceSlugTaken,
		biz.WorkspaceOwnerProtected, biz.WorkspaceMemberExists, biz.WorkspaceInvitationClosed,
		biz.WorkspaceSuccessorIneligible, biz.RoleChanged, biz.RoleInUse, biz.AssignmentsChanged,
		biz.PermissionUnavailable, biz.ProjectIdentifierTaken, biz.ProjectChanged, biz.ProjectArchived,
		biz.TreeChanged, biz.MoveIntoDescendant, biz.MoveOutsideProject, biz.RestoreParentUnavailable:
		p.Status, p.Message = 409, "Conflict"
	case biz.RateLimited:
		p.Status, p.Message = 429, "Too many requests"
	case biz.Unavailable:
		p.Status, p.Message = 503, "Service unavailable"
	default:
		p.Status, p.Code, p.Message = 500, "INTERNAL_ERROR", "Internal server error"
	}
	return p
}

// respond describes err for a response and logs an internal error, the one
// kind whose cause the response hides, so operators can find it by the
// request's correlation fields.
func respond(ctx context.Context, err error) problem {
	p := describe(err)
	if p.Status == http.StatusInternalServerError {
		slog.ErrorContext(ctx, "internal error", "error", err)
	}
	return p
}

func encodeError(w http.ResponseWriter, r *http.Request, err error) {
	p := respond(r.Context(), err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p) // the status is sent; the client went away
}
