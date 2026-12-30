package data

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type workspace struct {
	TrashRetentionDays, PageVersionRetentionDays int32
	ID, Name, OwnerID                            string
	CreatedAt, UpdatedAt                         time.Time
}

type workspaceMembership struct {
	ID, WorkspaceID, UserID string
	CreatedAt               time.Time
}

type workspaceSlug struct {
	Slug, WorkspaceID string
	IsCurrent         bool
}

// currentWorkspaces selects workspaces with their current address, as
// biz.Workspace holds them.
func currentWorkspaces(db *gorm.DB) *gorm.DB {
	return db.Table("workspaces").Select("workspaces.*, workspace_slugs.slug").
		Joins("JOIN workspace_slugs ON workspace_slugs.workspace_id = workspaces.id AND workspace_slugs.is_current")
}

// memberWorkspaces limits currentWorkspaces to those the user is a member of.
// Everything a member reads about a workspace starts here.
func memberWorkspaces(db *gorm.DB, userID string) *gorm.DB {
	return currentWorkspaces(db).
		Where("EXISTS (SELECT FROM workspace_memberships WHERE workspace_id = workspaces.id AND user_id = ?)", userID)
}

// takeWorkspace returns the workspace query finds, or biz.NotFound.
func takeWorkspace(query *gorm.DB) (biz.Workspace, error) {
	var w biz.Workspace
	err := query.Take(&w).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.Workspace{}, biz.NotFound
	}
	return w, err
}

