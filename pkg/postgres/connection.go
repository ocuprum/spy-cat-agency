package postgres

import (
	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/ocuprum/spy-cat-agency/migrations"
)

func NewConnection(dsn string) (*gorm.DB, error) {
	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	db, err := conn.DB()
	if err != nil {
		return nil, err
	}

	if _, err := goose.EnsureDBVersion(db); err != nil {
		return nil, err
	}

	goose.SetBaseFS(migrations.Migrations)

	if err := goose.Up(db, ".", goose.WithAllowMissing()); err != nil {
		return nil, err
	}

	return conn, nil
}
