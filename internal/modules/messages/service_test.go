package messages

import (
	"context"
	"encoding/base64"
	"path/filepath"
	"testing"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	framework "github.com/gatralaya/framework/internal/framework/core"
)

func TestSendMessageAndReadReceiptAcrossTenants(t *testing.T) {
	ctx := context.Background()
	master := make([]byte, 32)
	for i := range master {
		master[i] = byte(i + 1)
	}
	t.Setenv("GATRA_USER_DB_MASTER_KEY", base64.StdEncoding.EncodeToString(master))
	root := t.TempDir()
	controlPath := filepath.Join(root, "control.db")
	control, err := framework.Open(controlPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = control.Close() }()

	store := collectionstore.New(control.DB)
	for _, spec := range collectionstore.GlobalCollectionSpecs() {
		if _, err := store.EnsureCollection(ctx, spec); err != nil {
			t.Fatal(err)
		}
	}
	for _, u := range []struct{ id, email string }{
		{"sender", "sender@example.test"},
		{"recipient", "recipient@example.test"},
	} {
		_, err := store.Insert(ctx, collectionstore.UsersCollection, collectionstore.Document{
			ID:          u.id,
			Payload:     []byte(u.email),
			ContentType: "text/plain",
			Metadata:    map[string]any{"email": u.email, "email_norm": u.email},
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	resolver := framework.NewTenantDatabaseResolver(controlPath, filepath.Join(root, "tenants"))
	defer func() { _ = resolver.Close(ctx) }()

	senderHandle, err := resolver.Open("sender")
	if err != nil {
		t.Fatal(err)
	}
	defer senderHandle.Release()
	recipientHandle, err := resolver.Open("recipient")
	if err != nil {
		t.Fatal(err)
	}
	defer recipientHandle.Release()

	senderRepo := NewRepository(senderHandle.DB).WithStore(senderHandle.Store).WithUserDB(control.DB)
	recipientRepo := NewRepository(recipientHandle.DB).WithStore(recipientHandle.Store).WithUserDB(control.DB)
	if err := senderRepo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	if err := recipientRepo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}

	controlStore := collectionstore.New(control.DB)
	senderService := NewService(senderRepo).WithTenants(resolver).WithControlStore(controlStore)

	msg, err := senderService.SendMessage(ctx, "sender", "recipient@example.test", "halo")
	if err != nil {
		t.Fatal(err)
	}
	if msg.DeliveryStatus != DeliveryStatusPending {
		t.Fatalf("status = %s, want pending", msg.DeliveryStatus)
	}

	if err := DeliverMessage(ctx, resolver, DeliveryJobPayload{
		MessageID:      msg.ID,
		SenderID:       "sender",
		RecipientID:    "recipient",
		Body:           msg.Body,
		SenderEmail:    "sender@example.test",
		RecipientEmail: "recipient@example.test",
	}); err != nil {
		t.Fatal(err)
	}

	receivedItems, _, err := recipientRepo.ListReceived(ctx, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(receivedItems) != 1 || receivedItems[0].ID != msg.ID {
		t.Fatalf("received = %+v", receivedItems)
	}

	if err := recipientRepo.EnsureCollections(); err != nil {
		t.Fatal(err)
	}
	recipientService := NewService(recipientRepo).WithTenants(resolver).WithControlStore(controlStore)
	if err := recipientService.MarkRead(ctx, "recipient", msg.ID); err != nil {
		t.Fatal(err)
	}

	sentItems, _, err := senderRepo.ListSent(ctx, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(sentItems) != 1 || sentItems[0].ReadAt == nil {
		t.Fatalf("sent read_at not propagated: %+v", sentItems)
	}
}
