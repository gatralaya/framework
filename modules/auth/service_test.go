package auth

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "app.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("buka db: %v", err)
	}
	repo := NewRepository(db)
	if err := repo.RunMigrations(); err != nil {
		t.Fatalf("migrasi: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestRegisterAndAuthenticate(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))

	u, err := service.RegisterUser("joni@example.com", "rahasia123")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if u.Email != "joni@example.com" || u.ID == "" {
		t.Fatalf("user tidak lengkap: %+v", u)
	}

	// duplikat email
	if _, err := service.RegisterUser("joni@example.com", "lain"); !errorsIs(err, ErrEmailExists) {
		t.Fatalf("harap ErrEmailExists, dapat %v", err)
	}

	res, err := service.Authenticate("joni@example.com", "rahasia123")
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	if res.User.ID != u.ID || res.Token == "" {
		t.Fatalf("auth response salah: %+v", res)
	}

	// kata sandi salah
	if _, err := service.Authenticate("joni@example.com", "salah"); !errorsIs(err, ErrInvalidCredentials) {
		t.Fatalf("harap ErrInvalidCredentials, dapat %v", err)
	}

	// user tidak ada
	if _, err := service.Authenticate("tidak@example.com", "rahasia123"); !errorsIs(err, ErrInvalidCredentials) {
		t.Fatalf("harap ErrInvalidCredentials untuk user tidak ada, dapat %v", err)
	}

	// logout
	if err := service.Logout(res.Token); err != nil {
		t.Fatalf("logout: %v", err)
	}
	user, err := service.CurrentUserByToken(res.Token)
	if err != nil {
		t.Fatalf("current user after logout: %v", err)
	}
	if user != nil {
		t.Fatal("harap sesi sudah tidak valid setelah logout")
	}
}

func TestCurrentUserByTokenExpired(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))

	now := time.Now().UTC().Format(time.RFC3339)
	repo := NewRepository(db)
	if err := repo.CreateSession("s1", "u1", "token1", now); err != nil {
		t.Fatalf("create session: %v", err)
	}
	// token sudah kadaluarsa (now = sekarang) seharusnya tidak valid karena expires_at > now gagal
	user, err := service.CurrentUserByToken("token1")
	if err != nil {
		t.Fatalf("current user: %v", err)
	}
	if user != nil {
		t.Fatal("harap sesi kadaluarsa dianggap tidak valid")
	}
}

func errorsIs(err, target error) bool {
	return err == target
}
