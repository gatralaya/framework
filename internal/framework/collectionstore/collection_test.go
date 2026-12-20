// Package collectionstore — tes POC document store berbasis SQLite.
package collectionstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func testStore(t *testing.T) *Store {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "collection.db"))
	if err != nil {
		t.Fatalf("buka SQLite: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		EvictSchemaCache(db)
	})
	return New(db)
}

func customerSpec() CollectionSpec {
	return CollectionSpec{
		Name: "customer-records",
		Fields: []Field{
			{Key: "external_id", Type: FieldText, Required: true, Indexed: true},
			{Key: "score", Type: FieldNumber, Indexed: true},
			{Key: "active", Type: FieldBoolean},
			{Key: "updated_on", Type: FieldDatetime, Indexed: true},
		},
		Indexes: []IndexSpec{{Fields: []string{"external_id", "score"}, Unique: true}},
	}
}

func TestCreateSchemaInsertGetSearchAndUpdate(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := customerSpec()

	collection, err := store.CreateCollection(ctx, spec)
	if err != nil {
		t.Fatalf("CreateCollection: %v", err)
	}
	if collection.Name != spec.Name || len(collection.Fields) != 4 {
		t.Fatalf("koleksi = %+v", collection)
	}

	_, err = store.CreateCollection(ctx, spec)
	if !errors.Is(err, ErrCollectionExists) {
		t.Fatalf("duplikasi collection error = %v", err)
	}

	now := time.Now().UTC().Truncate(time.Millisecond)
	id, err := store.Insert(ctx, spec.Name, Document{
		Payload:     []byte(`{"name":"Alya"}`),
		ContentType: "application/json",
		Metadata: map[string]any{
			"external_id": "cust-42",
			"score":       8.5,
			"active":      true,
			"updated_on":  now,
		},
	})
	if err != nil {
		t.Fatalf("Insert: %v", err)
	}

	got, err := store.Get(ctx, spec.Name, id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ContentType != "application/json" || string(got.Payload) != `{"name":"Alya"}` {
		t.Fatalf("record salah: %+v", got)
	}
	if got.Metadata["external_id"] != "cust-42" || got.Metadata["score"] != 8.5 || got.Metadata["active"] != true {
		t.Fatalf("metadata salah: %+v", got.Metadata)
	}

	result, err := store.Search(ctx, spec.Name, SearchOptions{
		Filters: []Filter{{Field: "score", Op: OpGreaterEq, Value: 8.0}},
		SortBy:  "updated_on",
		Desc:    true,
		Limit:   10,
	})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(result.Documents) != 1 || result.Documents[0].ID != id {
		t.Fatalf("hasil search = %+v", result)
	}

	title := "application/octet-stream"
	if err := store.Update(ctx, spec.Name, id, DocumentPatch{
		ContentType: &title,
		Metadata:    map[string]any{"score": 9.25, "active": nil},
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, err = store.Get(ctx, spec.Name, id)
	if err != nil {
		t.Fatalf("Get sesudah update: %v", err)
	}
	if got.ContentType != title || got.Metadata["score"] != 9.25 || got.Metadata["active"] != nil {
		t.Fatalf("hasil update = %+v", got)
	}
}

func TestAddFieldIndexedRollbackOnIndexFailure(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := customerSpec()
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx, "CREATE INDEX "+quoteIdentifier("idx_customer-records_region")+" ON "+quoteIdentifier(spec.Name)+" (meta_score)"); err != nil {
		t.Fatal(err)
	}

	err := store.AddField(ctx, spec.Name, Field{Key: "region", Type: FieldText, Indexed: true})
	if err == nil {
		t.Fatal("AddField seharusnya gagal karena nama indeks bentrok")
	}
	schema, err := store.CollectionSchema(ctx, spec.Name)
	if err != nil {
		t.Fatal(err)
	}
	if findField(schema, "region") != nil {
		t.Fatalf("kolom region tertinggal setelah rollback: %+v", schema.Fields)
	}
}

func TestDropFieldRemovesSingleAndCompositeIndexes(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := customerSpec()
	spec.Indexes[0].Unique = false
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if err := store.DropField(ctx, spec.Name, "external_id"); err != nil {
		t.Fatal(err)
	}
	schema, err := store.CollectionSchema(ctx, spec.Name)
	if err != nil {
		t.Fatal(err)
	}
	if findField(schema, "external_id") != nil {
		t.Fatal("field external_id masih ada")
	}
	for _, index := range schema.Indexes {
		if len(index.Fields) > 0 && index.Fields[0] == "external_id" {
			t.Fatalf("indeks komposit masih mereferensikan external_id: %+v", index)
		}
	}
}

func TestSeparateDBPoolsReadLatestSchema(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "shared.db")
	db1, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	db2, err := sql.Open("sqlite", path)
	if err != nil {
		_ = db1.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db1.Close()
		EvictSchemaCache(db1)
	})
	t.Cleanup(func() {
		_ = db2.Close()
		EvictSchemaCache(db2)
	})

	store1 := New(db1)
	store2 := New(db2)
	spec := CollectionSpec{Name: "shared-pools", Fields: []Field{{Key: "name", Type: FieldText}}}
	if _, err := store1.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if _, err := store1.CollectionSchema(ctx, spec.Name); err != nil {
		t.Fatal(err)
	}
	if err := store2.AddField(ctx, spec.Name, Field{Key: "region", Type: FieldText, Indexed: true}); err != nil {
		t.Fatal(err)
	}
	schema, err := store1.CollectionSchema(ctx, spec.Name)
	if err != nil {
		t.Fatal(err)
	}
	field := findField(schema, "region")
	if field == nil || !field.Indexed {
		t.Fatalf("Store lintas pool tidak membaca schema terbaru: %+v", schema.Fields)
	}
}

