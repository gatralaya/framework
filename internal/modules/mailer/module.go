// Package mailer menyediakan provider email lazy dengan SMTP, log, dan noop.
package mailer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/jobs"
)

// Email adalah pesan email yang dapat dikirim lewat provider.
type Email struct {
	To      string `json:"to"`
	Subject string `json:"subject"`
	Text    string `json:"text"`
	HTML    string `json:"html"`
}

// Mailer mengirim pesan email.
type Mailer interface {
	Send(context.Context, Email) error
}

var current Mailer
var mailerConfig framework.Config
var mailerSemaphore chan struct{}
var mailerLimitMu sync.Mutex
var mailerTokens float64
var mailerRefill time.Time

type module struct {
	app *framework.App
}

func init() {
	framework.RegisterModuleInstance(&module{})
}

// Name mengembalikan nama modul.
func (m *module) Name() string { return "mailer" }

// Register memilih provider tanpa membuka koneksi atau membuat worker.
func (m *module) Register(app *framework.App) error {
	m.app = app
	cfg := app.Config()
	mailerConfig = cfg
	if !cfg.MailerEnabled {
		current = noopMailer{}
		return nil
	}
	switch cfg.MailerProvider {
	case "smtp":
		current = &smtpMailer{cfg: cfg}
	case "log":
		current = logMailer{}
	default:
		current = noopMailer{}
	}
	if cfg.JobsEnabled {
		jobs.RegisterHandler("mail.send", func(ctx context.Context, payload []byte) error {
			var msg Email
			if err := json.Unmarshal(payload, &msg); err != nil {
				return err
			}
			if err := mailerWait(ctx); err != nil {
				return fmt.Errorf("%w: %v", jobs.ErrRetryLater, err)
			}
			select {
			case mailerSemaphore <- struct{}{}:
				defer func() { <-mailerSemaphore }()
			case <-ctx.Done():
				return fmt.Errorf("%w: %v", jobs.ErrRetryLater, ctx.Err())
			}
			return current.Send(ctx, msg)
		})
	}
	mailerSemaphore = make(chan struct{}, cfg.MailerMaxWorkers)
	mailerTokens = float64(cfg.MailerRatePerMin)
	mailerRefill = time.Now()
	return nil
}

// Start menandai status tanpa membuat goroutine atau koneksi.
func (m *module) Start(_ context.Context) error {
	cfg := m.app.Config()
	if !cfg.MailerEnabled {
		framework.SetModuleStateWithReason("mailer", framework.StateDisabled, nil, "mailer_disabled")
		return nil
	}
	framework.SetModuleState("mailer", framework.StateStarted, nil)
	return nil
}

// Stop bersifat no-op karena provider tidak memiliki resource lintas request.
func (m *module) Stop(context.Context) error { return nil }

// Health memeriksa provider terpilih.
func (m *module) Health(context.Context) error {
	if current == nil {
		return errors.New("mailer belum dikonfigurasi")
	}
	return nil
}

// Send mengirim lewat queue bila jobs aktif; mode non-smtp tetap sinkron aman.
func Send(ctx context.Context, msg Email) error {
	if m := current; m != nil {
		if _, ok := m.(noopMailer); ok {
			return m.Send(ctx, msg)
		}
		if _, ok := m.(logMailer); ok {
			return m.Send(ctx, msg)
		}
	}
	if mailerConfig.MailerEnabled && mailerConfig.JobsEnabled {
		payload, err := json.Marshal(msg)
		if err != nil {
			return err
		}
		_, err = jobs.Enqueue(ctx, jobs.EnqueueRequest{Name: "mail.send", Payload: payload})
		return err
	}
	if current == nil {
		return errors.New("mailer belum dikonfigurasi")
	}
	return current.Send(ctx, msg)
}

type noopMailer struct{}

func (noopMailer) Send(context.Context, Email) error { return nil }

type logMailer struct{}

func (logMailer) Send(_ context.Context, msg Email) error {
	log.Printf("mail.log subject=%q", msg.Subject)
	return nil
}

func mailerAcquire() bool {
	mailerLimitMu.Lock()
	defer mailerLimitMu.Unlock()
	now := time.Now()
	rate := mailerConfig.MailerRatePerMin
	if rate < 1 {
		rate = 30
	}
	elapsed := now.Sub(mailerRefill)
	if elapsed >= time.Minute {
		mailerTokens = float64(rate)
		mailerRefill = now
	} else {
		mailerTokens += float64(rate) * elapsed.Seconds() / 60
		if mailerTokens > float64(rate) {
			mailerTokens = float64(rate)
		}
		mailerRefill = now
	}
	if mailerTokens < 1 {
		return false
	}
	mailerTokens--
	return true
}

func mailerWait(ctx context.Context) error {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		if mailerAcquire() {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
