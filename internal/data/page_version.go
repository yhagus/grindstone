package data

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// storedPageVersion is a version of a page with what its row does not say.
type storedPageVersion struct {
	ID             string
	Revision       int64
	Recovered      bool
	Name           string
	CreatedAt      time.Time
	ExpiresAt      *time.Time
	RestoredFrom   *string
	RestoredFromAt *time.Time
	Content        []byte
}

// versionRetention is how long the workspace of a version keeps it without a name. A day has 24 hours here, as
// for the Trash.
const versionRetention = "make_interval(hours => workspaces.page_version_retention_days * 24)"

// pageVersions selects the versions of pages, without their content.
func pageVersions(db *gorm.DB) *gorm.DB {
	return db.Table("page_versions").
		Select("page_versions.id, revision, recovered, page_versions.name, page_versions.created_at, restored_from, restored_from_at, " +
			"CASE WHEN page_versions.name = '' THEN superseded_at + " + versionRetention + " END AS expires_at").
		Joins("JOIN pages ON pages.id = page_versions.page_id JOIN workspaces ON workspaces.id = pages.workspace_id")
}

// withAuthors returns the versions that rows describe.
func withAuthors(db *gorm.DB, rows []storedPageVersion) ([]biz.PageVersion, error) {
	versions, ids := make([]biz.PageVersion, len(rows)), make([]string, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
		versions[i] = biz.PageVersion{ID: row.ID, Revision: row.Revision, Recovered: row.Recovered, Name: row.Name, CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt}
		if row.RestoredFromAt != nil {
			versions[i].RestoredFrom = &biz.PageVersionSource{ID: valueOf(row.RestoredFrom), CreatedAt: *row.RestoredFromAt}
		}
	}
	var authors []struct{ VersionID, ID, Name string }
	err := db.Raw(`SELECT page_versions.id AS version_id, users.id, users.name FROM page_versions JOIN users ON users.id = ANY(page_versions.authors)
		WHERE page_versions.id = ANY(CAST(? AS uuid[])) ORDER BY users.name, users.id`, anyOf(ids)).Scan(&authors).Error
	if err != nil {
		return nil, err
	}
	byVersion := map[string][]biz.PageVersionAuthor{}
	for _, a := range authors {
		byVersion[a.VersionID] = append(byVersion[a.VersionID], biz.PageVersionAuthor{ID: a.ID, Name: a.Name})
	}
	for i := range versions {
		versions[i].Authors = byVersion[versions[i].ID]
	}
	return versions, nil
}

