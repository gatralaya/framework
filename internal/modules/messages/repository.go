// Package messages — lapisan penyimpanan collection store untuk Messages.
package messages

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
)

const (
	messageSentCollection     = "message_sent"
	messageReceivedCollection = "message_received"
	messageJSONContentType    = "application/json"
)

var (
	ErrMessageNotFound = errors.New("message not found")
)

type Repository struct {
	db        *sql.DB
	store     *collectionstore.Store
	userDB    *sql.DB
	userStore *collectionstore.Store
}

func NewRepository(db *sql.DB) *Repository {
	key := defaultTenantEncryptionKey()
	return &Repository{
		db:        db,
		store:     collectionstore.New(db, collectionstore.WithEncryptionKey(key)),
		userDB:    db,
		userStore: collectionstore.New(db, collectionstore.WithEncryptionKey(key)),
	}
}

func defaultTenantEncryptionKey() []byte {
	if value := os.Getenv("GATRA_USER_DB_MASTER_KEY"); value != "" {
		if key, err := base64.StdEncoding.DecodeString(value); err == nil && len(key) > 0 {
			return key
		}
	}
	return []byte("gatra-dev-tenant-key")
}

func (r *Repository) WithUserDB(db *sql.DB) *Repository {
	if db != nil {
		r.userDB = db
		r.userStore = collectionstore.New(db)
	}
	return r
}

// WithStore menetapkan collection store yang dipakai repository, termasuk kunci
// enkripsi pengguna dari TenantHandle.Store.
func (r *Repository) WithStore(store *collectionstore.Store) *Repository {
	if store != nil {
		r.store = store
	}
	return r
}

var messageCollectionSpecs = []collectionstore.CollectionSpec{
	{
		Name:      messageSentCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "recipient_user_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "recipient_email", Type: collectionstore.FieldText},
			{Key: "body", Type: collectionstore.FieldText, Required: true},
			{Key: "sent_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "delivery_status", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "read_at", Type: collectionstore.FieldText, Indexed: true},
		},
	},
	{
		Name:      messageReceivedCollection,
		Encrypted: true,
		Fields: []collectionstore.Field{
			{Key: "sender_user_id", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "sender_email", Type: collectionstore.FieldText},
			{Key: "body", Type: collectionstore.FieldText, Required: true},
			{Key: "received_at", Type: collectionstore.FieldText, Required: true, Indexed: true},
			{Key: "read_at", Type: collectionstore.FieldText, Indexed: true},
		},
	},
}

func (r *Repository) EnsureCollections() error {
	ctx := context.Background()
	for _, spec := range messageCollectionSpecs {
		current := spec
		if _, err := r.store.EnsureCollection(ctx, current); err != nil {
			return fmt.Errorf("ensure collection %s: %w", current.Name, err)
		}
	}
	return nil
}

func (r *Repository) InsertSent(ctx context.Context, msg *MessageSent) error {
	payload, err := json.Marshal(map[string]string{"body": msg.Body})
	if err != nil {
		return err
	}
	_, err = r.store.Insert(ctx, messageSentCollection, collectionstore.Document{
		ID:          msg.ID,
		Payload:     payload,
		ContentType: messageJSONContentType,
		Metadata: map[string]any{
			"recipient_user_id": msg.RecipientUserID,
			"recipient_email":   msg.RecipientEmail,
			"body":              msg.Body,
			"sent_at":           msg.SentAt,
			"delivery_status":   string(msg.DeliveryStatus),
			"read_at":           nullableTimeString(msg.ReadAt),
		},
	})
	return err
}

func (r *Repository) GetSent(ctx context.Context, id string) (*MessageSent, error) {
	record, err := r.store.Get(ctx, messageSentCollection, id)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return nil, ErrMessageNotFound
	}
	if err != nil {
		return nil, err
	}
	return decodeSent(record)
}

