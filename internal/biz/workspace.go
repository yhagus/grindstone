package biz

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Workspace is the boundary for an organization's members and information.
type Workspace struct {
	ID, Name string
	// Slug is the current address. Former ones lead to the workspace too.
	Slug string
	// OwnerID is the user accountable for the workspace, always a member.
	OwnerID   string
	CreatedAt time.Time
	// UpdatedAt is later after every change, so it tells two states apart.
	UpdatedAt time.Time
}

// InstalledWorkspace is a workspace with the owner an Administrator can turn to.
type InstalledWorkspace struct {
	Workspace
	OwnerName, OwnerEmail string
}

// requireManager returns Forbidden unless the member with userID may change
// the workspace and who takes part in it. Only the owner may, whatever roles
// anyone holds. This is interim: once workspaces have roles, Spec 04 lets
// permissions decide, as the glossary says under "Workspace Owner".
func (w Workspace) requireManager(userID string) error {
	if w.OwnerID != userID {
		return Forbidden
	}
	return nil
}

// workspaceLocker is what WorkspaceWriter and MembershipWriter share to begin a
// change of a workspace.
type workspaceLocker interface {
	LockWorkspace(ctx context.Context, id, userID string) (Workspace, error)
}

// lockManagedWorkspace returns the workspace with id, locked until the
// transaction ends, to its manager with userID. It returns NotFound to anyone
// who is not a member and Forbidden to other members.
func lockManagedWorkspace(ctx context.Context, w workspaceLocker, id, userID string) (Workspace, error) {
	workspace, err := w.LockWorkspace(ctx, id, userID)
	if err != nil {
		return Workspace{}, err
	}
	return workspace, workspace.requireManager(userID)
}

// reservedSlugs are the first path segments of the pages of web/ and of the
// server's routes, and names the product will need. A workspace there would be
// out of reach.
var reservedSlugs = []string{
	"accept-invitation", "account", "admin", "api", "assets", "choose", "dashboard", "docs", "forgot-password",
	"health", "healthz", "help", "inbox", "invitations", "livez", "login", "logout", "metrics", "my-work", "new",
	"openapi", "profile", "public", "readyz", "register", "reset-password", "settings", "static", "swagger",
	"verify-email", "workspaces",
}

func requireFreeSlug(slug string) error {
	if slices.Contains(reservedSlugs, slug) {
		return WorkspaceSlugReserved
	}
	return nil
}

// WorkspaceRepo stores workspaces with their members and addresses. What a
// member reads is NotFound for everyone else, as if it did not exist.
type WorkspaceRepo interface {
	// MemberWorkspaces returns limit workspaces of the user after offset, by
	// name, and how many there are.
	MemberWorkspaces(ctx context.Context, userID string, offset, limit int) ([]Workspace, int64, error)
	// MemberWorkspace returns the workspace with id to a member.
	MemberWorkspace(ctx context.Context, id, userID string) (Workspace, error)
	// MemberWorkspaceAt returns the workspace with the current or former address
	// slug to a member.
	MemberWorkspaceAt(ctx context.Context, slug, userID string) (Workspace, error)
	// InstalledWorkspaces returns limit workspaces of the installation after
	// offset, by name, and how many there are.
	InstalledWorkspaces(ctx context.Context, offset, limit int) ([]InstalledWorkspace, int64, error)
	WithWorkspaceTransaction(context.Context, func(WorkspaceWriter) error) error
}

// WorkspaceWriter changes workspaces inside one transaction. Users are locked
// before workspaces.
type WorkspaceWriter interface {
	// LockStaff reports whether the user with id has an enabled Staff identity.
	// Neither the user nor the identity can go before the transaction ends.
	LockStaff(ctx context.Context, id string) (eligible bool, err error)
	// LockStaffByEmail is LockStaff for the user with that address, whose ID it
	// returns.
	LockStaffByEmail(ctx context.Context, email string) (id string, eligible bool, err error)
	// LockWorkspace returns the workspace with id to a member, locked until the
	// transaction ends. It returns NotFound to anyone else. Every change of a
	// workspace, its members or its owner starts here.
	LockWorkspace(ctx context.Context, id, userID string) (Workspace, error)
	// InsertWorkspace stores w with its owner as the only member, under
	// membershipID, and returns it as saved. It returns WorkspaceSlugTaken when
	// another workspace has or had the address.
	InsertWorkspace(ctx context.Context, w Workspace, membershipID string) (Workspace, error)
	// IsMember reports whether the user is a member of the workspace.
	IsMember(ctx context.Context, workspaceID, userID string) (bool, error)
	// SetOwner makes the member with ownerID the owner of the workspace. Call it
	// with the workspace locked.
	SetOwner(ctx context.Context, id, ownerID string) (Workspace, error)
	// UpdateWorkspace stores the name of w and makes its slug the current
	// address, keeping the former one. It fails as InsertWorkspace does. Call it
	// with the workspace locked.
	UpdateWorkspace(ctx context.Context, w Workspace) (Workspace, error)
}

// WorkspaceUsecase changes workspaces.
type WorkspaceUsecase struct {
	Repo  WorkspaceRepo
	Audit *Auditor
}

// WorkspaceCreator is the caller who creates a workspace.
type WorkspaceCreator struct {
	UserID string
	// Identity is the one the caller acts under.
	Identity IdentityType
}

