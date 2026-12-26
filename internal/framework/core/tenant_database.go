// Package framework — resolver database tenant per pengguna.
package framework

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	appid "github.com/gatralaya/framework/internal/framework/id"
	"github.com/gatralaya/framework/internal/framework/metrics"
)

var (
	tenantHandlesActive = metrics.Default().Gauge(
		"gatra_tenant_handles_active", "jumlah handle tenant yang tersimpan di resolver")
	tenantHandlesIdle = metrics.Default().Gauge(
		"gatra_tenant_handles_idle", "jumlah handle tenant tanpa operasi aktif")
	tenantOpensInFlight = metrics.Default().Gauge(
		"gatra_tenant_opens_in_flight", "jumlah pembukaan tenant yang sedang berlangsung")
	tenantEvictions = metrics.Default().Counter(
		"gatra_tenant_evictions_total", "jumlah handle tenant yang dievict karena idle atau batas cache")
	tenantOpenFailures = metrics.Default().Counter(
		"gatra_tenant_open_failures_total", "jumlah kegagalan membuka database tenant")
	tenantOpenDuration = metrics.Default().Histogram(
		"gatra_tenant_open_duration_seconds", "latensi membuka database tenant",
		[]float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 2, 5})
)

// TenantDatabaseResolver membuka satu SQLite database untuk setiap identitas user.
// Handle dibuka bersama untuk request serentak pada user yang sama, tetapi user
// berbeda dapat dibuka paralel karena I/O tidak memegang mutex global.
type TenantDatabaseResolver struct {
	controlDatabaseURL string
	root               string

	controlDB    *sql.DB
	controlDBErr error
	controlOnce  sync.Once
	masterKey    []byte
	masterKeyErr error
	masterOnce   sync.Once

	maxHandles      int
	idleTTL         time.Duration
	maxOpenConns    int
	maxIdleConns    int
	connMaxLifetime time.Duration
	connMaxIdleTime time.Duration

	mu       sync.Mutex
	closed   bool
	entries  map[string]*tenantEntry
	opening  map[string]*tenantOpening
	idleCh   chan struct{}
	stop     context.CancelFunc
	stopDone chan struct{}

	// openHook Dipakai tes untuk menahan pembukaan tenant.
	openHook func(string)
}

type tenantEntry struct {
	db            *DB
	refs          int64
	lastUsed      time.Time
	closed        bool
	encryptionKey []byte
}

type tenantOpening struct {
	done  chan struct{}
	entry *tenantEntry
	err   error
}

// TenantHandle adalah pinjaman handle tenant. Pemanggil wajib memanggil Release
// setelah selesai memakai DB agar handle dapat dievict dengan aman.
type TenantHandle struct {
	DB      *sql.DB
	Store   *collectionstore.Store
	release func()
}

func (h *TenantHandle) Exec(query string, args ...any) (sql.Result, error) {
	return h.DB.Exec(query, args...)
}

func (h *TenantHandle) Query(query string, args ...any) (*sql.Rows, error) {
	return h.DB.Query(query, args...)
}

func (h *TenantHandle) QueryRow(query string, args ...any) *sql.Row {
	return h.DB.QueryRow(query, args...)
}

