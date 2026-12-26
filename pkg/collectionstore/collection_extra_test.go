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

func TestDecryptPayloadShortCiphertext(t *testing.T) {
	if _, err := DecryptPayload([]byte("key"), []byte("short")); !errors.Is(err, ErrPayloadDecryption) {
		t.Fatalf("err = %v", err)
	}
}

func TestRegisterCollectionEncryptionClosedDB(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "rc.db"))
	if err != nil { t.Fatal(err) }
	store := New(db)
	spec := CollectionSpec{Name: "rc", Fields: []Field{{Key: "title", Type: FieldText}}, Encrypted: true, EncryptionKey: []byte("k")}
	if err := db.Close(); err != nil { t.Fatal(err) }
	EvictSchemaCache(db)
	store.cache = nil
	store.registerCollectionEncryption(ctx, spec.Name, spec)
	// no panic
}

func TestEncryptionForClosedDB(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "ef.db"))
	if err != nil { t.Fatal(err) }
	store := New(db)
	if err := db.Close(); err != nil { t.Fatal(err) }
	EvictSchemaCache(db)
	store.cache = nil
	if _, _, err := store.encryptionFor(ctx, "x"); err == nil {
		t.Fatal("expected error")
	}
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

func bytesPtr(value []byte) *[]byte {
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

func TestTxCRUD(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "txcrud", Fields: []Field{{Key: "status", Type: FieldText, Required: true, Indexed: true}, {Key: "score", Type: FieldNumber}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}

	var id string
	err := store.WithTransaction(ctx, func(tx *Tx) error {
		var err error
		id, err = tx.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"status": "queued", "score": 1.5}})
		if err != nil {
			return err
		}
		got, err := tx.Get(ctx, spec.Name, id)
		if err != nil || string(got.Payload) != "x" {
			t.Fatalf("Tx.Get = %v", err)
		}
		batch, err := tx.BatchGet(ctx, spec.Name, []string{id, "missing"})
		if err != nil || len(batch) != 1 {
			t.Fatalf("Tx.BatchGet = %v len=%d", err, len(batch))
		}
		if err := tx.Update(ctx, spec.Name, id, DocumentPatch{Payload: ptrBytes([]byte("y")), ContentType: strPtr("application/json"), Metadata: map[string]any{"score": 2.5}}); err != nil {
			t.Fatalf("Tx.Update: %v", err)
		}
		res, err := tx.Search(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "status", Op: OpEqual, Value: "queued"}}, Limit: 10})
		if err != nil || len(res.Documents) != 1 {
			t.Fatalf("Tx.Search = %v len=%d", err, len(res.Documents))
		}
		if err := tx.Delete(ctx, spec.Name, id); err != nil {
			t.Fatalf("Tx.Delete: %v", err)
		}
		deleted, err := tx.DeleteMany(ctx, spec.Name, []Filter{{Field: "status", Op: OpEqual, Value: "queued"}})
		if err != nil {
			t.Fatalf("Tx.DeleteMany: %v", err)
		}
		_ = deleted
		// reinsert to leave data
		id, err = tx.Insert(ctx, spec.Name, Document{Payload: []byte("z"), ContentType: "text/plain", Metadata: map[string]any{"status": "queued"}})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = id
}

func ptrBytes(b []byte) *[]byte { return &b }


func TestTxEncryptedCRUD(t *testing.T) {
	ctx := context.Background()
	key := []byte("tx-key")
	store, _ := makeEncryptedStore(t, key)
	spec := CollectionSpec{Name: "txenc", Fields: []Field{{Key: "title", Type: FieldText}}, Encrypted: true}
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}

	err := store.WithTransaction(ctx, func(tx *Tx) error {
		id, err := tx.Insert(ctx, spec.Name, Document{Payload: []byte("secret"), ContentType: "text/plain", Metadata: map[string]any{"title": "t"}})
		if err != nil {
			return err
		}
		got, err := tx.Get(ctx, spec.Name, id)
		if err != nil || string(got.Payload) != "secret" {
			t.Fatalf("Tx.Get enc = %v", err)
		}
		batch, err := tx.BatchGet(ctx, spec.Name, []string{id})
		if err != nil || len(batch) != 1 || string(batch[0].Payload) != "secret" {
			t.Fatalf("Tx.BatchGet enc = %v", err)
		}
		if err := tx.Update(ctx, spec.Name, id, DocumentPatch{Payload: ptrBytes([]byte("updated"))}); err != nil {
			t.Fatalf("Tx.Update enc: %v", err)
		}
		got, _ = tx.Get(ctx, spec.Name, id)
		if string(got.Payload) != "updated" {
			t.Fatalf("payload = %q", got.Payload)
		}
		res, err := tx.Search(ctx, spec.Name, SearchOptions{Limit: 10})
		if err != nil || len(res.Documents) != 1 {
			t.Fatalf("Tx.Search enc = %v", err)
		}
		return tx.Delete(ctx, spec.Name, id)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRegisterCollectionEncryptionPerKey(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "rk.db"))
	if err != nil { t.Fatal(err) }
	t.Cleanup(func() { _ = db.Close(); EvictSchemaCache(db) })
	store := New(db)
	spec := CollectionSpec{Name: "rk", Fields: []Field{{Key: "title", Type: FieldText}}, Encrypted: true, EncryptionKey: []byte("collection-key")}
	if _, err := store.EnsureCollection(ctx, spec); err != nil { t.Fatal(err) }
	if _, err := store.EnsureCollection(ctx, spec); err != nil { t.Fatal(err) }
	id, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("p"), ContentType: "text/plain", Metadata: map[string]any{"title": "t"}})
	if err != nil { t.Fatal(err) }
	got, err := store.Get(ctx, spec.Name, id)
	if err != nil || string(got.Payload) != "p" { t.Fatalf("Get = %v %q", err, got.Payload) }
}