func (s *Store) MemberWorkspaces(ctx context.Context, userID string, offset, limit int) ([]biz.Workspace, int64, error) {
	db := s.db.WithContext(ctx)
	var count int64
	if err := db.Model(&workspaceMembership{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var workspaces []biz.Workspace
	err := memberWorkspaces(db, userID).Order("workspaces.name, workspaces.id").Limit(limit).Offset(offset).Find(&workspaces).Error
	return workspaces, count, err
}

func (s *Store) MemberWorkspace(ctx context.Context, id, userID string) (biz.Workspace, error) {
	return takeWorkspace(memberWorkspaces(s.db.WithContext(ctx), userID).Where("workspaces.id = ?", id))
}

func (s *Store) MemberWorkspaceAt(ctx context.Context, slug, userID string) (biz.Workspace, error) {
	return takeWorkspace(memberWorkspaces(s.db.WithContext(ctx), userID).
		Where("workspaces.id = (SELECT workspace_id FROM workspace_slugs WHERE slug = ?)", slug))
}

func (s *Store) InstalledWorkspaces(ctx context.Context, offset, limit int) ([]biz.InstalledWorkspace, int64, error) {
	db := s.db.WithContext(ctx)
	var count int64
	if err := db.Model(&workspace{}).Count(&count).Error; err != nil {
		return nil, 0, err
	}
	var workspaces []biz.InstalledWorkspace
	err := currentWorkspaces(db).Select("workspaces.*, workspace_slugs.slug, users.name AS owner_name, users.email AS owner_email").
		Joins("JOIN users ON users.id = workspaces.owner_id").
		Order("workspaces.name, workspaces.id").Limit(limit).Offset(offset).Find(&workspaces).Error
	return workspaces, count, err
}

// WithWorkspaceTransaction runs fn in a transaction covering a workspace, its
// members and its addresses.
func (s *Store) WithWorkspaceTransaction(ctx context.Context, fn func(biz.WorkspaceWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

type workspaceWriter struct{ tx *gorm.DB }

func (w workspaceWriter) InsertOutboxEvents(ctx context.Context, records []biz.OutboxRecord) error {
	return outboxWriter(w).InsertOutboxEvents(ctx, records)
}

func (w workspaceWriter) LockStaff(ctx context.Context, id string) (bool, error) {
	_, eligible, err := lockStaff(w.tx.WithContext(ctx), "KEY SHARE", "id = ?", id)
	return eligible, err
}

func (w workspaceWriter) LockSuccessor(ctx context.Context, id string) (bool, error) {
	_, eligible, err := lockStaff(w.tx.WithContext(ctx), "KEY SHARE", "id = ? AND NOT noninteractive", id)
	return eligible, err
}

func (w workspaceWriter) LockStaffByEmail(ctx context.Context, email string) (string, bool, error) {
	return lockStaff(w.tx.WithContext(ctx), "KEY SHARE", "email = ? AND NOT noninteractive", email)
}

// lockStaff finds the user that matches the condition and reports whether they
// have an enabled Staff identity. Deleting a user and changing an identity lock
// the user for update, so neither can happen until tx ends, whatever the strength is.
func lockStaff(tx *gorm.DB, strength, condition, arg string) (id string, eligible bool, err error) {
	var row user
	found := tx.Clauses(clause.Locking{Strength: strength}).Select("id").Where(condition, arg).Limit(1).Find(&row)
	if found.Error != nil {
		return "", false, found.Error
	}
	if found.RowsAffected == 0 {
		return "", false, nil
	}
	// A query of its own sees what the lock waited for.
	var enabled int64
	err = tx.Model(&userIdentity{}).Where("user_id = ? AND identity_type = ? AND enabled", row.ID, biz.StaffIdentity).Count(&enabled).Error
	if err != nil {
		return "", false, err
	}
	return row.ID, enabled > 0, nil
}

// protectOwner returns biz.WorkspaceOwnerProtected when the user owns a
// workspace. Call it with the user locked for update, before changing anything:
// whoever makes them an owner locks them too, through lockStaff, so they cannot
// become one before tx ends. A transfer locks the former owner too, so this
// finds the owner it left.
func protectOwner(tx *gorm.DB, userID string) error {
	var owned int64
	if err := tx.Model(&workspace{}).Where("owner_id = ?", userID).Count(&owned).Error; err != nil {
		return err
	}
	if owned > 0 {
		return biz.WorkspaceOwnerProtected
	}
	return nil
}

// queueForWorkspace waits for the turn of tx to lock the row of the workspace. PostgreSQL gives a
// row lock for share to everybody who asks while others have one, also past somebody who waits to
// lock the row for update, so people who write on pages without a pause would hold off a revocation for as
// long as they like. An advisory lock keeps the order in which it was asked for.
func queueForWorkspace(tx *gorm.DB, id string, shared bool) error {
	lock := "pg_advisory_xact_lock"
	if shared {
		lock = "pg_advisory_xact_lock_shared"
	}
	return tx.Exec("SELECT "+lock+"(hashtextextended('workspace:' || CAST(? AS uuid), 0))", id).Error
}

// lockWorkspace locks the workspace with id for update until tx ends. found is false when there is none.
func lockWorkspace(tx *gorm.DB, id string) (found bool, err error) {
	if err := queueForWorkspace(tx, id, false); err != nil {
		return false, err
	}
	var locked workspace
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").Where("id = ?", id).Limit(1).Find(&locked).Error; err != nil || locked.ID == "" {
		return false, err
	}
	recordOf(tx).noteWorkspace(locked.ID)
	return true, nil
}

func (w workspaceWriter) LockWorkspace(ctx context.Context, id, userID string) (biz.Workspace, error) {
	tx := w.tx.WithContext(ctx)
	if _, err := lockWorkspace(tx, id); err != nil {
		return biz.Workspace{}, err
	}
	// A query of its own sees the members and the address the lock waited for.
	return takeWorkspace(memberWorkspaces(tx, userID).Where("workspaces.id = ?", id))
}

func (w workspaceWriter) LockAutomation(ctx context.Context, workspaceID, identityID string) (biz.Workspace, error) {
	if err := w.LockWorkspaceForCleanup(ctx, workspaceID); errors.Is(err, gorm.ErrRecordNotFound) {
		return biz.Workspace{}, biz.NotFound
	} else if err != nil {
		return biz.Workspace{}, err
	}
	// A query of its own sees the identities that the lock waited for.
	tx := w.tx.WithContext(ctx)
	var identities int64
	if err := tx.Model(&automationIdentity{}).Where("workspace_id = ? AND id = ?", workspaceID, identityID).Count(&identities).Error; err != nil {
		return biz.Workspace{}, err
	}
	if identities == 0 {
		return biz.Workspace{}, biz.Forbidden
	}
	return takeWorkspace(currentWorkspaces(tx).Where("workspaces.id = ?", workspaceID))
}

func (w workspaceWriter) InsertWorkspace(ctx context.Context, created biz.Workspace, membershipID string) (biz.Workspace, error) {
	tx := w.tx.WithContext(ctx)
	recordOf(tx).noteWorkspace(created.ID)
	defaults, err := (&Store{db: tx}).GeneralSettings(ctx)
	if err != nil {
		return biz.Workspace{}, err
	}
	if err := tx.Create(&workspace{ID: created.ID, Name: created.Name, OwnerID: created.OwnerID,
		TrashRetentionDays: defaults.TrashDays, PageVersionRetentionDays: defaults.VersionDays}).Error; err != nil {
		return biz.Workspace{}, err
	}
	if err := tx.Create(&accessScope{ID: created.ID, WorkspaceID: created.ID, Kind: biz.WorkspaceScope}).Error; err != nil {
		return biz.Workspace{}, err
	}
	if err := tx.Create(&workspaceMembership{ID: membershipID, WorkspaceID: created.ID, UserID: created.OwnerID}).Error; err != nil {
		return biz.Workspace{}, err
	}
	if err := insertSlug(tx, created.ID, created.Slug); err != nil {
		return biz.Workspace{}, err
	}
	return takeWorkspace(currentWorkspaces(tx).Where("workspaces.id = ?", created.ID))
}

// nextUpdate dates a change of a workspace now, or right after the previous one
// when the clock is not past that. Clients recognize a change by its date.
func nextUpdate() clause.Expr {
	return gorm.Expr("GREATEST(?, updated_at + interval '1 microsecond')", time.Now().UTC())
}

func (w workspaceWriter) SetOwner(ctx context.Context, id, ownerID string) (biz.Workspace, error) {
	tx := w.tx.WithContext(ctx)
	changes := map[string]any{"owner_id": ownerID, "updated_at": nextUpdate()}
	if err := tx.Model(&workspace{}).Where("id = ?", id).Updates(changes).Error; err != nil {
		return biz.Workspace{}, err
	}
	return takeWorkspace(currentWorkspaces(tx).Where("workspaces.id = ?", id))
}

func (w workspaceWriter) UpdateWorkspace(ctx context.Context, changed biz.Workspace) (biz.Workspace, error) {
	tx := w.tx.WithContext(ctx)
	changes := map[string]any{"name": changed.Name, "updated_at": nextUpdate()}
	if err := tx.Model(&workspace{}).Where("id = ?", changed.ID).Updates(changes).Error; err != nil {
		return biz.Workspace{}, err
	}
	if err := moveToSlug(tx, changed.ID, changed.Slug); err != nil {
		return biz.Workspace{}, err
	}
	return takeWorkspace(currentWorkspaces(tx).Where("workspaces.id = ?", changed.ID))
}

// moveToSlug makes slug the current address of the workspace and keeps the
// former one as an alias.
func moveToSlug(tx *gorm.DB, workspaceID, slug string) error {
	// Only read the address of another workspace: locking it could deadlock
	// with a rename in the opposite direction.
	var known workspaceSlug
	found := tx.Where("slug = ?", slug).Limit(1).Find(&known)
	if found.Error != nil {
		return found.Error
	}
	if found.RowsAffected == 1 && known.WorkspaceID != workspaceID {
		return biz.WorkspaceSlugTaken
	}
	if known.IsCurrent {
		return nil
	}
	err := tx.Model(&workspaceSlug{}).Where("workspace_id = ? AND is_current", workspaceID).Update("is_current", false).Error
	if err != nil {
		return err
	}
	if found.RowsAffected == 1 {
		return tx.Model(&workspaceSlug{}).Where("slug = ?", slug).Update("is_current", true).Error
	}
	return insertSlug(tx, workspaceID, slug)
}

func insertSlug(tx *gorm.DB, workspaceID, slug string) error {
	err := tx.Create(&workspaceSlug{Slug: slug, WorkspaceID: workspaceID, IsCurrent: true}).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return biz.WorkspaceSlugTaken
	}
	return err
}
