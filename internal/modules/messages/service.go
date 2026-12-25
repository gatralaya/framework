// Package messages — logika bisnis pengiriman pesan.
package messages

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
	appid "github.com/gatralaya/framework/internal/framework/id"
	"github.com/gatralaya/framework/internal/modules/jobs"
)

var (
	ErrInvalidBody       = errors.New("message body is required")
	ErrRecipientNotFound = errors.New("recipient not found")
)

type Service struct {
	repo         *Repository
	tenants      *framework.TenantDatabaseResolver
	controlStore *collectionstore.Store
	release      func()
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) WithTenants(t *framework.TenantDatabaseResolver) *Service {
	s.tenants = t
	return s
}

func (s *Service) WithControlStore(store *collectionstore.Store) *Service {
	s.controlStore = store
	return s
}

func (s *Service) WithRelease(release func()) *Service {
	s.release = release
	return s
}

func (s *Service) SendMessage(ctx context.Context, senderID, recipientInput, body string) (*MessageSent, error) {
	body = strings.TrimSpace(body)
	if body == "" {
		return nil, ErrInvalidBody
	}
	recipientID, recipientEmail, err := s.resolveRecipient(ctx, recipientInput)
	if err != nil {
		return nil, err
	}
	if recipientID == senderID {
		return nil, errors.New("cannot send message to yourself")
	}
	id, err := appid.NewULID()
	if err != nil {
		return nil, err
	}
	msg := &MessageSent{
		ID:              id,
		RecipientUserID: recipientID,
		RecipientEmail:  recipientEmail,
		Body:            body,
		SentAt:          nowUTC(),
		DeliveryStatus:  DeliveryStatusPending,
	}
	if err := s.repo.InsertSent(ctx, msg); err != nil {
		return nil, err
	}
	payload := DeliveryJobPayload{
		MessageID:      id,
		SenderID:       senderID,
		RecipientID:    recipientID,
		Body:           body,
		SenderEmail:    s.senderEmail(ctx, senderID),
		RecipientEmail: recipientEmail,
	}
	if s.tenants != nil {
		if _, err := jobs.Enqueue(ctx, jobs.EnqueueRequest{Name: "messages.deliver", Payload: mustMarshal(payload)}); err != nil {
			// Fallback for environments without a configured queue.
			if err2 := DeliverMessage(ctx, s.tenants, payload); err2 != nil {
				_ = s.repo.UpdateSentDelivery(ctx, id, DeliveryStatusFailed)
				return nil, err2
			}
			_ = s.repo.UpdateSentDelivery(ctx, id, DeliveryStatusDelivered)
		}
	} else {
		_ = s.repo.UpdateSentDelivery(ctx, id, DeliveryStatusDelivered)
	}
	return msg, nil
}

func (s *Service) ListSent(ctx context.Context, cursor string, limit int) ([]MessageSent, string, error) {
	return s.repo.ListSent(ctx, cursor, limit)
}

func (s *Service) ListReceived(ctx context.Context, cursor string, limit int) ([]MessageReceived, string, error) {
	return s.repo.ListReceived(ctx, cursor, limit)
}

func (s *Service) SearchSent(ctx context.Context, query string) ([]MessageSent, error) {
	return s.repo.SearchSent(ctx, query)
}

func (s *Service) SearchReceived(ctx context.Context, query string) ([]MessageReceived, error) {
	return s.repo.SearchReceived(ctx, query)
}

func (s *Service) CountUnreadReceived(ctx context.Context) (int, error) {
	return s.repo.CountUnreadReceived(ctx)
}

func (s *Service) MarkRead(ctx context.Context, recipientID, messageID string) error {
	now := nowUTC()
	received, err := s.repo.GetReceived(ctx, messageID)
	if err == nil {
		if err := s.repo.MarkReceivedRead(ctx, messageID, now); err != nil {
			return err
		}
		payload := ReadReceiptPayload{
			SenderID:  received.SenderUserID,
			MessageID: messageID,
			ReadAt:    now,
		}
		if s.tenants != nil {
			if _, err := jobs.Enqueue(ctx, jobs.EnqueueRequest{Name: "messages.read_receipt", Payload: mustMarshal(payload)}); err != nil {
				_ = SendReadReceipt(ctx, s.tenants, payload)
			}
		}
		return nil
	}
	if !errors.Is(err, ErrMessageNotFound) {
		return err
	}
	// Not delivered yet: queue application of read state.
	payload := ApplyReadPayload{
		RecipientID: recipientID,
		MessageID:   messageID,
		ReadAt:      now,
	}
	if s.tenants != nil {
		if _, err := jobs.Enqueue(ctx, jobs.EnqueueRequest{Name: "messages.apply_read", Payload: mustMarshal(payload)}); err != nil {
			return err
		}
		return nil
	}
	return ErrMessageNotFound
}

