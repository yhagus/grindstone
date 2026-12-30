package data

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// WithPageContentSnapshot implements biz.PageContentRepo.
func (s *Store) WithPageContentSnapshot(ctx context.Context, fn func(biz.PageContentSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(_ *gorm.DB, snapshot *Store) error { return fn(snapshot) })
}

// WithPageContentTransaction implements biz.PageContentRepo.
func (s *Store) WithPageContentTransaction(ctx context.Context, fn func(biz.PageContentWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(workspaceWriter{tx}) })
}

// PageUpdates implements biz.PageUpdateReader. Read in one statement, a compaction cannot come
// between the snapshot and the updates after it.
func (s *Store) PageUpdates(ctx context.Context, pageID string, after int64) ([]biz.PageUpdate, error) {
	var updates []biz.PageUpdate
	err := s.db.WithContext(ctx).Raw(`SELECT snapshot_revision AS revision, snapshot AS body FROM page_documents
			WHERE page_id = @page AND snapshot_revision > @after
		UNION ALL SELECT revision, body FROM page_updates WHERE page_id = @page AND revision > @after
		ORDER BY revision`, map[string]any{"page": pageID, "after": after}).Scan(&updates).Error
	return updates, err
}

func (w workspaceWriter) PageUpdates(ctx context.Context, pageID string, after int64) ([]biz.PageUpdate, error) {
	return (&Store{db: w.tx}).PageUpdates(ctx, pageID, after)
}

// pageClient is the user to whom a client ID belongs.
type pageClient struct {
	PageID   string
	ClientID int64
	UserID   *string
}

func pageClients(db *gorm.DB, pageID string, clients []int64) (map[uint64]string, error) {
	var rows []pageClient
	if err := db.Table("page_clients").Where("page_id = ? AND client_id IN ?", pageID, clients).Find(&rows).Error; err != nil {
		return nil, err
	}
	owners := make(map[uint64]string, len(rows))
	for _, row := range rows {
		owners[uint64(row.ClientID)] = valueOf(row.UserID)
	}
	return owners, nil
}

// storedClients returns the IDs as PostgreSQL keeps them. A Yjs client ID has at most 53 bits.
func storedClients(clients []uint64) []int64 {
	stored := make([]int64, len(clients))
	for i, client := range clients {
		stored[i] = int64(client)
	}
	return stored
}

// PageClients implements biz.PageContentSnapshot.
func (s *Store) PageClients(ctx context.Context, pageID string, clients []uint64) (map[uint64]string, error) {
	return pageClients(s.db.WithContext(ctx), pageID, storedClients(clients))
}

// LockAuthor implements biz.PageContentWriter.
func (w workspaceWriter) LockAuthor(ctx context.Context, id string) (bool, error) {
	_, eligible, err := lockStaff(w.tx.WithContext(ctx), "NO KEY UPDATE", "id = ?", id)
	return eligible, err
}

// ShareSession implements biz.PageContentWriter.
func (w workspaceWriter) ShareSession(ctx context.Context, live biz.LiveSession) (bool, error) {
	tx := w.tx.WithContext(ctx)
	var locked []string
	if err := tx.Raw("SELECT id FROM sessions WHERE id = ? FOR SHARE", live.ID).Scan(&locked).Error; err != nil {
		return false, err
	}
	// A query of its own sees what the lock waited for.
	found, err := liveSessions(tx, []biz.LiveSession{live})
	return len(found) == 1, err
}

// ShareWorkspace implements biz.PageContentWriter. Everything that changes the rights in a workspace holds
// it for update.
func (w workspaceWriter) ShareWorkspace(ctx context.Context, id string) error {
	tx := w.tx.WithContext(ctx)
	if err := queueForWorkspace(tx, id, true); err != nil {
		return err
	}
	var locked []string
	return tx.Raw("SELECT id FROM workspaces WHERE id = ? FOR SHARE", id).Scan(&locked).Error
}

// LockPageDocument implements biz.PageUpdateWriter.
func (w workspaceWriter) LockPageDocument(ctx context.Context, p biz.Page) (int64, error) {
	tx := w.tx.WithContext(ctx)
	lock := func() (revisions []int64, err error) {
		err = tx.Raw("SELECT revision FROM page_documents WHERE page_id = ? FOR UPDATE", p.ID).Scan(&revisions).Error
		return revisions, err
	}
	found, err := lock()
	if err != nil || len(found) > 0 {
		return first(found), err
	}
	if err := tx.Exec("INSERT INTO page_documents (page_id, workspace_id) VALUES (?, ?) ON CONFLICT DO NOTHING", p.ID, p.WorkspaceID).Error; err != nil {
		return 0, err
	}
	found, err = lock()
	return first(found), err
}

func first(numbers []int64) int64 {
	if len(numbers) == 0 {
		return 0
	}
	return numbers[0]
}

// ClaimPageClients implements biz.PageUpdateWriter.
func (w workspaceWriter) ClaimPageClients(ctx context.Context, pageID, userID string, clients []uint64) (bool, error) {
	if len(clients) == 0 {
		return true, nil
	}
	tx := w.tx.WithContext(ctx)
	owners, err := pageClients(tx, pageID, storedClients(clients))
	if err != nil {
		return false, err
	}
	var unclaimed []pageClient
	for _, client := range clients {
		owner, claimed := owners[client]
		// What the application wrote under is never used again, also not by itself.
		if claimed && (owner == "" || owner != userID) {
			return false, nil
		}
		if !claimed {
			unclaimed = append(unclaimed, pageClient{PageID: pageID, ClientID: int64(client), UserID: nullable(userID)})
		}
	}
	if len(unclaimed) == 0 {
		return true, nil
	}
	return true, tx.Create(&unclaimed).Error
}

