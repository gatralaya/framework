// Package framework — tes konfigurasi fitur opsional.
package framework

import (
	"testing"
	"time"
)

func TestLazyFeatureDefaultsOff(t *testing.T) {
	for _, key := range []string{
		"SCHEDULER_ENABLED",
		"JOBS_ENABLED",
		"MAILER_ENABLED",
	} {
		t.Setenv(key, "")
	}

	cfg := Default()
	if cfg.SchedulerEnabled || cfg.JobsEnabled || cfg.MailerEnabled {
		t.Fatalf("fitur berat harus default OFF: %+v", cfg)
	}
	if cfg.SchedulerMaxWorkers != 1 || cfg.JobsMaxWorkers != 1 || cfg.MailerMaxWorkers != 1 {
		t.Fatalf("worker default harus 1: %+v", cfg)
	}
}

func TestFeatureConfigBounds(t *testing.T) {
	t.Setenv("SCHEDULER_POLL_INTERVAL", "1s")
	t.Setenv("SCHEDULER_MAX_WORKERS", "99")
	t.Setenv("JOBS_POLL_INTERVAL", "1s")
	t.Setenv("JOBS_MAX_WORKERS", "0")
	t.Setenv("JOBS_DEFAULT_TIMEOUT", "100ms")
	t.Setenv("MAILER_PROVIDER", "unknown")
	t.Setenv("MAILER_MAX_WORKERS", "8")

	cfg := Default()
	if cfg.SchedulerPollInterval != 15*time.Second {
		t.Fatalf("scheduler interval = %v, want 15s", cfg.SchedulerPollInterval)
	}
	if cfg.SchedulerMaxWorkers != 2 {
		t.Fatalf("scheduler workers = %d, want 2", cfg.SchedulerMaxWorkers)
	}
	if cfg.JobsPollInterval != 2*time.Second {
		t.Fatalf("jobs interval = %v, want 2s", cfg.JobsPollInterval)
	}
	if cfg.JobsMaxWorkers != 1 {
		t.Fatalf("jobs workers = %d, want 1", cfg.JobsMaxWorkers)
	}
	if cfg.JobsDefaultTimeout != time.Second {
		t.Fatalf("jobs timeout = %v, want 1s", cfg.JobsDefaultTimeout)
	}
	if cfg.MailerProvider != "log" {
		t.Fatalf("mailer provider = %q, want log", cfg.MailerProvider)
	}
	if cfg.MailerMaxWorkers != 2 {
		t.Fatalf("mailer workers = %d, want 2", cfg.MailerMaxWorkers)
	}
}

func TestJobsDefaultTimeoutIsCapped(t *testing.T) {
	t.Setenv("JOBS_DEFAULT_TIMEOUT", "2h")
	cfg := Default()
	if cfg.JobsDefaultTimeout != 60*time.Second {
		t.Fatalf("JOBS_DEFAULT_TIMEOUT = %v, want 60s", cfg.JobsDefaultTimeout)
	}
}

func TestMailerSMTPConfigDirect(t *testing.T) {
	t.Setenv("MAILER_SMTP_HOST", "smtp.gmail.com")
	t.Setenv("MAILER_SMTP_PORT", "587")
	t.Setenv("MAILER_SMTP_USER", "gatralaya@gmail.com")
	t.Setenv("MAILER_SMTP_PASS", "app-password")
	t.Setenv("MAILER_FROM", "Gatralaya <noreply@gatralaya.com>")

	cfg := Default()
	if cfg.MailerSMTPHost != "smtp.gmail.com" || cfg.MailerSMTPPort != 587 {
		t.Fatalf("SMTP host/port = %s:%d", cfg.MailerSMTPHost, cfg.MailerSMTPPort)
	}
	if cfg.MailerSMTPUser != "gatralaya@gmail.com" || cfg.MailerSMTPPass != "app-password" {
		t.Fatal("MAILER_SMTP_* harus memuat kredensial SMTP")
	}
	if cfg.MailerFrom != "Gatralaya <noreply@gatralaya.com>" {
		t.Fatalf("SMTP from = %q", cfg.MailerFrom)
	}
}
