// Program operator untuk merotasi master key enkripsi payload per user.
package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	core "github.com/gatralaya/framework/internal/framework/core"
)

func main() {
	oldKeyFlag := flag.String("old-key", "", "master key lama (base64, 32 byte); default dari env GATRA_USER_DB_MASTER_KEY")
	newKeyFlag := flag.String("new-key", "", "master key baru (base64, 32 byte); jika kosong, dibuat acak")
	controlDBFlag := flag.String("control-db", "", "path/DSN database kontrol (default dari env DATABASE_URL/GATRA_DATABASE_URL)")
	dryRun := flag.Bool("dry-run", false, "jalankan validasi dan re-wrap tanpa mengubah data")
	lockFileFlag := flag.String("lock-file", "", "path lock file (default di samping database kontrol)")
	flag.Parse()

	if err := run(*oldKeyFlag, *newKeyFlag, *controlDBFlag, *dryRun, *lockFileFlag); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(oldKeyFlag, newKeyFlag, controlDBFlag string, dryRun bool, lockFileFlag string) error {
	// Master key lama.
	oldKeyStr := strings.TrimSpace(oldKeyFlag)
	if oldKeyStr == "" {
		oldKeyStr = strings.TrimSpace(os.Getenv("GATRA_USER_DB_MASTER_KEY"))
	}
	if oldKeyStr == "" {
		return fmt.Errorf("master key lama tidak tersedia (set --old-key atau env GATRA_USER_DB_MASTER_KEY)")
	}
	oldKey, err := decodeMasterKey(oldKeyStr)
	if err != nil {
		return fmt.Errorf("master key lama tidak valid: %w", err)
	}

	// Master key baru.
	generated := false
	newKeyStr := strings.TrimSpace(newKeyFlag)
	var newKey []byte
	if newKeyStr == "" {
		newKey = make([]byte, 32)
		if _, err := rand.Read(newKey); err != nil {
			return fmt.Errorf("gagal membuat master key baru: %w", err)
		}
		generated = true
	} else {
		newKey, err = decodeMasterKey(newKeyStr)
		if err != nil {
			return fmt.Errorf("master key baru tidak valid: %w", err)
		}
	}

	// Database kontrol.
	controlDB := strings.TrimSpace(controlDBFlag)
	if controlDB == "" {
		controlDB = strings.TrimSpace(os.Getenv("GATRA_DATABASE_URL"))
	}
	if controlDB == "" {
		controlDB = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	}
	if controlDB == "" {
		return fmt.Errorf("path database kontrol tidak tersedia (set --control-db atau env)")
	}

	// Lock file.
	lockPath := strings.TrimSpace(lockFileFlag)
	if lockPath == "" {
		lockPath = controlDB + ".rotate.lock"
	}
	lockFile, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("gagal membuka lock file: %w", err)
	}
	defer func() { _ = lockFile.Close(); _ = os.Remove(lockPath) }()
	if err := syscall.Flock(int(lockFile.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("rotasi lain sedang berjalan atau lock tidak bisa diperoleh: %w", err)
	}
	defer func() { _ = syscall.Flock(int(lockFile.Fd()), syscall.LOCK_UN) }()

	db, err := core.Open(controlDB)
	if err != nil {
		return fmt.Errorf("gagal membuka database kontrol: %w", err)
	}
	defer func() { _ = db.Close() }()

	ctx := context.Background()
	store := collectionstore.New(db.DB)
	if _, err := store.EnsureCollection(ctx, core.UserEncryptionKeySpec()); err != nil {
		return fmt.Errorf("gagal memastikan koleksi user_encryption_keys: %w", err)
	}

	// Baca semua record.
	records, err := readAll(ctx, store, core.UserEncryptionKeysCollection)
	if err != nil {
		return fmt.Errorf("gagal membaca record key: %w", err)
	}

	// Verifikasi semua dapat dibuka dengan master key lama.
	type item struct {
		id  string
		key []byte
	}
	items := make([]item, 0, len(records))
	for _, rec := range records {
		k, err := core.DecryptEnvelope(oldKey, rec.Payload)
		if err != nil {
			return fmt.Errorf("record %s tidak dapat dibuka dengan master key lama: %w", rec.ID, err)
		}
		if len(k) != 32 {
			return fmt.Errorf("record %s: key per user tidak 32 byte", rec.ID)
		}
		items = append(items, item{id: rec.ID, key: k})
	}

	// Re-wrap dalam satu transaksi.
	err = store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		for _, it := range items {
			ct, err := core.EncryptEnvelope(newKey, it.key)
			if err != nil {
				return fmt.Errorf("gagal membungkus ulang %s: %w", it.id, err)
			}
			if err := tx.Update(ctx, core.UserEncryptionKeysCollection, it.id, collectionstore.DocumentPatch{
				Payload: &ct,
			}); err != nil {
				return fmt.Errorf("gagal update %s: %w", it.id, err)
			}
		}
		// Read-back check dalam transaksi.
		for _, it := range items {
			rec, err := tx.Get(ctx, core.UserEncryptionKeysCollection, it.id)
			if err != nil {
				return fmt.Errorf("read-back gagal %s: %w", it.id, err)
			}
			got, err := core.DecryptEnvelope(newKey, rec.Payload)
			if err != nil {
				return fmt.Errorf("read-back decrypt gagal %s: %w", it.id, err)
			}
			if len(got) != 32 || string(got) != string(it.key) {
				return fmt.Errorf("read-back mismatch %s", it.id)
			}
		}
		if dryRun {
			return fmt.Errorf("dry-run: rollback")
		}
		return nil
	})
	if dryRun {
		// dry-run mengembalikan sentinel; perlakukan sebagai sukses tanpa perubahan.
		if err != nil && err.Error() == "dry-run: rollback" {
			err = nil
		}
	}
	if err != nil {
		return fmt.Errorf("rotasi gagal: %w", err)
	}

	fmt.Printf("rotasi master key selesai: %d key per user di-wrap ulang\n", len(items))
	if dryRun {
		fmt.Println("mode dry-run: tidak ada perubahan yang disimpan")
	}
	if generated {
		fmt.Println("MASTER KEY BARU (simpan aman, tampilkan sekali):")
		fmt.Println(base64.StdEncoding.EncodeToString(newKey))
	}
	fmt.Println("langkah selanjutnya: set GATRA_USER_DB_MASTER_KEY ke nilai baru, lalu start server.")
	return nil
}

func decodeMasterKey(value string) ([]byte, error) {
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, err
	}
	if len(decoded) != 32 {
		return nil, fmt.Errorf("master key harus 32 byte, dapat %d", len(decoded))
	}
	return decoded, nil
}

func readAll(ctx context.Context, store *collectionstore.Store, collection string) ([]collectionstore.Record, error) {
	var records []collectionstore.Record
	cursor := ""
	for {
		result, err := store.Search(ctx, collection, collectionstore.SearchOptions{
			Limit:  collectionstore.MaxSearchLimit,
			Cursor: cursor,
		})
		if err != nil {
			return nil, err
		}
		records = append(records, result.Documents...)
		if result.NextCursor == "" {
			return records, nil
		}
		cursor = result.NextCursor
	}
}

// local helper to avoid import cycle; strings import
func init() {}

var _ = sql.Open
var _ = filepath.Join
var _ = collectionstore.New