// AddPageUpdate implements biz.PageUpdateWriter.
func (w workspaceWriter) AddPageUpdate(ctx context.Context, page biz.Page, u biz.PageUpdate) error {
	pageID := page.ID
	noteWebhook(w.tx, biz.WebhookEvent{WorkspaceID: page.WorkspaceID, EventGroup: "page", PageID: pageID, ResourceID: pageID, Action: "edited"})
	recordOf(w.tx).noteDocument(pageID, u.Revision)
	tx := w.tx.WithContext(ctx)
	if err := tx.Exec("INSERT INTO page_updates (page_id, revision, body) VALUES (?, ?, ?)", pageID, u.Revision, u.Body).Error; err != nil {
		return err
	}
	return tx.Exec(`UPDATE page_documents SET revision = @revision, pending_bytes = pending_bytes + @bytes, unsettled = true,
			unversioned_since = COALESCE(unversioned_since, @now),
			unversioned_by = CASE WHEN CAST(@author AS uuid) IS NULL OR CAST(@author AS uuid) = ANY(unversioned_by) THEN unversioned_by ELSE unversioned_by || CAST(@author AS uuid) END
		WHERE page_id = @page`,
		map[string]any{"page": pageID, "revision": u.Revision, "bytes": len(u.Body), "author": nullable(u.AuthorID), "now": time.Now().UTC()}).Error
}

// UnsettledPages implements biz.PageUpkeepRepo.
func (s *Store) UnsettledPages(ctx context.Context, after string, limit int) ([]string, error) {
	query := s.db.WithContext(ctx).Table("page_documents").Where("unsettled")
	if after != "" {
		query = query.Where("page_id > ?", after)
	}
	var ids []string
	err := query.Order("page_id").Limit(limit).Pluck("page_id", &ids).Error
	return ids, err
}

// StoredPageDocument implements biz.PageUpkeepRepo.
func (s *Store) StoredPageDocument(ctx context.Context, pageID string) (biz.StoredPageDocument, error) {
	var stored biz.StoredPageDocument
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var snapshots []int64
		if err := tx.Table("page_documents").Where("page_id = ?", pageID).Pluck("snapshot_revision", &snapshots).Error; err != nil {
			return err
		}
		stored.SnapshotRevision = first(snapshots)
		var err error
		stored.Updates, err = (&Store{db: tx}).PageUpdates(ctx, pageID, 0)
		return err
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return stored, err
}

// CompactPage implements biz.PageUpkeepRepo.
func (s *Store) CompactPage(ctx context.Context, pageID string, former int64, snapshot biz.PageUpdate) (bool, error) {
	var compacted bool
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The statement after the lock sees the updates of whoever held it before.
		if err := tx.Exec("SELECT FROM page_documents WHERE page_id = ? FOR UPDATE", pageID).Error; err != nil {
			return err
		}
		replaced := tx.Exec(`UPDATE page_documents SET snapshot = @body, snapshot_revision = @revision,
				pending_bytes = (SELECT COALESCE(sum(octet_length(body)), 0) FROM page_updates WHERE page_id = @page AND revision > @revision)
			WHERE page_id = @page AND snapshot_revision = @former AND revision >= @revision`,
			map[string]any{"page": pageID, "former": former, "revision": snapshot.Revision, "body": snapshot.Body})
		if replaced.Error != nil || replaced.RowsAffected == 0 {
			return replaced.Error
		}
		compacted = true
		return tx.Exec("DELETE FROM page_updates WHERE page_id = ? AND revision <= ?", pageID, snapshot.Revision).Error
	})
	return compacted && err == nil, err
}

// SettlePage implements biz.PageUpkeepRepo.
func (s *Store) SettlePage(ctx context.Context, page biz.SettledPage, follow func(biz.PageSettler, string) error) error {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// The document comes first, as everywhere, and its lock keeps other workers away.
		var workspaces []string
		if err := tx.Raw("SELECT workspace_id FROM page_documents WHERE page_id = ? FOR UPDATE", page.ID).Scan(&workspaces).Error; err != nil || len(workspaces) == 0 {
			return err
		}
		// A later update keeps it unsettled.
		if err := tx.Exec("UPDATE page_documents SET unsettled = false WHERE page_id = ? AND revision = ?", page.ID, page.Revision).Error; err != nil {
			return err
		}
		// Whoever is mentioned on a page that is settled for the first time does not know of it yet.
		settled := tx.Exec(`INSERT INTO page_texts (page_id, workspace_id, revision, text, mentions_known)
			SELECT page_id, workspace_id, CAST(? AS bigint), CAST(? AS text), true FROM page_documents WHERE page_id = ?
			ON CONFLICT (page_id) DO UPDATE SET revision = excluded.revision, text = excluded.text WHERE page_texts.revision < excluded.revision`,
			page.Revision, page.Text, page.ID)
		if settled.Error != nil || settled.RowsAffected == 0 {
			return settled.Error
		}
		return follow(workspaceWriter{tx}, workspaces[0])
	})
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		return nil // The page was purged meanwhile.
	}
	return err
}