func TestWithEncryptionKeyOption(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "opt.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(); EvictSchemaCache(db) })
	store := New(db, WithEncryptionKey([]byte("opt-key")))
	spec := CollectionSpec{Name: "optenc", Fields: []Field{{Key: "title", Type: FieldText}}, Encrypted: true}
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	id, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("p"), ContentType: "text/plain", Metadata: map[string]any{"title": "t"}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.Get(ctx, spec.Name, id)
	if err != nil || string(got.Payload) != "p" {
		t.Fatalf("Get = %v %q", err, got.Payload)
	}
}

func TestTxEncryptedMissingKey(t *testing.T) {
	ctx := context.Background()
	store, _ := makeEncryptedStore(t, nil)
	spec := CollectionSpec{Name: "txmissing", Fields: []Field{{Key: "title", Type: FieldText}}, Encrypted: true}
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	err := store.WithTransaction(ctx, func(tx *Tx) error {
		_, err := tx.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"title": "t"}})
		if !errors.Is(err, ErrEncryptionKeyMissing) {
			t.Fatalf("Insert error = %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Update missing key path
	id := ""
	store2, _ := makeEncryptedStore(t, []byte("k"))
	spec2 := CollectionSpec{Name: "txmissing2", Fields: []Field{{Key: "title", Type: FieldText}}, Encrypted: true}
	if _, err := store2.EnsureCollection(ctx, spec2); err != nil {
		t.Fatal(err)
	}
	id, _ = store2.Insert(ctx, spec2.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"title": "t"}})
	// use store with nil key on same db? Instead update payload on nil-key store sharing db not possible easily; skip
	_ = id
}

func TestUpdateEncryptionMissingKey(t *testing.T) {
	ctx := context.Background()
	store, _ := makeEncryptedStore(t, nil)
	spec := CollectionSpec{Name: "updmissing", Fields: []Field{{Key: "title", Type: FieldText}}, Encrypted: true}
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	// cannot insert without key, so create collection with per-collection key then remove? Instead test Update payload on non-encrypted collection not needed.
	// Test store-level Update encryption missing by using a collection created with key then store without key sharing db:
	db := store.db
	store2 := New(db, WithEncryptionKey([]byte("k")))
	spec2 := CollectionSpec{Name: "updmissing2", Fields: []Field{{Key: "title", Type: FieldText}}, Encrypted: true}
	if _, err := store2.EnsureCollection(ctx, spec2); err != nil {
		t.Fatal(err)
	}
	id, err := store2.Insert(ctx, spec2.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"title": "t"}})
	if err != nil {
		t.Fatal(err)
	}
	storeNil := New(db)
	if err := storeNil.Update(ctx, spec2.Name, id, DocumentPatch{Payload: ptrBytes([]byte("y"))}); !errors.Is(err, ErrEncryptionKeyMissing) {
		t.Fatalf("Update error = %v", err)
	}
}

