package main

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	core "github.com/gatralaya/framework/internal/framework/core"
)

func TestRotateMasterKey(t *testing.T) {
	dir := t.TempDir()
	controlDB := filepath.Join(dir, "control.db")

	oldKey := make([]byte, 32)
	for i := range oldKey {
		oldKey[i] = byte(i + 1)
	}
	oldB64 := base64.StdEncoding.EncodeToString(oldKey)

	newKey := make([]byte, 32)
	for i := range newKey {
		newKey[i] = byte(32 - i)
	}
	newB64 := base64.StdEncoding.EncodeToString(newKey)

	// seed
	fdb, err := core.Open(controlDB)
	if err != nil {
		t.Fatal(err)
	}
	store := collectionstore.New(fdb.DB)
	if _, err := store.EnsureCollection(context.Background(), core.UserEncryptionKeySpec()); err != nil {
		t.Fatal(err)
	}
	userKey := make([]byte, 32)
	for i := range userKey {
		userKey[i] = byte(100 + i)
	}
	ct, _ := core.EncryptEnvelope(oldKey, userKey)
	if _, err := store.Insert(context.Background(), core.UserEncryptionKeysCollection, collectionstore.Document{
		ID: "u1", Payload: ct, ContentType: "application/octet-stream",
		Metadata: map[string]any{"user_id": "u1"},
	}); err != nil {
		t.Fatal(err)
	}
	_ = fdb.Close()

	// dry-run should not change
	if err := run(oldB64, newB64, controlDB, true, ""); err != nil {
		t.Fatalf("dry-run: %v", err)
	}
	// verify still old key
	verifyDB(t, controlDB, oldB64, true)
	verifyDB(t, controlDB, newB64, false)

	// real rotation
	if err := run(oldB64, newB64, controlDB, false, ""); err != nil {
		t.Fatalf("rotate: %v", err)
	}
	verifyDB(t, controlDB, newB64, true)
	verifyDB(t, controlDB, oldB64, false)

	// invalid old key fails
	badOld := base64.StdEncoding.EncodeToString(make([]byte, 32))
	if err := run(badOld, newB64, controlDB, false, ""); err == nil {
		t.Fatal("expected error with bad old key")
	}
	_ = os.Remove
}

func verifyDB(t *testing.T, path, keyB64 string, expectOK bool) {
	t.Helper()
	fdb, err := core.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fdb.Close() }()
	master, _ := base64.StdEncoding.DecodeString(keyB64)
	store := collectionstore.New(fdb.DB)
	res, err := store.Search(context.Background(), core.UserEncryptionKeysCollection, collectionstore.SearchOptions{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res.Documents {
		_, err := core.DecryptEnvelope(master, r.Payload)
		ok := err == nil
		if ok != expectOK {
			t.Fatalf("record %s: decrypt ok=%v want %v (%v)", r.ID, ok, expectOK, err)
		}
	}
}
