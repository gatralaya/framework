// Package mailer — tes provider tanpa jaringan.
package mailer

import (
	"context"
	"fmt"
	"log"
	"net"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/gatralaya/framework/internal/framework/collectionstore"
	"github.com/gatralaya/framework/internal/framework/core"
	"github.com/gatralaya/framework/internal/modules/jobs"
)

func TestNoopAndLogDoNotDial(t *testing.T) {
	msg := Email{To: "user@example.com", Subject: "test"}
	if err := (noopMailer{}).Send(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	if err := (logMailer{}).Send(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
}

func TestSMTPRequiresQueueWhenJobsDisabled(t *testing.T) {
	cfg := framework.Config{
		JobsEnabled:    false,
		MailerSMTPHost: "127.0.0.1",
		MailerSMTPPort: 587,
		MailerSMTPUser: "",
		MailerSMTPPass: "",
		MailerFrom:     "noreply@example.local",
	}
	mailer := &smtpMailer{cfg: cfg}
	err := mailer.Send(context.Background(), Email{To: "user@example.com"})
	if err == nil {
		t.Fatal("SMTP sinkron harus ditolak saat jobs disabled")
	}
}

func TestSMTPRejectsHeaderInjection(t *testing.T) {
	cfg := framework.Config{
		JobsEnabled:    true,
		MailerSMTPHost: "127.0.0.1",
		MailerSMTPPort: 587,
		MailerFrom:     "noreply@example.local",
	}
	mailer := &smtpMailer{cfg: cfg}
	tests := []Email{
		{To: "user@example.com\r\nBcc: victim@example.com", Subject: "test"},
		{To: "user@example.com", Subject: "test\r\nBcc: victim@example.com"},
	}
	for _, msg := range tests {
		if err := mailer.Send(context.Background(), msg); err == nil {
			t.Fatalf("header injection diterima: %+v", msg)
		}
	}
}

func TestSMTPRejectsInvalidFromAddressBeforeDialing(t *testing.T) {
	cfg := framework.Config{
		JobsEnabled:    true,
		MailerSMTPHost: "127.0.0.1",
		MailerSMTPPort: 1,
		MailerFrom:     "Gatralaya <not-an-address>",
	}
	err := (&smtpMailer{cfg: cfg}).Send(context.Background(), Email{To: "user@example.com"})
	if err == nil || !strings.Contains(err.Error(), "MAILER_FROM") {
		t.Fatalf("invalid MAILER_FROM error = %v, want validation error", err)
	}
}

func TestMailerWaitEventuallyAcquiresToken(t *testing.T) {
	mailerLimitMu.Lock()
	mailerConfig = framework.Config{MailerRatePerMin: 600}
	mailerTokens = 0
	mailerRefill = time.Now()
	mailerLimitMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := mailerWait(ctx); err != nil {
		t.Fatalf("mailerWait: %v", err)
	}
}

func TestSMTPEnabledEnqueuesMailJob(t *testing.T) {
	cfg := framework.Config{
		Port:               "0",
		DatabaseURL:        filepath.Join(t.TempDir(), "mailer.db"),
		MailerEnabled:      true,
		MailerProvider:     "smtp",
		JobsEnabled:        true,
		JobsMaxWorkers:     1,
		JobsPollInterval:   time.Millisecond,
		JobsDefaultTimeout: time.Second,
		JobsMaxRetries:     3,
		JobsBackoff:        time.Millisecond,
		MailerMaxWorkers:   1,
		MailerRatePerMin:   30,
		MailerFrom:         "noreply@example.local",
		MailerSMTPHost:     "127.0.0.1",
		MailerSMTPPort:     587,
	}
	app, err := framework.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.DB().Close() })
	if _, err := app.DB().Exec(jobs.Migrations); err != nil {
		t.Fatal(err)
	}
	jobs.ConfigureQueue(app.DB().DB, cfg)

	m := &module{}
	if err := m.Register(app); err != nil {
		t.Fatal(err)
	}
	if err := Send(context.Background(), Email{
		To: "user@example.com", Subject: "queued", Text: "body",
	}); err != nil {
		t.Fatal(err)
	}

	result, err := collectionstore.New(app.DB().DB).Search(context.Background(), collectionstore.JobsCollection, collectionstore.SearchOptions{
		Filters: []collectionstore.Filter{{Field: "name", Op: collectionstore.OpEqual, Value: "mail.send"}},
		Limit:   100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Documents) != 1 {
		t.Fatalf("mail job count = %d, want 1", len(result.Documents))
	}
}

func TestSMTPHonorsCanceledContext(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = listener.Close() }()
	accepted := make(chan net.Conn, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr == nil {
			accepted <- conn
		}
	}()
	host, portText, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	var port int
	if _, err := fmt.Sscanf(portText, "%d", &port); err != nil {
		t.Fatal(err)
	}

	cfg := framework.Config{
		JobsEnabled: true, MailerSMTPHost: host, MailerSMTPPort: port,
		MailerFrom: "noreply@example.local", MailerSMTPTLSRequired: true,
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err = (&smtpMailer{cfg: cfg}).Send(ctx, Email{To: "user@example.com", Subject: "test"})
	if err == nil {
		t.Fatal("SMTP harus gagal saat context dibatalkan")
	}
	select {
	case conn := <-accepted:
		_ = conn.Close()
	case <-time.After(time.Second):
		t.Fatal("listener tidak menerima koneksi SMTP")
	}
}

func TestDisabledMailerCreatesNoGoroutine(t *testing.T) {
	app, err := framework.New(framework.Config{
		Port:          "0",
		DatabaseURL:   ":memory:",
		MailerEnabled: false,
		JobsEnabled:   false,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = app.DB().Close() })
	m := &module{}
	if err := m.Register(app); err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	oldWriter := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(oldWriter) })

	before := runtime.NumGoroutine()
	if err := m.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := output.String(); !strings.Contains(got, "module=mailer state=disabled reason=mailer_disabled") {
		t.Fatalf("mailer disabled log = %q, want reason=mailer_disabled", got)
	}
	time.Sleep(20 * time.Millisecond)
	if after := runtime.NumGoroutine(); after > before+1 {
		t.Fatalf("disabled mailer goroutine leak: before=%d after=%d", before, after)
	}
}
