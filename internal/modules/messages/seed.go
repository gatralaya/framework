// Package messages — seed data awal untuk demo pesan.
package messages

import (
	"context"
	"database/sql"

	"errors"
	"fmt"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"time"
)

// SeedStarterMessages menambahkan beberapa pesan awal secara idempoten ke
// database tenant milik ownerID. Pesan terkirim disimpan sebagai delivered,
// sebagian sudah dibaca. Pesan diterima sebagian belum dibaca agar badge unread
// terlihat. Fungsi ini aman dipanggil berulang.
func SeedStarterMessages(db *sql.DB, store *collectionstore.Store, ownerID, lang, now string) error {
	if store == nil {
		store = collectionstore.New(db, collectionstore.WithEncryptionKey(defaultTenantEncryptionKey()))
	}
	repo := NewRepository(db).WithStore(store)
	if err := repo.EnsureCollections(); err != nil {
		return err
	}
	ctx := context.Background()

	base := time.Now().UTC()
	if parsed, err := time.Parse(time.RFC3339Nano, now); err == nil {
		base = parsed.UTC()
	} else if parsed, err := time.Parse(time.RFC3339, now); err == nil {
		base = parsed.UTC()
	}

	sentBodies := starterSentBodies(lang)
	receivedBodies := starterReceivedBodies(lang)

	const counterpartID = "demo-contact"
	const counterpartEmail = "demo@gatralaya.com"

	for i, body := range sentBodies {
		id := fmt.Sprintf("starter-message-sent-%s-%d", ownerID, i+1)
		if _, err := repo.GetSent(ctx, id); err == nil {
			continue
		} else if !errors.Is(err, ErrMessageNotFound) {
			return err
		}
		sentAt := base.Add(-time.Duration(i+1) * time.Hour).Format(time.RFC3339Nano)
		msg := &MessageSent{
			ID:              id,
			RecipientUserID: counterpartID,
			RecipientEmail:  counterpartEmail,
			Body:            body,
			SentAt:          sentAt,
			DeliveryStatus:  DeliveryStatusDelivered,
		}
		if i < len(sentBodies)/2 {
			readAt := base.Add(-time.Duration(i) * time.Minute).Format(time.RFC3339Nano)
			msg.ReadAt = &readAt
		}
		if err := repo.InsertSent(ctx, msg); err != nil {
			return err
		}
	}

	for i, body := range receivedBodies {
		id := fmt.Sprintf("starter-message-received-%s-%d", ownerID, i+1)
		if _, err := repo.GetReceived(ctx, id); err == nil {
			continue
		} else if !errors.Is(err, ErrMessageNotFound) {
			return err
		}
		receivedAt := base.Add(-time.Duration(i+2) * time.Hour).Format(time.RFC3339Nano)
		msg := &MessageReceived{
			ID:           id,
			SenderUserID: counterpartID,
			SenderEmail:  counterpartEmail,
			Body:         body,
			ReceivedAt:   receivedAt,
		}
		if i < len(receivedBodies)/3 {
			readAt := base.Add(-time.Duration(i) * time.Minute).Format(time.RFC3339Nano)
			msg.ReadAt = &readAt
		}
		if err := repo.InsertReceived(ctx, msg); err != nil {
			return err
		}
	}
	return nil
}

func starterSentBodies(lang string) []string {
	if lang == "en" {
		return []string{
			"Hello, this is a test message to check the sent tab.",
			"Team meeting tomorrow at 10 AM, please attend.",
			"Please review the latest sprint board before standup.",
			"The deployment checklist is ready for review.",
			"Can you confirm the release notes are complete?",
			"Thanks for the quick update on the task status.",
			"Let me know if you need help with the workspace setup.",
			"The capture screenshots look good after the last update.",
		}
	}
	return []string{
		"Halo, ini pesan percobaan untuk memastikan tab terkirim tampil.",
		"Rapat tim besok jam 10 pagi, mohon hadir tepat waktu.",
		"Mohon cek papan sprint terbaru sebelum standup.",
		"Daftar periksa deployment sudah siap ditinjau.",
		"Bisa konfirmasi catatan rilis sudah lengkap?",
		"Terima kasih atas pembaruan status tugas yang cepat.",
		"Beritahu saya jika butuh bantuan pengaturan workspace.",
		"Screenshot capture terlihat baik setelah pembaruan terakhir.",
	}
}

func starterReceivedBodies(lang string) []string {
	if lang == "en" {
		return []string{
			"Thanks, your message has been received.",
			"I will join the meeting tomorrow.",
			"The sprint board has been updated.",
			"Deployment checklist reviewed and approved.",
			"Release notes are complete and ready.",
			"Task status updated successfully.",
			"Workspace setup is complete.",
			"Capture screenshots are ready for landing page.",
		}
	}
	return []string{
		"Terima kasih, pesan Anda sudah diterima.",
		"Saya akan hadir rapat besok.",
		"Papan sprint sudah diperbarui.",
		"Daftar periksa deployment sudah ditinjau dan disetujui.",
		"Catatan rilis sudah lengkap dan siap.",
		"Status tugas berhasil diperbarui.",
		"Pengaturan workspace sudah selesai.",
		"Screenshot capture siap untuk halaman landing.",
	}
}