func (r *Repository) ListSent(ctx context.Context, cursor string, limit int) ([]MessageSent, string, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	result, err := r.store.Search(ctx, messageSentCollection, collectionstore.SearchOptions{
		SortBy: "sent_at",
		Desc:   true,
		Limit:  limit + 1,
		Cursor: cursor,
	})
	if err != nil {
		return nil, "", err
	}
	nextCursor := ""
	if len(result.Documents) > limit {
		nextCursor = strconv.Itoa(parseInt(cursor) + limit)
		result.Documents = result.Documents[:limit]
	}
	items := make([]MessageSent, 0, len(result.Documents))
	for i := range result.Documents {
		item, err := decodeSent(&result.Documents[i])
		if err != nil {
			return nil, "", err
		}
		items = append(items, *item)
	}
	return items, nextCursor, nil
}

func (r *Repository) UpdateSentDelivery(ctx context.Context, id string, status DeliveryStatus) error {
	return r.store.Update(ctx, messageSentCollection, id, collectionstore.DocumentPatch{
		Metadata: map[string]any{"delivery_status": string(status)},
	})
}

func (r *Repository) UpdateSentReadAt(ctx context.Context, id, readAt string) error {
	return r.store.Update(ctx, messageSentCollection, id, collectionstore.DocumentPatch{
		Metadata: map[string]any{"read_at": readAt},
	})
}

func (r *Repository) InsertReceived(ctx context.Context, msg *MessageReceived) error {
	// Idempotent: if the record already exists, do not overwrite read state.
	if existing, err := r.store.Get(ctx, messageReceivedCollection, msg.ID); err == nil {
		_ = existing
		return nil
	} else if !errors.Is(err, collectionstore.ErrDocumentFound) {
		return err
	}
	payload, err := json.Marshal(map[string]string{"body": msg.Body})
	if err != nil {
		return err
	}
	_, err = r.store.Insert(ctx, messageReceivedCollection, collectionstore.Document{
		ID:          msg.ID,
		Payload:     payload,
		ContentType: messageJSONContentType,
		Metadata: map[string]any{
			"sender_user_id": msg.SenderUserID,
			"sender_email":   msg.SenderEmail,
			"body":           msg.Body,
			"received_at":    msg.ReceivedAt,
			"read_at":        nullableTimeString(msg.ReadAt),
		},
	})
	if err != nil && strings.Contains(strings.ToLower(err.Error()), "constraint") {
		return nil
	}
	return err
}

func (r *Repository) GetReceived(ctx context.Context, id string) (*MessageReceived, error) {
	record, err := r.store.Get(ctx, messageReceivedCollection, id)
	if errors.Is(err, collectionstore.ErrDocumentFound) {
		return nil, ErrMessageNotFound
	}
	if err != nil {
		return nil, err
	}
	return decodeReceived(record)
}

func (r *Repository) ListReceived(ctx context.Context, cursor string, limit int) ([]MessageReceived, string, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	result, err := r.store.Search(ctx, messageReceivedCollection, collectionstore.SearchOptions{
		SortBy: "received_at",
		Desc:   true,
		Limit:  limit + 1,
		Cursor: cursor,
	})
	if err != nil {
		return nil, "", err
	}
	nextCursor := ""
	if len(result.Documents) > limit {
		nextCursor = strconv.Itoa(parseInt(cursor) + limit)
		result.Documents = result.Documents[:limit]
	}
	items := make([]MessageReceived, 0, len(result.Documents))
	for i := range result.Documents {
		item, err := decodeReceived(&result.Documents[i])
		if err != nil {
			return nil, "", err
		}
		items = append(items, *item)
	}
	return items, nextCursor, nil
}

func (r *Repository) SearchSent(ctx context.Context, query string) ([]MessageSent, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	items := []MessageSent{}
	cursor := ""
	for {
		result, err := r.store.Search(ctx, messageSentCollection, collectionstore.SearchOptions{
			SortBy: "sent_at",
			Desc:   true,
			Limit:  100,
			Cursor: cursor,
		})
		if err != nil {
			return nil, err
		}
		for i := range result.Documents {
			item, err := decodeSent(&result.Documents[i])
			if err != nil {
				continue
			}
			if query == "" || strings.Contains(strings.ToLower(item.Body), query) {
				items = append(items, *item)
			}
		}
		if len(result.Documents) < 100 {
			break
		}
		cursor = strconv.Itoa(parseInt(cursor) + 100)
	}
	return items, nil
}

