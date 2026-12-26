// Program operator untuk merotasi key per user (user key) enkripsi payload.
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
	"sort"
	"strings"
	"syscall"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	core "github.com/gatralaya/framework/internal/framework/core"
)

func main() {
	masterKeyFlag := flag.String("master-key", "", "master key server (base64, 32 byte); default dari env GATRA_USER_DB_MASTER_KEY")
	oldKeyAlias := flag.String("old-key", "", "alias untuk --master-key")
	newKeyFlag := flag.String("new-key", "", "key per user baru (base64, 32 byte); hanya untuk satu pengguna; jika kosong, dibuat acak")
	controlDBFlag := flag.String("control-db", "", "path/DSN database kontrol (default dari env DATABASE_URL/GATRA_DATABASE_URL)")
	userDBRootFlag := flag.String("user-db-root", "", "root direktori database per user (default dari env USER_DATABASE_DIR)")
	userIDFlag := flag.String("user-id", "", "ID pengguna yang key-nya dirotasi")
	allFlag := flag.Bool("all", false, "rotasi key semua pengguna yang memiliki record user_encryption_keys")
	collectionsFlag := flag.String("collections", "", "daftar koleksi (pisah koma) yang dibatasi; default semua tabel collectionstore")
	dryRun := flag.Bool("dry-run", false, "jalankan validasi dan re-wrap tanpa mengubah data")
	lockFileFlag := flag.String("lock-file", "", "path lock file (default di samping database kontrol)")
	flag.Parse()

	if err := run(*masterKeyFlag, *oldKeyAlias, *newKeyFlag, *controlDBFlag, *userDBRootFlag, *userIDFlag, *allFlag, *collectionsFlag, *dryRun, *lockFileFlag); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(masterKeyFlag, oldKeyAlias, newKeyFlag, controlDBFlag, userDBRootFlag, userIDFlag string, allFlag bool, collectionsFlag string, dryRun bool, lockFileFlag string) error {
	// Master key.
	masterKeyStr := strings.TrimSpace(masterKeyFlag)
	if masterKeyStr == "" {
		masterKeyStr = strings.TrimSpace(oldKeyAlias)
	}
	if masterKeyStr == "" {
		masterKeyStr = strings.TrimSpace(os.Getenv("GATRA_USER_DB_MASTER_KEY"))
	}
	if masterKeyStr == "" {
		return fmt.Errorf("master key tidak tersedia (set --master-key atau env GATRA_USER_DB_MASTER_KEY)")
	}
	masterKey, err := decodeKey(masterKeyStr)
	if err != nil {
		return fmt.Errorf("master key tidak valid: %w", err)
	}

	// Target pengguna.
	if (strings.TrimSpace(userIDFlag) == "") && !allFlag {
		return fmt.Errorf("tentukan salah satu: --user-id <id> atau --all")
	}
	if strings.TrimSpace(userIDFlag) != "" && allFlag {
		return fmt.Errorf("tentukan salah satu: --user-id <id> atau --all")
	}
	if allFlag && strings.TrimSpace(newKeyFlag) != "" {
		return fmt.Errorf("--new-key hanya berlaku untuk --user-id")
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

	// Root database per user.
	userDBRoot := strings.TrimSpace(userDBRootFlag)
	if userDBRoot == "" {
		userDBRoot = strings.TrimSpace(os.Getenv("USER_DATABASE_DIR"))
	}
	if userDBRoot == "" {
		return fmt.Errorf("root database per user tidak tersedia (set --user-db-root atau env USER_DATABASE_DIR)")
	}

	// Lock file.
	lockPath := strings.TrimSpace(lockFileFlag)
	if lockPath == "" {
		lockPath = controlDB + ".rotate-user-key.lock"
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

	allowedCollections := parseCollections(collectionsFlag)

	// Tentukan daftar pengguna target.
	var userIDs []string
	if strings.TrimSpace(userIDFlag) != "" {
		userIDs = []string{strings.TrimSpace(userIDFlag)}
	} else {
		records, err := readAll(ctx, store, core.UserEncryptionKeysCollection)
		if err != nil {
			return fmt.Errorf("gagal membaca record key: %w", err)
		}
		for _, rec := range records {
			userIDs = append(userIDs, rec.ID)
		}
		sort.Strings(userIDs)
	}

	var (
		processedUsers int
		failedUsers    []string
		totalDocs      int
		totalTables    int
	)
	for _, userID := range userIDs {
		newKey := []byte(nil)
		if strings.TrimSpace(newKeyFlag) != "" {
			nk, err := decodeKey(newKeyFlag)
			if err != nil {
				return fmt.Errorf("key per user baru tidak valid: %w", err)
			}
			newKey = nk
		} else {
			newKey = make([]byte, 32)
			if _, err := rand.Read(newKey); err != nil {
				return fmt.Errorf("gagal membuat key per user baru: %w", err)
			}
		}

		res, err := rotateOneUser(ctx, store, masterKey, userID, newKey, userDBRoot, allowedCollections, dryRun)
		if err != nil {
			fmt.Printf("GAGAL pengguna %s: %v\n", userID, err)
			failedUsers = append(failedUsers, userID)
			continue
		}
		processedUsers++
		totalDocs += res.docs
		totalTables += res.tables
		fmt.Printf("pengguna %s: %d dokumen pada %d koleksi dirotasi\n", userID, res.docs, res.tables)
	}

	fmt.Printf("rotasi user key selesai: %d pengguna berhasil, %d gagal, %d dokumen, %d koleksi\n",
		processedUsers, len(failedUsers), totalDocs, totalTables)
	if len(failedUsers) > 0 {
		fmt.Printf("pengguna gagal: %s\n", strings.Join(failedUsers, ", "))
		return fmt.Errorf("%d pengguna gagal: %s", len(failedUsers), strings.Join(failedUsers, ", "))
	}
	if dryRun {
		fmt.Println("mode dry-run: tidak ada perubahan yang disimpan")
	}
	fmt.Println("langkah selanjutnya: start server dan lakukan smoke check (buka data pengguna).")
	return nil
}

type rotateResult struct {
	docs   int
	tables int
}

func rotateOneUser(ctx context.Context, store *collectionstore.Store, masterKey []byte, userID string, newKey []byte, userDBRoot string, allowed []string, dryRun bool) (rotateResult, error) {
	record, err := store.Get(ctx, core.UserEncryptionKeysCollection, userID)
	if err != nil {
		return rotateResult{}, fmt.Errorf("record key pengguna tidak ditemukan: %w", err)
	}
	oldKey, err := core.DecryptEnvelope(masterKey, record.Payload)
	if err != nil {
		return rotateResult{}, fmt.Errorf("key per user lama tidak dapat dibuka: %w", err)
	}
	if len(oldKey) != 32 {
		return rotateResult{}, fmt.Errorf("key per user lama tidak 32 byte")
	}

	userDBPath := filepath.Join(userDBRoot, urlSafeTenantID(userID), "main.db")
	udb, err := core.Open(userDBPath)
	if err != nil {
		return rotateResult{}, fmt.Errorf("gagal membuka database per user: %w", err)
	}
	defer func() { _ = udb.Close() }()

	tables, err := discoverTables(ctx, udb.DB)
	if err != nil {
		return rotateResult{}, fmt.Errorf("gagal menemukan koleksi: %w", err)
	}
	if len(allowed) > 0 {
		set := map[string]bool{}
		for _, name := range allowed {
			set[name] = true
		}
		filtered := []string{}
		for _, name := range tables {
			if set[name] {
				filtered = append(filtered, name)
			}
		}
		tables = filtered
	}

	count, err := reencryptUserDB(ctx, udb.DB, tables, oldKey, newKey, !dryRun)
	if err != nil {
		return rotateResult{}, err
	}

	if !dryRun {
		if err := updateUserKey(ctx, store, userID, newKey, masterKey); err != nil {
			// Kompensasi: kembalikan database per user ke key lama.
			if cerr := compensateUserDB(ctx, udb.DB, tables, newKey, oldKey); cerr != nil {
				return rotateResult{}, fmt.Errorf("pembaruan database kontrol gagal: %v; kompensasi gagal: %v", err, cerr)
			}
			return rotateResult{}, fmt.Errorf("pembaruan database kontrol gagal, database per user dikembalikan: %w", err)
		}
		// Read-back check database kontrol.
		rec, err := store.Get(ctx, core.UserEncryptionKeysCollection, userID)
		if err != nil {
			return rotateResult{}, fmt.Errorf("read-back database kontrol gagal: %w", err)
		}
		got, err := core.DecryptEnvelope(masterKey, rec.Payload)
		if err != nil || len(got) != 32 || string(got) != string(newKey) {
			return rotateResult{}, fmt.Errorf("read-back database kontrol tidak cocok")
		}
	}

	return rotateResult{docs: count, tables: len(tables)}, nil
}

func reencryptUserDB(ctx context.Context, db *sql.DB, tables []string, oldKey, newKey []byte, commit bool) (int, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	rolledBack := false
	rollback := func() {
		if !rolledBack {
			_ = tx.Rollback()
			rolledBack = true
		}
	}
	defer rollback()

	total := 0
	for _, table := range tables {
		rows, err := tx.QueryContext(ctx, "SELECT id, payload FROM "+quoteIdent(table))
		if err != nil {
			return 0, fmt.Errorf("baca %s: %w", table, err)
		}
		type row struct {
			id      string
			payload []byte
		}
		var data []row
		for rows.Next() {
			var r row
			if err := rows.Scan(&r.id, &r.payload); err != nil {
				_ = rows.Close()
				return 0, fmt.Errorf("scan %s: %w", table, err)
			}
			data = append(data, r)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return 0, fmt.Errorf("rows %s: %w", table, err)
		}
		_ = rows.Close()

		for _, r := range data {
			var newPayload []byte
			if len(r.payload) == 0 {
				newPayload = r.payload
			} else {
				plain, err := collectionstore.DecryptPayload(oldKey, r.payload)
				if err != nil {
					return 0, fmt.Errorf("dekripsi %s/%s: %w", table, r.id, err)
				}
				enc, err := collectionstore.EncryptPayload(newKey, plain)
				if err != nil {
					return 0, fmt.Errorf("enkripsi %s/%s: %w", table, r.id, err)
				}
				newPayload = enc
			}
			if _, err := tx.ExecContext(ctx, "UPDATE "+quoteIdent(table)+" SET payload = ? WHERE id = ?", newPayload, r.id); err != nil {
				return 0, fmt.Errorf("update %s/%s: %w", table, r.id, err)
			}
			total++
		}
	}

	if !commit {
		rollback()
		return total, nil
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit: %w", err)
	}
	rolledBack = true // already committed; prevent deferred rollback
	return total, nil
}

func compensateUserDB(ctx context.Context, db *sql.DB, tables []string, fromKey, toKey []byte) error {
	_, err := reencryptUserDB(ctx, db, tables, fromKey, toKey, true)
	return err
}

func updateUserKey(ctx context.Context, store *collectionstore.Store, userID string, newKey, masterKey []byte) error {
	ct, err := core.EncryptEnvelope(masterKey, newKey)
	if err != nil {
		return fmt.Errorf("bungkus key baru: %w", err)
	}
	return store.WithTransaction(ctx, func(tx *collectionstore.Tx) error {
		return tx.Update(ctx, core.UserEncryptionKeysCollection, userID, collectionstore.DocumentPatch{
			Payload: &ct,
		})
	})
}

func discoverTables(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, "SELECT name FROM sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	result := []string{}
	for _, name := range names {
		ok, err := hasCoreColumns(ctx, db, name)
		if err != nil {
			return nil, err
		}
		if ok {
			result = append(result, name)
		}
	}
	return result, nil
}

func hasCoreColumns(ctx context.Context, db *sql.DB, table string) (bool, error) {
	rows, err := db.QueryContext(ctx, "PRAGMA table_info("+quoteIdent(table)+")")
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	seen := map[string]bool{}
	for rows.Next() {
		var cid, notNull, pk int
		var name, typ string
		var dflt any
		if err := rows.Scan(&cid, &name, &typ, &notNull, &dflt, &pk); err != nil {
			return false, err
		}
		seen[name] = true
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	for _, c := range []string{"id", "payload", "content_type", "created_at", "updated_at"} {
		if !seen[c] {
			return false, nil
		}
	}
	return true, nil
}

func parseCollections(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	result := []string{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

func decodeKey(value string) ([]byte, error) {
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(value))
	if err != nil {
		return nil, err
	}
	if len(decoded) != 32 {
		return nil, fmt.Errorf("key harus 32 byte, dapat %d", len(decoded))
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

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func urlSafeTenantID(userID string) string {
	return strings.NewReplacer("/", "-", "\\", "-", ".", "-", " ", "-").Replace(strings.TrimSpace(userID))
}

var _ = sql.Open
var _ = collectionstore.New
var _ = core.Open
var _ = filepath.Join
var _ = os.Remove