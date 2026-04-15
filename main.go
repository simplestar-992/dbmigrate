package main

import (
	"database/sql"
	"flag"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

var dbPath, migrationPath, direction string

func main() {
	flag.StringVar(&dbPath, "db", "app.db", "Database file")
	flag.StringVar(&migrationPath, "migrations", "./migrations", "Migrations directory")
	flag.Parse()

	args := flag.Args()
	if len(args) > 0 {
		direction = args[0]
	} else {
		direction = "up"
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Error: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	if direction == "up" {
		runMigrations(db, "up")
	} else {
		runMigrations(db, "down")
	}
}

func runMigrations(db *sql.DB, dir string) {
	// Create migrations table
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS migrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		applied INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		fmt.Fprintf(os.Stderr, "❌ Migration table error: %v\n", err)
		os.Exit(1)
	}

	files, _ := filepath.Glob(filepath.Join(migrationPath, "*.sql"))
	for _, f := range files {
		name := filepath.Base(f)

		if dir == "up" && !strings.Contains(name, "_up.sql") {
			continue
		}
		if dir == "down" && !strings.Contains(name, "_down.sql") {
			continue
		}

		content, err := ioutil.ReadFile(f)
		if err != nil {
			continue
		}

		_, err = db.Exec(string(content))
		if err != nil {
			fmt.Printf("❌ %s: %v\n", name, err)
			continue
		}

		fmt.Printf("✅ %s\n", name)
	}
}
