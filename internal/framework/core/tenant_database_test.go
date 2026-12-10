// Package framework — tes resolver database tenant.
package framework

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/oklog/ulid/v2"
)

func TestTenantDatabaseResolverIsolatesUsers(t *testing.T) {
	root := t.TempDir()
	resolver := NewTenantDatabaseResolver("/tmp/control.db", root)

	userA, err := resolver.Open("user-a")
	if err != nil {
		t.Fatalf("buka database user-a: %v", err)
	}

	userB, err := resolver.Open("user-b")
	if err != nil {
		t.Fatalf("buka database user-b: %v", err)
	}
	defer userA.Release()
	defer userB.Release()
	t.Cleanup(func() { _ = resolver.Close(t.Context()) })

	if userA == userB {
		t.Fatal("user berbeda tidak boleh memakai koneksi database yang sama")
	}
	if _, err := userA.Exec(`CREATE TABLE workspaces (id TEXT PRIMARY KEY, name TEXT NOT NULL); INSERT INTO workspaces(id,name) VALUES ('a','A')`); err != nil {
		t.Fatalf("buat workspace user-a: %v", err)
	}
	var count int
	if err := userB.QueryRow(`SELECT COUNT(*) FROM sqlite_schema WHERE name='workspaces'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("schema user-a bocor ke database user-b")
	}

	matches, err := filepath.Glob(filepath.Join(root, "*", "main.db"))
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 2 {
		t.Fatalf("jumlah database user = %d, want 2", len(matches))
	}
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
}

func TestNewULIDUsesSortableSafeIdentifier(t *testing.T) {
	first, err := NewULID()
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewULID()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 26 || len(second) != 26 {
		t.Fatalf("panjang ULID = %d dan %d", len(first), len(second))
	}
	if _, err := ulid.Parse(first); err != nil {
		t.Fatalf("ULID pertama tidak valid: %v", err)
	}
	if _, err := ulid.Parse(second); err != nil {
		t.Fatalf("ULID kedua tidak valid: %v", err)
	}
	if first == second {
		t.Fatal("dua ULID baru tidak boleh sama")
	}
}
