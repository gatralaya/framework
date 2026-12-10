package tasks

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
)

type tenantTestFixture struct {
	control  *framework.DB
	resolver *framework.TenantDatabaseResolver
	owner    *framework.TenantHandle
	member   *framework.TenantHandle
}

func newTenantTestFixture(t *testing.T) *tenantTestFixture {
	t.Helper()

	root := t.TempDir()
	controlPath := filepath.Join(root, "control.db")
	control, err := framework.Open(controlPath)
	if err != nil {
		t.Fatalf("buka control database: %v", err)
	}
	t.Cleanup(func() {
		if err := control.Close(); err != nil {
			t.Errorf("tutup control database: %v", err)
		}
	})

	store := collectionstore.New(control.DB)
	for _, spec := range collectionstore.GlobalCollectionSpecs() {
		if _, err := store.EnsureCollection(t.Context(), spec); err != nil {
			t.Fatalf("siapkan koleksi control %q: %v", spec.Name, err)
		}
	}
	for _, user := range []struct {
		id    string
		email string
	}{
		{id: "tenant-owner", email: "owner@example.test"},
		{id: "tenant-member", email: "member@example.test"},
	} {
		_, err := store.Insert(t.Context(), collectionstore.UsersCollection, collectionstore.Document{
			ID:          user.id,
			Payload:     []byte(user.email),
			ContentType: "text/plain",
			Metadata: map[string]any{
				"email":      user.email,
				"email_norm": user.email,
			},
		})
		if err != nil {
			t.Fatalf("buat user %q di control database: %v", user.id, err)
		}
	}

	resolver := framework.NewTenantDatabaseResolver(
		controlPath,
		filepath.Join(root, "tenants"),
	)
	t.Cleanup(func() {
		if err := resolver.Close(t.Context()); err != nil {
			t.Errorf("tutup tenant databases: %v", err)
		}
	})

	owner, err := resolver.Open("tenant-owner")
	if err != nil {
		t.Fatalf("buka tenant owner: %v", err)
	}
	t.Cleanup(func() { owner.Release() })
	member, err := resolver.Open("tenant-member")
	if err != nil {
		t.Fatalf("buka tenant member: %v", err)
	}
	t.Cleanup(func() { member.Release() })

	return &tenantTestFixture{
		control:  control,
		resolver: resolver,
		owner:    owner,
		member:   member,
	}
}

func TestTenantTestFixtureSeparatesControlAndUserDatabases(t *testing.T) {
	fixture := newTenantTestFixture(t)

	ctx := context.Background()
	users := collectionstore.New(fixture.control.DB)
	for _, userID := range []string{"tenant-owner", "tenant-member"} {
		if _, err := users.Get(ctx, collectionstore.UsersCollection, userID); err != nil {
			t.Fatalf("user %q tidak ada di control database: %v", userID, err)
		}
	}
	for _, collection := range []string{
		collectionstore.UsersCollection,
		collectionstore.OTPCollection,
	} {
		if _, err := users.CollectionSchema(ctx, collection); err != nil {
			t.Fatalf("koleksi control %q tidak tersedia: %v", collection, err)
		}
	}

	spec := collectionstore.CollectionSpec{
		Name: "tenant_fixture_probe",
		Fields: []collectionstore.Field{
			{Key: "value", Type: collectionstore.FieldText, Required: true},
		},
	}
	ownerStore := collectionstore.New(fixture.owner.DB)
	memberStore := collectionstore.New(fixture.member.DB)
	for _, entry := range []struct {
		store *collectionstore.Store
		value string
	}{
		{store: ownerStore, value: "owner-only"},
		{store: memberStore, value: "member-only"},
	} {
		if _, err := entry.store.EnsureCollection(ctx, spec); err != nil {
			t.Fatalf("buat koleksi tenant probe: %v", err)
		}
		_, err := entry.store.Insert(ctx, spec.Name, collectionstore.Document{
			ID: "same-id", Payload: []byte(entry.value), ContentType: "text/plain",
			Metadata: map[string]any{"value": entry.value},
		})
		if err != nil {
			t.Fatalf("simpan probe tenant: %v", err)
		}
	}
	for _, expected := range []struct {
		store *collectionstore.Store
		value string
	}{
		{store: ownerStore, value: "owner-only"},
		{store: memberStore, value: "member-only"},
	} {
		record, err := expected.store.Get(ctx, spec.Name, "same-id")
		if err != nil || string(record.Payload) != expected.value {
			t.Fatalf("data tenant = %q, err=%v; want %q", record.Payload, err, expected.value)
		}
	}
	if _, err := users.CollectionSchema(ctx, spec.Name); !errors.Is(err, collectionstore.ErrCollectionFound) {
		t.Fatalf("koleksi probe bocor ke control database: %v", err)
	}
}
