// Package framework — tes konfigurasi fitur opsional.
package framework

import (
	"testing"
	"time"
)

func TestLazyFeatureDefaults(t *testing.T) {
	for _, key := range []string{
		"SCHEDULER_ENABLED",
		"JOBS_ENABLED",
		"MAILER_ENABLED",
	} {
		t.Setenv(key, "")
	}
	cfg := Default()
	if cfg.SchedulerEnabled || !cfg.JobsEnabled || cfg.MailerEnabled {
		t.Fatalf("scheduler/mailer harus OFF dan jobs ON untuk feed global: %+v", cfg)
	}
	if cfg.SchedulerMaxWorkers != 1 || cfg.JobsMaxWorkers != 1 || cfg.MailerMaxWorkers != 1 {
		t.Fatalf("worker default harus 1: %+v", cfg)
	}
}

func TestCapacityConfigDefaultsAndOverrides(t *testing.T) {
	for _, key := range []string{
		"CAPACITY_CPU_THRESHOLD_PERCENT",
		"CAPACITY_CPU_PERCENT",
		"CAPACITY_MEMORY_THRESHOLD_PERCENT",
		"CAPACITY_MEMORY_PERCENT",
		"CAPACITY_DISK_THRESHOLD_PERCENT",
		"CAPACITY_DISK_PERCENT",
		"CONTROL_DB_MAX_OPEN_CONNS",
		"CONTROL_DB_MAX_IDLE_CONNS",
	} {
		t.Setenv(key, "")
	}

	cfg := Default()
	if cfg.CapacityCPUThresholdPercent != 80 ||
		cfg.CapacityMemoryThresholdPercent != 80 ||
		cfg.CapacityDiskThresholdPercent != 80 {
		t.Fatalf("capacity defaults = cpu:%d memory:%d disk:%d, want 80/80/80",
			cfg.CapacityCPUThresholdPercent,
			cfg.CapacityMemoryThresholdPercent,
			cfg.CapacityDiskThresholdPercent)
	}
	if cfg.ControlDBMaxOpenConns != 8 || cfg.ControlDBMaxIdleConns != 8 {
		t.Fatalf("control pool defaults = open:%d idle:%d, want 8/8",
			cfg.ControlDBMaxOpenConns, cfg.ControlDBMaxIdleConns)
	}

	t.Setenv("CAPACITY_CPU_THRESHOLD_PERCENT", "73")
	t.Setenv("CAPACITY_MEMORY_PERCENT", "67")
	t.Setenv("CAPACITY_DISK_THRESHOLD_PERCENT", "61")
	t.Setenv("CONTROL_DB_MAX_OPEN_CONNS", "19")
	t.Setenv("CONTROL_DB_MAX_IDLE_CONNS", "7")
	cfg = Default()
	if cfg.CapacityCPUThresholdPercent != 73 ||
		cfg.CapacityMemoryThresholdPercent != 67 ||
		cfg.CapacityDiskThresholdPercent != 61 {
		t.Fatalf("capacity operator overrides not preserved: %+v", cfg)
	}
	if cfg.ControlDBMaxOpenConns != 19 || cfg.ControlDBMaxIdleConns != 7 {
		t.Fatalf("control pool operator overrides not preserved: open:%d idle:%d",
			cfg.ControlDBMaxOpenConns, cfg.ControlDBMaxIdleConns)
	}

	t.Setenv("CAPACITY_CPU_THRESHOLD_PERCENT", "101")
	t.Setenv("CAPACITY_MEMORY_THRESHOLD_PERCENT", "0")
	t.Setenv("CAPACITY_DISK_THRESHOLD_PERCENT", "invalid")
	cfg = Default()
	if cfg.CapacityCPUThresholdPercent != 100 ||
		cfg.CapacityMemoryThresholdPercent != 1 ||
		cfg.CapacityDiskThresholdPercent != 80 {
		t.Fatalf("capacity bounds/fallback validation = cpu:%d memory:%d disk:%d, want 100/1/80",
			cfg.CapacityCPUThresholdPercent,
			cfg.CapacityMemoryThresholdPercent,
			cfg.CapacityDiskThresholdPercent)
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
