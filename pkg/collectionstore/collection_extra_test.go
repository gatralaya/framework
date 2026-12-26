package collectionstore

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func makeEncryptedStore(t *testing.T, key []byte) (*Store, *sql.DB) {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "enc.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		EvictSchemaCache(db)
	})
	return New(db, key), db
}

func TestEncryptDecryptPayloadHelpers(t *testing.T) {
	key := []byte("secret-key")
	ciphertext, err := EncryptPayload(key, []byte("hello"))
	if err != nil {
		t.Fatalf("EncryptPayload: %v", err)
	}
	plaintext, err := DecryptPayload(key, ciphertext)
	if err != nil {
		t.Fatalf("DecryptPayload: %v", err)
	}
	if string(plaintext) != "hello" {
		t.Fatalf("plaintext = %q", plaintext)
	}
	if _, err := DecryptPayload([]byte("wrong"), ciphertext); !errors.Is(err, ErrPayloadDecryption) {
		t.Fatalf("wrong key error = %v", err)
	}
}

func TestStoreEncryptionOptions(t *testing.T) {
	ctx := context.Background()
	key := []byte("store-key")

	store, _ := makeEncryptedStore(t, key)
	spec := CollectionSpec{Name: "encrypted", Fields: []Field{{Key: "title", Type: FieldText}}, Encrypted: true}
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	id, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("secret"), ContentType: "text/plain", Metadata: map[string]any{"title": "t"}})
	if err != nil {
		t.Fatalf("Insert: %v", err)
	}
	got, err := store.Get(ctx, spec.Name, id)
	if err != nil || string(got.Payload) != "secret" {
		t.Fatalf("Get = %v %q", err, got.Payload)
	}

	wrong := New(store.db, []byte("wrong"))
	if _, err := wrong.Get(ctx, spec.Name, id); !errors.Is(err, ErrPayloadDecryption) {
		t.Fatalf("wrong key Get = %v", err)
	}
}

func TestWithEncryptionKeyStringAndPerCollectionKey(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "enc2.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(); EvictSchemaCache(db) })

	store := New(db, WithEncryptionKeyString("string-key"))
	spec := CollectionSpec{Name: "per-collection", Fields: []Field{{Key: "title", Type: FieldText}}, Encrypted: true, EncryptionKey: []byte("collection-key")}
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	id, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("payload"), ContentType: "text/plain", Metadata: map[string]any{"title": "t"}})
	if err != nil {
		t.Fatalf("Insert: %v", err)
	}
	got, err := store.Get(ctx, spec.Name, id)
	if err != nil || string(got.Payload) != "payload" {
		t.Fatalf("Get = %v %q", err, got.Payload)
	}
}

func TestEncryptionKeyMissing(t *testing.T) {
	ctx := context.Background()
	store, _ := makeEncryptedStore(t, nil)
	spec := CollectionSpec{Name: "missing-key", Fields: []Field{{Key: "title", Type: FieldText}}, Encrypted: true}
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	_, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"title": "t"}})
	if !errors.Is(err, ErrEncryptionKeyMissing) {
		t.Fatalf("Insert error = %v", err)
	}
}

func TestEncryptedCollectionAliases(t *testing.T) {
	ctx := context.Background()
	store, _ := makeEncryptedStore(t, []byte("alias-key"))
	for _, spec := range []CollectionSpec{
		{Name: "alias1", Fields: []Field{{Key: "title", Type: FieldText}}, EncryptPayload: true},
		{Name: "alias2", Fields: []Field{{Key: "title", Type: FieldText}}, EncryptedPayload: true},
		{Name: "alias3", Fields: []Field{{Key: "title", Type: FieldText}}, PayloadEncrypted: true},
		{Name: "alias4", Fields: []Field{{Key: "title", Type: FieldText}}, EncryptPayloads: true},
	} {
		if _, err := store.EnsureCollection(ctx, spec); err != nil {
			t.Fatalf("Ensure %s: %v", spec.Name, err)
		}
		if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"title": "t"}}); err != nil {
			t.Fatalf("Insert %s: %v", spec.Name, err)
		}
	}
}

