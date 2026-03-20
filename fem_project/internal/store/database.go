package store

import (
	"database/sql"
	"fmt"
	"io/fs"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib" // Import the pgx driver for PostgreSQL
	"github.com/pressly/goose/v3"
)

func Open(logger *log.Logger) (*sql.DB, error) {
	db, err := sql.Open(
		"pgx",
		"host=localhost user=postgres password=postgres dbname=postgres port=5432 sslmode=disable",
	)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	logger.Println("Successfully connected to the database")

	return db, nil
}

func MigrateFS(db *sql.DB, migrationsFS fs.FS, dir string) error {
	goose.SetBaseFS(migrationsFS)
	defer func() {
		goose.SetBaseFS(nil) // Reset the base FS after migration
	}()

	return Migrate(db, dir)
}

func Migrate(db *sql.DB, dir string) error {
	err := goose.SetDialect("postgres")
	if err != nil {
		return fmt.Errorf("failed to set goose dialect: %w", err)
	}

	// The line below doesn't have a := because we're not declaring a new variable; instead, we're calling the goose.Up function and checking for an error. The goose.Up function returns an error, which we assign to the existing variable 'err' that was declared in the previous line. Using := would attempt to declare a new variable 'err', which would lead to a compilation error since 'err' is already declared in the current scope.
	err = goose.Up(db, dir)
	if err != nil {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}

	fmt.Println("Database migrations applied successfully")
	return nil
}