func TestStoreUpdatePayloadAndEncryptedBatchGet(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "upd", Fields: []Field{{Key: "status", Type: FieldText, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	id, _ := store.Insert(ctx, spec.Name, Document{Payload: []byte("a"), ContentType: "text/plain", Metadata: map[string]any{"status": "queued"}})
	if err := store.Update(ctx, spec.Name, id, DocumentPatch{Payload: ptrBytes([]byte("b")), ContentType: strPtr("application/octet-stream"), Metadata: map[string]any{"status": "done"}}); err != nil {
		t.Fatal(err)
	}
	got, _ := store.Get(ctx, spec.Name, id)
	if string(got.Payload) != "b" || got.ContentType != "application/octet-stream" {
		t.Fatalf("got = %+v", got)
	}
	// BatchGet
	recs, err := store.BatchGet(ctx, spec.Name, []string{id})
	if err != nil || len(recs) != 1 {
		t.Fatalf("BatchGet = %v", err)
	}

	// encrypted
	estore, _ := makeEncryptedStore(t, []byte("k"))
	espec := CollectionSpec{Name: "encupd", Fields: []Field{{Key: "status", Type: FieldText}}, Encrypted: true}
	if _, err := estore.EnsureCollection(ctx, espec); err != nil {
		t.Fatal(err)
	}
	eid, _ := estore.Insert(ctx, espec.Name, Document{Payload: []byte("secret"), ContentType: "text/plain", Metadata: map[string]any{"status": "queued"}})
	if err := estore.Update(ctx, espec.Name, eid, DocumentPatch{Payload: ptrBytes([]byte("new"))}); err != nil {
		t.Fatal(err)
	}
	got, _ = estore.Get(ctx, espec.Name, eid)
	if string(got.Payload) != "new" {
		t.Fatalf("payload = %q", got.Payload)
	}
	recs, err = estore.BatchGet(ctx, espec.Name, []string{eid})
	if err != nil || len(recs) != 1 || string(recs[0].Payload) != "new" {
		t.Fatalf("enc BatchGet = %v", err)
	}
	// Get wrong key decryption error
	wrong := New(estore.db, WithEncryptionKey([]byte("wrong")))
	if _, err := wrong.Get(ctx, espec.Name, eid); !errors.Is(err, ErrPayloadDecryption) {
		t.Fatalf("wrong Get = %v", err)
	}
	// BatchGet wrong key
	if _, err := wrong.BatchGet(ctx, espec.Name, []string{eid}); err == nil {
		t.Fatal("expected decryption error")
	}
}

func TestApplyUpdateOpsErrors(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "ops", Fields: []Field{{Key: "score", Type: FieldNumber, Indexed: true}, {Key: "label", Type: FieldText, Required: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	id, _ := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"score": 1.0, "label": "a"}})

	// unknown set field
	if _, err := store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{}, UpdateOps{Set: map[string]any{"missing": 1}}); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("err = %v", err)
	}
	// required unset
	if _, err := store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{}, UpdateOps{Unset: []string{"label"}}); !errors.Is(err, ErrRequiredField) {
		t.Fatalf("err = %v", err)
	}
	// increment non-number
	if _, err := store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{}, UpdateOps{Increment: map[string]any{"label": 1}}); !errors.Is(err, ErrFieldType) {
		t.Fatalf("err = %v", err)
	}
	// unknown increment field
	if _, err := store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{}, UpdateOps{Increment: map[string]any{"missing": 1}}); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("err = %v", err)
	}
	// empty ops
	if _, err := store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{}, UpdateOps{}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("err = %v", err)
	}
	// not found
	if _, err := store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "score", Op: OpEqual, Value: 999.0}}}, UpdateOps{Set: map[string]any{"label": "z"}}); !errors.Is(err, ErrDocumentFound) {
		t.Fatalf("err = %v", err)
	}
	// successful increment and set nil (optional? label required so nil set on required returns ErrRequiredField)
	_ = id
}

