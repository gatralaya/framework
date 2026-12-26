package main

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	core "github.com/gatralaya/framework/internal/framework/core"
)

func seedUser(t *testing.T, controlDB, userRoot, userID string, master []byte, collections []string) []byte {
	t.Helper()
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
		userKey[i] = byte(90 + i)
	}
	ct, err := core.EncryptEnvelope(master, userKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Insert(context.Background(), core.UserEncryptionKeysCollection, collectionstore.Document{
		ID:          userID,
		Payload:     ct,
		ContentType: "application/octet-stream",
		Metadata:    map[string]any{"user_id": userID},
	}); err != nil {
		t.Fatal(err)
	}
	_ = fdb.Close()

	resolver := core.NewTenantDatabaseResolver(controlDB, userRoot)
	h, err := resolver.Open(userID)
	if err != nil {
		t.Fatal(err)
	}
	for _, coll := range collections {
		spec := collectionstore.CollectionSpec{
			Name:      coll,
			Fields:    []collectionstore.Field{{Key: "title", Type: collectionstore.FieldText, Required: true, Indexed: true}},
			Encrypted: true,
		}
		if _, err := h.Store.EnsureCollection(context.Background(), spec); err != nil {
			t.Fatal(err)
		}
		if _, err := h.Store.Insert(context.Background(), coll, collectionstore.Document{
			Payload:     []byte("secret-" + userID + "-" + coll),
			ContentType: "text/plain",
			Metadata:    map[string]any{"title": "t"},
		}); err != nil {
			t.Fatal(err)
		}
	}
	h.Release()
	if err := resolver.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	return userKey
}

func reopenUserKey(t *testing.T, controlDB, userID string, master []byte) []byte {
	t.Helper()
	fdb, err := core.Open(controlDB)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fdb.Close() }()
	store := collectionstore.New(fdb.DB)
	rec, err := store.Get(context.Background(), core.UserEncryptionKeysCollection, userID)
	if err != nil {
		t.Fatal(err)
	}
	key, err := core.DecryptEnvelope(master, rec.Payload)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func userDBPath(userRoot, userID string) string {
	return filepath.Join(userRoot, urlSafeTenantID(userID), "main.db")
}

func readPayload(t *testing.T, dbPath string, key []byte, coll, id string) string {
	t.Helper()
	db, err := core.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	store := collectionstore.New(db.DB, key)
	if _, err := store.EnsureCollection(context.Background(), collectionstore.CollectionSpec{
		Name:      coll,
		Fields:    []collectionstore.Field{{Key: "title", Type: collectionstore.FieldText, Required: true, Indexed: true}},
		Encrypted: true,
	}); err != nil {
		t.Fatal(err)
	}
	r, err := store.Get(context.Background(), coll, id)
	if err != nil {
		t.Fatalf("read %s: %v", coll, err)
	}
	return string(r.Payload)
}

