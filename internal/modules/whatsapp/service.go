package whatsapp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/skip2/go-qrcode"
	"go.mau.fi/whatsmeow"
	waE2E "go.mau.fi/whatsmeow/proto/waE2E"
	"go.mau.fi/whatsmeow/store/sqlstore"
	"go.mau.fi/whatsmeow/types"
	"go.mau.fi/whatsmeow/types/events"
	waLog "go.mau.fi/whatsmeow/util/log"
	"google.golang.org/protobuf/proto"
	_ "modernc.org/sqlite"
)

const (
	otpTTL           = 5 * time.Minute
	retentionPeriod  = 24 * time.Hour
	cleanupInterval  = 1 * time.Hour
	maxOTPAttempts   = 5
	maxOTPSendsPhone = 5
	maxOTPSendsIP    = 20
)

type Service struct {
	dbPath    string
	db        *sql.DB
	container *sqlstore.Container
	client    *whatsmeow.Client

	mu        sync.Mutex
	qrCode    string
	qrPNG     string
	qrReady   bool
	paired    bool
	connected bool
	lastSeen  time.Time

	sendMu sync.Mutex

	rateMu      sync.Mutex
	phoneRates  map[string]rateBucket
	sourceRates map[string]rateBucket
}

type rateBucket struct {
	count int
	reset time.Time
}

func NewService(dbPath string) (*Service, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
		return nil, err
	}
	dsn := "file:" + dbPath + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)"
	container, err := sqlstore.New(context.Background(), "sqlite", dsn, nil)
	if err != nil {
		return nil, fmt.Errorf("open whatsmeow store: %w", err)
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		_ = container.Close()
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	s := &Service{
		dbPath:      dbPath,
		db:          db,
		container:   container,
		phoneRates:  make(map[string]rateBucket),
		sourceRates: make(map[string]rateBucket),
	}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		_ = container.Close()
		return nil, err
	}

	device, err := container.GetFirstDevice(context.Background())
	if err != nil {
		_ = db.Close()
		_ = container.Close()
		return nil, fmt.Errorf("get device: %w", err)
	}
	client := whatsmeow.NewClient(device, waLog.Noop)
	client.AddEventHandler(s.eventHandler)
	s.client = client

	if device.ID == nil {
		s.startQRLoop()
	} else {
		s.paired = true
		go s.connect()
	}
	return s, nil
}

