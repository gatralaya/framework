// Package messages menyediakan pengiriman pesan antar pengguna.
package messages

import "time"

// DeliveryStatus adalah status pengiriman pesan.
type DeliveryStatus string

const (
	DeliveryStatusPending   DeliveryStatus = "pending"
	DeliveryStatusDelivered DeliveryStatus = "delivered"
	DeliveryStatusFailed    DeliveryStatus = "failed"
)

// MessageSent adalah pesan yang tersimpan di database pengirim.
type MessageSent struct {
	ID              string         `json:"id"`
	RecipientUserID string         `json:"recipient_user_id"`
	RecipientEmail  string         `json:"recipient_email,omitempty"`
	Body            string         `json:"body"`
	SentAt          string         `json:"sent_at"`
	DeliveryStatus  DeliveryStatus `json:"delivery_status"`
	ReadAt          *string        `json:"read_at,omitempty"`
}

// MessageReceived adalah pesan yang tersimpan di database penerima.
type MessageReceived struct {
	ID           string  `json:"id"`
	SenderUserID string  `json:"sender_user_id"`
	SenderEmail  string  `json:"sender_email,omitempty"`
	Body         string  `json:"body"`
	ReceivedAt   string  `json:"received_at"`
	ReadAt       *string `json:"read_at,omitempty"`
}

// SendMessageRequest adalah body pengiriman pesan.
type SendMessageRequest struct {
	Recipient string `json:"recipient"`
	Body      string `json:"body"`
}

// MarkReadRequest adalah body penandaan pesan telah dibaca.
type MarkReadRequest struct {
	ReadAt string `json:"read_at,omitempty"`
}

// MessageSentResponse membungkus satu pesan terkirim.
type MessageSentResponse struct {
	Message MessageSent `json:"message"`
}

// MessageReceivedResponse membungkus satu pesan diterima.
type MessageReceivedResponse struct {
	Message MessageReceived `json:"message"`
}

// SentListResponse membungkus daftar pesan terkirim.
type SentListResponse struct {
	Messages   []MessageSent `json:"messages"`
	NextCursor string        `json:"next_cursor,omitempty"`
}

// ReceivedListResponse membungkus daftar pesan diterima.
type ReceivedListResponse struct {
	Messages   []MessageReceived `json:"messages"`
	NextCursor string            `json:"next_cursor,omitempty"`
}

// nowUTC mengembalikan waktu saat ini dalam RFC3339.
func nowUTC() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}
