package data

import (
	"database/sql"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"grindstone/internal/biz"
)

// Store keeps business data in the relational database. Its SQL runs on
// PostgreSQL and MySQL alike; dialect.go holds what differs.
type Store struct {
	db *gorm.DB
	// WorkItems reaches the stored work items inside tx, for a change that takes statuses
	// or a workflow away from them. Nil means that there are none.
	WorkItems func(tx *gorm.DB) biz.WorkItems
}

func NewStore(pool *sql.DB) (*Store, error) {
	db, err := gorm.Open(dialect(pool), &gorm.Config{
		DisableAutomaticPing: true,
		// Report unique violations as gorm.ErrDuplicatedKey on every database.
		TranslateError: true,
		Logger:         logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}