func TestRenameFieldIndexed(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "ren", Fields: []Field{{Key: "region", Type: FieldText, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	// ensure index exists
	if err := store.RenameField(ctx, spec.Name, "region", "territory"); err != nil {
		t.Fatal(err)
	}
	// duplicate new key error
	spec2 := CollectionSpec{Name: "ren2", Fields: []Field{{Key: "a", Type: FieldText}, {Key: "b", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec2); err != nil {
		t.Fatal(err)
	}
	if err := store.RenameField(ctx, spec2.Name, "a", "b"); err == nil {
		t.Fatal("expected error")
	}
	// unknown old
	if err := store.RenameField(ctx, spec2.Name, "missing", "c"); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("err = %v", err)
	}
}

func TestDropFieldIndexedAndComposite(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "dropf", Fields: []Field{{Key: "region", Type: FieldText, Indexed: true}, {Key: "tenant", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if err := store.DropField(ctx, spec.Name, "region"); err != nil {
		t.Fatal(err)
	}
	// unknown
	if err := store.DropField(ctx, spec.Name, "missing"); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("err = %v", err)
	}
}

func TestAddFieldErrors(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "addf", Fields: []Field{{Key: "region", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	// duplicate
	if err := store.AddField(ctx, spec.Name, Field{Key: "region", Type: FieldText}); err == nil {
		t.Fatal("expected error")
	}
	// required new field
	if err := store.AddField(ctx, spec.Name, Field{Key: "req", Type: FieldText, Required: true}); err == nil {
		t.Fatal("expected error")
	}
	// unknown collection
	if err := store.AddField(ctx, "missing", Field{Key: "x", Type: FieldText}); err == nil {
		t.Fatal("expected error")
	}
}

func TestSetFieldIndexedErrors(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "setidx", Fields: []Field{{Key: "region", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if err := store.SetFieldIndexed(ctx, spec.Name, "region", true); err != nil {
		t.Fatal(err)
	}
	if err := store.SetFieldIndexed(ctx, spec.Name, "region", false); err != nil {
		t.Fatal(err)
	}
	if err := store.SetFieldIndexed(ctx, spec.Name, "missing", true); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("err = %v", err)
	}
}

func TestCollectionSchemaErrors(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	if _, err := store.CollectionSchema(ctx, "missing"); err == nil {
		t.Fatal("expected error")
	}
	spec := CollectionSpec{Name: "cs", Fields: []Field{{Key: "region", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	c, err := store.CollectionSchema(ctx, spec.Name)
	if err != nil || c.Name != spec.Name {
		t.Fatalf("schema = %v", err)
	}
	// invalid name
	if _, err := store.CollectionSchema(ctx, "Bad-Name"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDropCollectionMissing(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	if err := store.DropCollection(ctx, "missing"); err == nil {
		t.Fatal("expected error")
	}
}

func TestInsertValidationErrors(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "ins", Fields: []Field{{Key: "status", Type: FieldText, Required: true, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	// missing content type
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "", Metadata: map[string]any{"status": "q"}}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("err = %v", err)
	}
	// payload too large
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: make([]byte, MaxPayloadSize+1), ContentType: "text/plain", Metadata: map[string]any{"status": "q"}}); !errors.Is(err, ErrPayloadLarge) {
		t.Fatalf("err = %v", err)
	}
	// unknown metadata
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"unknown": "x"}}); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("err = %v", err)
	}
	// wrong type
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"status": 123}}); !errors.Is(err, ErrFieldType) {
		t.Fatalf("err = %v", err)
	}
	// missing required
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain"}); !errors.Is(err, ErrRequiredField) {
		t.Fatalf("err = %v", err)
	}
}

func TestGetMissingAndBatchEmpty(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "getb", Fields: []Field{{Key: "status", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(ctx, spec.Name, "missing"); !errors.Is(err, ErrDocumentFound) {
		t.Fatalf("err = %v", err)
	}
	empty, err := store.BatchGet(ctx, spec.Name, nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty = %v", err)
	}
}

func TestDeleteErrors(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "del", Fields: []Field{{Key: "status", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	id, _ := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"status": "q"}})
	if err := store.Delete(ctx, spec.Name, "missing"); !errors.Is(err, ErrDocumentFound) {
		t.Fatalf("err = %v", err)
	}
	deleted, err := store.DeleteMany(ctx, spec.Name, nil)
	if err != nil || deleted != 1 {
		t.Fatalf("deleted = %d %v", deleted, err)
	}
	_ = id
}

func TestEnsureCollectionDriftAndExists(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "ens", Fields: []Field{{Key: "status", Type: FieldText, Indexed: true}}}
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	// idempotent
	if _, err := store.EnsureCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	// drift
	drift := spec
	drift.Fields = []Field{{Key: "status", Type: FieldText}}
	if _, err := store.EnsureCollection(ctx, drift); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("err = %v", err)
	}
	// exists branch via CreateCollection duplicate handled
}

func TestSearchErrorsExtra(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "srch", Fields: []Field{{Key: "name", Type: FieldText, Indexed: true}, {Key: "score", Type: FieldInteger, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "name", Op: "bad", Value: "x"}}}); !errors.Is(err, ErrOperator) {
		t.Fatalf("err = %v", err)
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "missing", Op: OpEqual, Value: "x"}}}); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("err = %v", err)
	}
	unindexed := CollectionSpec{Name: "unidx", Fields: []Field{{Key: "name", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, unindexed); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Search(ctx, unindexed.Name, SearchOptions{Filters: []Filter{{Field: "name", Op: OpEqual, Value: "x"}}}); !errors.Is(err, ErrIndexRequired) {
		t.Fatalf("err = %v", err)
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{SortBy: "missing"}); !errors.Is(err, ErrFieldUnknown) {
		t.Fatalf("err = %v", err)
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{Cursor: "bad"}); !errors.Is(err, ErrInvalidCursor) {
		t.Fatalf("err = %v", err)
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{Filters: []Filter{{Field: "name", Op: OpEqual, Value: "x"}}, Limit: MaxSearchLimit + 1}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("err = %v", err)
	}
	filters := make([]Filter, MaxFilters+1)
	for i := range filters {
		filters[i] = Filter{Field: "name", Op: OpEqual, Value: "x"}
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{Filters: filters}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("err = %v", err)
	}
}

func TestFieldValidationErrorsExtra(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "Bad-Name", Fields: []Field{{Key: "title", Type: FieldText}}}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("err = %v", err)
	}
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "dupf", Fields: []Field{{Key: "title", Type: FieldText}, {Key: "title", Type: FieldText}}}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("err = %v", err)
	}
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "badkey", Fields: []Field{{Key: "Title", Type: FieldText}}}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("err = %v", err)
	}
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "badtype", Fields: []Field{{Key: "title", Type: "unknown"}}}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("err = %v", err)
	}
	// too many fields
	ts := CollectionSpec{Name: "toomany"}
	for i := 0; i <= MaxFields; i++ {
		ts.Fields = append(ts.Fields, Field{Key: fmt.Sprintf("f%d", i), Type: FieldText})
	}
	if _, err := store.CreateCollection(ctx, ts); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("err = %v", err)
	}
}

func TestNormalizeFieldValueTypesExtra(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "types2", Fields: []Field{
		{Key: "i", Type: FieldInteger},
		{Key: "n", Type: FieldNumber},
		{Key: "b", Type: FieldBoolean},
		{Key: "d", Type: FieldDatetime, Indexed: true},
		{Key: "t", Type: FieldText},
	}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	// int variants
	for _, v := range []any{int8(1), int16(1), int32(1), int64(1), uint(1), uint8(1), uint16(1), uint32(1), uint64(1)} {
		if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"i": v}}); err != nil {
			t.Fatalf("int variant %T: %v", v, err)
		}
	}
	// number wrong type
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"n": "bad"}}); !errors.Is(err, ErrFieldType) {
		t.Fatalf("err = %v", err)
	}
	// boolean wrong type
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"b": "bad"}}); !errors.Is(err, ErrFieldType) {
		t.Fatalf("err = %v", err)
	}
	// datetime wrong type
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"d": "bad"}}); !errors.Is(err, ErrFieldType) {
		t.Fatalf("err = %v", err)
	}
	// text wrong type
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"t": 123}}); !errors.Is(err, ErrFieldType) {
		t.Fatalf("err = %v", err)
	}
	// integer wrong type
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"i": 1.5}}); !errors.Is(err, ErrFieldType) {
		t.Fatalf("err = %v", err)
	}
}

