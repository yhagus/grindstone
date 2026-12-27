package data

import (
	"context"

	"gorm.io/gorm"

	"grindstone/internal/biz"
)

// itemSnapshot is a snapshot that also reaches the work items.
type itemSnapshot struct {
	*Store
	biz.WorkItems
}

// itemWriter is a workspaceWriter that also reaches the work items.
type itemWriter struct {
	workspaceWriter
	biz.WorkItems
}

// withItemSnapshot is WithAccessSnapshot with the work items.
func (s *Store) withItemSnapshot(ctx context.Context, fn func(itemSnapshot) error) error {
	return s.WithAccessSnapshot(ctx, func(tx *gorm.DB, snapshot *Store) error { return fn(itemSnapshot{snapshot, s.itemsIn(tx)}) })
}

// withItemTransaction runs fn in a transaction with the work items.
func (s *Store) withItemTransaction(ctx context.Context, fn func(itemWriter) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(itemWriter{workspaceWriter{tx}, s.itemsIn(tx)}) })
}

func (s *Store) itemsIn(tx *gorm.DB) biz.WorkItems {
	if s.WorkItems == nil {
		return noWorkItems{}
	}
	return s.WorkItems(tx)
}

// noWorkItems stands for a product that stores no work items.
type noWorkItems struct{}

func (noWorkItems) CountItems(context.Context, string, []string) ([]biz.ItemCount, error) {
	return nil, nil
}

func (noWorkItems) ReplaceStatuses(context.Context, biz.StatusMapping) error { return nil }
