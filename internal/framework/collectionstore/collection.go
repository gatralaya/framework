// Package collectionstore — penyimpanan dokumen koleksi berbasis SQLite.
package collectionstore

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	appid "github.com/gatralaya/framework/internal/framework/id"
)

const (
	MaxPayloadSize = 1 << 20
	MaxFields      = 100
	MaxFilters     = 20
	MaxSearchLimit = 100
)

var (
	ErrInvalidSpec          = errors.New("spesifikasi koleksi tidak valid")
	ErrCollectionExists     = errors.New("koleksi sudah ada")
	ErrCollectionFound      = errors.New("koleksi tidak ditemukan")
	ErrDocumentFound        = errors.New("dokumen tidak ditemukan")
	ErrFieldUnknown         = errors.New("field tidak dikenal")
	ErrFieldType            = errors.New("tipe nilai field tidak cocok")
	ErrRequiredField        = errors.New("field wajib tidak boleh kosong")
	ErrPayloadLarge         = errors.New("payload melebihi batas 1 MiB")
	ErrEncryptionKeyMissing = errors.New("kunci enkripsi payload tidak tersedia")
	ErrPayloadDecryption    = errors.New("payload tidak dapat didekripsi")
	ErrOperator             = errors.New("operator pencarian tidak didukung")
	ErrIndexRequired        = errors.New("field harus berindeks untuk pencarian")
	ErrInvalidCursor        = errors.New("cursor pencarian tidak valid")
)

type FieldType string

const (
	FieldText     FieldType = "text"
	FieldInteger  FieldType = "integer"
	FieldNumber   FieldType = "number"
	FieldBoolean  FieldType = "boolean"
	FieldDatetime FieldType = "datetime"
)

type Field struct {
	Key      string
	Type     FieldType
	Required bool
	Indexed  bool
}

type IndexSpec struct {
	Fields []string
	Unique bool
}

type CollectionSpec struct {
	Name    string
	Fields  []Field
	Indexes []IndexSpec

	// Encrypted mengaktifkan enkripsi payload pada koleksi ini.
	Encrypted bool
	// Alias yang umum dipakai untuk opsi enkripsi payload.
	EncryptPayload   bool
	EncryptedPayload bool
	PayloadEncrypted bool
	EncryptPayloads  bool
	// EncryptionKey adalah kunci opsional yang khusus dipakai koleksi ini.
	EncryptionKey []byte
}

type Collection struct {
	Name      string
	Fields    []Field
	Indexes   []IndexSpec
	Encrypted bool
}

type Document struct {
	ID          string
	Payload     []byte
	ContentType string
	Metadata    map[string]any
}