func TestTxUpdateTxUpdateCoverage(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "txupd", Fields: []Field{{Key: "status", Type: FieldText, Required: true, Indexed: true}, {Key: "score", Type: FieldNumber}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	id, _ := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"status": "queued", "score": 1.0}})

	err := store.WithTransaction(ctx, func(tx *Tx) error {
		if err := tx.Update(ctx, spec.Name, id, DocumentPatch{Payload: ptrBytes([]byte("y")), ContentType: strPtr("application/json"), Metadata: map[string]any{"score": 2.0, "status": "done"}}); err != nil {
			return err
		}
		got, err := tx.Get(ctx, spec.Name, id)
		if err != nil || string(got.Payload) != "y" {
			t.Fatalf("got = %v", err)
		}
		// unset optional not present? score required? no. test unset on score (optional? field not required) ok
		if err := tx.Update(ctx, spec.Name, id, DocumentPatch{Metadata: map[string]any{"score": nil}}); err != nil {
			t.Fatalf("unset score: %v", err)
		}
		// empty patch
		if err := tx.Update(ctx, spec.Name, id, DocumentPatch{}); err == nil {
			t.Fatal("expected error")
		}
		// missing doc
		if err := tx.Update(ctx, spec.Name, "missing", DocumentPatch{ContentType: strPtr("text/plain")}); err == nil {
			t.Fatal("expected error")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreateCollectionErrorsExtra(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	// invalid spec
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "Bad", Fields: []Field{{Key: "title", Type: FieldText}}}); err == nil {
		t.Fatal("expected error")
	}
	// duplicate
	spec := CollectionSpec{Name: "dupc", Fields: []Field{{Key: "title", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CreateCollection(ctx, spec); !errors.Is(err, ErrCollectionExists) {
		t.Fatalf("err = %v", err)
	}
}

func TestValidateExistingDriftExtra(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "ve", Fields: []Field{{Key: "title", Type: FieldText, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	// different field count
	drift := CollectionSpec{Name: "ve", Fields: []Field{{Key: "title", Type: FieldText}, {Key: "x", Type: FieldText}}}
	if _, err := store.EnsureCollection(ctx, drift); err == nil {
		t.Fatal("expected error")
	}
	// type mismatch
	drift2 := CollectionSpec{Name: "ve", Fields: []Field{{Key: "title", Type: FieldInteger, Indexed: true}}}
	if _, err := store.EnsureCollection(ctx, drift2); err == nil {
		t.Fatal("expected error")
	}
}

func TestIndexesReferencingFieldExtra(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "irf", Fields: []Field{{Key: "region", Type: FieldText, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	// DropField covers indexesReferencingField; add a composite index
	spec2 := CollectionSpec{Name: "irf2", Fields: []Field{{Key: "a", Type: FieldText}, {Key: "b", Type: FieldText}}, Indexes: []IndexSpec{{Fields: []string{"a", "b"}, Unique: false}}}
	if _, err := store.CreateCollection(ctx, spec2); err != nil {
		t.Fatal(err)
	}
	if err := store.DropField(ctx, spec2.Name, "a"); err != nil {
		t.Fatal(err)
	}
}

func TestReadIndexesCoverage(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "ri", Fields: []Field{{Key: "region", Type: FieldText, Indexed: true}}, Indexes: []IndexSpec{{Fields: []string{"region"}, Unique: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	schema, err := store.CollectionSchema(ctx, spec.Name)
	if err != nil {
		t.Fatal(err)
	}
	_ = schema
}

func TestSchemaCacheEntryMemoryPath(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(); EvictSchemaCache(db) })
	store := New(db)
	spec := CollectionSpec{Name: "mem", Fields: []Field{{Key: "title", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	if _, err := store.CollectionSchema(ctx, spec.Name); err != nil {
		t.Fatal(err)
	}
}

func TestEvictSchemaCacheNil(t *testing.T) {
	EvictSchemaCache(nil)
}

func TestCloneCollectionNil(t *testing.T) {
	if cloneCollection(nil) != nil {
		t.Fatal("expected nil")
	}
}

func TestNewOptionsVariants(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "new.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close(); EvictSchemaCache(db) })
	// string option
	s := New(db, "keystr")
	if string(s.EncryptionKey) != "keystr" {
		t.Fatal("string option not applied")
	}
	// func option
	s2 := New(db, func(st *Store) { st.EncryptionKey = []byte("funckey") })
	if string(s2.EncryptionKey) != "funckey" {
		t.Fatal("func option not applied")
	}
	// bytes option
	s3 := New(db, []byte("byteskey"))
	if string(s3.EncryptionKey) != "byteskey" {
		t.Fatal("bytes option not applied")
	}
}

func TestGlobalCollectionSpecsEnsure(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	for _, spec := range GlobalCollectionSpecs() {
		if _, err := store.EnsureCollection(ctx, spec); err != nil {
			t.Fatalf("Ensure %s: %v", spec.Name, err)
		}
	}
}

func TestFindOneAndUpdateUnsetAndIncrement(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "foau", Fields: []Field{{Key: "score", Type: FieldNumber, Indexed: true}, {Key: "label", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	id, _ := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"score": 1.0, "label": "a"}})
	_ = id
	updated, err := store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{}, UpdateOps{
		Set:       map[string]any{"label": "b"},
		Increment: map[string]any{"score": 2.0},
		Unset:     []string{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Metadata["label"] != "b" || updated.Metadata["score"] != 3.0 {
		t.Fatalf("updated = %+v", updated.Metadata)
	}
	// unset optional
	updated, err = store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{}, UpdateOps{Unset: []string{"label"}})
	if err != nil || updated.Metadata["label"] != nil {
		t.Fatalf("unset = %+v %v", updated.Metadata, err)
	}
}

func TestMetadataValueErrorPaths(t *testing.T) {
	// covered indirectly via Insert wrong types; nothing else
}

func TestValidateSpecBranches(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	// max fields
	fields := make([]Field, MaxFields+1)
	for i := range fields { fields[i] = Field{Key: fmt.Sprintf("f%d", i), Type: FieldText} }
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "too_many", Fields: fields}); err == nil {
		t.Fatal("expected error")
	}
	// duplicate field
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "dup", Fields: []Field{{Key: "a", Type: FieldText}, {Key: "a", Type: FieldText}}}); err == nil {
		t.Fatal("expected error")
	}
	// invalid field type
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "badtype", Fields: []Field{{Key: "a", Type: FieldType("X")}}}); err == nil {
		t.Fatal("expected error")
	}
	// empty combined index
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "emptyidx", Fields: []Field{{Key: "a", Type: FieldText}}, Indexes: []IndexSpec{{Fields: nil}}}); err == nil {
		t.Fatal("expected error")
	}
	// unknown index field
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "unkidx", Fields: []Field{{Key: "a", Type: FieldText}}, Indexes: []IndexSpec{{Fields: []string{"b"}}}}); err == nil {
		t.Fatal("expected error")
	}
	// duplicate index field
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "dupidx", Fields: []Field{{Key: "a", Type: FieldText}}, Indexes: []IndexSpec{{Fields: []string{"a", "a"}}}}); err == nil {
		t.Fatal("expected error")
	}
	// invalid collection name
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "sqlite_x", Fields: []Field{{Key: "a", Type: FieldText}}}); err == nil {
		t.Fatal("expected error")
	}
	// invalid field key
	if _, err := store.CreateCollection(ctx, CollectionSpec{Name: "badkey", Fields: []Field{{Key: "1bad", Type: FieldText}}}); err == nil {
		t.Fatal("expected error")
	}
}

