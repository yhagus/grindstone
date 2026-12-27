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
	// PresetsSeededAt is nil until the workspace received its presets.
	PresetsSeededAt *time.Time
}

// InstalledWorkspace is a workspace with the owner an Administrator can turn to.
type InstalledWorkspace struct {
	Workspace
	OwnerName, OwnerEmail string
}

// workspaceLocker is what the writers share to begin a change of a workspace.
type workspaceLocker interface {
	accessReader
	LockWorkspace(ctx context.Context, id, userID string) (Workspace, error)
}

// lockWorkspaceFor returns the workspace with id, locked until the transaction
// ends, to an actor who holds the permission in the whole workspace. It returns
// NotFound to anyone who is not a member and Forbidden to other members.
func lockWorkspaceFor(ctx context.Context, w workspaceLocker, actor Actor, id, permission string) (Workspace, error) {
	workspace, err := w.LockWorkspace(ctx, id, actor.UserID)
	if err != nil {
		return Workspace{}, err
	}
	return workspace, requirePermission(ctx, w, actor, workspace.ID, workspace.ID, permission)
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
	accessReader
	presetWriter
	// Presets returns the IDs of the presets that the workspace still has.
	Presets(ctx context.Context, workspaceID string) (map[Preset]string, error)
	// UnassignRole takes the role from what the user holds at the scope, if they
	// hold it.
	UnassignRole(ctx context.Context, to Assignee, roleID string) error

	// LockUsers keeps the users with ids from being deleted before the
	// transaction ends. Lock everyone whose assignments change.
	LockUsers(ctx context.Context, ids ...string) error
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
	// InsertWorkspace stores w with its scope and its owner as the only member,
	// under membershipID, and returns it as saved. It returns WorkspaceSlugTaken when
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
	Repo WorkspaceRepo
	// Catalog decides what the presets of a new workspace grant.
	Catalog WorkspaceCatalog
	Audit   *Auditor
}

// Create stores a workspace with its presets and its owner as the first member,
// who holds the preset for owners. The owner is the user with the address
// ownerEmail or, when that is empty, the creator, who then has to act as Staff:
// an Administrator gets WorkspaceOwnerRequired. Create returns
// WorkspaceOwnerIneligible unless the owner has an enabled Staff identity, and
// WorkspaceSlugReserved or WorkspaceSlugTaken for an address that is not free.
// Naming another owner gives the creator no access.
func (uc WorkspaceUsecase) Create(ctx context.Context, creator Actor, name, slug, ownerEmail string) (_ Workspace, err error) {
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
		if err != nil {
			return err
		}
		return seedPresets(ctx, w, saved, uc.Catalog)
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

// Update applies patch to the workspace with id. It returns NotFound to anyone
// who is not a member, Forbidden to a member without UpdateWorkspace,
// WorkspaceChanged when the workspace is no longer as the patch started from,
// and WorkspaceSlugReserved or WorkspaceSlugTaken for an address that is not
// free. The former address stays with the workspace, which can return to it.
func (uc WorkspaceUsecase) Update(ctx context.Context, actor Actor, id string, patch WorkspacePatch) (_ Workspace, err error) {
	event := AuditEvent{Action: AuditWorkspaceUpdate, TargetType: TargetWorkspace, TargetID: id, Details: patch.details()}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var saved Workspace
	err = uc.Repo.WithWorkspaceTransaction(ctx, func(w WorkspaceWriter) error {
		workspace, err := lockWorkspaceFor(ctx, w, actor, id, UpdateWorkspace)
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
// enabled Staff identity. While the workspace has its preset for owners, the
// successor receives it and the former owner the one for members instead. Other
// roles of both stay.
func (uc WorkspaceUsecase) Transfer(ctx context.Context, userID, id, successorID string) (_ Workspace, err error) {
	event := AuditEvent{Action: AuditWorkspaceTransferOwnership, TargetType: TargetWorkspace, TargetID: id, Details: map[string]any{"new_owner_id": successorID}}
	defer func() { uc.Audit.Result(ctx, event, err) }()
	var before, after Workspace
	err = uc.Repo.WithWorkspaceTransaction(ctx, func(w WorkspaceWriter) error {
		// Users are locked before workspaces. What this finds counts only once
		// the caller turns out to be the owner.
		if err := w.LockUsers(ctx, userID, successorID); err != nil {
			return err
		}
		eligible, err := w.LockStaff(ctx, successorID)
		if err != nil {
			return err
		}
		if before, err = w.LockWorkspace(ctx, id, userID); err != nil {
			return err
		}
		if before.OwnerID != userID {
			return Forbidden
		}
		member, err := w.IsMember(ctx, id, successorID)
		if err != nil {
			return err
		}
		// The ID comes from a client, which can write it in capitals.
		if !eligible || !member || strings.EqualFold(successorID, before.OwnerID) {
			return WorkspaceSuccessorIneligible
		}
		if after, err = w.SetOwner(ctx, id, successorID); err != nil {
			return err
		}
		return handOverPresets(ctx, w, before, after)
	})
	if err != nil {
		return Workspace{}, err
	}
	event.Details = map[string]any{"previous_owner_id": before.OwnerID, "new_owner_id": after.OwnerID}
	return after, nil
}

// handOverPresets moves the preset for owners from the owner before to the one
// after, and gives the former the preset for members. Without a preset for owners
// it changes nothing.
func handOverPresets(ctx context.Context, w WorkspaceWriter, before, after Workspace) error {
	presets, err := w.Presets(ctx, after.ID)
	if err != nil {
		return err
	}
	ownerRole, found := presets[OwnerPreset]
	if !found {
		return nil
	}
	former := Assignee{UserID: before.OwnerID, ScopeID: after.ID}
	if err := w.AssignRole(ctx, after.ID, Assignee{UserID: after.OwnerID, ScopeID: after.ID}, ownerRole); err != nil {
		return err
	}
	if err := w.UnassignRole(ctx, former, ownerRole); err != nil {
		return err
	}
	if memberRole, found := presets[MemberPreset]; found {
		return w.AssignRole(ctx, after.ID, former, memberRole)
	}
	return nil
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
