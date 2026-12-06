package auth

import (
	"database/sql"
	"path/filepath"
	"testing"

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

	// JWT stateless: token harus bisa diverifikasi menjadi user ID tanpa DB.
	id, err := service.UserIDFromToken(res.Token)
	if err != nil || id != u.ID {
		t.Fatalf("UserIDFromToken = %q, %v; harap %q", id, err, u.ID)
	}

	// CurrentUserByToken mengembalikan data user lengkap dari JWT.
	user, err := service.CurrentUserByToken(res.Token)
	if err != nil {
		t.Fatalf("current user: %v", err)
	}
	if user == nil || user.ID != u.ID {
		t.Fatalf("harap user %q, dapat %+v", u.ID, user)
	}
}

func TestUserIDFromTokenInvalid(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))

	for _, token := range []string{"", "bukan-jwt", "a.b.c"} {
		id, err := service.UserIDFromToken(token)
		if err != nil || id != "" {
			t.Fatalf("token %q: harap id kosong & no error, dapat %q, %v", token, id, err)
		}
	}
}

func TestCurrentUserByTokenInvalid(t *testing.T) {
	db := testDB(t)
	service := NewService(NewRepository(db))

	user, err := service.CurrentUserByToken("bukan-jwt")
	if err != nil || user != nil {
		t.Fatalf("harap user nil & no error, dapat %+v, %v", user, err)
	}
}

func TestJWTStatelessAcrossServiceInstances(t *testing.T) {
	db := testDB(t)
	signer := NewService(NewRepository(db))
	verifier := NewService(NewRepository(db)) // instance lain, secret sama

	u, err := signer.RegisterUser("stateless@example.com", "rahasia123")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	res, err := signer.Authenticate("stateless@example.com", "rahasia123")
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}

	// Token divalidasi oleh instance lain tanpa session store bersama.
	id, err := verifier.UserIDFromToken(res.Token)
	if err != nil || id != u.ID {
		t.Fatalf("verifier.UserIDFromToken = %q, %v; harap %q", id, err, u.ID)
	}
}

func TestSessionSecretOverrideIsUsedByService(t *testing.T) {
	db := testDB(t)
	signer := NewService(NewRepository(db), "secret-from-config")
	verifier := NewService(NewRepository(db), "different-secret")

	u, err := signer.RegisterUser("config-secret@example.com", "rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	res, err := signer.Authenticate("config-secret@example.com", "rahasia123")
	if err != nil {
		t.Fatal(err)
	}
	id, err := verifier.UserIDFromToken(res.Token)
	if err != nil {
		t.Fatal(err)
	}
	if id != "" || u.ID == "" {
		t.Fatalf("different secret should reject token; id=%q", id)
	}
}

func errorsIs(err, target error) bool {
	return err == target
}