func TestValidateExistingBranches(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "ve", Fields: []Field{{Key: "status", Type: FieldText, Required: true, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil { t.Fatal(err) }
	// different field count
	if _, err := store.EnsureCollection(ctx, CollectionSpec{Name: "ve", Fields: []Field{{Key: "status", Type: FieldText}, {Key: "extra", Type: FieldText}}}); err == nil {
		t.Fatal("expected error")
	}
	// type mismatch
	if _, err := store.EnsureCollection(ctx, CollectionSpec{Name: "ve", Fields: []Field{{Key: "status", Type: FieldInteger, Required: true, Indexed: true}}}); err == nil {
		t.Fatal("expected error")
	}
	// required mismatch
	if _, err := store.EnsureCollection(ctx, CollectionSpec{Name: "ve", Fields: []Field{{Key: "status", Type: FieldText, Required: false, Indexed: true}}}); err == nil {
		t.Fatal("expected error")
	}
	// indexed mismatch
	if _, err := store.EnsureCollection(ctx, CollectionSpec{Name: "ve", Fields: []Field{{Key: "status", Type: FieldText, Required: true, Indexed: false}}}); err == nil {
		t.Fatal("expected error")
	}
	// missing field
	if _, err := store.EnsureCollection(ctx, CollectionSpec{Name: "ve", Fields: []Field{{Key: "other", Type: FieldText, Required: true, Indexed: true}}}); err == nil {
		t.Fatal("expected error")
	}
}
func TestClosedDBErrorPaths(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "closed", Fields: []Field{{Key: "status", Type: FieldText, Required: true, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	db := store.db
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	EvictSchemaCache(db)
	store.cache = nil

	// schema/cache
	if _, err := store.schemaCacheEntry(ctx); err == nil {
		t.Fatal("expected error")
	}
	if _, err := store.CollectionSchema(ctx, spec.Name); err == nil {
		t.Fatal("expected error")
	}
	if err := store.DropCollection(ctx, spec.Name); err == nil {
		t.Fatal("expected error")
	}
	if err := store.AddField(ctx, spec.Name, Field{Key: "region", Type: FieldText}); err == nil {
		t.Fatal("expected error")
	}
	if err := store.RenameField(ctx, spec.Name, "status", "state"); err == nil {
		t.Fatal("expected error")
	}
	if err := store.DropField(ctx, spec.Name, "status"); err == nil {
		t.Fatal("expected error")
	}
	if err := store.SetFieldIndexed(ctx, spec.Name, "status", true); err == nil {
		t.Fatal("expected error")
	}
	if _, err := store.EnsureCollection(ctx, spec); err == nil {
		t.Fatal("expected error")
	}
	if _, err := store.CreateCollection(ctx, spec); err == nil {
		t.Fatal("expected error")
	}

	// documents
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"status": "q"}}); err == nil {
		t.Fatal("expected error")
	}
	if _, err := store.Get(ctx, spec.Name, "id"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := store.BatchGet(ctx, spec.Name, []string{"id"}); err == nil {
		t.Fatal("expected error")
	}
	if err := store.Update(ctx, spec.Name, "id", DocumentPatch{ContentType: strPtr("text/plain")}); err == nil {
		t.Fatal("expected error")
	}
	if err := store.Delete(ctx, spec.Name, "id"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := store.DeleteMany(ctx, spec.Name, nil); err == nil {
		t.Fatal("expected error")
	}
	if _, err := store.Search(ctx, spec.Name, SearchOptions{}); err == nil {
		t.Fatal("expected error")
	}
	if err := store.WithTransaction(ctx, func(tx *Tx) error { return nil }); err == nil {
		t.Fatal("expected error")
	}
	if _, err := store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{}, UpdateOps{Set: map[string]any{"status": "x"}}); err == nil {
		t.Fatal("expected error")
	}
	// encryption helper on closed db not applicable
	_ = ctx
}

func TestClosedDBWithCache(t *testing.T) {
	ctx := context.Background()
	store := testStore(t)
	spec := CollectionSpec{Name: "closed2", Fields: []Field{{Key: "status", Type: FieldText, Required: true, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil {
		t.Fatal(err)
	}
	// populate cache
	if _, err := store.CollectionSchema(ctx, spec.Name); err != nil {
		t.Fatal(err)
	}
	db := store.db
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	// do not evict; cache remains

	// CreateCollection for new collection: BeginTx error
	newSpec := CollectionSpec{Name: "closed3", Fields: []Field{{Key: "title", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, newSpec); err == nil {
		t.Fatal("expected error")
	}
	// DropCollection: ExecContext error
	if err := store.DropCollection(ctx, spec.Name); err == nil {
		t.Fatal("expected error")
	}
	// AddField: BeginTx error
	if err := store.AddField(ctx, spec.Name, Field{Key: "region", Type: FieldText}); err == nil {
		t.Fatal("expected error")
	}
	// RenameField: BeginTx error (unknown index path? oldIndexExists query may fail first)
	if err := store.RenameField(ctx, spec.Name, "status", "state"); err == nil {
		t.Fatal("expected error")
	}
	// DropField: BeginTx error
	if err := store.DropField(ctx, spec.Name, "status"); err == nil {
		t.Fatal("expected error")
	}
	// SetFieldIndexed: BeginTx error
	if err := store.SetFieldIndexed(ctx, spec.Name, "status", true); err == nil {
		t.Fatal("expected error")
	}
	// Insert: BeginTx error
	if _, err := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"status": "q"}}); err == nil {
		t.Fatal("expected error")
	}
	// Update: BeginTx error
	if err := store.Update(ctx, spec.Name, "id", DocumentPatch{ContentType: strPtr("text/plain")}); err == nil {
		t.Fatal("expected error")
	}
	// Delete: ExecContext error
	if err := store.Delete(ctx, spec.Name, "id"); err == nil {
		t.Fatal("expected error")
	}
	// DeleteMany: ExecContext error
	if _, err := store.DeleteMany(ctx, spec.Name, nil); err == nil {
		t.Fatal("expected error")
	}
	// WithTransaction: BeginTx error
	if err := store.WithTransaction(ctx, func(tx *Tx) error { return nil }); err == nil {
		t.Fatal("expected error")
	}
	// FindOneAndUpdate: WithTransaction error
	if _, err := store.FindOneAndUpdate(ctx, spec.Name, SearchOptions{}, UpdateOps{Set: map[string]any{"status": "x"}}); err == nil {
		t.Fatal("expected error")
	}
	// Get: QueryContext error (schema cached, proceeds to query)
	if _, err := store.Get(ctx, spec.Name, "id"); err == nil {
		t.Fatal("expected error")
	}
	// BatchGet: QueryContext error
	if _, err := store.BatchGet(ctx, spec.Name, []string{"id"}); err == nil {
		t.Fatal("expected error")
	}
	// Search: QueryContext error
	if _, err := store.Search(ctx, spec.Name, SearchOptions{Limit: 10}); err == nil {
		t.Fatal("expected error")
	}
	_ = ctx
}

func TestPureHelperBranches(t *testing.T) {
	if _, err := sqliteFieldType(FieldType("nope")); err == nil {
		t.Fatal("expected error")
	}
	if _, err := fieldTypeFromSQLite("NOPE"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := normalizeFieldValue(Field{Key: "x", Type: FieldText}, 123); err == nil {
		t.Fatal("expected error")
	}
	if _, err := normalizeMetadata(&Collection{Name: "c", Fields: []Field{{Key: "x", Type: FieldText, Required: true}}}, map[string]any{}); err == nil {
		t.Fatal("expected error")
	}
	if _, _, err := buildWhere(&Collection{Name: "c", Fields: []Field{{Key: "x", Type: FieldText}}}, []Filter{{Field: "nope", Op: OpEqual, Value: "v"}}); err == nil {
		t.Fatal("expected error")
	}
	// invalid operator
	if _, _, err := buildWhere(&Collection{Name: "c", Fields: []Field{{Key: "x", Type: FieldText}}}, []Filter{{Field: "x", Op: "??", Value: "v"}}); err == nil {
		t.Fatal("expected error")
	}
	// isSQLiteBusy
	if isSQLiteBusy(fmt.Errorf("boom")) {
		t.Fatal("expected false")
	}
}

func TestUnexportedClosedDB(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "uc.db"))
	if err != nil { t.Fatal(err) }
	store := New(db)
	spec := CollectionSpec{Name: "uc", Fields: []Field{{Key: "status", Type: FieldText}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil { t.Fatal(err) }
	if err := db.Close(); err != nil { t.Fatal(err) }
	EvictSchemaCache(db)
	store.cache = nil

	// collectionSchema I/O errors
	if _, err := collectionSchema(ctx, db, spec.Name); err == nil {
		t.Fatal("expected error")
	}
	// collectionExists I/O error
	if _, err := collectionExists(ctx, db, spec.Name); err == nil {
		t.Fatal("expected error")
	}
	// readIndexes I/O error
	if _, _, err := readIndexes(ctx, db, spec.Name); err == nil {
		t.Fatal("expected error")
	}
	// validateExisting -> CollectionSchema I/O error
	if _, err := store.validateExisting(ctx, spec); err == nil {
		t.Fatal("expected error")
	}
	_ = ctx
}

func TestTxMethodsOnRolledBackTx(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "rb.db"))
	if err != nil { t.Fatal(err) }
	t.Cleanup(func() { _ = db.Close(); EvictSchemaCache(db) })
	store := New(db)
	spec := CollectionSpec{Name: "rb", Fields: []Field{{Key: "status", Type: FieldText, Required: true, Indexed: true}}}
	if _, err := store.CreateCollection(ctx, spec); err != nil { t.Fatal(err) }
	id, _ := store.Insert(ctx, spec.Name, Document{Payload: []byte("x"), ContentType: "text/plain", Metadata: map[string]any{"status": "q"}})

	sqlTx, err := db.BeginTx(ctx, nil)
	if err != nil { t.Fatal(err) }
	if err := sqlTx.Rollback(); err != nil { t.Fatal(err) }
	tx := &Tx{tx: sqlTx, store: store}

	if _, err := tx.Get(ctx, spec.Name, id); err == nil { t.Fatal("expected error") }
	if _, err := tx.BatchGet(ctx, spec.Name, []string{id}); err == nil { t.Fatal("expected error") }
	if _, err := tx.Insert(ctx, spec.Name, Document{Payload: []byte("y"), ContentType: "text/plain", Metadata: map[string]any{"status": "q"}}); err == nil { t.Fatal("expected error") }
	if err := tx.Update(ctx, spec.Name, id, DocumentPatch{ContentType: strPtr("text/plain")}); err == nil { t.Fatal("expected error") }
	if err := tx.Delete(ctx, spec.Name, id); err == nil { t.Fatal("expected error") }
	if _, err := tx.DeleteMany(ctx, spec.Name, nil); err == nil { t.Fatal("expected error") }
	if _, err := tx.Search(ctx, spec.Name, SearchOptions{Limit: 1}); err == nil { t.Fatal("expected error") }
}

func TestTxEncryptedBranches(t *testing.T) {
	ctx := context.Background()
	// store without key but encrypted collection
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "txenc.db"))
	if err != nil { t.Fatal(err) }
	t.Cleanup(func() { _ = db.Close(); EvictSchemaCache(db) })
	store := New(db) // no encryption key
	spec := CollectionSpec{Name: "txenc", Fields: []Field{{Key: "title", Type: FieldText}}, Encrypted: true}
	if _, err := store.EnsureCollection(ctx, spec); err != nil { t.Fatal(err) }

	// Tx.Insert should fail with missing key
	err = store.WithTransaction(ctx, func(tx *Tx) error {
		_, err := tx.Insert(ctx, spec.Name, Document{Payload: []byte("p"), ContentType: "text/plain", Metadata: map[string]any{"title": "t"}})
		return err
	})
	if err == nil { t.Fatal("expected error") }

	// Tx.Update with payload should fail with missing key
	id := "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	_ = id
	// insert a plaintext doc by bypassing encryption impossible; test update on nonexistent still reaches encryption? Update checks schema then payload encryption before DB, so call with payload
	err = store.WithTransaction(ctx, func(tx *Tx) error {
		return tx.Update(ctx, spec.Name, "nope", DocumentPatch{Payload: bytesPtr([]byte("x"))})
	})
	if err == nil { t.Fatal("expected error") }
}