func TestEnsureSchemaAndFieldOperations(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := customerSpec()
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatalf("Ensure pertama: %v", err)
	}
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatalf("Ensure idempotent: %v", err)
	}

	drift := spec
	drift.Fields = append([]Field(nil), spec.Fields...)
	drift.Fields[1].Indexed = false
	if _, err := store.EnsureCollection(ctx, drift); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("schema drift error = %v", err)
	}

	if err := store.AddField(ctx, spec.Name, Field{Key: "region", Type: FieldText}); err != nil {
		t.Fatalf("AddField: %v", err)
	}
	if err := store.RenameField(ctx, spec.Name, "region", "territory"); err != nil {
		t.Fatalf("RenameField: %v", err)
	}
	schema, err := store.CollectionSchema(ctx, spec.Name)
	if err != nil {
		t.Fatalf("CollectionSchema: %v", err)
	}
	found := false
	for _, field := range schema.Fields {
		if field.Key == "territory" {
			found = true
		}
	}
	if !found {
		t.Fatalf("field hasil rename tidak ada: %+v", schema.Fields)
	}
	if err := store.DropField(ctx, spec.Name, "territory"); err != nil {
		t.Fatalf("DropField: %v", err)
	}
}

func TestAddBooleanFieldAndCacheInvalidation(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "boolean-fields"}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}

	if err := store.AddField(ctx, spec.Name, Field{Key: "enabled", Type: FieldBoolean}); err != nil {
		t.Fatal(err)
	}
	schema, err := store.CollectionSchema(ctx, spec.Name)
	if err != nil {
		t.Fatal(err)
	}
	field := findField(schema, "enabled")
	if field == nil || field.Type != FieldBoolean {
		t.Fatalf("field boolean tidak tersedia: %+v", schema.Fields)
	}
	if _, err := store.Insert(ctx, spec.Name, Document{
		Payload: []byte("{}"), ContentType: "application/json",
		Metadata: map[string]any{"enabled": true},
	}); err != nil {
		t.Fatalf("Insert boolean: %v", err)
	}
	if err := store.RenameField(ctx, spec.Name, "enabled", "active"); err != nil {
		t.Fatal(err)
	}
	schema, err = store.CollectionSchema(ctx, spec.Name)
	if err != nil {
		t.Fatal(err)
	}
	if findField(schema, "active") == nil {
		t.Fatalf("cache tidak invalidated setelah rename: %+v", schema.Fields)
	}
}

func TestSchemaCacheSharedAcrossStoresOnSameDB(t *testing.T) {
	ctx := context.Background()
	store1 := testStore(t)
	store2 := New(store1.db)
	spec := CollectionSpec{Name: "shared-cache"}
	if _, err := store1.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if _, err := store1.CollectionSchema(ctx, spec.Name); err != nil {
		t.Fatal(err)
	}
	if err := store2.AddField(ctx, spec.Name, Field{Key: "region", Type: FieldText, Indexed: true}); err != nil {
		t.Fatal(err)
	}
	schema, err := store1.CollectionSchema(ctx, spec.Name)
	if err != nil {
		t.Fatal(err)
	}
	field := findField(schema, "region")
	if field == nil || !field.Indexed {
		t.Fatalf("store lain tidak melihat skema terbaru: %+v", schema.Fields)
	}
}

