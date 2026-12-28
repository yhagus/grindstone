package data

import (
	"database/sql"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Store keeps business data in the relational database. Its SQL runs on
// PostgreSQL and MySQL alike; dialect.go holds what differs.
type Store struct{ db *gorm.DB }

// NewStore returns a store that announces each committed change through publisher, or nowhere
// when that is nil. Something that people see while it changes needs a publisher.
func NewStore(pool *sql.DB, publisher *Publisher) (*Store, error) {
	db, err := gorm.Open(dialect(&recordingPool{DB: pool, publisher: publisher}), &gorm.Config{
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