// NewTenantDatabaseResolver membuat resolver database per user.
func NewTenantDatabaseResolver(controlDatabaseURL, configuredRoot string) *TenantDatabaseResolver {
	root := strings.TrimSpace(configuredRoot)
	if root == "" {
		if controlDatabaseURL == ":memory:" {
			root = ""
		} else if !strings.Contains(controlDatabaseURL, "://") {
			root = filepath.Join(filepath.Dir(controlDatabaseURL), "users")
		} else {
			root = filepath.Join(".", "data", "users")
		}
	}
	stopCtx, stop := context.WithCancel(context.Background())
	r := &TenantDatabaseResolver{
		controlDatabaseURL: controlDatabaseURL,
		root:               root,
		maxHandles:         boundedEnvInt("TENANT_MAX_HANDLES", 64, 1, 4096),
		idleTTL:            durationEnvMin("TENANT_IDLE_TTL", 5*time.Minute, time.Millisecond),
		maxOpenConns:       boundedEnvInt("TENANT_MAX_OPEN_CONNS", 8, 1, 64),
		connMaxLifetime:    durationEnvMin("TENANT_CONN_MAX_LIFETIME", time.Hour, time.Second),
		stop:               stop,
		stopDone:           make(chan struct{}),
	}
	r.maxIdleConns = boundedEnvInt("TENANT_MAX_IDLE_CONNS", r.maxOpenConns, 1, 64)
	r.connMaxIdleTime = durationEnvMin("TENANT_CONN_MAX_IDLE_TIME", r.idleTTL, time.Second)
	r.entries = make(map[string]*tenantEntry)
	r.opening = make(map[string]*tenantOpening)
	r.idleCh = make(chan struct{})
	go r.evictLoop(stopCtx)
	return r
}

// Open membuka atau memakai koneksi database tenant untuk userID. Handle yang
// dikembalikan harus dilepaskan lewat Release setelah selesai dipakai.
func (r *TenantDatabaseResolver) Open(userID string) (*TenantHandle, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, errors.New("user ID wajib diisi")
	}
	for attempt := 0; attempt < 3; attempt++ {
		handle, err := r.tryOpen(userID)
		if err == nil {
			return handle, nil
		}
		if !errors.Is(err, errTenantClosed) {
			return nil, err
		}
	}
	return nil, errTenantClosed
}

const UserEncryptionKeysCollection = "user_encryption_keys"

var (
	errTenantClosed   = errors.New("handle tenant ditutup saat akan dipakai")
	errResolverClosed = errors.New("resolver tenant sudah ditutup")
)

func (r *TenantDatabaseResolver) tryOpen(userID string) (*TenantHandle, error) {
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil, errResolverClosed
	}
	if opening := r.opening[userID]; opening != nil {
		r.mu.Unlock()
		<-opening.done
		if opening.err != nil {
			return nil, opening.err
		}
		r.mu.Lock()
		closed := r.closed
		r.mu.Unlock()
		if closed {
			return nil, errResolverClosed
		}
		return r.lease(opening.entry)
	}
	if entry := r.entries[userID]; entry != nil {
		r.mu.Unlock()
		return r.lease(entry)
	}
	if len(r.entries)+len(r.opening) >= r.maxHandles && !r.hasIdleLocked() {
		r.mu.Unlock()
		return nil, fmt.Errorf("batas handle tenant tercapai (%d); retry setelah handle idle dibebaskan", r.maxHandles)
	}
	opening := &tenantOpening{done: make(chan struct{})}
	r.opening[userID] = opening
	r.mu.Unlock()

	tenantOpensInFlight.With().Inc()
	started := time.Now()
	db, key, err := r.openDatabase(userID)
	tenantOpensInFlight.With().Dec()
	tenantOpenDuration.With("all").Observe(time.Since(started).Seconds())

	r.mu.Lock()
	delete(r.opening, userID)
	if r.closed {
		opening.err = errResolverClosed
		close(opening.done)
		r.notifyIdleLocked()
		r.mu.Unlock()
		if db != nil {
			_ = closeTenantDB(db)
		}
		return nil, errResolverClosed
	}
	if err != nil {
		opening.err = err
		close(opening.done)
		r.notifyIdleLocked()
		r.mu.Unlock()
		tenantOpenFailures.With().Inc()
		return nil, err
	}
	entry := &tenantEntry{db: db, lastUsed: time.Now(), encryptionKey: key}
	r.entries[userID] = entry
	opening.entry = entry
	close(opening.done)
	r.notifyIdleLocked()
	r.mu.Unlock()
	r.updateHandleGauges()
	return r.lease(entry)
}

