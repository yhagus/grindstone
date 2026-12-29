package data

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"grindstone/internal/biz"
)

type userPreference struct {
	UserID          string `gorm:"primaryKey"`
	biz.Preferences `gorm:"embedded"`
}

func (s *Store) Preferences(ctx context.Context, userID string) (biz.Preferences, error) {
	row := userPreference{Preferences: biz.DefaultPreferences()}
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Limit(1).Find(&row).Error
	return row.Preferences, err
}

func (w workspaceWriter) Preferences(ctx context.Context, userID string) (biz.Preferences, error) {
	return (&Store{db: w.tx}).Preferences(ctx, userID)
}

func (s *Store) ChangePreferences(ctx context.Context, userID string, change func(*biz.Preferences)) (biz.Preferences, error) {
	row := userPreference{UserID: userID, Preferences: biz.DefaultPreferences()}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lockOrCreate(tx, &row); err != nil {
			return err
		}
		change(&row.Preferences)
		return tx.Select("*").Updates(&row).Error
	})
	if goneMeanwhile(err) {
		return biz.Preferences{}, biz.Unauthenticated
	}
	return row.Preferences, err
}

// lockOrCreate locks the row with the primary key of row until tx ends and
// loads it into row, which it stores first when there is none. Of two
// transactions that find none, the second waits here for the first.
func lockOrCreate(tx *gorm.DB, row any) error {
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(row).Error; err != nil {
		return err
	}
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(row).Error
}

// goneMeanwhile reports whether a change after lockOrCreate failed because what
// the row belongs to was deleted, before or after the row was found.
func goneMeanwhile(err error) bool {
	return errors.Is(err, gorm.ErrForeignKeyViolated) || errors.Is(err, gorm.ErrRecordNotFound)
}

func (w accountWriter) ChosenLanguage(ctx context.Context, userID string) (biz.Language, error) {
	p, err := (&Store{db: w.tx}).Preferences(ctx, userID)
	return p.Language, err
}