func (s *Service) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS otp_requests (
			id TEXT PRIMARY KEY,
			phone TEXT NOT NULL,
			code_hash TEXT NOT NULL,
			created_at TEXT NOT NULL,
			expires_at TEXT NOT NULL,
			used_at TEXT,
			attempts INTEGER NOT NULL DEFAULT 0
		);`,
		`CREATE INDEX IF NOT EXISTS idx_otp_requests_phone ON otp_requests(phone);`,
		`CREATE TABLE IF NOT EXISTS message_log (
			id TEXT PRIMARY KEY,
			direction TEXT NOT NULL,
			phone TEXT NOT NULL,
			body TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_message_log_created ON message_log(created_at);`,
		`CREATE TABLE IF NOT EXISTS phone_users (
			phone TEXT PRIMARY KEY,
			user_id TEXT NOT NULL
		);`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("migrate whatsapp: %w", err)
		}
	}
	return nil
}

func (s *Service) startQRLoop() {
	if s.client != nil && s.client.IsConnected() {
		s.client.Disconnect()
		time.Sleep(500 * time.Millisecond)
	}
	qrChan, err := s.client.GetQRChannel(context.Background())
	if err != nil {
		log.Printf("whatsapp qr channel: %v", err)
		return
	}
	go func() {
		for item := range qrChan {
			if item.Event == whatsmeow.QRChannelEventCode {
				s.mu.Lock()
				s.qrCode = item.Code
				png, err := qrcode.Encode(item.Code, qrcode.Medium, 256)
				if err == nil {
					s.qrPNG = base64.StdEncoding.EncodeToString(png)
					s.qrReady = true
				}
				s.mu.Unlock()
			} else if item == whatsmeow.QRChannelSuccess {
				s.mu.Lock()
				s.paired = true
				s.qrReady = false
				s.qrCode = ""
				s.qrPNG = ""
				s.mu.Unlock()
			}
		}
	}()
	go s.connect()
}

func (s *Service) connect() {
	s.mu.Lock()
	s.lastSeen = time.Now().UTC()
	s.mu.Unlock()
	if err := s.client.Connect(); err != nil {
		log.Printf("whatsapp connect: %v", err)
	}
}

func (s *Service) eventHandler(evt any) {
	switch v := evt.(type) {
	case *events.Connected:
		s.mu.Lock()
		s.connected = true
		s.lastSeen = time.Now().UTC()
		s.mu.Unlock()
	case *events.Disconnected:
		s.mu.Lock()
		s.connected = false
		s.lastSeen = time.Now().UTC()
		s.mu.Unlock()
	case *events.LoggedOut:
		s.mu.Lock()
		s.connected = false
		s.paired = false
		s.qrReady = false
		s.qrCode = ""
		s.qrPNG = ""
		s.lastSeen = time.Now().UTC()
		s.mu.Unlock()
		if s.client != nil {
			s.client.Disconnect()
		}
		go s.startQRLoop()
	case *events.Message:
		if v.Info.IsFromMe {
			return
		}
		text := ""
		if v.Message != nil {
			text = v.Message.GetConversation()
			if text == "" && v.Message.GetExtendedTextMessage() != nil {
				text = v.Message.GetExtendedTextMessage().GetText()
			}
		}
		phone := v.Info.Sender.User
		s.logMessage("in", phone, text)
		reply := s.handleCommand(phone, text)
		if reply != "" {
			s.sendText(phone, reply)
		}
	}
}

func (s *Service) handleCommand(phone, text string) string {
	text = strings.TrimSpace(strings.ToLower(text))
	switch text {
	case "help":
		return "Perintah: help, status, ping"
	case "status":
		s.mu.Lock()
		connected := s.connected
		s.mu.Unlock()
		if connected {
			return "Status: terhubung"
		}
		return "Status: tidak terhubung"
	case "ping":
		return "pong"
	default:
		return "Perintah tidak dikenal. Ketik help."
	}
}

func (s *Service) sendText(phone, text string) {
	jid := types.NewJID(phone, types.DefaultUserServer)
	msg := &waE2E.Message{Conversation: proto.String(text)}
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	if _, err := s.client.SendMessage(context.Background(), jid, msg); err != nil {
		log.Printf("whatsapp send: %v", err)
		return
	}
	s.logMessage("out", phone, text)
}

func (s *Service) SendOTP(ctx context.Context, phone, code string) error {
	phone = normalizePhone(phone)
	if phone == "" {
		return fmt.Errorf("invalid phone")
	}
	if s.client == nil {
		return fmt.Errorf("whatsapp belum terhubung")
	}
	msg := "Kode OTP Anda: " + code + ". Berlaku 5 menit."
	s.sendMu.Lock()
	jid := types.NewJID(phone, types.DefaultUserServer)
	wmsg := &waE2E.Message{Conversation: proto.String(msg)}
	_, err := s.client.SendMessage(ctx, jid, wmsg)
	s.sendMu.Unlock()
	if err != nil {
		return err
	}
	s.logMessage("out", phone, "OTP sent")
	return nil
}

func (s *Service) CreateOTP(phone string) (string, error) {
	phone = normalizePhone(phone)
	if phone == "" {
		return "", fmt.Errorf("invalid phone")
	}
	code := randomDigits(6)
	hash := hashOTP(code)
	id := newID()
	now := time.Now().UTC()
	_, err := s.db.Exec(
		`INSERT INTO otp_requests (id, phone, code_hash, created_at, expires_at, attempts) VALUES (?, ?, ?, ?, ?, 0)`,
		id, phone, hash, now.Format(time.RFC3339), now.Add(otpTTL).Format(time.RFC3339),
	)
	if err != nil {
		return "", err
	}
	return code, nil
}

func (s *Service) VerifyOTP(phone, code string) bool {
	phone = normalizePhone(phone)
	code = strings.TrimSpace(code)
	if phone == "" || code == "" {
		return false
	}
	row := s.db.QueryRow(
		`SELECT id, code_hash, expires_at, used_at, attempts FROM otp_requests WHERE phone = ? ORDER BY created_at DESC LIMIT 1`,
		phone,
	)
	var id, hash, expires, used sql.NullString
	var attempts int
	if err := row.Scan(&id, &hash, &expires, &used, &attempts); err != nil {
		return false
	}
	if used.Valid && used.String != "" {
		return false
	}
	if attempts >= maxOTPAttempts {
		return false
	}
	exp, err := time.Parse(time.RFC3339, expires.String)
	if err != nil || time.Now().UTC().After(exp) {
		return false
	}
	if hashOTP(code) != hash.String {
		_, _ = s.db.Exec(`UPDATE otp_requests SET attempts = attempts + 1 WHERE id = ?`, id.String)
		return false
	}
	_, _ = s.db.Exec(`UPDATE otp_requests SET used_at = ? WHERE id = ?`, time.Now().UTC().Format(time.RFC3339), id.String)
	return true
}

func (s *Service) Logout() {
	if s.client != nil {
		_ = s.client.Logout(context.Background())
		s.client.Disconnect()
	}
	s.mu.Lock()
	s.connected = false
	s.paired = false
	s.qrReady = false
	s.qrCode = ""
	s.qrPNG = ""
	s.lastSeen = time.Now().UTC()
	s.mu.Unlock()
	go s.startQRLoop()
}

func (s *Service) Status() map[string]any {
	s.mu.Lock()
	connected := s.connected
	paired := s.paired
	qrReady := s.qrReady
	lastSeen := s.lastSeen
	s.mu.Unlock()

	if s.client != nil {
		connected = s.client.IsConnected() && s.client.IsLoggedIn()
		paired = s.client.Store != nil && s.client.Store.ID != nil && s.client.IsLoggedIn()
	}
	return map[string]any{
		"connected": connected,
		"paired":    paired,
		"qr_ready":  qrReady,
		"last_seen": lastSeen.Format(time.RFC3339),
	}
}

func (s *Service) QRCodePNG() (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.qrReady {
		return "", false
	}
	return s.qrPNG, true
}

func (s *Service) LinkPhone(phone, userID string) {
	phone = normalizePhone(phone)
	if phone == "" {
		return
	}
	_, _ = s.db.Exec(`INSERT INTO phone_users (phone, user_id) VALUES (?, ?) ON CONFLICT(phone) DO UPDATE SET user_id=excluded.user_id`, phone, userID)
}

func (s *Service) UserForPhone(phone string) (string, bool) {
	phone = normalizePhone(phone)
	var userID string
	err := s.db.QueryRow(`SELECT user_id FROM phone_users WHERE phone = ?`, phone).Scan(&userID)
	if err != nil {
		return "", false
	}
	return userID, true
}

func (s *Service) logMessage(direction, phone, body string) {
	id := newID()
	_, _ = s.db.Exec(
		`INSERT INTO message_log (id, direction, phone, body, created_at) VALUES (?, ?, ?, ?, ?)`,
		id, direction, normalizePhone(phone), body, time.Now().UTC().Format(time.RFC3339),
	)
}

func (s *Service) RunCleanup() {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for range ticker.C {
		cutoff := time.Now().UTC().Add(-retentionPeriod).Format(time.RFC3339)
		_, _ = s.db.Exec(`DELETE FROM message_log WHERE created_at < ?`, cutoff)
		_, _ = s.db.Exec(`DELETE FROM otp_requests WHERE expires_at < ?`, cutoff)
	}
}

func (s *Service) AllowRateLimit(phone, source string) bool {
	now := time.Now().UTC()
	s.rateMu.Lock()
	defer s.rateMu.Unlock()

	phone = normalizePhone(phone)
	if phone != "" {
		b := s.phoneRates[phone]
		if now.After(b.reset) {
			b = rateBucket{reset: now.Add(time.Hour)}
		}
		if b.count >= maxOTPSendsPhone {
			return false
		}
		b.count++
		s.phoneRates[phone] = b
	}
	if source != "" {
		b := s.sourceRates[source]
		if now.After(b.reset) {
			b = rateBucket{reset: now.Add(time.Hour)}
		}
		if b.count >= maxOTPSendsIP {
			return false
		}
		b.count++
		s.sourceRates[source] = b
	}
	return true
}

func NormalizePhone(phone string) string {
	return normalizePhone(phone)
}

func normalizePhone(phone string) string {
	phone = strings.TrimSpace(phone)
	phone = strings.TrimPrefix(phone, "+")
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	if phone == "" {
		return ""
	}
	if strings.HasPrefix(phone, "0") {
		phone = "62" + phone[1:]
	}
	return phone
}

func randomDigits(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	out := make([]byte, n)
	for i := range out {
		out[i] = byte('0' + (b[i] % 10))
	}
	return string(out)
}

func hashOTP(code string) string {
	h := sha256.Sum256([]byte(code))
	return hex.EncodeToString(h[:])
}

func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
