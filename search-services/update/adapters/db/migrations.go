package db

import (
	"embed"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func (db *DB) Migrate(dbAddress string) error {
	files, err := iofs.New(migrationFiles, "migrations")
	if err != nil {
		return err
	}

	m, err := migrate.NewWithSourceInstance("iofs", files, dbAddress)
	if err != nil {
		return err
	}
	defer func() {
		srcErr, dbErr := m.Close()
		if srcErr != nil {
			db.log.Error("failed to close migration source", "error", srcErr)
		}
		if dbErr != nil {
			db.log.Error("failed to close migration source", "error", dbErr)
		}
	}()

	err = m.Up()

	if err != nil && err != migrate.ErrNoChange {
		db.log.Error("migration failed", "error", err)
		return err
	}

	return nil
}
