// Package whatsapp — model permintaan dan respons API kirim.
package whatsapp

// LocationPayload adalah payload lokasi.
type LocationPayload struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Name      string  `json:"name,omitempty"`
	Address   string  `json:"address,omitempty"`
}

// ContactPayload adalah payload kartu kontak sederhana.
type ContactPayload struct {
	DisplayName string `json:"display_name,omitempty"`
	VCard       string `json:"vcard,omitempty"`
	Phone       string `json:"phone,omitempty"`
}

// SendMessageRequest adalah body endpoint kirim WhatsApp.
type SendMessageRequest struct {
	To       string           `json:"to"`
	Type     string           `json:"type"`
	Text     string           `json:"text"`
	MediaURL string           `json:"media_url"`
	FileName string           `json:"file_name"`
	MimeType string           `json:"mime_type"`
	Location *LocationPayload `json:"location"`
	Contact  *ContactPayload  `json:"contact"`
	ReplyTo  string           `json:"reply_to"`
	DeviceID string           `json:"device_id"`
}

// SendResult adalah hasil pengiriman.
type SendResult struct {
	MessageID string `json:"message_id"`
	Status    string `json:"status"`
	To        string `json:"to"`
	Type      string `json:"type"`
}
