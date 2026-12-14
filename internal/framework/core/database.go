package framework

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// DB membungkus *sql.DB dengan lifecycle sederhana.
type DB struct {
	*sql.DB
	mu     sync.Mutex
	closed bool
}

// Open membuka koneksi SQLite dengan pengaturan aman untuk satu instance.
func Open(dsn string) (*DB, error) {
	isMemory := dsn == ":memory:" || strings.HasPrefix(dsn, ":memory:?") || strings.HasPrefix(dsn, "file::memory:")
	// busy_timeout harus berlaku untuk setiap koneksi dalam pool, bukan hanya
	// koneksi yang dipakai saat PRAGMA dijalankan.
	if !strings.Contains(dsn, "_pragma=busy_timeout") {
		if strings.Contains(dsn, "?") {
			dsn += "&_pragma=busy_timeout(5000)"
		} else {
			dsn += "?_pragma=busy_timeout(5000)"
		}
	}
	if !strings.Contains(dsn, "_pragma=foreign_keys") {
		if strings.Contains(dsn, "?") {
			dsn += "&_pragma=foreign_keys(1)"
		} else {
			dsn += "?_pragma=foreign_keys(1)"
		}
	}
	if !strings.Contains(dsn, "_txlock") {
		if strings.Contains(dsn, "?") {
			dsn += "&_txlock=immediate"
		} else {
			dsn += "?_txlock=immediate"
		}
	}

	// Buat direktori parent agar file database bisa dibuat otomatis.
	if !isMemory && !strings.Contains(dsn, "://") {
		path := strings.SplitN(dsn, "?", 2)[0]
		if dir := filepath.Dir(path); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("buat direktori database: %w", err)
			}
		}
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("buka database: %w", err)
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	// Pengaturan SQLite aman untuk satu instance.
	if _, err := db.Exec(`PRAGMA journal_mode = WAL`); err != nil {
		log.Printf("peringatan PRAGMA journal_mode: %v", err)
	}
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		log.Printf("peringatan PRAGMA foreign_keys: %v", err)
	}
	if _, err := db.Exec(`PRAGMA busy_timeout = 5000`); err != nil {
		log.Printf("peringatan PRAGMA busy_timeout: %v", err)
	}

	// SQLite WAL mendukung banyak pembaca paralel. Pool 1 koneksi memaksa
	// semua request mengantri (gejala "pending" di DevTools); beri ruang
	// agar konkurensi request tidak saling memblokir.
	maxConns := 8
	if isMemory {
		// Setiap koneksi :memory: adalah database terpisah; batasi satu koneksi
		// agar semua operasi memakai database yang sama.
		maxConns = 1
	}
	db.SetMaxOpenConns(maxConns)
	db.SetMaxIdleConns(maxConns)
	db.SetConnMaxLifetime(time.Hour)

	return &DB{DB: db}, nil
}

// Close menutup koneksi database secara aman.
func (d *DB) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return nil
	}
	d.closed = true
	return d.DB.Close()
}

// ExecTx menjalankan fungsi dalam transaksi dengan rollback otomatis pada error.
func ExecTx(ctx context.Context, db *DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		rbErr := tx.Rollback()
		if rbErr != nil {
			return fmt.Errorf("transaksi gagal: %w; rollback: %v", err, rbErr)
		}
		return err
	}
	return tx.Commit()
}
