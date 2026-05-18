package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

// Init initialises (or opens) the SQLite database and creates all tables.
func Init() (*sql.DB, error) {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/app.db"
	}

	// Ensure the data directory exists
	if err := os.MkdirAll("./data", os.ModePerm); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Ping to confirm connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Connection pool settings for SQLite
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := createTables(db); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	DB = db
	log.Println("✅ Database initialised:", dbPath)
	return db, nil
}

func createTables(db *sql.DB) error {
	queries := []string{
		// ── Images table ────────────────────────────────────────────────────────────
		`CREATE TABLE IF NOT EXISTS images (
			id          TEXT NOT NULL,
			type        TEXT NOT NULL,
			url         TEXT NOT NULL,
			file_name   TEXT NOT NULL,
			file_size   INTEGER DEFAULT 0,
			mime_type   TEXT NOT NULL,
			width       INTEGER DEFAULT 0,
			height      INTEGER DEFAULT 0,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (id, type)
		);`,

		// ── Videos table ────────────────────────────────────────────────────────────
		`CREATE TABLE IF NOT EXISTS videos (
			id           TEXT PRIMARY KEY,
			url          TEXT NOT NULL,
			title        TEXT DEFAULT '',
			description  TEXT DEFAULT '',
			platform     TEXT DEFAULT '',
			quality      TEXT DEFAULT 'best',
			format       TEXT DEFAULT 'mp4',
			file_name    TEXT DEFAULT '',
			file_size    INTEGER DEFAULT 0,
			duration     INTEGER DEFAULT 0,
			thumbnail    TEXT DEFAULT '',
			download_url TEXT DEFAULT '',
			status       TEXT DEFAULT 'pending',
			error_msg    TEXT DEFAULT '',
			created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at   DATETIME DEFAULT CURRENT_TIMESTAMP
		);`,

		// Index for faster status lookups
		`CREATE INDEX IF NOT EXISTS idx_videos_status ON videos(status);`,
		`CREATE INDEX IF NOT EXISTS idx_videos_platform ON videos(platform);`,
	}

	for _, q := range queries {
		if _, err := db.Exec(q); err != nil {
			return fmt.Errorf("migration failed: %w\nQuery: %s", err, q)
		}
	}

	log.Println("✅ Database tables ready")
	return nil
}