func TestBatchGetDeleteAndDropCollection(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "items", Fields: []Field{{Key: "status", Type: FieldText, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	id1, _ := store.Insert(ctx, spec.Name, Document{Payload: []byte("a"), ContentType: "text/plain", Metadata: map[string]any{"status": "queued"}})
	id2, _ := store.Insert(ctx, spec.Name, Document{Payload: []byte("b"), ContentType: "text/plain", Metadata: map[string]any{"status": "done"}})

	records, err := store.BatchGet(ctx, spec.Name, []string{id1, id2, "missing"})
	if err != nil || len(records) != 2 {
		t.Fatalf("BatchGet = %v len=%d", err, len(records))
	}
	empty, err := store.BatchGet(ctx, spec.Name, nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("BatchGet empty = %v len=%d", err, len(empty))
	}

	if err := store.Delete(ctx, spec.Name, id1); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := store.Delete(ctx, spec.Name, id1); !errors.Is(err, ErrDocumentFound) {
		t.Fatalf("Delete missing = %v", err)
	}
	deleted, err := store.DeleteMany(ctx, spec.Name, nil)
	if err != nil || deleted != 1 {
		t.Fatalf("DeleteMany = %v %d", err, deleted)
	}
	remaining, _ := store.Search(ctx, spec.Name, SearchOptions{Limit: 10})
	if len(remaining.Documents) != 0 {
		t.Fatalf("remaining = %d", len(remaining.Documents))
	}

	if err := store.DropCollection(ctx, spec.Name); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CollectionSchema(ctx, spec.Name); !errors.Is(err, ErrCollectionFound) {
		t.Fatalf("schema after drop = %v", err)
	}
}

func TestTransactionsAndRollback(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "txitems", Fields: []Field{{Key: "status", Type: FieldText, Required: true, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	id, _ := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"status": "queued"}})

	err := store.WithTransaction(ctx, func(tx *Tx) error {
		got, err := tx.Get(ctx, spec.Name, id)
		if err != nil || string(got.Payload) != "x" {
			t.Fatalf("Tx.Get = %v", err)
		}
		batch, err := tx.BatchGet(ctx, spec.Name, []string{id})
		if err != nil || len(batch) != 1 {
			t.Fatalf("Tx.BatchGet = %v", err)
		}
		if err := tx.Update(ctx, spec.Name, id, DocumentPatch{Metadata: map[string]any{"status": "done"}}); err != nil {
			t.Fatalf("Tx.Update: %v", err)
		}
		result, err := tx.Search(ctx, spec.Name, SearchOptions{Limit: 10})
		if err != nil || len(result.Documents) != 1 {
			t.Fatalf("Tx.Search = %v", err)
		}
		if err := tx.Delete(ctx, spec.Name, id); err != nil {
			t.Fatalf("Tx.Delete: %v", err)
		}
		deleted, err := tx.DeleteMany(ctx, spec.Name, []Filter{{Field: "status", Op: OpEqual, Value: "done"}})
		if err != nil {
			t.Fatalf("Tx.DeleteMany: %v", err)
		}
		_ = deleted
		return errors.New("rollback")
	})
	if err == nil {
		t.Fatal("expected rollback error")
	}
	got, err := store.Get(ctx, spec.Name, id)
	if err != nil || string(got.Payload) != "x" {
		t.Fatalf("rollback failed: %v", err)
	}
}

func TestFindOneAndUpdate(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "scores", Fields: []Field{{Key: "score", Type: FieldNumber, Indexed: true}, {Key: "label", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	id, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"score": 1.0, "label": "a"}})
	if err != nil {
		t.Fatal(err)
	}
	_ = id

	updated, err := store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "score", Op: OpEqual, Value: 1.0}}}, UpdateOps{
		Set:       map[string]any{"label": "b"},
		Increment: map[string]any{"score": 2.0},
	})
	if err != nil {
		t.Fatalf("FindOneAndUpdate: %v", err)
	}
	if updated.Metadata["label"] != "b" || updated.Metadata["score"] != 3.0 {
		t.Fatalf("updated = %+v", updated.Metadata)
	}

	// Unset optional field.
	updated, err = store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{}, UpdateOps{Unset: []string{"label"}})
	if err != nil {
		t.Fatalf("FindOneAndUpdate unset: %v", err)
	}
	if updated.Metadata["label"] != nil {
		t.Fatalf("label not unset: %+v", updated.Metadata)
	}

	if _, err := store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "score", Op: OpEqual, Value: 999.0}}}, UpdateOps{Set: map[string]any{"label": "z"}}); !errors.Is(err, ErrDocumentFound) {
		t.Fatalf("missing FindOneAndUpdate = %v", err)
	}
}

