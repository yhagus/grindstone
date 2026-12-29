package data

import (
	"context"
	"encoding/json"
	"errors"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

type pagePassage struct {
	ID, WorkspaceID, PageID        string
	CommentID, CreationKey, ItemID *string
	Quote                          string
	// Anchors is a list of biz.PageAnchor as JSON.
	Anchors                     string
	Text, TextBefore, TextAfter string
	KnownBySides                int
}

func newPagePassage(p biz.PagePassage) (pagePassage, error) {
	anchors, err := json.Marshal(p.Anchors)
	return pagePassage{ID: p.ID, WorkspaceID: p.WorkspaceID, PageID: p.PageID, CommentID: nullable(p.CommentID), CreationKey: nullable(p.CreationKey), ItemID: nullable(p.ItemID),
		Quote: p.Quote, Anchors: string(anchors), Text: p.Text, TextBefore: p.Before, TextAfter: p.After, KnownBySides: p.KnownBy}, err
}

func (row pagePassage) entity() (biz.PagePassage, error) {
	p := biz.PagePassage{ID: row.ID, WorkspaceID: row.WorkspaceID, PageID: row.PageID, CommentID: valueOf(row.CommentID), CreationKey: valueOf(row.CreationKey), ItemID: valueOf(row.ItemID),
		Quote: row.Quote, PassageTrace: biz.PassageTrace{Text: row.Text, Before: row.TextBefore, After: row.TextAfter, KnownBy: row.KnownBySides}}
	return p, json.Unmarshal([]byte(row.Anchors), &p.Anchors)
}

func findPassages(query *gorm.DB) ([]biz.PagePassage, error) {
	var rows []pagePassage
	if err := query.Order("id").Find(&rows).Error; err != nil {
		return nil, err
	}
	found := make([]biz.PagePassage, len(rows))
	for i, row := range rows {
		var err error
		if found[i], err = row.entity(); err != nil {
			return nil, err
		}
	}
	return found, nil
}

// onePassage returns the only passage of the query, or biz.NotFound.
func onePassage(query *gorm.DB) (biz.PagePassage, error) {
	found, err := findPassages(query)
	if err != nil {
		return biz.PagePassage{}, err
	}
	if len(found) == 0 {
		return biz.PagePassage{}, biz.NotFound
	}
	return found[0], nil
}

// CommentPassages implements biz.WorkItemSnapshot.
func (s *Store) CommentPassages(ctx context.Context, commentIDs []string) (map[string]biz.PagePassage, error) {
	found, err := findPassages(s.db.WithContext(ctx).Where("comment_id = ANY(?::uuid[])", anyOf(commentIDs)))
	passages := make(map[string]biz.PagePassage, len(found))
	for _, p := range found {
		passages[p.CommentID] = p
	}
	return passages, err
}

// ItemPassage implements biz.WorkItemSnapshot.
func (s *Store) ItemPassage(ctx context.Context, workspaceID, id string) (*biz.PagePassage, error) {
	found, err := onePassage(s.db.WithContext(ctx).Where("workspace_id = ? AND item_id = ?", workspaceID, id))
	if errors.Is(err, biz.NotFound) {
		return nil, nil
	}
	return &found, err
}

// Passage implements biz.WorkItemSnapshot.
func (s *Store) Passage(ctx context.Context, pageID, id string) (biz.PagePassage, error) {
	return onePassage(s.db.WithContext(ctx).Where("page_id = ? AND id = ?", pageID, id))
}

func (w workspaceWriter) CommentPassages(ctx context.Context, commentIDs []string) (map[string]biz.PagePassage, error) {
	return (&Store{db: w.tx}).CommentPassages(ctx, commentIDs)
}

func (w workspaceWriter) ItemPassage(ctx context.Context, workspaceID, id string) (*biz.PagePassage, error) {
	return (&Store{db: w.tx}).ItemPassage(ctx, workspaceID, id)
}

func (w workspaceWriter) Passage(ctx context.Context, pageID, id string) (biz.PagePassage, error) {
	return (&Store{db: w.tx}).Passage(ctx, pageID, id)
}

func (w workspaceWriter) CreatedPassage(ctx context.Context, pageID, key string) (biz.PagePassage, error) {
	return onePassage(w.tx.WithContext(ctx).Where("page_id = ? AND creation_key = ?", pageID, key))
}

func (w workspaceWriter) InsertPassage(ctx context.Context, p biz.PagePassage) error {
	row, err := newPagePassage(p)
	if err != nil {
		return err
	}
	return w.tx.WithContext(ctx).Create(&row).Error
}

func (w workspaceWriter) CountPassages(ctx context.Context, pageID string, ofThreads bool) (int, error) {
	having := "item_id IS NOT NULL"
	if ofThreads {
		having = "comment_id IS NOT NULL"
	}
	var count int64
	err := w.tx.WithContext(ctx).Model(&pagePassage{}).Where("page_id = ?", pageID).Where(having).Count(&count).Error
	return int(count), err
}

// FollowedPassages implements biz.PageUpkeepRepo.
func (s *Store) FollowedPassages(ctx context.Context, pageID string) ([]biz.PagePassage, error) {
	return findPassages(s.db.WithContext(ctx).Where("page_id = ? AND num_nonnulls(comment_id, item_id) = 1", pageID))
}

// UpdatePassageTrace implements biz.PageUpkeepRepo. It locks one row at a time, so it cannot block a purge.
func (s *Store) UpdatePassageTrace(ctx context.Context, id string, former, next biz.PassageTrace) error {
	was, err := newPagePassage(biz.PagePassage{PassageTrace: former})
	if err != nil {
		return err
	}
	row, err := newPagePassage(biz.PagePassage{PassageTrace: next})
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&pagePassage{}).
		Where("id = ? AND anchors = ?::jsonb AND text = ? AND text_before = ? AND text_after = ? AND known_by_sides = ?", id, was.Anchors, was.Text, was.TextBefore, was.TextAfter, was.KnownBySides).
		UpdateColumns(map[string]any{"anchors": row.Anchors, "text": row.Text, "text_before": row.TextBefore, "text_after": row.TextAfter, "known_by_sides": row.KnownBySides}).Error
}