func (r *TenantDatabaseResolver) notifyIdleLocked() {
	close(r.idleCh)
	r.idleCh = make(chan struct{})
}

func (r *TenantDatabaseResolver) openDatabase(userID string) (*DB, []byte, error) {
	if r.openHook != nil {
		r.openHook(userID)
	}
	key, err := r.userEncryptionKey(userID)
	if err != nil {
		return nil, nil, err
	}
	dsn, err := r.databaseURL(userID)
	if err != nil {
		return nil, nil, err
	}
	db, err := Open(dsn)
	if err != nil {
		return nil, nil, err
	}
	db.SetMaxOpenConns(r.maxOpenConns)
	db.SetMaxIdleConns(r.maxIdleConns)
	db.SetConnMaxLifetime(r.connMaxLifetime)
	db.SetConnMaxIdleTime(r.connMaxIdleTime)
	return db, key, nil
}

func closeTenantDB(db *DB) error {
	err := db.Close()
	collectionstore.EvictSchemaCache(db.DB)
	return err
}

func (r *TenantDatabaseResolver) lease(entry *tenantEntry) (*TenantHandle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if entry.closed {
		return nil, errTenantClosed
	}
	entry.refs++
	entry.lastUsed = time.Now()
	r.updateHandleGaugesLocked()
	store := collectionstore.New(entry.db.DB)
	if len(entry.encryptionKey) > 0 {
		store = collectionstore.New(entry.db.DB, entry.encryptionKey)
	}
	return &TenantHandle{DB: entry.db.DB, Store: store, release: func() { r.release(entry) }}, nil
}

// Release mengembalikan pinjaman handle. Aman dipanggil lebih dari sekali.
func (h *TenantHandle) Release() {
	if h == nil || h.release == nil {
		return
	}
	release := h.release
	h.release = nil
	release()
}

func (r *TenantDatabaseResolver) release(entry *tenantEntry) {
	r.mu.Lock()
	if entry.refs > 0 {
		entry.refs--
	}
	entry.lastUsed = time.Now()
	r.notifyIdleLocked()
	r.mu.Unlock()
	r.updateHandleGauges()
}

func (r *TenantDatabaseResolver) hasIdleLocked() bool {
	for _, entry := range r.entries {
		if entry.refs == 0 {
			return true
		}
	}
	return false
}

func (r *TenantDatabaseResolver) evictLoop(ctx context.Context) {
	defer close(r.stopDone)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			r.evictIdle()
		}
	}
}

func (r *TenantDatabaseResolver) evictIdle() {
	r.mu.Lock()
	now := time.Now()
	limit := 0
	if len(r.entries) > r.maxHandles {
		limit = len(r.entries) - r.maxHandles
	}
	var victims []*tenantEntry
	for userID, entry := range r.entries {
		expired := now.Sub(entry.lastUsed) > r.idleTTL
		overLimit := limit > 0 && entry.refs == 0
		if entry.refs == 0 && (expired || overLimit) {
			entry.closed = true
			delete(r.entries, userID)
			victims = append(victims, entry)
			if overLimit {
				limit--
			}
		}
	}
	r.mu.Unlock()
	for _, entry := range victims {
		if err := closeTenantDB(entry.db); err == nil {
			tenantEvictions.With().Inc()
		}
	}
	r.updateHandleGauges()
}

func (r *TenantDatabaseResolver) updateHandleGauges() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.updateHandleGaugesLocked()
}

type tenantCapacitySnapshot struct {
	openHandles    int
	idleHandles    int
	openingHandles int
	maxHandles     int
}

func (r *TenantDatabaseResolver) capacitySnapshot() tenantCapacitySnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()

	idle := 0
	for _, entry := range r.entries {
		if entry.refs == 0 {
			idle++
		}
	}
	return tenantCapacitySnapshot{
		openHandles:    len(r.entries),
		idleHandles:    idle,
		openingHandles: len(r.opening),
		maxHandles:     r.maxHandles,
	}
}

