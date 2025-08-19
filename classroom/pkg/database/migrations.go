package database

import (
	"github.com/golang-migrate/migrate/v4"

	// Importing PostgreSQL driver for use with golang-migrate
	_ "github.com/golang-migrate/migrate/v4/database/postgres"

	// Importing file source for migrations
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func RunMigrations(connString string) error {
	m, err := migrate.New("file://internal/db/migrations", connString)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}
	return nil
}
