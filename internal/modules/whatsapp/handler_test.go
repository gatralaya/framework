package whatsapp

import (
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	_ "modernc.org/sqlite"
)

func TestHandlerIsRootUsesPlatformAdminAllowlist(t *testing.T) {
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "control.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	store := collectionstore.New(db)
	if _, err := store.EnsureCollection(context.Background(), collectionstore.GlobalCollectionSpecs()[0]); err != nil {
		t.Fatal(err)
	}
	users := []struct{ id, email string }{
		{"admin-id", "root@gatralaya.com"},
		{"ops-id", "ops@example.com"},
		{"member-id", "budi@example.com"},
	}
	for _, user := range users {
		if _, err := store.Insert(context.Background(), collectionstore.UsersCollection, collectionstore.Document{
			ID:          user.id,
			Payload:     []byte(user.email),
			ContentType: "text/plain",
			Metadata: map[string]any{
				"email":      user.email,
				"email_norm": user.email,
			},
		}); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("PLATFORM_ADMIN_EMAILS", "root@gatralaya.com, ops@example.com")
	h := NewHandler(nil).WithControlDB(db)
	req := httptestRequest()
	for _, tc := range []struct {
		userID string
		want   bool
	}{
		{"root", true},
		{"admin-id", true},
		{"ops-id", true},
		{"member-id", false},
		{"missing-id", false},
	} {
		if got := h.isRoot(req, tc.userID); got != tc.want {
			t.Fatalf("isRoot(%q) = %v, want %v", tc.userID, got, tc.want)
		}
	}
}

func TestHandlerIsRootFallsBackToLegacyRootEmail(t *testing.T) {
	t.Setenv("PLATFORM_ADMIN_EMAILS", "")
	if got := platformAdminEmails(); len(got) != 1 || got[0] != "root@gatralaya.com" {
		t.Fatalf("platformAdminEmails() = %v, want [root@gatralaya.com]", got)
	}
}

func httptestRequest() *http.Request {
	return httptest.NewRequest(http.MethodGet, "/api/whatsapp/qr", nil)
}