type Record struct {
	ID          string
	Payload     []byte
	ContentType string
	Metadata    map[string]any
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type DocumentPatch struct {
	Payload     *[]byte
	ContentType *string
	Metadata    map[string]any
}

type UpdateOps struct {
	Set       map[string]any
	Unset     []string
	Increment map[string]any
}

type Operator string

const (
	OpEqual     Operator = "eq"
	OpNotEqual  Operator = "ne"
	OpLess      Operator = "lt"
	OpLessEq    Operator = "lte"
	OpGreater   Operator = "gt"
	OpGreaterEq Operator = "gte"
	OpPrefix    Operator = "prefix"
)

type Filter struct {
	Field string
	Op    Operator
	Value any
}

type SearchOptions struct {
	Filters []Filter
	SortBy  string
	Desc    bool
	Limit   int
	Cursor  string
}

type SearchResult struct {
	Documents  []Record
	NextCursor string
}

type Store struct {
	db             *sql.DB
	cacheMu        sync.Mutex
	cache          *schemaCacheEntry
	EncryptionKey  []byte
	keysMu         sync.Mutex
	collectionKeys map[string][]byte
}

type schemaCacheEntry struct {
	mu        sync.Mutex
	key       string
	schemas   map[string]*Collection
	databases map[*sql.DB]struct{}
	encrypted map[string]bool
}

// New membuat Store yang terikat pada satu database SQLite.
// Opsi tambahan dapat diberikan sebagai []byte, string, atau Option.
func New(db *sql.DB, options ...any) *Store {
	store := &Store{db: db}
	for _, option := range options {
		switch value := option.(type) {
		case []byte:
			store.EncryptionKey = append([]byte(nil), value...)
		case string:
			store.EncryptionKey = []byte(value)
		case Option:
			value(store)
		case func(*Store):
			value(store)
		}
	}
	return store
}

var schemaCaches = struct {
	sync.Mutex
	entries   map[string]*schemaCacheEntry
	databases map[*sql.DB]*schemaCacheEntry
}{
	entries:   make(map[string]*schemaCacheEntry),
	databases: make(map[*sql.DB]*schemaCacheEntry),
}

func (s *Store) schemaCacheEntry(ctx context.Context) (*schemaCacheEntry, error) {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()
	if s.cache != nil {
		return s.cache, nil
	}

	rows, err := s.db.QueryContext(ctx, "PRAGMA database_list")
	if err != nil {
		return nil, err
	}
	var mainPath string
	for rows.Next() {
		var sequence int
		var name, path string
		if err := rows.Scan(&sequence, &name, &path); err != nil {
			_ = rows.Close()
			return nil, err
		}
		if name == "main" {
			mainPath = path
			break
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	key := fmt.Sprintf("memory:%p", s.db)
	if mainPath != "" {
		path, err := filepath.Abs(filepath.Clean(mainPath))
		if err != nil {
			return nil, err
		}
		key = "file:" + path
	}

	schemaCaches.Lock()
	defer schemaCaches.Unlock()
	entry := schemaCaches.databases[s.db]
	if entry == nil {
		entry = schemaCaches.entries[key]
	}
	if entry == nil {
		entry = &schemaCacheEntry{
			key:       key,
			schemas:   make(map[string]*Collection),
			databases: make(map[*sql.DB]struct{}),
			encrypted: make(map[string]bool),
		}
		schemaCaches.entries[key] = entry
	}
	entry.databases[s.db] = struct{}{}
	schemaCaches.databases[s.db] = entry
	s.cache = entry
	return entry, nil
}

// EvictSchemaCache releases the cache reference for a closed SQLite pool.
// Shared file-backed entries remain until every registered pool is closed.
func EvictSchemaCache(db *sql.DB) {
	if db == nil {
		return
	}
	schemaCaches.Lock()
	entry := schemaCaches.databases[db]
	if entry == nil {
		schemaCaches.Unlock()
		return
	}
	delete(schemaCaches.databases, db)
	delete(entry.databases, db)
	evict := len(entry.databases) == 0 && schemaCaches.entries[entry.key] == entry
	if evict {
		delete(schemaCaches.entries, entry.key)
	}
	schemaCaches.Unlock()
	if evict {
		entry.mu.Lock()
		clear(entry.schemas)
		clear(entry.encrypted)
		entry.mu.Unlock()
	}
}

func cloneCollection(collection *Collection) *Collection {
	if collection == nil {
		return nil
	}
	return &Collection{
		Name:      collection.Name,
		Fields:    cloneFields(collection.Fields),
		Indexes:   cloneIndexes(collection.Indexes),
		Encrypted: collection.Encrypted,
	}
}

func cloneFields(fields []Field) []Field {
	return append([]Field(nil), fields...)
}

func cloneIndexes(indexes []IndexSpec) []IndexSpec {
	cloned := make([]IndexSpec, len(indexes))
	for i, index := range indexes {
		cloned[i] = IndexSpec{
			Fields: append([]string(nil), index.Fields...),
			Unique: index.Unique,
		}
	}
	return cloned
}

// Tx menyediakan operasi dokumen dalam satu transaksi SQLite.
type Tx struct {
	tx    *sql.Tx
	store *Store
}

var collectionNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,62}$`)
var fieldKeyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)

// EnsureCollection membuat koleksi bila belum ada dan menolak schema drift.
func (s *Store) EnsureCollection(ctx context.Context, spec CollectionSpec) (*Collection, error) {
	if err := validateSpec(spec); err != nil {
		return nil, err
	}
	exists, err := s.collectionExists(ctx, spec.Name)
	if err != nil {
		return nil, err
	}
	if exists {
		collection, err := s.validateExisting(ctx, spec)
		if err != nil {
			return nil, err
		}
		s.registerCollectionEncryption(ctx, spec.Name, spec)
		if collection != nil {
			encrypted, _, _ := s.encryptionFor(ctx, spec.Name)
			collection.Encrypted = encrypted
		}
		return collection, nil
	}
	collection, err := s.CreateCollection(ctx, spec)
	if errors.Is(err, ErrCollectionExists) {
		collection, err = s.validateExisting(ctx, spec)
		if err == nil {
			s.registerCollectionEncryption(ctx, spec.Name, spec)
			if collection != nil {
				encrypted, _, _ := s.encryptionFor(ctx, spec.Name)
				collection.Encrypted = encrypted
			}
		}
		return collection, err
	}
	if err == nil && collection != nil {
		collection.Encrypted = specEncrypted(spec)
	}
	return collection, err
}

// CreateCollection membuat tabel koleksi beserta indeksnya secara atomik.
func (s *Store) CreateCollection(ctx context.Context, spec CollectionSpec) (*Collection, error) {
	if err := validateSpec(spec); err != nil {
		return nil, err
	}
	cache, err := s.schemaCacheEntry(ctx)
	if err != nil {
		return nil, err
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	exists, err := objectExists(ctx, tx, spec.Name)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("%w: %s", ErrCollectionExists, spec.Name)
	}

	table := quoteIdentifier(spec.Name)
	var b strings.Builder
	fmt.Fprintf(&b, "CREATE TABLE %s (\n", table)
	b.WriteString("    id TEXT PRIMARY KEY NOT NULL,\n")
	b.WriteString("    payload BLOB NOT NULL,\n")
	b.WriteString("    content_type TEXT NOT NULL,\n")
	b.WriteString("    created_at TEXT NOT NULL,\n")
	b.WriteString("    updated_at TEXT NOT NULL")
	for _, field := range spec.Fields {
		sqlType, err := sqliteFieldType(field.Type)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&b, ",\n    %s %s", quoteIdentifier("meta_"+field.Key), sqlType)
		if field.Required {
			b.WriteString(" NOT NULL")
		}
		if field.Type == FieldBoolean {
			fmt.Fprintf(&b, " CHECK (%s IN (0, 1))", quoteIdentifier("meta_"+field.Key))
		}
	}
	b.WriteString("\n)")
	if _, err := tx.ExecContext(ctx, b.String()); err != nil {
		return nil, err
	}

	for _, field := range spec.Fields {
		if field.Indexed {
			if err := createColumnIndex(ctx, tx, spec.Name, []string{field.Key}, false); err != nil {
				return nil, err
			}
		}
	}
	for i, index := range spec.Indexes {
		if err := createNamedIndex(ctx, tx, spec.Name, i, index.Fields, index.Unique); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	delete(cache.schemas, spec.Name)
	if cache.encrypted == nil {
		cache.encrypted = make(map[string]bool)
	}
	encrypted := specEncrypted(spec)
	cache.encrypted[spec.Name] = encrypted
	if encrypted && len(spec.EncryptionKey) > 0 {
		s.keysMu.Lock()
		if s.collectionKeys == nil {
			s.collectionKeys = make(map[string][]byte)
		}
		s.collectionKeys[spec.Name] = append([]byte(nil), spec.EncryptionKey...)
		s.keysMu.Unlock()
	}
	collection := &Collection{
		Name:      spec.Name,
		Fields:    cloneFields(spec.Fields),
		Indexes:   cloneIndexes(spec.Indexes),
		Encrypted: encrypted,
	}
	return cloneCollection(collection), nil
}

// CollectionSchema membaca definisi koleksi dari PRAGMA SQLite.
func (s *Store) CollectionSchema(ctx context.Context, collectionName string) (*Collection, error) {
	if err := validateCollectionName(collectionName); err != nil {
		return nil, err
	}
	cache, err := s.schemaCacheEntry(ctx)
	if err != nil {
		return nil, err
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	return s.collectionSchemaLocked(ctx, cache, collectionName)
}

func (s *Store) collectionSchemaLocked(ctx context.Context, cache *schemaCacheEntry, collectionName string) (*Collection, error) {
	if schema := cache.schemas[collectionName]; schema != nil {
		schema.Encrypted = cache.encrypted[collectionName]
		return cloneCollection(schema), nil
	}
	schema, err := collectionSchema(ctx, s.db, collectionName)
	if err != nil {
		return nil, err
	}
	schema.Encrypted = cache.encrypted[collectionName]
	cache.schemas[collectionName] = cloneCollection(schema)
	return cloneCollection(schema), nil
}

// dbQueryer dipenuhi oleh *sql.DB maupun *sql.Tx. Skema yang dibaca di dalam
// transaksi harus memakai koneksi transaksi yang sama agar tidak memakan
// koneksi pool lain (dapat menyebabkan deadlock saat pool penuh).
type dbQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func collectionSchema(ctx context.Context, q dbQueryer, collectionName string) (*Collection, error) {
	if err := validateCollectionName(collectionName); err != nil {
		return nil, err
	}
	exists, err := collectionExists(ctx, q, collectionName)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("%w: %s", ErrCollectionFound, collectionName)
	}

	rows, err := q.QueryContext(ctx, "PRAGMA table_info("+quoteIdentifier(collectionName)+")")
	if err != nil {
		return nil, err
	}
	seenCore := map[string]bool{}
	fields := []Field{}
	for rows.Next() {
		var cid, notNull, pk int
		var name, typ string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &typ, &notNull, &defaultValue, &pk); err != nil {
			_ = rows.Close()
			return nil, err
		}
		switch name {
		case "id", "payload", "content_type", "created_at", "updated_at":
			seenCore[name] = true
		case "":
		default:
			if strings.HasPrefix(name, "meta_") {
				key := strings.TrimPrefix(name, "meta_")
				fieldType, err := fieldTypeFromSQLite(typ)
				if err != nil {
					_ = rows.Close()
					return nil, err
				}
				fields = append(fields, Field{Key: key, Type: fieldType, Required: notNull == 1})
			}
		}
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for _, name := range []string{"id", "payload", "content_type", "created_at", "updated_at"} {
		if !seenCore[name] {
			return nil, fmt.Errorf("%w: tabel %s bukan koleksi", ErrInvalidSpec, collectionName)
		}
	}

	indexed, indexes, err := readIndexes(ctx, q, collectionName)
	if err != nil {
		return nil, err
	}
	for i := range fields {
		fields[i].Indexed = indexed[fields[i].Key]
	}
	return &Collection{Name: collectionName, Fields: fields, Indexes: indexes}, nil
}

// DropCollection menghapus tabel koleksi beserta seluruh dokumen.
func (s *Store) DropCollection(ctx context.Context, collectionName string) error {
	if err := validateCollectionName(collectionName); err != nil {
		return err
	}
	cache, err := s.schemaCacheEntry(ctx)
	if err != nil {
		return err
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	exists, err := s.collectionExists(ctx, collectionName)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("%w: %s", ErrCollectionFound, collectionName)
	}
	_, err = s.db.ExecContext(ctx, "DROP TABLE "+quoteIdentifier(collectionName))
	if err == nil {
		delete(cache.schemas, collectionName)
		delete(cache.encrypted, collectionName)
	}
	return err
}

// AddField menambahkan field metadata optional ke koleksi yang ada.
func (s *Store) AddField(ctx context.Context, collectionName string, field Field) error {
	if err := validateCollectionName(collectionName); err != nil {
		return err
	}
	if err := validateField(field); err != nil {
		return err
	}
	if field.Required {
		return fmt.Errorf("%w: field baru harus optional", ErrInvalidSpec)
	}
	cache, err := s.schemaCacheEntry(ctx)
	if err != nil {
		return err
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	schema, err := s.collectionSchemaLocked(ctx, cache, collectionName)
	if err != nil {
		return err
	}
	for _, existing := range schema.Fields {
		if existing.Key == field.Key {
			return fmt.Errorf("%w: %s", ErrInvalidSpec, field.Key)
		}
	}
	sqlType, err := sqliteFieldType(field.Type)
	if err != nil {
		return err
	}
	columnDef := sqlType
	if field.Type == FieldBoolean {
		columnDef += " CHECK (" + quoteIdentifier("meta_"+field.Key) + " IN (0, 1))"
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s",
		quoteIdentifier(collectionName), quoteIdentifier("meta_"+field.Key), columnDef)); err != nil {
		return err
	}
	if field.Indexed {
		if err := createColumnIndex(ctx, tx, collectionName, []string{field.Key}, false); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	delete(cache.schemas, collectionName)
	return nil
}

// RenameField mengganti nama kolom metadata secara eksplisit.
func (s *Store) RenameField(ctx context.Context, collectionName, oldKey, newKey string) error {
	if err := validateCollectionName(collectionName); err != nil {
		return err
	}
	if err := validateFieldKey(oldKey); err != nil {
		return err
	}
	if err := validateFieldKey(newKey); err != nil {
		return err
	}
	cache, err := s.schemaCacheEntry(ctx)
	if err != nil {
		return err
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	schema, err := s.collectionSchemaLocked(ctx, cache, collectionName)
	if err != nil {
		return err
	}
	found := false
	for _, field := range schema.Fields {
		if field.Key == oldKey {
			found = true
		}
		if field.Key == newKey {
			return fmt.Errorf("%w: %s", ErrInvalidSpec, newKey)
		}
	}
	if !found {
		return fmt.Errorf("%w: %s", ErrFieldUnknown, oldKey)
	}
	oldIndexName := columnIndexName(collectionName, oldKey)
	var oldIndexExists int
	if err := s.db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type = 'index' AND name = ?)",
		oldIndexName).Scan(&oldIndexExists); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s",
		quoteIdentifier(collectionName), quoteIdentifier("meta_"+oldKey), quoteIdentifier("meta_"+newKey))); err != nil {
		return err
	}
	if oldIndexExists == 1 {
		if _, err := tx.ExecContext(ctx, "DROP INDEX IF EXISTS "+quoteIdentifier(oldIndexName)); err != nil {
			return err
		}
		if err := createColumnIndex(ctx, tx, collectionName, []string{newKey}, false); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	delete(cache.schemas, collectionName)
	return nil
}

// DropField menghapus kolom metadata beserta nilainya.
func (s *Store) DropField(ctx context.Context, collectionName, key string) error {
	if err := validateCollectionName(collectionName); err != nil {
		return err
	}
	if err := validateFieldKey(key); err != nil {
		return err
	}
	cache, err := s.schemaCacheEntry(ctx)
	if err != nil {
		return err
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	schema, err := s.collectionSchemaLocked(ctx, cache, collectionName)
	if err != nil {
		return err
	}
	found := false
	for _, field := range schema.Fields {
		if field.Key == key {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("%w: %s", ErrFieldUnknown, key)
	}
	for _, index := range schema.Indexes {
		if index.Unique && len(index.Fields) > 1 && indexContains(index.Fields, key) {
			return fmt.Errorf("%w: field %s termasuk indeks UNIQUE komposit", ErrInvalidSpec, key)
		}
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	indexes, err := indexesReferencingField(ctx, tx, collectionName, key)
	if err != nil {
		return err
	}
	for _, indexName := range indexes {
		if _, err := tx.ExecContext(ctx, "DROP INDEX "+quoteIdentifier(indexName)); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s",
		quoteIdentifier(collectionName), quoteIdentifier("meta_"+key))); err != nil {
		return err
	}
	for i, index := range schema.Indexes {
		if !indexContains(index.Fields, key) {
			continue
		}
		fields := []string{}
		for _, field := range index.Fields {
			if field != key {
				fields = append(fields, field)
			}
		}
		if len(fields) == 0 {
			continue
		}
		if err := createNamedIndex(ctx, tx, collectionName, i, fields, index.Unique); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	delete(cache.schemas, collectionName)
	return nil
}

// SetFieldIndexed menambah atau menghapus indeks satu kolom.
func (s *Store) SetFieldIndexed(ctx context.Context, collectionName, key string, indexed bool) error {
	cache, err := s.schemaCacheEntry(ctx)
	if err != nil {
		return err
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	schema, err := s.collectionSchemaLocked(ctx, cache, collectionName)
	if err != nil {
		return err
	}
	found := false
	for _, field := range schema.Fields {
		if field.Key == key {
			found = true
		}
	}
	if !found {
		return fmt.Errorf("%w: %s", ErrFieldUnknown, key)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if indexed {
		if err := createColumnIndex(ctx, tx, collectionName, []string{key}, false); err != nil {
			return err
		}
	} else {
		_, err = tx.ExecContext(ctx, "DROP INDEX IF EXISTS "+quoteIdentifier(columnIndexName(collectionName, key)))
		if err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	delete(cache.schemas, collectionName)
	return nil
}

// Insert membuat dokumen baru dan menghasilkan ID bila ID kosong.
func (s *Store) Insert(ctx context.Context, collectionName string, doc Document) (string, error) {
	if doc.ID == "" {
		id, err := newDocumentID()
		if err != nil {
			return "", err
		}
		doc.ID = id
	}
	var id string
	err := retryOnBusy(ctx, func() error {
		var insertErr error
		id, insertErr = s.insertOnce(ctx, collectionName, doc)
		return insertErr
	})
	if err != nil {
		return "", err
	}
	if id == "" {
		id = doc.ID
	}
	return id, nil
}

func (s *Store) insertOnce(ctx context.Context, collectionName string, doc Document) (string, error) {
	schema, err := s.CollectionSchema(ctx, collectionName)
	if err != nil {
		return "", err
	}
	id := doc.ID
	if id == "" {
		id, err = newDocumentID()
		if err != nil {
			return "", err
		}
	}
	metadata, err := normalizeMetadata(schema, doc.Metadata)
	if err != nil {
		return "", err
	}
	if err := validatePayload(doc.Payload); err != nil {
		return "", err
	}
	payload := doc.Payload
	encrypted, key, err := s.encryptionFor(ctx, collectionName)
	if err != nil {
		return "", err
	}
	if encrypted {
		if len(key) == 0 {
			return "", ErrEncryptionKeyMissing
		}
		payload, err = encryptPayload(key, payload)
		if err != nil {
			return "", err
		}
	}
	if strings.TrimSpace(doc.ContentType) == "" {
		return "", ErrInvalidSpec
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	if err := txInsert(ctx, tx, schema, id, payload, doc.ContentType, metadata, now, now); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return id, nil
}

// Get mengambil satu dokumen berdasarkan ID.
func (s *Store) Get(ctx context.Context, collectionName, documentID string) (*Record, error) {
	schema, err := s.CollectionSchema(ctx, collectionName)
	if err != nil {
		return nil, err
	}
	row, err := s.db.QueryContext(ctx, selectSQL(schema)+" WHERE id = ? LIMIT 1", documentID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = row.Close() }()
	if !row.Next() {
		if err := row.Err(); err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %s", ErrDocumentFound, documentID)
	}
	record, err := scanRecord(row, schema)
	if err != nil {
		return nil, err
	}
	encrypted, key, err := s.encryptionFor(ctx, collectionName)
	if err != nil {
		return nil, err
	}
	if encrypted && len(record.Payload) > 0 {
		decrypted, err := decryptPayload(key, record.Payload)
		if err != nil {
			return nil, err
		}
		record.Payload = decrypted
	}
	return &record, nil
}

// BatchGet mengambil beberapa dokumen dengan satu query.
func (s *Store) BatchGet(ctx context.Context, collectionName string, documentIDs []string) ([]Record, error) {
	schema, err := s.CollectionSchema(ctx, collectionName)
	if err != nil {
		return nil, err
	}
	if len(documentIDs) == 0 {
		return []Record{}, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(documentIDs)), ",")
	args := make([]any, len(documentIDs))
	for i, id := range documentIDs {
		args[i] = id
	}
	rows, err := s.db.QueryContext(ctx, selectSQL(schema)+" WHERE id IN ("+placeholders+")", args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	records := []Record{}
	encrypted, key, err := s.encryptionFor(ctx, collectionName)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		record, err := scanRecord(rows, schema)
		if err != nil {
			return nil, err
		}
		if encrypted && len(record.Payload) > 0 {
			decrypted, err := decryptPayload(key, record.Payload)
			if err != nil {
				return nil, err
			}
			record.Payload = decrypted
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

// Update memperbarui payload, content type, atau metadata parsial.
func (s *Store) Update(ctx context.Context, collectionName, documentID string, patch DocumentPatch) error {
	return retryOnBusy(ctx, func() error { return s.updateOnce(ctx, collectionName, documentID, patch) })
}

func (s *Store) updateOnce(ctx context.Context, collectionName, documentID string, patch DocumentPatch) error {
	schema, err := s.CollectionSchema(ctx, collectionName)
	if err != nil {
		return err
	}
	if patch.Payload != nil {
		if err := validatePayload(*patch.Payload); err != nil {
			return err
		}
		encrypted, key, err := s.encryptionFor(ctx, collectionName)
		if err != nil {
			return err
		}
		if encrypted {
			if len(key) == 0 {
				return ErrEncryptionKeyMissing
			}
			encryptedPayload, err := encryptPayload(key, *patch.Payload)
			if err != nil {
				return err
			}
			*patch.Payload = encryptedPayload
		}
	}
	if patch.ContentType != nil && strings.TrimSpace(*patch.ContentType) == "" {
		return ErrInvalidSpec
	}
	if err := validatePatchMetadata(schema, patch.Metadata); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var b strings.Builder
	b.WriteString("UPDATE " + quoteIdentifier(collectionName) + " SET ")
	args := []any{}
	parts := []string{}
	if patch.Payload != nil {
		parts = append(parts, "payload = ?")
		args = append(args, *patch.Payload)
	}
	if patch.ContentType != nil {
		parts = append(parts, "content_type = ?")
		args = append(args, *patch.ContentType)
	}
	for key, value := range patch.Metadata {
		field := findField(schema, key)
		if field == nil {
			return fmt.Errorf("%w: %s", ErrFieldUnknown, key)
		}
		if value == nil {
			if field.Required {
				return ErrRequiredField
			}
			parts = append(parts, quoteIdentifier("meta_"+key)+" = NULL")
			continue
		}
		normalized, err := normalizeFieldValue(*field, value)
		if err != nil {
			return err
		}
		parts = append(parts, quoteIdentifier("meta_"+key)+" = ?")
		args = append(args, normalized)
	}
	if patch.Payload == nil && patch.ContentType == nil && len(patch.Metadata) == 0 {
		return ErrInvalidSpec
	}
	parts = append(parts, "updated_at = ?")
	args = append(args, time.Now().UTC().Format(time.RFC3339Nano))
	b.WriteString(strings.Join(parts, ", "))
	b.WriteString(" WHERE id = ?")
	args = append(args, documentID)
	result, err := tx.ExecContext(ctx, b.String(), args...)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("%w: %s", ErrDocumentFound, documentID)
	}
	return tx.Commit()
}

// Delete menghapus satu dokumen.
func (s *Store) Delete(ctx context.Context, collectionName, documentID string) error {
	return retryOnBusy(ctx, func() error { return s.deleteOnce(ctx, collectionName, documentID) })
}

func (s *Store) deleteOnce(ctx context.Context, collectionName, documentID string) error {
	if _, err := s.CollectionSchema(ctx, collectionName); err != nil {
		return err
	}
	result, err := s.db.ExecContext(ctx, "DELETE FROM "+quoteIdentifier(collectionName)+" WHERE id = ?", documentID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("%w: %s", ErrDocumentFound, documentID)
	}
	return nil
}

// DeleteMany menghapus semua dokumen yang cocok.
func (s *Store) DeleteMany(ctx context.Context, collectionName string, filters []Filter) (int64, error) {
	var deleted int64
	err := retryOnBusy(ctx, func() error {
		var deleteErr error
		deleted, deleteErr = s.deleteManyOnce(ctx, collectionName, filters)
		return deleteErr
	})
	return deleted, err
}

func (s *Store) deleteManyOnce(ctx context.Context, collectionName string, filters []Filter) (int64, error) {
	schema, err := s.CollectionSchema(ctx, collectionName)
	if err != nil {
		return 0, err
	}
	where, args, err := buildWhere(schema, filters)
	if err != nil {
		return 0, err
	}
	result, err := s.db.ExecContext(ctx, "DELETE FROM "+quoteIdentifier(collectionName)+where, args...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Search mencari dokumen melalui metadata terindeks.
func (s *Store) Search(ctx context.Context, collectionName string, options SearchOptions) (SearchResult, error) {
	schema, err := s.CollectionSchema(ctx, collectionName)
	if err != nil {
		return SearchResult{}, err
	}
	return s.searchWithQuerier(ctx, s.db, schema, options)
}

// WithTransaction menjalankan operasi dokumen pada satu transaksi. Retry hanya
// terjadi untuk SQLITE_BUSY dan mengulang seluruh callback yang harus idempoten.
func (s *Store) WithTransaction(ctx context.Context, fn func(tx *Tx) error) error {
	return retryOnBusy(ctx, func() error { return s.withTransactionOnce(ctx, fn) })
}

func (s *Store) withTransactionOnce(ctx context.Context, fn func(tx *Tx) error) error {
	sqlTx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	tx := &Tx{tx: sqlTx, store: s}
	if err := fn(tx); err != nil {
		_ = sqlTx.Rollback()
		return err
	}
	return sqlTx.Commit()
}

// TxGet mengambil dokumen dalam transaksi.
func (tx *Tx) Get(ctx context.Context, collectionName, documentID string) (*Record, error) {
	schema, err := collectionSchema(ctx, tx.tx, collectionName)
	if err != nil {
		return nil, err
	}
	row := tx.tx.QueryRowContext(ctx, selectSQL(schema)+" WHERE id = ? LIMIT 1", documentID)
	record, err := scanRecordRow(row, schema)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("%w: %s", ErrDocumentFound, documentID)
	}
	if err != nil || record == nil {
		return record, err
	}
	encrypted, key, err := tx.store.encryptionFor(ctx, collectionName)
	if err != nil {
		return nil, err
	}
	if encrypted && len(record.Payload) > 0 {
		decrypted, err := decryptPayload(key, record.Payload)
		if err != nil {
			return nil, err
		}
		record.Payload = decrypted
	}
	return record, nil
}

// BatchGet mengambil beberapa dokumen dalam transaksi.
func (tx *Tx) BatchGet(ctx context.Context, collectionName string, documentIDs []string) ([]Record, error) {
	schema, err := collectionSchema(ctx, tx.tx, collectionName)
	if err != nil {
		return nil, err
	}
	if len(documentIDs) == 0 {
		return []Record{}, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(documentIDs)), ",")
	args := make([]any, len(documentIDs))
	for i, id := range documentIDs {
		args[i] = id
	}
	rows, err := tx.tx.QueryContext(ctx, selectSQL(schema)+" WHERE id IN ("+placeholders+")", args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	result := []Record{}
	encrypted, key, err := tx.store.encryptionFor(ctx, collectionName)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		record, err := scanRecord(rows, schema)
		if err != nil {
			return nil, err
		}
		if encrypted && len(record.Payload) > 0 {
			decrypted, err := decryptPayload(key, record.Payload)
			if err != nil {
				return nil, err
			}
			record.Payload = decrypted
		}
		result = append(result, record)
	}
	return result, rows.Err()
}

// Insert membuat dokumen dalam transaksi.
func (tx *Tx) Insert(ctx context.Context, collectionName string, doc Document) (string, error) {
	schema, err := collectionSchema(ctx, tx.tx, collectionName)
	if err != nil {
		return "", err
	}
	id := doc.ID
	if id == "" {
		id, err = newDocumentID()
		if err != nil {
			return "", err
		}
	}
	metadata, err := normalizeMetadata(schema, doc.Metadata)
	if err != nil {
		return "", err
	}
	if err := validatePayload(doc.Payload); err != nil {
		return "", err
	}
	payload := doc.Payload
	encrypted, key, err := tx.store.encryptionFor(ctx, collectionName)
	if err != nil {
		return "", err
	}
	if encrypted {
		if len(key) == 0 {
			return "", ErrEncryptionKeyMissing
		}
		payload, err = encryptPayload(key, payload)
		if err != nil {
			return "", err
		}
	}
	if strings.TrimSpace(doc.ContentType) == "" {
		return "", ErrInvalidSpec
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if err := txInsert(ctx, tx.tx, schema, id, payload, doc.ContentType, metadata, now, now); err != nil {
		return "", err
	}
	return id, nil
}

// Update memperbarui dokumen dalam transaksi.
func (tx *Tx) Update(ctx context.Context, collectionName, documentID string, patch DocumentPatch) error {
	schema, err := collectionSchema(ctx, tx.tx, collectionName)
	if err != nil {
		return err
	}
	if patch.Payload != nil {
		if err := validatePayload(*patch.Payload); err != nil {
			return err
		}
		encrypted, key, err := tx.store.encryptionFor(ctx, collectionName)
		if err != nil {
			return err
		}
		if encrypted {
			if len(key) == 0 {
				return ErrEncryptionKeyMissing
			}
			encryptedPayload, err := encryptPayload(key, *patch.Payload)
			if err != nil {
				return err
			}
			*patch.Payload = encryptedPayload
		}
	}
	return txUpdate(ctx, tx.tx, schema, documentID, patch)
}

// Delete menghapus dokumen dalam transaksi.
func (tx *Tx) Delete(ctx context.Context, collectionName, documentID string) error {
	if _, err := collectionSchema(ctx, tx.tx, collectionName); err != nil {
		return err
	}
	result, err := tx.tx.ExecContext(ctx, "DELETE FROM "+quoteIdentifier(collectionName)+" WHERE id = ?", documentID)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("%w: %s", ErrDocumentFound, documentID)
	}
	return nil
}

// DeleteMany menghapus dokumen yang cocok dalam transaksi.
func (tx *Tx) DeleteMany(ctx context.Context, collectionName string, filters []Filter) (int64, error) {
	schema, err := collectionSchema(ctx, tx.tx, collectionName)
	if err != nil {
		return 0, err
	}
	where, args, err := buildWhere(schema, filters)
	if err != nil {
		return 0, err
	}
	result, err := tx.tx.ExecContext(ctx, "DELETE FROM "+quoteIdentifier(collectionName)+where, args...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// Search mencari dokumen dalam transaksi.
func (tx *Tx) Search(ctx context.Context, collectionName string, options SearchOptions) (SearchResult, error) {
	schema, err := collectionSchema(ctx, tx.tx, collectionName)
	if err != nil {
		return SearchResult{}, err
	}
	return tx.store.searchWithQuerierTx(ctx, tx.tx, schema, options)
}

// FindOneAndUpdate mencari dokumen pertama lalu menerapkan update atomik.
func (s *Store) FindOneAndUpdate(ctx context.Context, collectionName string, options SearchOptions, update UpdateOps) (*Record, error) {
	options.Limit = 1
	var found *Record
	err := s.WithTransaction(ctx, func(tx *Tx) error {
		result, err := tx.Search(ctx, collectionName, options)
		if err != nil {
			return err
		}
		if len(result.Documents) == 0 {
			return fmt.Errorf("%w: pencarian", ErrDocumentFound)
		}
		id := result.Documents[0].ID
		schema, err := collectionSchema(ctx, tx.tx, collectionName)
		if err != nil {
			return err
		}
		if err := applyUpdateOps(ctx, tx.tx, schema, id, update); err != nil {
			return err
		}
		found, err = tx.Get(ctx, collectionName, id)
		return err
	})
	return found, err
}

func validateSpec(spec CollectionSpec) error {
	if err := validateCollectionName(spec.Name); err != nil {
		return err
	}
	if len(spec.Fields) > MaxFields {
		return fmt.Errorf("%w: maksimal %d field", ErrInvalidSpec, MaxFields)
	}
	keys := map[string]bool{}
	for _, field := range spec.Fields {
		if err := validateField(field); err != nil {
			return err
		}
		if keys[field.Key] {
			return fmt.Errorf("%w: field duplikat %s", ErrInvalidSpec, field.Key)
		}
		keys[field.Key] = true
	}
	for _, index := range spec.Indexes {
		if len(index.Fields) == 0 {
			return fmt.Errorf("%w: indeks gabungan kosong", ErrInvalidSpec)
		}
		seen := map[string]bool{}
		for _, key := range index.Fields {
			if !keys[key] {
				return fmt.Errorf("%w: field indeks %s tidak dikenal", ErrInvalidSpec, key)
			}
			if seen[key] {
				return fmt.Errorf("%w: field indeks duplikat %s", ErrInvalidSpec, key)
			}
			seen[key] = true
		}
	}
	return nil
}

func validateField(field Field) error {
	if err := validateFieldKey(field.Key); err != nil {
		return err
	}
	switch field.Type {
	case FieldText, FieldInteger, FieldNumber, FieldBoolean, FieldDatetime:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrInvalidSpec, field.Type)
	}
}

func validateCollectionName(name string) error {
	if strings.HasPrefix(name, "sqlite_") || !collectionNamePattern.MatchString(name) {
		return fmt.Errorf("%w: nama koleksi %q", ErrInvalidSpec, name)
	}
	return nil
}

func validateFieldKey(key string) error {
	if !fieldKeyPattern.MatchString(key) {
		return fmt.Errorf("%w: key field %q", ErrInvalidSpec, key)
	}
	return nil
}

func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func sqliteFieldType(fieldType FieldType) (string, error) {
	switch fieldType {
	case FieldText:
		return "TEXT", nil
	case FieldInteger:
		return "INTEGER", nil
	case FieldNumber:
		return "REAL", nil
	case FieldBoolean:
		return "BOOLEAN", nil
	case FieldDatetime:
		return "DATETIME", nil
	default:
		return "", fmt.Errorf("%w: %s", ErrInvalidSpec, fieldType)
	}
}

func fieldTypeFromSQLite(sqlType string) (FieldType, error) {
	switch strings.ToUpper(strings.TrimSpace(sqlType)) {
	case "TEXT":
		return FieldText, nil
	case "INTEGER":
		return FieldInteger, nil
	case "REAL":
		return FieldNumber, nil
	case "BOOLEAN":
		return FieldBoolean, nil
	case "DATETIME":
		return FieldDatetime, nil
	default:
		return "", fmt.Errorf("%w: tipe SQLite %s", ErrInvalidSpec, sqlType)
	}
}

func (s *Store) collectionExists(ctx context.Context, name string) (bool, error) {
	return collectionExists(ctx, s.db, name)
}

func collectionExists(ctx context.Context, q dbQueryer, name string) (bool, error) {
	var exists bool
	err := q.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM sqlite_schema WHERE name = ? COLLATE NOCASE)`, name).Scan(&exists)
	return exists, err
}

