// Package messages menyediakan pengiriman pesan antar pengguna.
package messages

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/jobs"
	"github.com/gatralaya/framework/internal/modules/scheduler"
)

func init() {
	framework.RegisterModuleNamed("messages", Register)
}

// Register memasang rute messages dan handler job.
func Register(a *framework.App) {
	controlService := NewService(NewRepository(a.DB().DB))
	handler := NewHandler(controlService, a.TenantDatabases()).WithControlDB(a.DB().DB)

	store := collectionstore.New(a.DB().DB)
	handler.lookupUser = func(email string) (string, bool) {
		result, err := store.Search(context.Background(), collectionstore.UsersCollection, collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{{
				Field: "email_norm",
				Op:    collectionstore.OpEqual,
				Value: strings.ToLower(strings.TrimSpace(email)),
			}},
			Limit: 1,
		})
		if err != nil || len(result.Documents) == 0 {
			return "", false
		}
		return result.Documents[0].ID, true
	}
	handler.lookupEmail = func(userID string) (string, bool) {
		record, err := store.Get(context.Background(), collectionstore.UsersCollection, userID)
		if err != nil {
			return "", false
		}
		email, _ := record.Metadata["email"].(string)
		if email == "" {
			return "", false
		}
		return email, true
	}

	framework.RegisterMenu(framework.MenuItem{
		Key:      "messages",
		Href:     "/messages",
		LabelKey: "app.menu.messages",
		DescKey:  "app.dashboard.messages_desc",
		AfterKey: "feed",
	})

	tenants := a.TenantDatabases()

	jobs.RegisterHandler("messages.deliver", func(ctx context.Context, payload []byte) error {
		var p DeliveryJobPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		return DeliverMessage(ctx, tenants, p)
	})
	jobs.RegisterHandler("messages.apply_read", func(ctx context.Context, payload []byte) error {
		var p ApplyReadPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		return ApplyReceivedRead(ctx, tenants, p)
	})
	jobs.RegisterHandler("messages.read_receipt", func(ctx context.Context, payload []byte) error {
		var p ReadReceiptPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		return SendReadReceipt(ctx, tenants, p)
	})
	jobs.RegisterHandler("messages.sweep_pending", func(ctx context.Context, payload []byte) error {
		return SweepPendingMessages(ctx, tenants, a.DB().DB)
	})

	scheduler.RegisterSchedule(scheduler.Schedule{
		Name:    "messages.sweep_pending",
		Every:   5 * time.Minute,
		JobName: "messages.sweep_pending",
		Payload: func() []byte { return []byte("{}") },
		Enabled: func() bool { return true },
	})

	a.RegisterUserMount(framework.Group{
		Prefix: "/{username}",
		Routes: routes(handler),
	})

	log.Printf("module=messages status=registered")
}