type pageMention struct {
	PageID          string
	ClientID, Clock int64
	UserID          string
}

// PageMentions implements biz.PageSettler.
func (w workspaceWriter) PageMentions(ctx context.Context, pageID string) ([]biz.PageMention, bool, error) {
	tx := w.tx.WithContext(ctx)
	var known []bool
	if err := tx.Table("page_texts").Where("page_id = ?", pageID).Pluck("mentions_known", &known).Error; err != nil {
		return nil, false, err
	}
	var rows []pageMention
	err := tx.Where("page_id = ?", pageID).Order("client_id, clock").Find(&rows).Error
	mentions := make([]biz.PageMention, len(rows))
	for i, row := range rows {
		mentions[i] = biz.PageMention{UserID: row.UserID, Client: uint64(row.ClientID), Clock: uint64(row.Clock)}
	}
	return mentions, len(known) == 1 && known[0], err
}

// ReplacePageMentions implements biz.PageSettler.
func (w workspaceWriter) ReplacePageMentions(ctx context.Context, pageID string, mentions []biz.PageMention) error {
	tx := w.tx.WithContext(ctx)
	if err := tx.Where("page_id = ?", pageID).Delete(&pageMention{}).Error; err != nil {
		return err
	}
	if len(mentions) > 0 {
		rows := make([]pageMention, len(mentions))
		for i, m := range mentions {
			rows[i] = pageMention{PageID: pageID, ClientID: int64(m.Client), Clock: int64(m.Clock), UserID: m.UserID}
		}
		// A statement has a limit of parameters.
		if err := tx.CreateInBatches(&rows, 1000).Error; err != nil {
			return err
		}
	}
	return tx.Exec("UPDATE page_texts SET mentions_known = true WHERE page_id = ?", pageID).Error
}

// PageClients implements biz.PageSettler.
func (w workspaceWriter) PageClients(ctx context.Context, pageID string, clients []uint64) (map[uint64]string, error) {
	return (&Store{db: w.tx}).PageClients(ctx, pageID, clients)
}
