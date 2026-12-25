package workspaces

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	_ "modernc.org/sqlite"
)

func TestWorkspaceIDCarriesOwnerAndRejectsMalformedValues(t *testing.T) {
	id, err := NewWorkspaceID("owner / one")
	if err != nil {
		t.Fatalf("create workspace ID: %v", err)
	}
	ownerID, err := OwnerIDFromWorkspaceID(id)
	if err != nil {
		t.Fatalf("parse workspace owner: %v", err)
	}
	if ownerID != "owner / one" {
		t.Fatalf("owner ID = %q; want %q", ownerID, "owner / one")
	}

	for _, invalid := range []string{"", "old-id", "w1.not!base64.abc", "w1.b3duZXI."} {
		if _, err := OwnerIDFromWorkspaceID(invalid); err == nil {
			t.Errorf("OwnerIDFromWorkspaceID(%q) succeeded; want error", invalid)
		}
	}
}

func TestEnsureCollectionsIsIdempotent(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "tenant.db"))
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	defer func() { _ = db.Close() }()

	repository := NewRepository(db)
	for range 2 {
		if err := repository.EnsureCollections(); err != nil {
			t.Fatalf("ensure workspace collections: %v", err)
		}
	}
	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	for _, spec := range workspaceCollectionSpecs {
		if _, err := store.CollectionSchema(context.Background(), spec.Name); err != nil {
			t.Errorf("collection %q missing: %v", spec.Name, err)
		}
	}
}
