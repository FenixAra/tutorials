package store

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Note struct {
	ID   uint   `json:"id"`
	Text string `json:"text"`
}

// Open connects to Postgres and creates the notes table if needed.
func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, db.AutoMigrate(&Note{})
}