// Create stores a workspace with its owner as the first member. The owner is
// the user with the address ownerEmail or, when that is empty, the creator, who
// then has to act as Staff: an Administrator gets WorkspaceOwnerRequired.
// Create returns WorkspaceOwnerIneligible unless the owner has an enabled Staff
// identity, and WorkspaceSlugReserved or WorkspaceSlugTaken for an address that
// is not free. Naming another owner gives the creator no access.
func (uc WorkspaceUsecase) Create(ctx context.Context, creator WorkspaceCreator, name, slug, ownerEmail string) (_ Workspace, err error) {
	event := AuditEvent{Action: AuditWorkspaceCreate, TargetType: TargetWorkspace, Details: map[string]any{"name": name, "slug": slug}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	if ownerEmail == "" && creator.Identity != StaffIdentity {
		return Workspace{}, WorkspaceOwnerRequired
	}
	if err := requireFreeSlug(slug); err != nil {
		return Workspace{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Workspace{}, err
	}
	membershipID, err := uuid.NewV7()
	if err != nil {
		return Workspace{}, err
	}
	var saved Workspace
	err = uc.Repo.WithWorkspaceTransaction(ctx, func(w WorkspaceWriter) error {
		ownerID, err := lockOwner(ctx, w, creator.UserID, ownerEmail)
		if err != nil {
			return err
		}
		saved, err = w.InsertWorkspace(ctx, Workspace{ID: id.String(), Name: name, Slug: slug, OwnerID: ownerID}, membershipID.String())
		return err
	})
	if err != nil {
		return Workspace{}, err
	}
	event.TargetID = saved.ID
	event.Details["owner_id"] = saved.OwnerID
	return saved, nil
}

// lockOwner returns the ID of the user with the address email, or creatorID
// when it is empty, who stays eligible to own a workspace until the
// transaction ends.
func lockOwner(ctx context.Context, w WorkspaceWriter, creatorID, email string) (string, error) {
	id, eligible := creatorID, false
	var err error
	if email == "" {
		eligible, err = w.LockStaff(ctx, creatorID)
	} else {
		id, eligible, err = w.LockStaffByEmail(ctx, NormalizeEmail(email))
	}
	if err != nil {
		return "", err
	}
	if !eligible {
		return "", WorkspaceOwnerIneligible
	}
	return id, nil
}

// WorkspacePatch holds the changes of a workspace. Nil leaves a field as it is.
type WorkspacePatch struct {
	// From is the UpdatedAt of the state that the changes started from.
	From       time.Time
	Name, Slug *string
}

// Update applies patch to the workspace with id in the name of the user with
// userID. It returns NotFound to anyone who is not a member, Forbidden to a
// member who is not the owner, WorkspaceChanged when the workspace is no longer
// as the patch started from, and WorkspaceSlugReserved or WorkspaceSlugTaken for
// an address that is not free. The former address stays with the workspace,
// which can return to it.
func (uc WorkspaceUsecase) Update(ctx context.Context, userID, id string, patch WorkspacePatch) (_ Workspace, err error) {
	event := AuditEvent{Action: AuditWorkspaceUpdate, TargetType: TargetWorkspace, TargetID: id, Details: patch.details()}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved Workspace
	err = uc.Repo.WithWorkspaceTransaction(ctx, func(w WorkspaceWriter) error {
		workspace, err := lockManagedWorkspace(ctx, w, id, userID)
		if err != nil {
			return err
		}
		// PostgreSQL keeps microseconds, and a client may send more digits.
		if !patch.From.Truncate(time.Microsecond).Equal(workspace.UpdatedAt) {
			return WorkspaceChanged
		}
		if patch.Name != nil {
			workspace.Name = *patch.Name
		}
		// The current address stays valid even if it became reserved later.
		if patch.Slug != nil && *patch.Slug != workspace.Slug {
			if err := requireFreeSlug(*patch.Slug); err != nil {
				return err
			}
			workspace.Slug = *patch.Slug
		}
		saved, err = w.UpdateWorkspace(ctx, workspace)
		return err
	})
	if err != nil {
		return Workspace{}, err
	}
	return saved, nil
}

// Transfer makes the member with successorID the owner of the workspace with id,
// in the name of its owner with userID, who stays a member. It returns NotFound
// to anyone who is not a member and Forbidden to a member who is not the owner,
// also when they were until a transfer that came first. It returns
// WorkspaceSuccessorIneligible unless the successor is another member with an
// enabled Staff identity.
func (uc WorkspaceUsecase) Transfer(ctx context.Context, userID, id, successorID string) (_ Workspace, err error) {
	event := AuditEvent{Action: AuditWorkspaceTransferOwnership, TargetType: TargetWorkspace, TargetID: id, Details: map[string]any{"new_owner_id": successorID}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var before, after Workspace
	err = uc.Repo.WithWorkspaceTransaction(ctx, func(w WorkspaceWriter) error {
		// Users are locked before workspaces. What this finds counts only once
		// the caller turns out to be the owner.
		eligible, err := w.LockStaff(ctx, successorID)
		if err != nil {
			return err
		}
		if before, err = lockManagedWorkspace(ctx, w, id, userID); err != nil {
			return err
		}
		member, err := w.IsMember(ctx, id, successorID)
		if err != nil {
			return err
		}
		// The ID comes from a client, which can write it in capitals.
		if !eligible || !member || strings.EqualFold(successorID, before.OwnerID) {
			return WorkspaceSuccessorIneligible
		}
		after, err = w.SetOwner(ctx, id, successorID)
		return err
	})
	if err != nil {
		return Workspace{}, err
	}
	event.Details = map[string]any{"previous_owner_id": before.OwnerID, "new_owner_id": after.OwnerID}
	return after, nil
}

// details lists the changes p requests for the audit trail.
func (p WorkspacePatch) details() map[string]any {
	details := map[string]any{}
	if p.Name != nil {
		details["name"] = *p.Name
	}
	if p.Slug != nil {
		details["slug"] = *p.Slug
	}
	return details
}