func (r *Repository) SearchReceived(ctx context.Context, query string) ([]MessageReceived, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	items := []MessageReceived{}
	cursor := ""
	for {
		result, err := r.store.Search(ctx, messageReceivedCollection, collectionstore.SearchOptions{
			SortBy: "received_at",
			Desc:   true,
			Limit:  100,
			Cursor: cursor,
		})
		if err != nil {
			return nil, err
		}
		for i := range result.Documents {
			item, err := decodeReceived(&result.Documents[i])
			if err != nil {
				continue
			}
			if query == "" || strings.Contains(strings.ToLower(item.Body), query) {
				items = append(items, *item)
			}
		}
		if len(result.Documents) < 100 {
			break
		}
		cursor = strconv.Itoa(parseInt(cursor) + 100)
	}
	return items, nil
}

func (r *Repository) CountUnreadReceived(ctx context.Context) (int, error) {
	count := 0
	cursor := ""
	for {
		result, err := r.store.Search(ctx, messageReceivedCollection, collectionstore.SearchOptions{
			Limit:  100,
			Cursor: cursor,
		})
		if err != nil {
			return 0, err
		}
		for i := range result.Documents {
			if v, _ := result.Documents[i].Metadata["read_at"].(string); v == "" {
				count++
			}
		}
		if result.NextCursor == "" {
			break
		}
		cursor = result.NextCursor
	}
	return count, nil
}

func (r *Repository) MarkReceivedRead(ctx context.Context, id, readAt string) error {
	// Preserve an existing read time; do not overwrite it.
	record, err := r.store.Get(ctx, messageReceivedCollection, id)
	if err != nil {
		if errors.Is(err, collectionstore.ErrDocumentFound) {
			return ErrMessageNotFound
		}
		return err
	}
	if existing, _ := record.Metadata["read_at"].(string); existing != "" {
		return nil
	}
	return r.store.Update(ctx, messageReceivedCollection, id, collectionstore.DocumentPatch{
		Metadata: map[string]any{"read_at": readAt},
	})
}

func decodeSent(record *collectionstore.Record) (*MessageSent, error) {
	msg := &MessageSent{ID: record.ID}
	if v, ok := record.Metadata["recipient_user_id"].(string); ok {
		msg.RecipientUserID = v
	}
	if v, ok := record.Metadata["recipient_email"].(string); ok {
		msg.RecipientEmail = v
	}
	if v, ok := record.Metadata["body"].(string); ok {
		msg.Body = v
	}
	if v, ok := record.Metadata["sent_at"].(string); ok && v != "" {
		msg.SentAt = v
	}
	if v, ok := record.Metadata["delivery_status"].(string); ok {
		msg.DeliveryStatus = DeliveryStatus(v)
	}
	if v, ok := record.Metadata["read_at"].(string); ok && v != "" {
		s := v
		msg.ReadAt = &s
	}
	if msg.SentAt == "" {
		msg.SentAt = record.CreatedAt.Format(time.RFC3339Nano)
	}
	return msg, nil
}

func decodeReceived(record *collectionstore.Record) (*MessageReceived, error) {
	msg := &MessageReceived{ID: record.ID}
	if v, ok := record.Metadata["sender_user_id"].(string); ok {
		msg.SenderUserID = v
	}
	if v, ok := record.Metadata["sender_email"].(string); ok {
		msg.SenderEmail = v
	}
	if v, ok := record.Metadata["body"].(string); ok {
		msg.Body = v
	}
	if v, ok := record.Metadata["received_at"].(string); ok && v != "" {
		msg.ReceivedAt = v
	}
	if v, ok := record.Metadata["read_at"].(string); ok && v != "" {
		s := v
		msg.ReadAt = &s
	}
	if msg.ReceivedAt == "" {
		msg.ReceivedAt = record.CreatedAt.Format(time.RFC3339Nano)
	}
	return msg, nil
}

func mustParseTime(value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	if parsed, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return parsed.UTC()
	}
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.UTC()
	}
	return time.Now().UTC()
}

func nullableTimeString(value *string) any {
	if value == nil || *value == "" {
		return nil
	}
	return *value
}

func parseInt(value string) int {
	n, _ := strconv.Atoi(value)
	return n
}
