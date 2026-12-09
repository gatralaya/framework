// Package framework — resolver database tenant per pengguna.
package framework

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	appid "github.com/gatralaya/framework/internal/framework/id"
)

// TenantDatabaseResolver membuka satu SQLite database untuk setiap identitas user.
type TenantDatabaseResolver struct {
	controlDatabaseURL string
	root               string
	mu                 sync.Mutex
	dbs                map[string]*DB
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
	return &TenantDatabaseResolver{
		controlDatabaseURL: controlDatabaseURL,
		root:               root,
		dbs:                make(map[string]*DB),
	}
}

// Open membuka atau memakai koneksi database tenant untuk userID.
func (r *TenantDatabaseResolver) Open(userID string) (*DB, error) {
	if strings.TrimSpace(userID) == "" {
		return nil, errors.New("user ID wajib diisi")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if db := r.dbs[userID]; db != nil {
		return db, nil
	}
	dsn, err := r.databaseURL(userID)
	if err != nil {
		return nil, err
	}
	db, err := Open(dsn)
	if err != nil {
		return nil, err
	}
	r.dbs[userID] = db
	return db, nil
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

// Close menutup semua database tenant yang terbuka.
func (r *TenantDatabaseResolver) Close(ctx context.Context) error {
	r.mu.Lock()
	dbs := make([]*DB, 0, len(r.dbs))
	for _, db := range r.dbs {
		dbs = append(dbs, db)
	}
	r.dbs = make(map[string]*DB)
	r.mu.Unlock()
	var joined error
	for _, db := range dbs {
		if err := db.Close(); err != nil {
			joined = errors.Join(joined, err)
		}
	}
	return joined
}

// NewULID membuat identifier 26 karakter yang dapat dipakai sebagai nama folder tenant.
func NewULID() (string, error) {
	return appid.NewULID()
}

func urlSafeTenantID(userID string) string {
	return strings.NewReplacer("/", "-", "\\", "-", ".", "-", " ", "-").Replace(strings.TrimSpace(userID))
}