func (s *Service) RetrySent(ctx context.Context, senderID, messageID string) error {
	msg, err := s.repo.GetSent(ctx, messageID)
	if err != nil {
		return err
	}
	if msg.RecipientUserID == "" {
		return ErrMessageNotFound
	}
	payload := DeliveryJobPayload{
		MessageID:      messageID,
		SenderID:       senderID,
		RecipientID:    msg.RecipientUserID,
		Body:           msg.Body,
		SenderEmail:    s.senderEmail(ctx, senderID),
		RecipientEmail: msg.RecipientEmail,
	}
	if s.tenants != nil {
		if _, err := jobs.Enqueue(ctx, jobs.EnqueueRequest{Name: "messages.deliver", Payload: mustMarshal(payload)}); err != nil {
			return DeliverMessage(ctx, s.tenants, payload)
		}
		return nil
	}
	// Tanpa tenant resolver, jangan menandai delivered palsu; laporkan tidak tersedia.
	return errors.New("tenant resolver unavailable")
}

func (s *Service) resolveRecipient(ctx context.Context, input string) (string, string, error) {
	if s.controlStore == nil {
		return "", "", ErrRecipientNotFound
	}
	input = strings.TrimSpace(input)
	if strings.Contains(input, "@") {
		result, err := s.controlStore.Search(ctx, collectionstore.UsersCollection, collectionstore.SearchOptions{
			Filters: []collectionstore.Filter{{Field: "email_norm", Op: collectionstore.OpEqual, Value: strings.ToLower(input)}},
			Limit:   1,
		})
		if err != nil || len(result.Documents) == 0 {
			return "", "", ErrRecipientNotFound
		}
		record := result.Documents[0]
		email, _ := record.Metadata["email"].(string)
		return record.ID, email, nil
	}
	record, err := s.controlStore.Get(ctx, collectionstore.UsersCollection, input)
	if err != nil {
		return "", "", ErrRecipientNotFound
	}
	email, _ := record.Metadata["email"].(string)
	return input, email, nil
}

func (s *Service) senderEmail(ctx context.Context, senderID string) string {
	if s.controlStore == nil {
		return ""
	}
	record, err := s.controlStore.Get(ctx, collectionstore.UsersCollection, senderID)
	if err != nil {
		return ""
	}
	email, _ := record.Metadata["email"].(string)
	return email
}

func (s *Service) Release() {
	if s.release != nil {
		s.release()
	}
}

// Job payload types.
type DeliveryJobPayload struct {
	MessageID      string `json:"message_id"`
	SenderID       string `json:"sender_id"`
	RecipientID    string `json:"recipient_id"`
	Body           string `json:"body"`
	SenderEmail    string `json:"sender_email"`
	RecipientEmail string `json:"recipient_email"`
}

type ApplyReadPayload struct {
	RecipientID string `json:"recipient_id"`
	MessageID   string `json:"message_id"`
	ReadAt      string `json:"read_at"`
}

type ReadReceiptPayload struct {
	SenderID  string `json:"sender_id"`
	MessageID string `json:"message_id"`
	ReadAt    string `json:"read_at"`
}

// Job processor functions.
func DeliverMessage(ctx context.Context, tenants *framework.TenantDatabaseResolver, payload DeliveryJobPayload) error {
	if tenants == nil {
		return errors.New("tenant resolver unavailable")
	}
	handle, err := tenants.Open(payload.RecipientID)
	if err != nil {
		return err
	}
	defer handle.Release()
	repo := NewRepository(handle.DB).WithStore(handle.Store)
	if err := repo.EnsureCollections(); err != nil {
		return err
	}
	received := &MessageReceived{
		ID:           payload.MessageID,
		SenderUserID: payload.SenderID,
		SenderEmail:  payload.SenderEmail,
		Body:         payload.Body,
		ReceivedAt:   nowUTC(),
	}
	if err := repo.InsertReceived(ctx, received); err != nil {
		return err
	}
	handle2, err := tenants.Open(payload.SenderID)
	if err != nil {
		return err
	}
	defer handle2.Release()
	repo2 := NewRepository(handle2.DB).WithStore(handle2.Store)
	if err := repo2.EnsureCollections(); err != nil {
		return err
	}
	return repo2.UpdateSentDelivery(ctx, payload.MessageID, DeliveryStatusDelivered)
}