func (r *TenantDatabaseResolver) updateHandleGaugesLocked() {
	idle := 0
	for _, entry := range r.entries {
		if entry.refs == 0 {
			idle++
		}
	}
	tenantHandlesActive.With().Set(int64(len(r.entries)))
	tenantHandlesIdle.With().Set(int64(idle))
}

func (r *TenantDatabaseResolver) databaseURL(userID string) (string, error) {
	if r.controlDatabaseURL == ":memory:" {
		return "file:" + urlSafeTenantID(userID) + "?mode=memory&cache=shared", nil
	}
	if r.root == "" {
		return "", errors.New("root database user tidak dikonfigurasi")
	}
	if err := os.MkdirAll(r.root, 0o750); err != nil {
		return "", fmt.Errorf("buat direktori database user: %w", err)
	}
	userDir := filepath.Join(r.root, urlSafeTenantID(userID))
	if err := os.MkdirAll(userDir, 0o750); err != nil {
		return "", fmt.Errorf("buat direktori database user: %w", err)
	}
	return filepath.Join(userDir, "main.db"), nil
}

// Close menghentikan evictor, menolak pembukaan baru, lalu menunggu semua
// pembukaan in-flight dan lease selesai sebelum menutup handle. Bila context
// habis lebih dulu, Close mengembalikan error tanpa menutup handle yang masih
// dipakai: penutupan paksa bukan perilaku default.
func (r *TenantDatabaseResolver) Close(ctx context.Context) error {
	r.stop()
	select {
	case <-r.stopDone:
	case <-ctx.Done():
		// Tetap lanjut; drainCtx di bawah memberi batas waktu yang jelas.
	}

	// t.Context() dibatalkan sebelum t.Cleanup berjalan. Beri jendela tunggu
	// baru agar cleanup tetap graceful, bukan memaksa menutup lease aktif.
	drainCtx := ctx
	if ctx.Err() != nil {
		var cancel context.CancelFunc
		drainCtx, cancel = context.WithTimeout(context.WithoutCancel(ctx), 500*time.Millisecond)
		defer cancel()
	}

	r.mu.Lock()
	r.closed = true
	r.notifyIdleLocked()
	r.mu.Unlock()

	for {
		r.mu.Lock()
		busy := len(r.opening) > 0
		for _, entry := range r.entries {
			if entry.refs > 0 {
				busy = true
				break
			}
		}
		if !busy {
			entries := r.entries
			r.entries = make(map[string]*tenantEntry)
			for _, entry := range entries {
				entry.closed = true
			}
			r.notifyIdleLocked()
			r.mu.Unlock()
			var joined error
			for _, entry := range entries {
				if err := closeTenantDB(entry.db); err != nil {
					joined = errors.Join(joined, err)
				}
			}
			r.updateHandleGauges()
			return joined
		}
		wait := r.idleCh
		r.mu.Unlock()
		select {
		case <-drainCtx.Done():
			return fmt.Errorf("%w: pembukaan atau lease tenant masih aktif", drainCtx.Err())
		case <-wait:
		}
	}
}

// NewULID membuat identifier 26 karakter yang dapat dipakai sebagai nama folder tenant.
func NewULID() (string, error) {
	return appid.NewULID()
}

func urlSafeTenantID(userID string) string {
	return strings.NewReplacer("/", "-", "\\", "-", ".", "-", " ", "-").Replace(strings.TrimSpace(userID))
}

func boundedEnvInt(key string, fallback, min, max int) int {
	value, err := strconv.Atoi(strings.TrimSpace(os.Getenv(key)))
	if err != nil || value < min {
		return fallback
	}
	if value > max {
		return max
	}
	return value
}

func durationEnvMin(key string, fallback, min time.Duration) time.Duration {
	value, err := time.ParseDuration(strings.TrimSpace(os.Getenv(key)))
	if err != nil || value < min {
		return fallback
	}
	return value
}

