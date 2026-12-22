package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	dsn := os.Getenv("MIGRATION_DATABASE_URL")
	if dsn == "" {
		dsn = os.Getenv("DATABASE_URL")
	}
	if dsn == "" {
		logger.Error("MIGRATION_DATABASE_URL or DATABASE_URL is required")
		os.Exit(1)
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	migrationsDir := os.Getenv("MIGRATIONS_DIR")
	if migrationsDir == "" {
		migrationsDir = "db/migrations"
	}
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
	if err != nil || len(files) == 0 {
		logger.Error("no migration files found", "dir", migrationsDir)
		os.Exit(1)
	}
	sort.Strings(files)

	for _, f := range files {
		sqlBytes, err := os.ReadFile(f)
		if err != nil {
			logger.Error("failed to read migration", "file", f, "error", err)
			os.Exit(1)
		}
		if _, err := conn.Exec(ctx, string(sqlBytes)); err != nil {
			logger.Error("failed to execute migration", "file", f, "error", err)
			os.Exit(1)
		}
		logger.Info("applied migration", "file", filepath.Base(f))
	}

	appUser := os.Getenv("APP_DB_USER")
	appPass := os.Getenv("APP_DB_PASSWORD")
	if appUser != "" && appPass != "" {
		_, err := conn.Exec(ctx, fmt.Sprintf(`
			DO $$
			BEGIN
				IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '%s') THEN
					CREATE ROLE %s LOGIN PASSWORD '%s';
				ELSE
					ALTER ROLE %s WITH PASSWORD '%s';
				END IF;
			END $$;
			GRANT CONNECT ON DATABASE vegham TO %s;
			GRANT USAGE ON SCHEMA public TO %s;
			GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO %s;
			GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO %s;
		`, appUser, appUser, appPass, appUser, appPass, appUser, appUser, appUser, appUser))
		if err != nil {
			logger.Warn("could not configure app db role (may already exist or non-superuser)", "error", err)
		} else {
			logger.Info("configured least-privilege app db role", "role", appUser)
		}
	}
}
