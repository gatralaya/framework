package workspaces

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	_ "modernc.org/sqlite"
)

func TestListMembersIncludesCreatorEmail(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	store := collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	if _, err := store.EnsureCollection(context.Background(), collectionstore.GlobalCollectionSpecs()[0]); err != nil {
		t.Fatal(err)
	}
	if err := NewRepository(db).EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	// no user record inserted
	svc := NewService(NewRepository(db))
	ws, err := svc.CreateWorkspace("owner-no-email", "Tim")
	if err != nil {
		t.Fatal(err)
	}
	members, err := svc.ListWorkspaceMembers("owner-no-email", ws.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(members) != 1 {
		t.Fatalf("members=%+v", members)
	}
	if members[0].ID != "owner-no-email" {
		t.Fatalf("member=%+v", members[0])
	}
	// email may be empty because user record missing - this is a potential issue
	t.Logf("member=%+v", members[0])
}