func ApplyReceivedRead(ctx context.Context, tenants *framework.TenantDatabaseResolver, payload ApplyReadPayload) error {
	if tenants == nil {
		return errors.New("tenant resolver unavailable")
	}
	handle, err := tenants.Open(payload.RecipientID)
	if err != nil {
		return err
	}
	defer handle.Release()
	repo := NewRepository(handle.DB).WithStore(handle.Store)
	if err := repo.EnsureCollections(); err != nil {
		return err
	}
	received, err := repo.GetReceived(ctx, payload.MessageID)
	if errors.Is(err, ErrMessageNotFound) {
		return jobs.ErrRetryLater
	}
	if err != nil {
		return err
	}
	if err := repo.MarkReceivedRead(ctx, payload.MessageID, payload.ReadAt); err != nil {
		return err
	}
	readPayload := ReadReceiptPayload{
		SenderID:  received.SenderUserID,
		MessageID: payload.MessageID,
		ReadAt:    payload.ReadAt,
	}
	if _, err := jobs.Enqueue(ctx, jobs.EnqueueRequest{Name: "messages.read_receipt", Payload: mustMarshal(readPayload)}); err != nil {
		_ = SendReadReceipt(ctx, tenants, readPayload)
	}
	return nil
}

func SendReadReceipt(ctx context.Context, tenants *framework.TenantDatabaseResolver, payload ReadReceiptPayload) error {
	if tenants == nil {
		return errors.New("tenant resolver unavailable")
	}
	handle, err := tenants.Open(payload.SenderID)
	if err != nil {
		return err
	}
	defer handle.Release()
	repo := NewRepository(handle.DB).WithStore(handle.Store)
	if err := repo.EnsureCollections(); err != nil {
		return err
	}
	if err := repo.UpdateSentReadAt(ctx, payload.MessageID, payload.ReadAt); err != nil {
		if errors.Is(err, ErrMessageNotFound) {
			return nil
		}
		return err
	}
	return nil
}

// SweepPendingMessages mencari pesan terkirim yang masih pending dan usianya
// lewat batas tertentu, lalu mengantre ulang job pengirimannya. Ini menutup
// celah crash antara InsertSent dan enqueue messages.deliver.
func SweepPendingMessages(ctx context.Context, tenants *framework.TenantDatabaseResolver, controlDB *sql.DB) error {
	if tenants == nil || controlDB == nil {
		return nil
	}
	controlStore := collectionstore.New(controlDB)
	threshold := time.Now().UTC().Add(-1 * time.Minute)
	cursor := ""
	for {
		users, err := controlStore.Search(ctx, collectionstore.UsersCollection, collectionstore.SearchOptions{
			Limit:  100,
			Cursor: cursor,
		})
		if err != nil {
			return err
		}
		for _, userDoc := range users.Documents {
			senderID := userDoc.ID
			senderEmail, _ := userDoc.Metadata["email"].(string)
			handle, err := tenants.Open(senderID)
			if err != nil {
				continue
			}
			repoStore := handle.Store
			if err := NewRepository(handle.DB).WithStore(handle.Store).EnsureCollections(); err != nil {
				handle.Release()
				continue
			}
			pending, err := repoStore.Search(ctx, messageSentCollection, collectionstore.SearchOptions{
				Filters: []collectionstore.Filter{{
					Field: "delivery_status",
					Op:    collectionstore.OpEqual,
					Value: string(DeliveryStatusPending),
				}},
				Limit: 100,
			})
			if err != nil {
				handle.Release()
				continue
			}
			for i := range pending.Documents {
				sentAt, _ := pending.Documents[i].Metadata["sent_at"].(string)
				if parsed := mustParseTime(sentAt); parsed.After(threshold) {
					continue
				}
				recipientID, _ := pending.Documents[i].Metadata["recipient_user_id"].(string)
				recipientEmail, _ := pending.Documents[i].Metadata["recipient_email"].(string)
				body, _ := pending.Documents[i].Metadata["body"].(string)
				if recipientID == "" {
					continue
				}
				payload := DeliveryJobPayload{
					MessageID:      pending.Documents[i].ID,
					SenderID:       senderID,
					RecipientID:    recipientID,
					Body:           body,
					SenderEmail:    senderEmail,
					RecipientEmail: recipientEmail,
				}
				_, _ = jobs.Enqueue(ctx, jobs.EnqueueRequest{
					Name:      "messages.deliver",
					Payload:   mustMarshal(payload),
					DedupeKey: "messages.deliver:" + pending.Documents[i].ID,
				})
			}
			handle.Release()
		}
		if len(users.Documents) < 100 {
			break
		}
		cursor = strconv.Itoa(parseInt(cursor) + 100)
	}
	return nil
}

func mustMarshal(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}
