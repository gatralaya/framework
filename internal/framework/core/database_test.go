// Package framework — tes lifecycle dan koneksi SQLite.
package framework

import (
	"path/filepath"
	"testing"
)

func TestOpenKeepsForeignKeysOnRecycledConnections(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "foreign-keys.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.Exec(`
		CREATE TABLE parent (id TEXT PRIMARY KEY);
		CREATE TABLE child (
			id TEXT PRIMARY KEY,
			parent_id TEXT NOT NULL,
			FOREIGN KEY(parent_id) REFERENCES parent(id)
		);
	`); err != nil {
		t.Fatal(err)
	}

	db.SetMaxIdleConns(0)
	db.SetConnMaxLifetime(0)
	if _, err := db.Exec(`INSERT INTO child(id, parent_id) VALUES ('child-1', 'missing')`); err == nil {
		t.Fatal("foreign-key violation harus ditolak")
	}

	var enabled int
	if err := db.QueryRow(`PRAGMA foreign_keys`).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 {
		t.Fatalf("PRAGMA foreign_keys = %d, want 1", enabled)
	}
}

func TestOpenInMemoryUsesOneConnection(t *testing.T) {
	db, err := Open(":memory:?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if db.DB.Stats().MaxOpenConnections != 1 {
		t.Fatalf("max open = %d, want 1", db.DB.Stats().MaxOpenConnections)
	}
	var enabled int
	if err := db.QueryRow(`PRAGMA foreign_keys`).Scan(&enabled); err != nil {
		t.Fatal(err)
	}
	if enabled != 1 {
		t.Fatalf("PRAGMA foreign_keys = %d, want 1", enabled)
	}
}