func TestSearchOperatorsPaginationAndErrors(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "search", Fields: []Field{{Key: "name", Type: FieldText, Indexed: true}, {Key: "score", Type: FieldInteger, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"alpha", "beta", "gamma"} {
		if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte(name), ContentType: "text/plain", Metadata: map[string]any{"name": name, "score": int64(i + 1)}}); err != nil {
			t.Fatal(err)
		}
	}

	// prefix
	res, err := store.Search(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "name", Op: OpPrefix, Value: "al"}}})
	if err != nil || len(res.Documents) != 1 {
		t.Fatalf("prefix = %v %d", err, len(res.Documents))
	}
	// not equal
	res, err = store.Search(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "score", Op: OpNotEqual, Value: int64(2)}}})
	if err != nil || len(res.Documents) != 2 {
		t.Fatalf("ne = %v %d", err, len(res.Documents))
	}
	// less / greater
	res, err = store.Search(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "score", Op: OpLess, Value: int64(2)}}})
	if err != nil || len(res.Documents) != 1 {
		t.Fatalf("lt = %v %d", err, len(res.Documents))
	}
	res, err = store.Search(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "score", Op: OpGreaterEq, Value: int64(2)}}})
	if err != nil || len(res.Documents) != 2 {
		t.Fatalf("gte = %v %d", err, len(res.Documents))
	}

	// pagination
	page1, err := store.Search(ctx, spec.Name, SearchOptions{SortBy: "score", Limit: 2})
	if err != nil || len(page1.Documents) != 2 || page1.NextCursor == "" {
		t.Fatalf("page1 = %+v", page1)
	}
	page2, err := store.Search(ctx, spec.Name, SearchOptions{SortBy: "score", Limit: 2, Cursor: page1.NextCursor})
	if err != nil || len(page2.Documents) != 1 {
		t.Fatalf("page2 = %+v", page2)
	}

	// errors
	if _, err := store.Search(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "name", Op: "bad", Value: "x"}}}); !errors.Is(err, ErrOperator) {
		t.Fatalf("bad op = %v", err)
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "missing", Op: OpEqual, Value: "x"}}}); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("unknown field = %v", err)
	}
	unindexedSpec := CollectionSpec{Name: "unindexed", Fields: []Field{{Key: "name", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, unindexedSpec); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Search(ctx, unindexedSpec.Name, SearchOptions{Filters: []Filter{{Field: "name", Op: OpEqual, Value: "x"}}}); !errors.Is(err, ErrIndexRequired) {
		t.Fatalf("unindexed filter = %v", err)
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{SortBy: "missing"}); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("unknown sort = %v", err)
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{Cursor: "bad"}); !errors.Is(err, ErrInvalidCursor) {
		t.Fatalf("bad cursor = %v", err)
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{Cursor: "-1"}); !errors.Is(err, ErrInvalidCursor) {
		t.Fatalf("negative cursor = %v", err)
	}
}