func TestEvictSchemaCacheAfterLastPoolCloses(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "shared-cache.db")
	db1, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	db2, err := sql.Open("sqlite", path)
	if err != nil {
		_ = db1.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db1.Close()
		EvictSchemaCache(db1)
		_ = db2.Close()
		EvictSchemaCache(db2)
	})

	store1 := New(db1)
	store2 := New(db2)
	spec := CollectionSpec{Name: "evict-cache"}
	if _, err := store1.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if _, err := store1.CollectionSchema(ctx, spec.Name); err != nil {
		t.Fatal(err)
	}
	if _, err := store2.CollectionSchema(ctx, spec.Name); err != nil {
		t.Fatal(err)
	}
	entry := store1.cache
	if entry == nil || store2.cache != entry {
		t.Fatal("pool untuk file yang sama tidak berbagi cache")
	}

	if err := db1.Close(); err != nil {
		t.Fatal(err)
	}
	EvictSchemaCache(db1)
	schemaCaches.Lock()
	retained := schemaCaches.entries[entry.key] == entry
	schemaCaches.Unlock()
	if !retained {
		t.Fatal("cache bersama terhapus sebelum pool terakhir ditutup")
	}

	if err := db2.Close(); err != nil {
		t.Fatal(err)
	}
	EvictSchemaCache(db2)
	schemaCaches.Lock()
	_, retained = schemaCaches.entries[entry.key]
	schemaCaches.Unlock()
	if retained {
		t.Fatal("cache tidak terhapus setelah pool terakhir ditutup")
	}
}

func TestDropFieldRejectsRemovingUniqueCompositeIndexField(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{
		Name: "unique-composite",
		Fields: []Field{
			{Key: "tenant_id", Type: FieldText, Required: true},
			{Key: "email", Type: FieldText, Required: true},
		},
		Indexes: []IndexSpec{{Fields: []string{"tenant_id", "email"}, Unique: true}},
	}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	for _, tenant := range []string{"tenant-a", "tenant-b"} {
		if _, err := store.Insert(ctx, spec.Name, Document{
			Payload: []byte("{}"), ContentType: "application/json",
			Metadata: map[string]any{"tenant_id": tenant, "email": "same@example.com"},
		}); err != nil {
			t.Fatal(err)
		}
	}

	if err := store.DropField(ctx, spec.Name, "tenant_id"); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("DropField error = %v; want ErrInvalidSpec", err)
	}
	schema, err := store.CollectionSchema(ctx, spec.Name)
	if err != nil {
		t.Fatal(err)
	}
	if findField(schema, "tenant_id") == nil || len(schema.Indexes) != 1 || !schema.Indexes[0].Unique {
		t.Fatalf("schema berubah setelah DropField ditolak: %+v", schema)
	}
}

func TestCreateNamedIndexSkipsOccupiedPosition(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{
		Name: "index-position",
		Fields: []Field{
			{Key: "region", Type: FieldText},
			{Key: "tenant", Type: FieldText},
		},
	}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if _, err := store.db.ExecContext(ctx,
		"CREATE INDEX "+quoteIdentifier("idx_index-position_composite_4")+" ON "+quoteIdentifier(spec.Name)+" (meta_tenant)",
	); err != nil {
		t.Fatal(err)
	}

	tx, err := store.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := createNamedIndex(ctx, tx, spec.Name, 4, []string{"region"}, false); err != nil {
		_ = tx.Rollback()
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	var exists int
	if err := store.db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type = 'index' AND name = ?)",
		"idx_index-position_composite_5",
	).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if exists != 1 {
		t.Fatal("indeks baru tidak memakai suffix bebas setelah bentrok nama")
	}
}

func TestCollectionStorageLimitsOptionalMetadataAndCompositeUniqueIndex(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := customerSpec()
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatalf("EnsureCollection should be idempotent: %v", err)
	}

	insert := func(externalID string, score float64) error {
		_, err := store.Insert(ctx, spec.Name, Document{
			Payload: []byte("{}"), ContentType: "application/json",
			Metadata: map[string]any{"external_id": externalID, "score": score},
		})
		return err
	}
	if _, err := store.Insert(ctx, spec.Name, Document{
		Payload: []byte("{}"), ContentType: "application/json",
		Metadata: map[string]any{"external_id": "optional-fields"},
	}); err != nil {
		t.Fatalf("optional metadata fields should be omittable: %v", err)
	}
	if err := insert("same-id", 1); err != nil {
		t.Fatal(err)
	}
	if err := insert("same-id", 2); err != nil {
		t.Fatalf("composite index rejected a distinct tuple: %v", err)
	}
	if err := insert("same-id", 1); err == nil {
		t.Fatal("duplicate composite unique key was accepted")
	}

	tooManyFields := CollectionSpec{Name: "too-many-fields"}
	for i := 0; i <= MaxFields; i++ {
		tooManyFields.Fields = append(tooManyFields.Fields, Field{
			Key: fmt.Sprintf("field_%d", i), Type: FieldText,
		})
	}
	if _, err := store.CreateCollection(ctx, tooManyFields); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("too many fields error = %v; want ErrInvalidSpec", err)
	}

	filters := make([]Filter, MaxFilters+1)
	for i := range filters {
		filters[i] = Filter{Field: "external_id", Op: OpEqual, Value: "same-id"}
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{Filters: filters}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("too many filters error = %v; want ErrInvalidSpec", err)
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{Limit: MaxSearchLimit + 1}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("too-large search limit error = %v; want ErrInvalidSpec", err)
	}
}

