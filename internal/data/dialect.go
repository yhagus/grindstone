package data

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// dialect lets GORM write PostgreSQL through pool.
func dialect(pool gorm.ConnPool) gorm.Dialector {
	return postgres.New(postgres.Config{Conn: pool})
}