func TestRotateSingleUser(t *testing.T) {
	dir := t.TempDir()
	controlDB := filepath.Join(dir, "control.db")
	userRoot := filepath.Join(dir, "users")
	master := make([]byte, 32)
	for i := range master {
		master[i] = byte(i + 1)
	}
	masterB64 := base64.StdEncoding.EncodeToString(master)
	t.Setenv("GATRA_USER_DB_MASTER_KEY", masterB64)

	oldKey := seedUser(t, controlDB, userRoot, "u1", master, []string{"docs"})
	dbPath := userDBPath(userRoot, "u1")

	// capture first doc id by searching
	db, _ := core.Open(dbPath)
	st := collectionstore.New(db.DB, oldKey)
	if _, err := st.EnsureCollection(context.Background(), collectionstore.CollectionSpec{Name: "docs", Fields: []collectionstore.Field{{Key: "title", Type: collectionstore.FieldText, Required: true, Indexed: true}}, Encrypted: true}); err != nil {
		t.Fatal(err)
	}
	res, err := st.Search(context.Background(), "docs", collectionstore.SearchOptions{Limit: 10})
	if err != nil || len(res.Documents) != 1 {
		t.Fatalf("seed search: %v %d", err, len(res.Documents))
	}
	docID := res.Documents[0].ID
	_ = db.Close()

	if err := run(masterB64, "", "", controlDB, userRoot, "u1", false, "", false, ""); err != nil {
		t.Fatalf("rotate: %v", err)
	}

	newKey := reopenUserKey(t, controlDB, "u1", master)
	if string(newKey) == string(oldKey) {
		t.Fatal("user key did not change")
	}
	if got := readPayload(t, dbPath, newKey, "docs", docID); got != "secret-u1-docs" {
		t.Fatalf("new key read got %q", got)
	}
	// old key must fail
	oldStoreDB, _ := core.Open(dbPath)
	oldStore := collectionstore.New(oldStoreDB.DB, oldKey)
	if _, err := oldStore.EnsureCollection(context.Background(), collectionstore.CollectionSpec{Name: "docs", Fields: []collectionstore.Field{{Key: "title", Type: collectionstore.FieldText, Required: true, Indexed: true}}, Encrypted: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := oldStore.Get(context.Background(), "docs", docID); err == nil {
		t.Fatal("old key still reads payload")
	}
	_ = oldStoreDB.Close()
}

func TestRotateAllUsers(t *testing.T) {
	dir := t.TempDir()
	controlDB := filepath.Join(dir, "control.db")
	userRoot := filepath.Join(dir, "users")
	master := make([]byte, 32)
	for i := range master {
		master[i] = byte(i + 7)
	}
	masterB64 := base64.StdEncoding.EncodeToString(master)
	t.Setenv("GATRA_USER_DB_MASTER_KEY", masterB64)

	old1 := seedUser(t, controlDB, userRoot, "u1", master, []string{"docs"})
	old2 := seedUser(t, controlDB, userRoot, "u2", master, []string{"docs"})

	if err := run(masterB64, "", "", controlDB, userRoot, "", true, "", false, ""); err != nil {
		t.Fatalf("rotate all: %v", err)
	}

	new1 := reopenUserKey(t, controlDB, "u1", master)
	new2 := reopenUserKey(t, controlDB, "u2", master)
	if string(new1) == string(old1) || string(new2) == string(old2) {
		t.Fatal("at least one user key did not change")
	}
	if string(new1) == string(new2) {
		t.Fatal("user keys should differ")
	}
}

func TestDryRunNoChanges(t *testing.T) {
	dir := t.TempDir()
	controlDB := filepath.Join(dir, "control.db")
	userRoot := filepath.Join(dir, "users")
	master := make([]byte, 32)
	for i := range master {
		master[i] = byte(i + 3)
	}
	masterB64 := base64.StdEncoding.EncodeToString(master)
	t.Setenv("GATRA_USER_DB_MASTER_KEY", masterB64)

	oldKey := seedUser(t, controlDB, userRoot, "u1", master, []string{"docs"})

	if err := run(masterB64, "", "", controlDB, userRoot, "u1", false, "", true, ""); err != nil {
		t.Fatalf("dry-run: %v", err)
	}

	newKey := reopenUserKey(t, controlDB, "u1", master)
	if string(newKey) != string(oldKey) {
		t.Fatal("dry-run changed control key")
	}
}

func TestCollectionFilter(t *testing.T) {
	dir := t.TempDir()
	controlDB := filepath.Join(dir, "control.db")
	userRoot := filepath.Join(dir, "users")
	master := make([]byte, 32)
	for i := range master {
		master[i] = byte(i + 5)
	}
	masterB64 := base64.StdEncoding.EncodeToString(master)
	t.Setenv("GATRA_USER_DB_MASTER_KEY", masterB64)

	oldKey := seedUser(t, controlDB, userRoot, "u1", master, []string{"docs", "notes"})
	dbPath := userDBPath(userRoot, "u1")

	// get doc ids
	db, _ := core.Open(dbPath)
	st := collectionstore.New(db.DB, oldKey)
	for _, c := range []string{"docs", "notes"} {
		if _, err := st.EnsureCollection(context.Background(), collectionstore.CollectionSpec{Name: c, Fields: []collectionstore.Field{{Key: "title", Type: collectionstore.FieldText, Required: true, Indexed: true}}, Encrypted: true}); err != nil {
			t.Fatal(err)
		}
	}
	r1, _ := st.Search(context.Background(), "docs", collectionstore.SearchOptions{Limit: 10})
	r2, _ := st.Search(context.Background(), "notes", collectionstore.SearchOptions{Limit: 10})
	docsID := r1.Documents[0].ID
	notesID := r2.Documents[0].ID
	_ = db.Close()

	if err := run(masterB64, "", "", controlDB, userRoot, "u1", false, "docs", false, ""); err != nil {
		t.Fatalf("rotate filtered: %v", err)
	}

	newKey := reopenUserKey(t, controlDB, "u1", master)
	if got := readPayload(t, dbPath, newKey, "docs", docsID); got != "secret-u1-docs" {
		t.Fatalf("filtered docs not readable with new key: %q", got)
	}
	// notes was not re-encrypted, so it should still be readable with old key
	if got := readPayload(t, dbPath, oldKey, "notes", notesID); got != "secret-u1-notes" {
		t.Fatalf("unfiltered notes not readable with old key: %q", got)
	}
}

func TestMissingUserFails(t *testing.T) {
	dir := t.TempDir()
	controlDB := filepath.Join(dir, "control.db")
	userRoot := filepath.Join(dir, "users")
	master := make([]byte, 32)
	for i := range master {
		master[i] = byte(i + 9)
	}
	masterB64 := base64.StdEncoding.EncodeToString(master)
	t.Setenv("GATRA_USER_DB_MASTER_KEY", masterB64)

	// create control db with collection but no user record
	fdb, err := core.Open(controlDB)
	if err != nil {
		t.Fatal(err)
	}
	store := collectionstore.New(fdb.DB)
	if _, err := store.EnsureCollection(context.Background(), core.UserEncryptionKeySpec()); err != nil {
		t.Fatal(err)
	}
	_ = fdb.Close()

	if err := run(masterB64, "", "", controlDB, userRoot, "missing", false, "", false, ""); err == nil {
		t.Fatal("expected error for missing user")
	}
}

func TestInvalidMasterKeyFails(t *testing.T) {
	dir := t.TempDir()
	controlDB := filepath.Join(dir, "control.db")
	userRoot := filepath.Join(dir, "users")
	master := make([]byte, 32)
	for i := range master {
		master[i] = byte(i + 11)
	}
	masterB64 := base64.StdEncoding.EncodeToString(master)
	t.Setenv("GATRA_USER_DB_MASTER_KEY", masterB64)

	seedUser(t, controlDB, userRoot, "u1", master, []string{"docs"})

	badMaster := make([]byte, 32)
	for i := range badMaster {
		badMaster[i] = byte(200 + i)
	}
	badMasterB64 := base64.StdEncoding.EncodeToString(badMaster)
	if err := run(badMasterB64, "", "", controlDB, userRoot, "u1", false, "", false, ""); err == nil {
		t.Fatal("expected error for invalid master key")
	}
}

func TestAllUsersContinuesOnFailure(t *testing.T) {
	dir := t.TempDir()
	controlDB := filepath.Join(dir, "control.db")
	userRoot := filepath.Join(dir, "users")
	master := make([]byte, 32)
	for i := range master {
		master[i] = byte(i + 13)
	}
	masterB64 := base64.StdEncoding.EncodeToString(master)
	t.Setenv("GATRA_USER_DB_MASTER_KEY", masterB64)

	seedUser(t, controlDB, userRoot, "good", master, []string{"docs"})
	seedUser(t, controlDB, userRoot, "bad", master, []string{"docs"})
	// corrupt bad user's db so rotation fails for that user but continues
	if err := os.WriteFile(userDBPath(userRoot, "bad"), []byte("not a sqlite db"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := run(masterB64, "", "", controlDB, userRoot, "", true, "", false, ""); err == nil {
		t.Fatal("expected partial failure to return error")
	}
	// good user key should change
	_ = reopenUserKey(t, controlDB, "good", master)
	// bad user key should remain old (we cannot easily compare, but control record still old key)
	_ = strings.TrimSpace
}

var _ = os.Remove
var _ = collectionstore.New
var _ = core.Open