func TestValidationBatchDeleteAndTransactionRollback(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{
		Name: "jobs",
		Fields: []Field{
			{Key: "status", Type: FieldText, Required: true, Indexed: true},
			{Key: "attempts", Type: FieldInteger, Indexed: true},
		},
	}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatalf("CreateCollection: %v", err)
	}
	if _, err := store.Insert(ctx, spec.Name, Document{
		Payload:     []byte("job"),
		ContentType: "text/plain",
		Metadata:    map[string]any{"status": "queued", "attempts": int64(0)},
	}); err != nil {
		t.Fatalf("Insert: %v", err)
	}
	if _, err := store.Insert(ctx, spec.Name, Document{
		Payload:     []byte("job"),
		ContentType: "text/plain",
		Metadata:    map[string]any{"status": "queued", "attempts": int64(1)},
	}); err != nil {
		t.Fatalf("Insert kedua: %v", err)
	}

	err := store.WithTransaction(ctx, func(tx *Tx) error {
		ids := []string{}
		result, err := tx.Search(ctx, spec.Name, SearchOptions{Limit: 10})
		if err != nil {
			return err
		}
		for _, record := range result.Documents {
			ids = append(ids, record.ID)
		}
		if len(ids) != 2 {
			t.Fatalf("batch dalam transaksi = %d", len(ids))
		}
		if err := tx.Delete(ctx, spec.Name, ids[0]); err != nil {
			return err
		}
		return errors.New("rollback sengaja")
	})
	if err == nil {
		t.Fatal("transaksi seharusnya mengembalikan error")
	}
	result, err := store.Search(ctx, spec.Name, SearchOptions{Limit: 10})
	if err != nil {
		t.Fatalf("Search sesudah rollback: %v", err)
	}
	if len(result.Documents) != 2 {
		t.Fatalf("rollback gagal, dokumen tersisa = %d", len(result.Documents))
	}

	deleted, err := store.DeleteMany(ctx, spec.Name, []Filter{{Field: "status", Op: OpEqual, Value: "queued"}})
	if err != nil {
		t.Fatalf("DeleteMany: %v", err)
	}
	if deleted != 2 {
		t.Fatalf("DeleteMany = %d", deleted)
	}

	if _, err := store.Insert(ctx, spec.Name, Document{
		Payload: []byte("x"), ContentType: "text/plain",
		Metadata: map[string]any{"attempts": int64(1)},
	}); !errors.Is(err, ErrRequiredField) {
		t.Fatalf("required validation error = %v", err)
	}
	if _, err := store.Insert(ctx, spec.Name, Document{
		Payload: make([]byte, MaxPayloadSize+1), ContentType: "application/octet-stream",
		Metadata: map[string]any{"status": "queued"},
	}); !errors.Is(err, ErrPayloadLarge) {
		t.Fatalf("payload validation error = %v", err)
	}
}

func TestGlobalCollectionSpecs(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)

	specs := GlobalCollectionSpecs()
	if len(specs) != 7 {
		t.Fatalf("jumlah koleksi global = %d", len(specs))
	}
	names := map[string]bool{}
	for _, spec := range specs {
		names[spec.Name] = true
		if _, err := store.EnsureCollection(ctx, spec); err != nil {
			t.Fatalf("Ensure %s: %v", spec.Name, err)
		}
	}
	for _, name := range []string{UsersCollection, OTPCollection, JobsCollection, SchedulesCollection, UserProvisioningCollection, GlobalFeedPostsCollection, GlobalFeedDeletionsCollection} {
		if !names[name] {
			t.Fatalf("koleksi global %s tidak terdefinisi", name)
		}
		if _, err := store.CollectionSchema(ctx, name); err != nil {
			t.Fatalf("schema %s: %v", name, err)
		}
	}
}
