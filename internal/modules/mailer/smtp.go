// Package mailer — implementasi SMTP lazy.
package mailer

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"strings"
	"time"
	"unicode"

	"github.com/gatralaya/framework/internal/framework/core"
)

type smtpMailer struct {
	cfg framework.Config
}

func (m *smtpMailer) Send(ctx context.Context, msg Email) error {
	if !m.cfg.JobsEnabled {
		return fmt.Errorf("SMTP harus dikirim lewat jobs queue")
	}
	if strings.TrimSpace(m.cfg.MailerSMTPHost) == "" {
		return fmt.Errorf("SMTP_HOST wajib diisi")
	}
	if hasHeaderInjection(m.cfg.MailerFrom) {
		return fmt.Errorf("MAILER_FROM mengandung karakter header tidak valid")
	}
	from, err := mail.ParseAddress(m.cfg.MailerFrom)
	if err != nil {
		return fmt.Errorf("MAILER_FROM harus berupa alamat email yang valid: %w", err)
	}
	headerFrom := m.cfg.MailerFrom
	if strings.EqualFold(m.cfg.MailerSMTPHost, "smtp.gmail.com") {
		headerFrom = (&mail.Address{Name: from.Name, Address: m.cfg.MailerSMTPUser}).String()
	}
	if hasHeaderInjection(msg.To) {
		return fmt.Errorf("alamat penerima mengandung karakter header tidak valid")
	}
	if hasHeaderInjection(msg.Subject) {
		return fmt.Errorf("subject mengandung karakter header tidak valid")
	}
	addr := net.JoinHostPort(m.cfg.MailerSMTPHost, fmt.Sprintf("%d", m.cfg.MailerSMTPPort))
	dialer := net.Dialer{Timeout: 10 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	deadline := time.Now().Add(10 * time.Second)
	if ctxDeadline, ok := ctx.Deadline(); ok && ctxDeadline.Before(deadline) {
		deadline = ctxDeadline
	}
	_ = conn.SetDeadline(deadline)
	stopCancelWatch := context.AfterFunc(ctx, func() {
		_ = conn.SetDeadline(time.Now())
	})
	defer stopCancelWatch()

	tlsConn := conn
	if m.cfg.MailerSMTPPort == 465 {
		tlsConfig := &tls.Config{
			ServerName: m.cfg.MailerSMTPHost,
			MinVersion: tls.VersionTLS12,
		}
		secure := tls.Client(conn, tlsConfig)
		if err := secure.HandshakeContext(ctx); err != nil {
			_ = conn.Close()
			return err
		}
		tlsConn = secure
	}

	client, err := smtp.NewClient(tlsConn, m.cfg.MailerSMTPHost)
	if err != nil {
		_ = conn.Close()
		return err
	}
	defer func() { _ = client.Close() }()

	if m.cfg.MailerSMTPPort != 465 {
		if ok, _ := client.Extension("STARTTLS"); ok {
			tlsConfig := &tls.Config{
				ServerName: m.cfg.MailerSMTPHost,
				MinVersion: tls.VersionTLS12,
			}
			if err := client.StartTLS(tlsConfig); err != nil {
				return err
			}
		} else if m.cfg.MailerSMTPTLSRequired {
			return fmt.Errorf("SMTP server tidak mendukung STARTTLS")
		}
	}
	if m.cfg.MailerSMTPUser != "" {
		password := strings.Map(func(r rune) rune {
			if unicode.IsSpace(r) {
				return -1
			}
			return r
		}, m.cfg.MailerSMTPPass)
		auth := smtp.PlainAuth("", m.cfg.MailerSMTPUser, password, m.cfg.MailerSMTPHost)
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	envelopeFrom := from.Address
	if strings.EqualFold(m.cfg.MailerSMTPHost, "smtp.gmail.com") {
		envelopeFrom = m.cfg.MailerSMTPUser
	}
	if err := client.Mail(envelopeFrom); err != nil {
		return err
	}
	if err := client.Rcpt(msg.To); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	boundary := "=_gatra_mime_boundary"
	contentType := "text/plain; charset=UTF-8"
	messageID := fmt.Sprintf("<%d@%s>", time.Now().UnixNano(), m.cfg.MailerSMTPHost)
	body := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: %s\r\nMIME-Version: 1.0\r\n",
		headerFrom, msg.To, msg.Subject, time.Now().UTC().Format(time.RFC1123Z), messageID)
	if strings.TrimSpace(msg.HTML) != "" {
		contentType = "multipart/alternative; boundary=\"" + boundary + "\""
		body += "Content-Type: " + contentType + "\r\n\r\n" +
			"--" + boundary + "\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + msg.Text + "\r\n" +
			"--" + boundary + "\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n" + msg.HTML + "\r\n" +
			"--" + boundary + "--\r\n"
	} else {
		body += "Content-Type: " + contentType + "\r\n\r\n" + msg.Text
	}
	if _, err := writer.Write([]byte(body)); err != nil {
		_ = writer.Close()
		return err
	}
	return writer.Close()
}

func hasHeaderInjection(value string) bool {
	return strings.ContainsAny(value, "\r\n")
}
