package framework

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

func TestTenantDatabasePayloadEncryptionIsolatesUsers(t *testing.T) {
	master := make([]byte, 32)
	for i := range master {
		master[i] = byte(i + 1)
	}
	t.Setenv("GATRA_USER_DB_MASTER_KEY", base64.StdEncoding.EncodeToString(master))

	root := t.TempDir()
	controlPath := filepath.Join(root, "control.db")
	resolver := NewTenantDatabaseResolver(controlPath, filepath.Join(root, "users"))

	handleA, err := resolver.Open("user-a")
	if err != nil {
		t.Fatal(err)
	}
	handleB, err := resolver.Open("user-b")
	if err != nil {
		handleA.Release()
		t.Fatal(err)
	}

	ctx := context.Background()
	spec := collectionstore.CollectionSpec{
		Name:      "private_docs",
		Fields:    []collectionstore.Field{{Key: "title", Type: collectionstore.FieldText, Required: true, Indexed: true}},
		Encrypted: true,
	}
	if _, err := handleA.Store.EnsureCollection(ctx, spec); err != nil {
		handleA.Release()
		handleB.Release()
		t.Fatal(err)
	}
	if _, err := handleB.Store.EnsureCollection(ctx, spec); err != nil {
		handleA.Release()
		handleB.Release()
		t.Fatal(err)
	}

	id, err := handleA.Store.Insert(ctx, "private_docs", collectionstore.Document{
		Payload:     []byte("secret-a"),
		ContentType: "text/plain",
		Metadata:    map[string]any{"title": "a"},
	})
	if err != nil {
		handleA.Release()
		handleB.Release()
		t.Fatal(err)
	}

	rec, err := handleA.Store.Get(ctx, "private_docs", id)
	if err != nil || string(rec.Payload) != "secret-a" {
		handleA.Release()
		handleB.Release()
		t.Fatalf("user A read failed: %v %s", err, rec.Payload)
	}

	if _, err := handleB.Store.Get(ctx, "private_docs", id); err == nil {
		t.Fatal("user B should not read user A payload")
	}

	row := handleA.DB.QueryRowContext(ctx, "SELECT payload FROM private_docs WHERE id = ?", id)
	var raw []byte
	if err := row.Scan(&raw); err != nil {
		handleA.Release()
		handleB.Release()
		t.Fatal(err)
	}
	if string(raw) == "secret-a" {
		handleA.Release()
		handleB.Release()
		t.Fatal("payload is not encrypted at rest")
	}

	results, err := handleA.Store.Search(ctx, "private_docs", collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{{Field: "title", Op: collectionstore.OpEqual, Value: "a"}},
	})
	if err != nil || len(results.Documents) != 1 {
		handleA.Release()
		handleB.Release()
		t.Fatalf("metadata search failed: %v", err)
	}

	handleA.Release()
	handleB.Release()
	if err := resolver.Close(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestTenantDatabaseEncryptionDisabledWithoutMasterKey(t *testing.T) {
	_ = os.Unsetenv("GATRA_USER_DB_MASTER_KEY")
	root := t.TempDir()
	resolver := NewTenantDatabaseResolver(filepath.Join(root, "control.db"), filepath.Join(root, "users"))
	handle, err := resolver.Open("user-a")
	if err != nil {
		t.Fatal(err)
	}
	if handle.Store == nil {
		handle.Release()
		t.Fatal("store should be available even without encryption")
	}
	handle.Release()
	if err := resolver.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestTenantDatabaseInvalidMasterKeyRejected(t *testing.T) {
	t.Setenv("GATRA_USER_DB_MASTER_KEY", "not-base64")
	root := t.TempDir()
	resolver := NewTenantDatabaseResolver(filepath.Join(root, "control.db"), filepath.Join(root, "users"))
	if _, err := resolver.Open("user-a"); err == nil {
		_ = resolver.Close(context.Background())
		t.Fatal("expected error for invalid master key")
	}
	_ = resolver.Close(context.Background())
}
