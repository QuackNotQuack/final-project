package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

// schema defines the SQLite objects required for the app
const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id      INTEGER PRIMARY KEY AUTOINCREMENT,
    date    CHAR(8)        NOT NULL DEFAULT '',
    title   VARCHAR(255)   NOT NULL DEFAULT '',
    comment TEXT           NOT NULL DEFAULT '',
    repeat  VARCHAR(128)   NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler(date);
`

// Init opens (and creates if absent) the SQLite DB at dbFile
// Installs the schema on the first run
func Init(dbFile string) error {
	install := false
	if _, err := os.Stat(dbFile); err != nil {
		install = true
	}

	d, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return err
	}
	if err := d.Ping(); err != nil {
		_ = d.Close()
		return err
	}

	if install {
		if _, err := d.Exec(schema); err != nil {
			_ = d.Close()
			return err
		}
	}

	DB = d
	return nil
}

func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