func TestValidationAndCollectionErrors(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)

	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "Bad-Name", Fields: []Field{{Key: "title", Type: FieldText}}}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("bad collection name = %v", err)
	}
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "dup", Fields: []Field{{Key: "title", Type: FieldText}, {Key: "title", Type: FieldText}}}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("duplicate field = %v", err)
	}
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "badfield", Fields: []Field{{Key: "Title", Type: FieldText}}}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("bad field key = %v", err)
	}
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "badtype", Fields: []Field{{Key: "title", Type: "unknown"}}}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("bad field type = %v", err)
	}

	spec := CollectionSpec{Name: "validation", Fields: []Field{{Key: "status", Type: FieldText, Required: true, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"unknown": "x"}}); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("unknown metadata = %v", err)
	}
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"status": 123}}); !errors.Is(err, ErrFieldType) {
		t.Fatalf("wrong metadata type = %v", err)
	}
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "", Metadata: map[string]any{"status": "queued"}}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("empty content type = %v", err)
	}
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain"}); !errors.Is(err, ErrRequiredField) {
		t.Fatalf("missing required = %v", err)
	}
	if _, err := store.Get(ctx, spec.Name, "missing"); !errors.Is(err, ErrDocumentFound) {
		t.Fatalf("Get missing = %v", err)
	}
	if err := store.Update(ctx, spec.Name, "missing", DocumentPatch{ContentType: strPtr("text/plain")}); !errors.Is(err, ErrDocumentFound) {
		t.Fatalf("Update missing = %v", err)
	}
	if err := store.Update(ctx, spec.Name, "x", DocumentPatch{}); !errors.Is(err, ErrInvalidSpec) && !errors.Is(err, ErrDocumentFound) {
		t.Fatalf("empty patch = %v", err)
	}
	if err := store.RenameField(ctx, spec.Name, "missing", "region"); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("RenameField unknown = %v", err)
	}
	if err := store.DropField(ctx, spec.Name, "missing"); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("DropField unknown = %v", err)
	}
	if err := store.SetFieldIndexed(ctx, spec.Name, "missing", true); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("SetFieldIndexed unknown = %v", err)
	}
}

func strPtr(value string) *string {
	return &value
}

func TestMetadataNormalizationTypes(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "types", Fields: []Field{
		{Key: "text", Type: FieldText},
		{Key: "integer", Type: FieldInteger},
		{Key: "number", Type: FieldNumber},
		{Key: "boolean", Type: FieldBoolean},
		{Key: "datetime", Type: FieldDatetime, Indexed: true},
	}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Millisecond)
	id, err := store.Insert(ctx, spec.Name, Document{
		Payload:     []byte("x"),
		ContentType: "text/plain",
		Metadata: map[string]any{
			"text":     "hello",
			"integer":  int(5),
			"number":   float32(1.5),
			"boolean":  false,
			"datetime": now,
		},
	})
	if err != nil {
		t.Fatalf("Insert: %v", err)
	}
	got, err := store.Get(ctx, spec.Name, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.Metadata["text"] != "hello" || got.Metadata["integer"] != int64(5) || got.Metadata["number"] != float64(1.5) || got.Metadata["boolean"] != false {
		t.Fatalf("metadata = %+v", got.Metadata)
	}
	if ts, ok := got.Metadata["datetime"].(time.Time); !ok || !ts.Equal(now) {
		t.Fatalf("datetime = %v", got.Metadata["datetime"])
	}
}

func TestTxGetMissingAndDropField(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "txdrop", Fields: []Field{{Key: "region", Type: FieldText, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	err := store.WithTransaction(ctx, func(tx *Tx) error {
		if _, err := tx.Get(ctx, spec.Name, "missing"); !errors.Is(err, ErrDocumentFound) {
			t.Fatalf("Tx.Get missing = %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.DropField(ctx, spec.Name, "region"); err != nil {
		t.Fatal(err)
	}
	schema, _ := store.CollectionSchema(ctx, spec.Name)
	if findField(schema, "region") != nil {
		t.Fatal("region still present")
	}
}

func TestSetFieldIndexed(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "indexed", Fields: []Field{{Key: "region", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if err := store.SetFieldIndexed(ctx, spec.Name, "region", true); err != nil {
		t.Fatal(err)
	}
	schema, _ := store.CollectionSchema(ctx, spec.Name)
	field := findField(schema, "region")
	if field == nil || !field.Indexed {
		t.Fatalf("field not indexed: %+v", field)
	}
	if err := store.SetFieldIndexed(ctx, spec.Name, "region", false); err != nil {
		t.Fatal(err)
	}
}