// WithPageVersionSnapshot implements biz.PageVersionRepo.
func (s *Store) WithPageVersionSnapshot(ctx context.Context, fn func(biz.PageVersionSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithPageVersionTransaction implements biz.PageVersionRepo.
func (s *Store) WithPageVersionTransaction(ctx context.Context, fn func(biz.PageVersionWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// WithPageVersionUpkeep implements biz.PageVersionUpkeepRepo.
func (s *Store) WithPageVersionUpkeep(ctx context.Context, fn func(biz.PageVersionUpkeepWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// PageVersions implements biz.PageVersionReader.
func (s *Store) PageVersions(ctx context.Context, pageID string, offset, limit int) ([]biz.PageVersion, int, error) {
	db := s.db.WithContext(ctx)
	var total int64
	if err := db.Table("page_versions").Where("page_id = ?", pageID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []storedPageVersion
	if err := pageVersions(db).Where("page_id = ?", pageID).Order("revision DESC, page_versions.id DESC").Offset(offset).Limit(limit).Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	versions, err := withAuthors(db, rows)
	return versions, int(total), err
}

// PageVersion implements biz.PageVersionReader.
func (s *Store) PageVersion(ctx context.Context, pageID, id string) (biz.PageVersion, biz.PageNode, error) {
	db := s.db.WithContext(ctx)
	var content biz.PageNode
	var rows []storedPageVersion
	err := db.Table("(?) AS version", pageVersions(db).Where("page_id = ? AND page_versions.id = ?", pageID, id)).
		Select("version.*, (SELECT content FROM page_versions WHERE page_versions.id = version.id) AS content").Scan(&rows).Error
	if err != nil {
		return biz.PageVersion{}, content, err
	}
	if len(rows) == 0 {
		return biz.PageVersion{}, content, biz.NotFound
	}
	if err := json.Unmarshal(rows[0].Content, &content); err != nil {
		return biz.PageVersion{}, content, fmt.Errorf("decode page version: %w", err)
	}
	versions, err := withAuthors(db, rows)
	if err != nil {
		return biz.PageVersion{}, content, err
	}
	return versions[0], content, nil
}

// PageVersionRetention implements biz.PageVersionReader.
func (s *Store) PageVersionRetention(ctx context.Context, workspaceID string) (int, error) {
	var days int
	err := s.db.WithContext(ctx).Table("workspaces").Select("page_version_retention_days").Where("id = ?", workspaceID).Take(&days).Error
	return days, err
}

func (w workspaceWriter) PageVersions(ctx context.Context, pageID string, offset, limit int) ([]biz.PageVersion, int, error) {
	return (&Store{db: w.tx}).PageVersions(ctx, pageID, offset, limit)
}

func (w workspaceWriter) PageVersion(ctx context.Context, pageID, id string) (biz.PageVersion, biz.PageNode, error) {
	return (&Store{db: w.tx}).PageVersion(ctx, pageID, id)
}

func (w workspaceWriter) PageVersionRetention(ctx context.Context, workspaceID string) (int, error) {
	return (&Store{db: w.tx}).PageVersionRetention(ctx, workspaceID)
}

// SetPageVersionRetention implements biz.PageVersionWriter.
func (w workspaceWriter) SetPageVersionRetention(ctx context.Context, workspaceID string, days int) error {
	return w.tx.WithContext(ctx).Table("workspaces").Where("id = ?", workspaceID).UpdateColumn("page_version_retention_days", days).Error
}

// LatestPageVersion implements biz.PageVersionKeeperWriter.
func (w workspaceWriter) LatestPageVersion(ctx context.Context, pageID string) (string, error) {
	var ids []string
	err := w.tx.WithContext(ctx).Table("page_versions").Where("page_id = ? AND NOT recovered", pageID).Order("revision DESC").Limit(1).Pluck("id", &ids).Error
	if err != nil || len(ids) == 0 {
		return "", err
	}
	return ids[0], nil
}

// AddPageVersion implements biz.PageVersionKeeperWriter.
func (w workspaceWriter) AddPageVersion(ctx context.Context, pageID string, v biz.NewPageVersion) error {
	content, err := json.Marshal(v.Content.Content)
	if err != nil {
		return fmt.Errorf("encode page version: %w", err)
	}
	recordOf(w.tx).notePages(pageID)
	tx := w.tx.WithContext(ctx)
	if err := tx.Exec(`UPDATE page_versions SET superseded_at = @now
		WHERE id = (SELECT id FROM page_versions WHERE page_id = @page AND NOT recovered ORDER BY revision DESC LIMIT 1)`, map[string]any{"page": pageID, "now": v.CreatedAt}).Error; err != nil {
		return err
	}
	var source, by *string
	var sourceAt *time.Time
	if v.RestoredFrom != nil {
		source, sourceAt, by = &v.RestoredFrom.ID, &v.RestoredFrom.CreatedAt, &v.RestoredBy
	}
	return tx.Exec(`INSERT INTO page_versions (id, page_id, revision, name, authors, content, created_at, restored_from, restored_from_at)
		SELECT CAST(@id AS uuid), page_id, CAST(@revision AS bigint), CAST(@name AS text),
			CASE WHEN CAST(@by AS uuid) IS NULL THEN unversioned_by ELSE ARRAY[CAST(@by AS uuid)] END,
			CAST(@content AS jsonb), CAST(@now AS timestamptz), CAST(@source AS uuid), CAST(@sourceAt AS timestamptz)
		FROM page_documents WHERE page_id = @page`,
		map[string]any{"id": v.ID, "page": pageID, "revision": v.Content.Revision, "name": v.Name, "by": by, "content": string(content),
			"now": v.CreatedAt, "source": source, "sourceAt": sourceAt}).Error
}

// MarkPageVersioned implements biz.PageVersionKeeperWriter.
func (w workspaceWriter) MarkPageVersioned(ctx context.Context, pageID string, revision int64) error {
	return w.tx.WithContext(ctx).Exec("UPDATE page_documents SET versioned_revision = ?, unversioned_since = NULL, unversioned_by = '{}' WHERE page_id = ?", revision, pageID).Error
}

// RenamePageVersion implements biz.PageVersionWriter.
func (w workspaceWriter) RenamePageVersion(ctx context.Context, pageID, id, name string) error {
	recordOf(w.tx).notePages(pageID)
	return w.tx.WithContext(ctx).Exec(`UPDATE page_versions SET name = @name, superseded_at = CASE WHEN @name = '' AND superseded_at IS NOT NULL THEN @now ELSE superseded_at END
		WHERE page_id = @page AND id = @id`, map[string]any{"page": pageID, "id": id, "name": name, "now": time.Now().UTC()}).Error
}

// DeletePageVersion implements biz.PageVersionWriter.
func (w workspaceWriter) DeletePageVersion(ctx context.Context, pageID, id string) error {
	recordOf(w.tx).notePages(pageID)
	return w.tx.WithContext(ctx).Exec("DELETE FROM page_versions WHERE page_id = ? AND id = ?", pageID, id).Error
}

// PagesForVersions implements biz.PageVersionUpkeepRepo.
func (s *Store) PagesForVersions(ctx context.Context, policy biz.PageVersionPolicy, now time.Time, after string, limit int) ([]string, error) {
	var ids []string
	err := s.db.WithContext(ctx).Raw(`SELECT page_id FROM (
			SELECT page_id FROM page_documents
			WHERE unversioned_since IS NOT NULL AND (unversioned_since <= @before OR revision - versioned_revision >= @edits)
			UNION SELECT page_versions.page_id FROM page_versions
			JOIN page_documents ON page_documents.page_id = page_versions.page_id JOIN workspaces ON workspaces.id = page_documents.workspace_id
			WHERE page_versions.name = '' AND superseded_at <= CAST(@now AS timestamptz) - `+versionRetention+`
			UNION SELECT page_replacements.page_id FROM page_replacements
			JOIN page_documents ON page_documents.page_id = page_replacements.page_id JOIN workspaces ON workspaces.id = page_documents.workspace_id
			WHERE replaced_at <= CAST(@now AS timestamptz) - `+versionRetention+`
		) AS waiting WHERE CAST(@after AS uuid) IS NULL OR page_id > CAST(@after AS uuid) ORDER BY page_id LIMIT @limit`,
		map[string]any{"before": now.Add(-policy.After), "edits": policy.AfterEdits, "now": now, "after": nullable(after), "limit": limit}).Scan(&ids).Error
	return ids, err
}

// LockUnversionedPage implements biz.PageVersionUpkeepWriter.
func (w workspaceWriter) LockUnversionedPage(ctx context.Context, pageID string) (biz.UnversionedPage, error) {
	var found []struct {
		WorkspaceID      string
		Edits            int64
		UnversionedSince *time.Time
	}
	err := w.tx.WithContext(ctx).Raw("SELECT workspace_id, revision - versioned_revision AS edits, unversioned_since FROM page_documents WHERE page_id = ? FOR UPDATE", pageID).Scan(&found).Error
	if err != nil {
		return biz.UnversionedPage{}, err
	}
	if len(found) == 0 {
		return biz.UnversionedPage{}, biz.NotFound
	}
	return biz.UnversionedPage{WorkspaceID: found[0].WorkspaceID, Edits: found[0].Edits, Since: found[0].UnversionedSince}, nil
}

// DeleteExpiredPageVersions implements biz.PageVersionUpkeepWriter.
func (w workspaceWriter) DeleteExpiredPageVersions(ctx context.Context, pageID string, now time.Time) (int, error) {
	tx, values := w.tx.WithContext(ctx), map[string]any{"page": pageID, "now": now}
	if err := tx.Exec(`DELETE FROM page_replacements USING page_documents, workspaces
		WHERE page_replacements.page_id = @page AND page_documents.page_id = page_replacements.page_id AND workspaces.id = page_documents.workspace_id
		AND replaced_at <= CAST(@now AS timestamptz) - `+versionRetention, values).Error; err != nil {
		return 0, err
	}
	deleted := tx.Exec(`DELETE FROM page_versions USING page_documents, workspaces
		WHERE page_versions.page_id = @page AND page_documents.page_id = page_versions.page_id AND workspaces.id = page_documents.workspace_id
		AND page_versions.name = '' AND superseded_at <= CAST(@now AS timestamptz) - `+versionRetention, values)
	return int(deleted.RowsAffected), deleted.Error
}

// AnnouncePageVersions implements biz.PageVersionUpkeepWriter.
func (w workspaceWriter) AnnouncePageVersions(_ context.Context, workspaceID, pageID string) {
	r := recordOf(w.tx)
	r.noteWorkspace(workspaceID)
	r.notePages(pageID)
}
