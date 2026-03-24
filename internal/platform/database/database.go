package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/skooleasy/skooleasy-backend/internal/config"
)

type DB struct {
	conn *sql.DB
}

func New(ctx context.Context, cfg config.DatabaseConfig) (*DB, error) {
	if cfg.URL == "" {
		log.Printf("database disabled: DATABASE_URL is not set")
		return &DB{}, nil
	}

	conn, err := sql.Open("pgx", cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := conn.PingContext(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	client := &DB{conn: conn}

	if cfg.AutoMigrate {
		if err := client.RunMigrations(ctx, cfg.MigrationsPath); err != nil {
			_ = conn.Close()
			return nil, err
		}
	}

	return client, nil
}

func (db *DB) Close(ctx context.Context) error {
	if db == nil || db.conn == nil {
		return nil
	}

	done := make(chan error, 1)
	go func() {
		done <- db.conn.Close()
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (db *DB) RunMigrations(ctx context.Context, migrationsPath string) error {
	if db == nil || db.conn == nil {
		return nil
	}

	files, err := os.ReadDir(migrationsPath)
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}

	filenames := make([]string, 0, len(files))
	for _, file := range files {
		if file.IsDir() || !strings.HasSuffix(file.Name(), ".sql") {
			continue
		}

		filenames = append(filenames, file.Name())
	}

	sort.Strings(filenames)

	for _, name := range filenames {
		content, err := os.ReadFile(filepath.Join(migrationsPath, name))
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}

		statement := strings.TrimSpace(string(content))
		if statement == "" {
			continue
		}

		if _, err := db.conn.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
	}

	return nil
}

func (db *DB) Conn() (*sql.DB, error) {
	if db == nil || db.conn == nil {
		return nil, errors.New("database connection is not initialized")
	}

	return db.conn, nil
}
