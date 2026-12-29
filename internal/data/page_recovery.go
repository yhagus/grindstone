package data

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"grindstone/internal/biz"
)

// AddPageReplacement implements biz.PageUpdateWriter.
func (w workspaceWriter) AddPageReplacement(ctx context.Context, pageID string, r biz.PageReplacement) error {
	return w.tx.WithContext(ctx).Exec("INSERT INTO page_replacements (page_id, revision, before, change, replaced_at) VALUES (?, ?, ?, ?, ?)",
		pageID, r.Revision, r.Before, r.Change, time.Now().UTC()).Error
}

// PageReplacements implements biz.PageRecoverer.
func (w workspaceWriter) PageReplacements(ctx context.Context, pageID string) ([]biz.PageReplacement, error) {
	tx := w.tx.WithContext(ctx)
	var rows []struct {
		Revision       int64
		Before, Change []byte
		VersionID      *string
	}
	err := tx.Raw(`SELECT revision, before, change, (
			SELECT id FROM page_versions WHERE id = page_version_id AND name = ''
			AND NOT EXISTS (SELECT FROM page_versions AS repeating WHERE repeating.restored_from = page_versions.id)
		) AS version_id
		FROM page_replacements JOIN pages ON pages.id = page_replacements.page_id JOIN workspaces ON workspaces.id = pages.workspace_id
		WHERE page_id = @page AND replaced_at > CAST(@now AS timestamptz) - `+versionRetention+` ORDER BY revision`,
		map[string]any{"page": pageID, "now": time.Now().UTC()}).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	var late []struct {
		Replacement, Revision int64
		Body                  []byte
	}
	if err := tx.Raw("SELECT replacement, revision, body FROM page_late_updates WHERE page_id = ? ORDER BY revision", pageID).Scan(&late).Error; err != nil {
		return nil, err
	}
	byReplacement := map[int64][]biz.PageUpdate{}
	for _, u := range late {
		byReplacement[u.Replacement] = append(byReplacement[u.Replacement], biz.PageUpdate{Revision: u.Revision, Body: u.Body})
	}
	replacements := make([]biz.PageReplacement, len(rows))
	for i, row := range rows {
		replacements[i] = biz.PageReplacement{Revision: row.Revision, Before: row.Before, Change: row.Change, Late: byReplacement[row.Revision], VersionID: valueOf(row.VersionID)}
	}
	return replacements, nil
}

// PageUpdatesSince implements biz.PageRecoverer.
func (w workspaceWriter) PageUpdatesSince(ctx context.Context, pageID string, revision int64) ([]biz.PageUpdate, error) {
	var updates []biz.PageUpdate
	err := w.tx.WithContext(ctx).Raw("SELECT revision, body FROM page_updates WHERE page_id = ? AND revision > ? ORDER BY revision", pageID, revision).Scan(&updates).Error
	return updates, err
}

// RecoverPageEdit implements biz.PageRecoverer.
func (w workspaceWriter) RecoverPageEdit(ctx context.Context, page biz.Page, e biz.RecoveredPageVersionEdit) error {
	content, err := json.Marshal(e.Content.Content)
	if err != nil {
		return fmt.Errorf("encode page version: %w", err)
	}
	// The editor only shares the workspace, so nothing else names it in the record.
	w.AnnouncePageVersions(ctx, page.WorkspaceID, page.ID)
	tx := w.tx.WithContext(ctx)
	err = tx.Exec(`INSERT INTO page_versions (id, page_id, revision, recovered, authors, content, created_at, superseded_at)
		VALUES (@id, @page, @revision, true, ARRAY[CAST(@author AS uuid)], CAST(@content AS jsonb), @now, @now)
		ON CONFLICT (id) DO UPDATE SET revision = excluded.revision, content = excluded.content, superseded_at = excluded.superseded_at,
			authors = CASE WHEN CAST(@author AS uuid) = ANY(page_versions.authors) THEN page_versions.authors ELSE page_versions.authors || CAST(@author AS uuid) END`,
		map[string]any{"id": e.VersionID, "page": page.ID, "revision": e.Content.Revision, "author": e.AuthorID, "content": string(content), "now": e.At}).Error
	if err != nil {
		return err
	}
	if err := tx.Exec("UPDATE page_replacements SET page_version_id = ? WHERE page_id = ? AND revision = ?", e.VersionID, page.ID, e.Replacement).Error; err != nil {
		return err
	}
	for _, u := range e.Added {
		// One that an earlier edit needed as well is there already.
		if err := tx.Exec("INSERT INTO page_late_updates (page_id, replacement, revision, body) VALUES (?, ?, ?, ?) ON CONFLICT DO NOTHING",
			page.ID, e.Replacement, u.Revision, u.Body).Error; err != nil {
			return err
		}
	}
	return nil
}