func objectExists(ctx context.Context, tx *sql.Tx, name string) (bool, error) {
	var exists bool
	err := tx.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM sqlite_schema WHERE name = ? COLLATE NOCASE)`, name).Scan(&exists)
	return exists, err
}

func (s *Store) validateExisting(ctx context.Context, spec CollectionSpec) (*Collection, error) {
	actual, err := s.CollectionSchema(ctx, spec.Name)
	if err != nil {
		return nil, err
	}
	if len(actual.Fields) != len(spec.Fields) {
		return nil, fmt.Errorf("%w: jumlah field koleksi %s berbeda", ErrInvalidSpec, spec.Name)
	}
	for _, wanted := range spec.Fields {
		found := false
		for _, got := range actual.Fields {
			if got.Key == wanted.Key {
				found = true
				if got.Type != wanted.Type || got.Required != wanted.Required || got.Indexed != wanted.Indexed {
					return nil, fmt.Errorf("%w: field %s", ErrInvalidSpec, wanted.Key)
				}
			}
		}
		if !found {
			return nil, fmt.Errorf("%w: field %s tidak ditemukan", ErrInvalidSpec, wanted.Key)
		}
	}
	return actual, nil
}

func columnIndexName(collectionName, key string) string {
	return "idx_" + collectionName + "_" + key
}

func indexContains(fields []string, key string) bool {
	for _, field := range fields {
		if field == key {
			return true
		}
	}
	return false
}

func indexesReferencingField(ctx context.Context, tx *sql.Tx, collectionName, key string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, "PRAGMA index_list("+quoteIdentifier(collectionName)+")")
	if err != nil {
		return nil, err
	}
	type indexInfo struct {
		name   string
		origin string
	}
	found := []indexInfo{}
	for rows.Next() {
		var seq, unique, partial int
		var name, origin string
		if err := rows.Scan(&seq, &name, &unique, &origin, &partial); err != nil {
			_ = rows.Close()
			return nil, err
		}
		found = append(found, indexInfo{name: name, origin: origin})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}

	target := "meta_" + key
	names := []string{}
	for _, info := range found {
		if info.origin != "c" {
			continue
		}
		infoRows, err := tx.QueryContext(ctx, "PRAGMA index_info("+quoteIdentifier(info.name)+")")
		if err != nil {
			return nil, err
		}
		references := false
		for infoRows.Next() {
			var seq, cid int
			var name string
			if err := infoRows.Scan(&seq, &cid, &name); err != nil {
				_ = infoRows.Close()
				return nil, err
			}
			if name == target {
				references = true
			}
		}
		if err := infoRows.Err(); err != nil {
			_ = infoRows.Close()
			return nil, err
		}
		if err := infoRows.Close(); err != nil {
			return nil, err
		}
		if references {
			names = append(names, info.name)
		}
	}
	return names, nil
}

func createColumnIndex(ctx context.Context, tx *sql.Tx, collectionName string, fields []string, unique bool) error {
	name := "idx_" + collectionName + "_" + strings.Join(fields, "_")
	parts := make([]string, len(fields))
	for i, key := range fields {
		parts[i] = quoteIdentifier("meta_" + key)
	}
	prefix := "CREATE INDEX "
	if unique {
		prefix = "CREATE UNIQUE INDEX "
	}
	_, err := tx.ExecContext(ctx, prefix+quoteIdentifier(name)+" ON "+quoteIdentifier(collectionName)+" ("+strings.Join(parts, ", ")+")")
	return err
}

func createNamedIndex(ctx context.Context, tx *sql.Tx, collectionName string, position int, fields []string, unique bool) error {
	name := ""
	for suffix := position; ; suffix++ {
		candidate := "idx_" + collectionName + "_composite_" + strconv.Itoa(suffix)
		var exists bool
		if err := tx.QueryRowContext(ctx,
			"SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type = 'index' AND name = ?)",
			candidate,
		).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			name = candidate
			break
		}
	}
	parts := make([]string, len(fields))
	for i, key := range fields {
		parts[i] = quoteIdentifier("meta_" + key)
	}
	prefix := "CREATE INDEX "
	if unique {
		prefix = "CREATE UNIQUE INDEX "
	}
	_, err := tx.ExecContext(ctx, prefix+quoteIdentifier(name)+" ON "+quoteIdentifier(collectionName)+" ("+strings.Join(parts, ", ")+")")
	return err
}

func readIndexes(ctx context.Context, q dbQueryer, collectionName string) (map[string]bool, []IndexSpec, error) {
	indexed := map[string]bool{}
	indexes := []IndexSpec{}
	rows, err := q.QueryContext(ctx, "PRAGMA index_list("+quoteIdentifier(collectionName)+")")
	if err != nil {
		return nil, nil, err
	}
	type indexInfo struct {
		name   string
		unique bool
	}
	found := []indexInfo{}
	for rows.Next() {
		var seq, unique, partial int
		var name, origin string
		if err := rows.Scan(&seq, &name, &unique, &origin, &partial); err != nil {
			_ = rows.Close()
			return nil, nil, err
		}
		found = append(found, indexInfo{name: name, unique: unique == 1})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, nil, err
	}
	// Tutup sebelum query berikutnya: *sql.Tx hanya punya satu koneksi dan
	// result set yang masih terbuka akan memblokir query berikutnya.
	if err := rows.Close(); err != nil {
		return nil, nil, err
	}
	for _, info := range found {
		infoRows, err := q.QueryContext(ctx, "PRAGMA index_info("+quoteIdentifier(info.name)+")")
		if err != nil {
			return nil, nil, err
		}
		keys := []string{}
		validComposite := true
		for infoRows.Next() {
			var seq, cid int
			var name string
			if err := infoRows.Scan(&seq, &cid, &name); err != nil {
				_ = infoRows.Close()
				return nil, nil, err
			}
			if strings.HasPrefix(name, "meta_") {
				key := strings.TrimPrefix(name, "meta_")
				keys = append(keys, key)
				indexed[key] = true
			} else {
				validComposite = false
			}
		}
		if err := infoRows.Err(); err != nil {
			_ = infoRows.Close()
			return nil, nil, err
		}
		_ = infoRows.Close()
		if validComposite && len(keys) > 1 {
			indexes = append(indexes, IndexSpec{Fields: keys, Unique: info.unique})
		}
	}
	return indexed, indexes, nil
}

func findField(schema *Collection, key string) *Field {
	for i := range schema.Fields {
		if schema.Fields[i].Key == key {
			return &schema.Fields[i]
		}
	}
	return nil
}

func validateMetadataKeys(schema *Collection, metadata map[string]any) error {
	if metadata == nil {
		return nil
	}
	for key := range metadata {
		if findField(schema, key) == nil {
			return fmt.Errorf("%w: %s", ErrFieldUnknown, key)
		}
	}
	return nil
}

func normalizeMetadata(schema *Collection, metadata map[string]any) (map[string]any, error) {
	if err := validateMetadataKeys(schema, metadata); err != nil {
		return nil, err
	}
	result := make(map[string]any, len(schema.Fields))
	for _, field := range schema.Fields {
		value, present := metadata[field.Key]
		if !present || value == nil {
			if field.Required {
				return nil, fmt.Errorf("%w: %s", ErrRequiredField, field.Key)
			}
			result[field.Key] = nil
			continue
		}
		normalized, err := normalizeFieldValue(field, value)
		if err != nil {
			return nil, err
		}
		result[field.Key] = normalized
	}
	return result, nil
}

func normalizeFieldValue(field Field, value any) (any, error) {
	switch field.Type {
	case FieldText:
		text, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("%w: %s memerlukan string", ErrFieldType, field.Key)
		}
		return text, nil
	case FieldInteger:
		switch number := value.(type) {
		case int:
			return int64(number), nil
		case int8:
			return int64(number), nil
		case int16:
			return int64(number), nil
		case int32:
			return int64(number), nil
		case int64:
			return number, nil
		case uint:
			if uint64(number) <= uint64(^uint64(0)>>1) {
				return int64(number), nil
			}
		case uint8:
			return int64(number), nil
		case uint16:
			return int64(number), nil
		case uint32:
			return int64(number), nil
		case uint64:
			if number <= uint64(^uint64(0)>>1) {
				return int64(number), nil
			}
		}
		return nil, fmt.Errorf("%w: %s memerlukan integer", ErrFieldType, field.Key)
	case FieldNumber:
		switch number := value.(type) {
		case float32:
			return float64(number), nil
		case float64:
			return number, nil
		}
		return nil, fmt.Errorf("%w: %s memerlukan number", ErrFieldType, field.Key)
	case FieldBoolean:
		boolean, ok := value.(bool)
		if !ok {
			return nil, fmt.Errorf("%w: %s memerlukan boolean", ErrFieldType, field.Key)
		}
		if boolean {
			return int64(1), nil
		}
		return int64(0), nil
	case FieldDatetime:
		datetime, ok := value.(time.Time)
		if !ok {
			return nil, fmt.Errorf("%w: %s memerlukan time.Time", ErrFieldType, field.Key)
		}
		return datetime.UTC().UnixMilli(), nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrFieldType, field.Key)
	}
}

func validatePayload(payload []byte) error {
	if len(payload) > MaxPayloadSize {
		return ErrPayloadLarge
	}
	return nil
}

func validatePatchMetadata(schema *Collection, metadata map[string]any) error {
	return validateMetadataKeys(schema, metadata)
}

func newDocumentID() (string, error) {
	return appid.NewULID()
}

// retryOnBusy memberi backpressure terukur untuk penulis SQLite yang sedang
// terkontensi. Retry dibatasi memakai backoff; error tetap dilaporkan bila
// kontensi tidak selesai, bukan dianggap sukses.
func retryOnBusy(ctx context.Context, fn func() error) error {
	const attempts = 12
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		err = fn()
		if err == nil || !isSQLiteBusy(err) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 20 * time.Millisecond):
		}
	}
	return err
}

func isSQLiteBusy(err error) bool {
	if err == nil {
		return false
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "database is locked") ||
		strings.Contains(message, "database table is locked") ||
		strings.Contains(message, "sqlite_busy")
}

func txInsert(ctx context.Context, tx interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}, schema *Collection, id string, payload []byte, contentType string, metadata map[string]any, createdAt, updatedAt string) error {
	columns := []string{"id", "payload", "content_type", "created_at", "updated_at"}
	placeholders := []string{"?", "?", "?", "?", "?"}
	args := []any{id, payload, contentType, createdAt, updatedAt}
	for _, field := range schema.Fields {
		columns = append(columns, "meta_"+field.Key)
		placeholders = append(placeholders, "?")
		args = append(args, metadata[field.Key])
	}
	query := "INSERT INTO " + quoteIdentifier(schema.Name) + " (" +
		quoteColumns(columns) + ") VALUES (" + strings.Join(placeholders, ", ") + ")"
	_, err := tx.ExecContext(ctx, query, args...)
	return err
}

func quoteColumns(columns []string) string {
	quoted := make([]string, len(columns))
	for i, column := range columns {
		quoted[i] = quoteIdentifier(column)
	}
	return strings.Join(quoted, ", ")
}

func selectSQL(schema *Collection) string {
	columns := []string{"id", "payload", "content_type", "created_at", "updated_at"}
	for _, field := range schema.Fields {
		columns = append(columns, "meta_"+field.Key)
	}
	return "SELECT " + quoteColumns(columns) + " FROM " + quoteIdentifier(schema.Name)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRecord(scanner rowScanner, schema *Collection) (Record, error) {
	values := make([]any, 5+len(schema.Fields))
	dest := make([]any, len(values))
	for i := range values {
		dest[i] = &values[i]
	}
	if err := scanner.Scan(dest...); err != nil {
		return Record{}, err
	}
	return recordFromValues(values, schema)
}

func scanRecordRow(row *sql.Row, schema *Collection) (*Record, error) {
	record, err := scanRecord(row, schema)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func recordFromValues(values []any, schema *Collection) (Record, error) {
	id, _ := values[0].(string)
	payload, _ := values[1].([]byte)
	contentType, _ := values[2].(string)
	createdAt, err := parseTimestamp(values[3])
	if err != nil {
		return Record{}, err
	}
	updatedAt, err := parseTimestamp(values[4])
	if err != nil {
		return Record{}, err
	}
	metadata := make(map[string]any, len(schema.Fields))
	for i, field := range schema.Fields {
		value := values[5+i]
		converted, err := metadataValue(field, value)
		if err != nil {
			return Record{}, err
		}
		metadata[field.Key] = converted
	}
	return Record{ID: id, Payload: payload, ContentType: contentType, Metadata: metadata, CreatedAt: createdAt, UpdatedAt: updatedAt}, nil
}

func parseTimestamp(value any) (time.Time, error) {
	text, ok := value.(string)
	if !ok {
		return time.Time{}, fmt.Errorf("timestamp SQLite tidak valid")
	}
	return time.Parse(time.RFC3339Nano, text)
}

func metadataValue(field Field, value any) (any, error) {
	if value == nil {
		return nil, nil
	}
	switch field.Type {
	case FieldText:
		text, ok := value.(string)
		if !ok {
			return nil, ErrFieldType
		}
		return text, nil
	case FieldInteger:
		number, ok := value.(int64)
		if !ok {
			return nil, ErrFieldType
		}
		return number, nil
	case FieldNumber:
		switch number := value.(type) {
		case float64:
			return number, nil
		case int64:
			return float64(number), nil
		default:
			return nil, ErrFieldType
		}
	case FieldBoolean:
		number, ok := value.(int64)
		if !ok {
			return nil, ErrFieldType
		}
		return number == 1, nil
	case FieldDatetime:
		var millis int64
		switch number := value.(type) {
		case int64:
			millis = number
		default:
			return nil, ErrFieldType
		}
		return time.UnixMilli(millis).UTC(), nil
	default:
		return nil, ErrFieldType
	}
}

func txUpdate(ctx context.Context, tx *sql.Tx, schema *Collection, documentID string, patch DocumentPatch) error {
	if patch.Payload != nil {
		if err := validatePayload(*patch.Payload); err != nil {
			return err
		}
	}
	if patch.ContentType != nil && strings.TrimSpace(*patch.ContentType) == "" {
		return ErrInvalidSpec
	}
	if err := validatePatchMetadata(schema, patch.Metadata); err != nil {
		return err
	}
	parts := []string{}
	args := []any{}
	if patch.Payload != nil {
		parts = append(parts, "payload = ?")
		args = append(args, *patch.Payload)
	}
	if patch.ContentType != nil {
		parts = append(parts, "content_type = ?")
		args = append(args, *patch.ContentType)
	}
	for key, value := range patch.Metadata {
		field := findField(schema, key)
		if field == nil {
			return fmt.Errorf("%w: %s", ErrFieldUnknown, key)
		}
		if value == nil {
			if field.Required {
				return ErrRequiredField
			}
			parts = append(parts, quoteIdentifier("meta_"+key)+" = NULL")
			continue
		}
		normalized, err := normalizeFieldValue(*field, value)
		if err != nil {
			return err
		}
		parts = append(parts, quoteIdentifier("meta_"+key)+" = ?")
		args = append(args, normalized)
	}
	if len(parts) == 0 {
		return ErrInvalidSpec
	}
	parts = append(parts, "updated_at = ?")
	args = append(args, time.Now().UTC().Format(time.RFC3339Nano))
	args = append(args, documentID)
	result, err := tx.ExecContext(ctx,
		"UPDATE "+quoteIdentifier(schema.Name)+" SET "+strings.Join(parts, ", ")+" WHERE id = ?",
		args...)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("%w: %s", ErrDocumentFound, documentID)
	}
	return nil
}

func buildWhere(schema *Collection, filters []Filter) (string, []any, error) {
	if len(filters) > MaxFilters {
		return "", nil, fmt.Errorf("%w: maksimal %d filter", ErrInvalidSpec, MaxFilters)
	}
	parts := []string{}
	args := []any{}
	for _, filter := range filters {
		field := findField(schema, filter.Field)
		if field == nil {
			return "", nil, fmt.Errorf("%w: %s", ErrFieldUnknown, filter.Field)
		}
		if !field.Indexed {
			return "", nil, fmt.Errorf("%w: %s", ErrIndexRequired, filter.Field)
		}
		value, err := normalizeFilterValue(*field, filter)
		if err != nil {
			return "", nil, err
		}
		column := quoteIdentifier("meta_" + filter.Field)
		switch filter.Op {
		case OpEqual:
			parts = append(parts, column+" = ?")
		case OpNotEqual:
			parts = append(parts, column+" != ?")
		case OpLess:
			parts = append(parts, column+" < ?")
		case OpLessEq:
			parts = append(parts, column+" <= ?")
		case OpGreater:
			parts = append(parts, column+" > ?")
		case OpGreaterEq:
			parts = append(parts, column+" >= ?")
		case OpPrefix:
			if field.Type != FieldText {
				return "", nil, ErrOperator
			}
			parts = append(parts, column+" LIKE ? ESCAPE '\\'")
			text := value.(string)
			text = strings.ReplaceAll(text, `\`, `\\`)
			text = strings.ReplaceAll(text, `%`, `\%`)
			text = strings.ReplaceAll(text, `_`, `\_`)
			value = text + "%"
		default:
			return "", nil, fmt.Errorf("%w: %s", ErrOperator, filter.Op)
		}
		args = append(args, value)
	}
	if len(parts) == 0 {
		return "", args, nil
	}
	return " WHERE " + strings.Join(parts, " AND "), args, nil
}

func normalizeFilterValue(field Field, filter Filter) (any, error) {
	if filter.Op == OpPrefix {
		text, ok := filter.Value.(string)
		if !ok {
			return nil, ErrFieldType
		}
		return text, nil
	}
	return normalizeFieldValue(field, filter.Value)
}

type queryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func (s *Store) searchWithQuerier(ctx context.Context, db queryer, schema *Collection, options SearchOptions) (SearchResult, error) {
	result, err := search(ctx, db, schema, options)
	if err != nil {
		return result, err
	}
	encrypted, key, err := s.encryptionFor(ctx, schema.Name)
	if err != nil {
		return SearchResult{}, err
	}
	if encrypted {
		for i := range result.Documents {
			if len(result.Documents[i].Payload) > 0 {
				decrypted, err := decryptPayload(key, result.Documents[i].Payload)
				if err != nil {
					return SearchResult{}, err
				}
				result.Documents[i].Payload = decrypted
			}
		}
	}
	return result, nil
}

func (s *Store) searchWithQuerierTx(ctx context.Context, tx *sql.Tx, schema *Collection, options SearchOptions) (SearchResult, error) {
	result, err := searchTx(ctx, tx, schema, options)
	if err != nil {
		return result, err
	}
	encrypted, key, err := s.encryptionFor(ctx, schema.Name)
	if err != nil {
		return SearchResult{}, err
	}
	if encrypted {
		for i := range result.Documents {
			if len(result.Documents[i].Payload) > 0 {
				decrypted, err := decryptPayload(key, result.Documents[i].Payload)
				if err != nil {
					return SearchResult{}, err
				}
				result.Documents[i].Payload = decrypted
			}
		}
	}
	return result, nil
}

func search(ctx context.Context, db queryer, schema *Collection, options SearchOptions) (SearchResult, error) {
	query, args, limit, offset, err := buildSearch(schema, options)
	if err != nil {
		return SearchResult{}, err
	}
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return SearchResult{}, err
	}
	defer func() { _ = rows.Close() }()
	records := []Record{}
	for rows.Next() {
		record, err := scanRecord(rows, schema)
		if err != nil {
			return SearchResult{}, err
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return SearchResult{}, err
	}
	next := ""
	if len(records) == limit {
		next = strconv.Itoa(offset + limit)
	}
	return SearchResult{Documents: records, NextCursor: next}, nil
}

func searchTx(ctx context.Context, tx *sql.Tx, schema *Collection, options SearchOptions) (SearchResult, error) {
	query, args, limit, offset, err := buildSearch(schema, options)
	if err != nil {
		return SearchResult{}, err
	}
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return SearchResult{}, err
	}
	defer func() { _ = rows.Close() }()
	records := []Record{}
	for rows.Next() {
		record, err := scanRecord(rows, schema)
		if err != nil {
			return SearchResult{}, err
		}
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return SearchResult{}, err
	}
	next := ""
	if len(records) == limit {
		next = strconv.Itoa(offset + limit)
	}
	return SearchResult{Documents: records, NextCursor: next}, nil
}

func buildSearch(schema *Collection, options SearchOptions) (string, []any, int, int, error) {
	where, args, err := buildWhere(schema, options.Filters)
	if err != nil {
		return "", nil, 0, 0, err
	}
	limit := options.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > MaxSearchLimit {
		return "", nil, 0, 0, fmt.Errorf("%w: maksimal %d", ErrInvalidSpec, MaxSearchLimit)
	}
	offset := 0
	if options.Cursor != "" {
		offset, err = strconv.Atoi(options.Cursor)
		if err != nil || offset < 0 {
			return "", nil, 0, 0, ErrInvalidCursor
		}
	}
	sortBy := options.SortBy
	if sortBy == "" {
		sortBy = "id"
	}
	sortColumn := ""
	if sortBy == "id" {
		sortColumn = "id"
	} else {
		field := findField(schema, sortBy)
		if field == nil {
			return "", nil, 0, 0, fmt.Errorf("%w: %s", ErrFieldUnknown, sortBy)
		}
		if !field.Indexed {
			return "", nil, 0, 0, fmt.Errorf("%w: %s", ErrIndexRequired, sortBy)
		}
		sortColumn = "meta_" + sortBy
	}
	direction := "ASC"
	if options.Desc {
		direction = "DESC"
	}
	query := selectSQL(schema) + where + " ORDER BY " + quoteIdentifier(sortColumn) + " " + direction + ", id ASC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	return query, args, limit, offset, nil
}

func applyUpdateOps(ctx context.Context, tx *sql.Tx, schema *Collection, documentID string, update UpdateOps) error {
	parts := []string{}
	args := []any{}
	for key, value := range update.Set {
		field := findField(schema, key)
		if field == nil {
			return fmt.Errorf("%w: %s", ErrFieldUnknown, key)
		}
		if value == nil {
			if field.Required {
				return ErrRequiredField
			}
			parts = append(parts, quoteIdentifier("meta_"+key)+" = NULL")
			continue
		}
		normalized, err := normalizeFieldValue(*field, value)
		if err != nil {
			return err
		}
		parts = append(parts, quoteIdentifier("meta_"+key)+" = ?")
		args = append(args, normalized)
	}
	for _, key := range update.Unset {
		field := findField(schema, key)
		if field == nil {
			return fmt.Errorf("%w: %s", ErrFieldUnknown, key)
		}
		if field.Required {
			return ErrRequiredField
		}
		parts = append(parts, quoteIdentifier("meta_"+key)+" = NULL")
	}
	for key, value := range update.Increment {
		field := findField(schema, key)
		if field == nil {
			return fmt.Errorf("%w: %s", ErrFieldUnknown, key)
		}
		if field.Type != FieldInteger && field.Type != FieldNumber {
			return fmt.Errorf("%w: increment hanya untuk integer/number", ErrFieldType)
		}
		delta, err := normalizeFieldValue(*field, value)
		if err != nil {
			return err
		}
		column := quoteIdentifier("meta_" + key)
		parts = append(parts, column+" = COALESCE("+column+", 0) + ?")
		args = append(args, delta)
	}
	if len(parts) == 0 {
		return ErrInvalidSpec
	}
	parts = append(parts, "updated_at = ?")
	args = append(args, time.Now().UTC().Format(time.RFC3339Nano))
	args = append(args, documentID)
	result, err := tx.ExecContext(ctx,
		"UPDATE "+quoteIdentifier(schema.Name)+" SET "+strings.Join(parts, ", ")+" WHERE id = ?",
		args...)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("%w: %s", ErrDocumentFound, documentID)
	}
	return nil
}
