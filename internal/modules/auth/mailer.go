package auth

import (
	"crypto/tls"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/gatralaya/framework/internal/framework/core"
)

var sendOTPEmail = sendOTPEmailSMTP

func smtpConfigured() bool {
	return strings.EqualFold(os.Getenv("MAILER_ENABLED"), "true") &&
		os.Getenv("MAILER_PROVIDER") == "smtp" &&
		os.Getenv("MAILER_SMTP_HOST") != "" &&
		os.Getenv("MAILER_SMTP_USER") != "" &&
		os.Getenv("MAILER_SMTP_PASS") != ""
}

func normalizeSMTPPassword(password string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, password)
}

func developmentOTPEnabled() bool {
	return os.Getenv("GATRA_DEV") == "1"
}

func sendOTPEmailSMTP(to, code, lang string) error {
	if !smtpConfigured() {
		if !developmentOTPEnabled() {
			return errors.New("SMTP email belum dikonfigurasi")
		}
		return nil
	}

	host := os.Getenv("MAILER_SMTP_HOST")
	port, err := strconv.Atoi(os.Getenv("MAILER_SMTP_PORT"))
	if err != nil || port < 1 || port > 65535 {
		port = 587
	}
	smtpUser := os.Getenv("MAILER_SMTP_USER")
	from := strings.TrimSpace(os.Getenv("MAILER_FROM"))
	if from == "" || strings.HasSuffix(from, "@example.local") {
		from = smtpUser
	}
	fromAddress, err := mail.ParseAddress(from)
	if err != nil {
		return fmt.Errorf("alamat pengirim SMTP tidak valid: %w", err)
	}
	if strings.EqualFold(host, "smtp.gmail.com") {
		fromAddress = &mail.Address{Name: fromAddress.Name, Address: smtpUser}
	}

	var conn net.Conn
	if port == 465 {
		dialer := &net.Dialer{Timeout: 10 * time.Second}
		conn, err = tls.DialWithDialer(dialer, "tcp", net.JoinHostPort(host, strconv.Itoa(port)), &tls.Config{
			ServerName: host,
			MinVersion: tls.VersionTLS12,
		})
	} else {
		conn, err = net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), 10*time.Second)
	}
	if err != nil {
		return fmt.Errorf("hubungkan ke SMTP: %w", err)
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		return fmt.Errorf("atur batas waktu SMTP: %w", err)
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("buat klien SMTP: %w", err)
	}
	defer func() { _ = client.Close() }()

	if port != 465 {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
				return fmt.Errorf("mulai TLS SMTP: %w", err)
			}
		} else if !strings.EqualFold(os.Getenv("MAILER_SMTP_TLS_REQUIRED"), "false") {
			return errors.New("server SMTP tidak mendukung STARTTLS")
		}
	}
	password := normalizeSMTPPassword(os.Getenv("MAILER_SMTP_PASS"))
	if password == "" {
		return errors.New("SMTP password wajib diisi")
	}
	if err := client.Auth(smtp.PlainAuth("", smtpUser, password, host)); err != nil {
		return fmt.Errorf("autentikasi SMTP: %w", err)
	}
	envelopeFrom := fromAddress.Address
	if strings.EqualFold(host, "smtp.gmail.com") {
		envelopeFrom = smtpUser
	}
	if err := client.Mail(envelopeFrom); err != nil {
		return fmt.Errorf("alamat pengirim SMTP ditolak: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("alamat penerima SMTP ditolak: %w", err)
	}
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("mulai data email SMTP: %w", err)
	}
	if _, err := writer.Write([]byte(buildOTPMessage(fromAddress.String(), to, code, lang))); err != nil {
		_ = writer.Close()
		return fmt.Errorf("kirim isi email SMTP: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("selesaikan email SMTP: %w", err)
	}
	if err := client.Quit(); err != nil {
		return fmt.Errorf("tutup koneksi SMTP: %w", err)
	}
	return nil
}

func buildOTPMessage(from, to, code, lang string) string {
	body := strings.ReplaceAll(framework.T(lang, "auth.otp.email_body"), "{code}", code)
	return "From: " + from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + mime.QEncoding.Encode("UTF-8", framework.T(lang, "auth.otp.email_subject")) + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"Content-Transfer-Encoding: 8bit\r\n" +
		"\r\n" + body + "\r\n"
}