// Exported wrappers for external operator tools (e.g. key rotation).
func EncryptEnvelope(key, plaintext []byte) ([]byte, error) {
	return encryptEnvelope(key, plaintext)
}

func DecryptEnvelope(key, ciphertext []byte) ([]byte, error) {
	return decryptEnvelope(key, ciphertext)
}

func UserEncryptionKeySpec() collectionstore.CollectionSpec {
	return userEncryptionKeySpec()
}

// masterKey returns the server master key used to protect per-user keys.
func (r *TenantDatabaseResolver) loadMasterKey() ([]byte, error) {
	r.masterOnce.Do(func() {
		value := strings.TrimSpace(os.Getenv("GATRA_USER_DB_MASTER_KEY"))
		if value == "" {
			r.masterKey = nil
			return
		}
		decoded, err := base64.StdEncoding.DecodeString(value)
		if err != nil {
			r.masterKeyErr = fmt.Errorf("decode master key: %w", err)
			return
		}
		if len(decoded) != 32 {
			r.masterKeyErr = fmt.Errorf("master key must be 32 bytes")
			return
		}
		r.masterKey = decoded
	})
	return r.masterKey, r.masterKeyErr
}

// controlDB opens the shared control database used to store per-user keys.
func (r *TenantDatabaseResolver) loadControlDB() (*sql.DB, error) {
	r.controlOnce.Do(func() {
		db, err := Open(r.controlDatabaseURL)
		if err != nil {
			r.controlDBErr = err
			return
		}
		r.controlDB = db.DB
	})
	if r.controlDBErr != nil {
		return nil, r.controlDBErr
	}
	return r.controlDB, nil
}

func userEncryptionKeySpec() collectionstore.CollectionSpec {
	return collectionstore.CollectionSpec{
		Name: UserEncryptionKeysCollection,
		Fields: []collectionstore.Field{
			{Key: "user_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
		},
		Indexes: []collectionstore.IndexSpec{
			{Fields: []string{"user_id"}, Unique: true},
		},
	}
}

// userEncryptionKey returns the unique payload encryption key for a user.
func (r *TenantDatabaseResolver) userEncryptionKey(userID string) ([]byte, error) {
	master, err := r.loadMasterKey()
	if err != nil {
		return nil, err
	}
	if master == nil {
		return nil, nil
	}
	ctrl, err := r.loadControlDB()
	if err != nil {
		return nil, err
	}
	store := collectionstore.New(ctrl)
	ctx := context.Background()
	if _, err := store.EnsureCollection(ctx, userEncryptionKeySpec()); err != nil {
		return nil, err
	}
	record, err := store.Get(ctx, UserEncryptionKeysCollection, userID)
	if err == nil {
		return decryptEnvelope(master, record.Payload)
	}
	if !errors.Is(err, collectionstore.ErrDocumentFound) {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	ciphertext, err := encryptEnvelope(master, key)
	if err != nil {
		return nil, err
	}
	if _, err := store.Insert(ctx, UserEncryptionKeysCollection, collectionstore.Document{
		ID:          userID,
		Payload:     ciphertext,
		ContentType: "application/octet-stream",
		Metadata:    map[string]any{"user_id": userID},
	}); err != nil {
		record, err := store.Get(ctx, UserEncryptionKeysCollection, userID)
		if err != nil {
			return nil, err
		}
		return decryptEnvelope(master, record.Payload)
	}
	return key, nil
}

func encryptEnvelope(key, plaintext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

func decryptEnvelope(key, ciphertext []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(ciphertext) < gcm.NonceSize() {
		return nil, errors.New("ciphertext too short")
	}
	nonce := ciphertext[:gcm.NonceSize()]
	data := ciphertext[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, data, nil)
	if err != nil {
		return nil, err
	}
	return plaintext, nil
}
