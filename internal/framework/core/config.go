package framework

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Config menyimpan pengaturan runtime aplikasi.
type Config struct {
	Port            string
	Env             string
	DatabaseURL     string
	SessionSecret   string
	BaseURL         string
	UserDatabaseDir string
	Debug           bool
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration

	CapacityCPUThresholdPercent    int
	CapacityMemoryThresholdPercent int
	CapacityDiskThresholdPercent   int
	ControlDBMaxOpenConns          int
	ControlDBMaxIdleConns          int

	SchedulerEnabled      bool
	SchedulerPollInterval time.Duration
	SchedulerMaxWorkers   int

	JobsEnabled        bool
	JobsMaxWorkers     int
	JobsPollInterval   time.Duration
	JobsDefaultTimeout time.Duration
	JobsMaxRetries     int
	JobsBackoff        time.Duration

	MailerEnabled         bool
	MailerProvider        string
	MailerFrom            string
	MailerSMTPHost        string
	MailerSMTPPort        int
	MailerSMTPUser        string
	MailerSMTPPass        string
	MailerSMTPTLSRequired bool
	MailerMaxWorkers      int
	MailerRatePerMin      int
}

// Default mengembalikan konfigurasi dengan nilai default.
func Default() Config {
	loadDotEnv(".env")
	cfg := Config{
		Port:            env("PORT", "3000"),
		Env:             env("APP_ENV", "development"),
		DatabaseURL:     env("DATABASE_URL", "data/app.db"),
		SessionSecret:   env("SESSION_SECRET", "change-me-in-production"),
		BaseURL:         env("BASE_URL", "http://localhost:3000"),
		UserDatabaseDir: env("USER_DATABASE_DIR", ""),
		Debug:           env("APP_ENV", "") == "development",
		ReadTimeout:     durationEnv("READ_TIMEOUT", "5s"),
		WriteTimeout:    durationEnv("WRITE_TIMEOUT", "10s"),
		IdleTimeout:     durationEnv("IDLE_TIMEOUT", "30s"),

		CapacityCPUThresholdPercent:    capacityPercentEnv("CAPACITY_CPU_THRESHOLD_PERCENT", "CAPACITY_CPU_PERCENT", 80),
		CapacityMemoryThresholdPercent: capacityPercentEnv("CAPACITY_MEMORY_THRESHOLD_PERCENT", "CAPACITY_MEMORY_PERCENT", 80),
		CapacityDiskThresholdPercent:   capacityPercentEnv("CAPACITY_DISK_THRESHOLD_PERCENT", "CAPACITY_DISK_PERCENT", 80),
		ControlDBMaxOpenConns:          boundedIntEnv("CONTROL_DB_MAX_OPEN_CONNS", 8, 1, 64),
		ControlDBMaxIdleConns:          boundedIntEnv("CONTROL_DB_MAX_IDLE_CONNS", 8, 1, 64),

		SchedulerEnabled:      BoolEnv("SCHEDULER_ENABLED", false),
		SchedulerPollInterval: durationMinEnv("SCHEDULER_POLL_INTERVAL", "30s", 15*time.Second),
		SchedulerMaxWorkers:   boundedIntEnv("SCHEDULER_MAX_WORKERS", 1, 1, 2),

		JobsEnabled:        BoolEnv("JOBS_ENABLED", false),
		JobsMaxWorkers:     boundedIntEnv("JOBS_MAX_WORKERS", 1, 1, 2),
		JobsPollInterval:   durationMinEnv("JOBS_POLL_INTERVAL", "5s", 2*time.Second),
		JobsDefaultTimeout: durationRangeEnv("JOBS_DEFAULT_TIMEOUT", "30s", time.Second, 60*time.Second),
		JobsMaxRetries:     boundedIntEnv("JOBS_MAX_RETRIES", 3, 0, 10),
		JobsBackoff:        durationMinEnv("JOBS_BACKOFF", "5s", time.Second),

		MailerEnabled:         BoolEnv("MAILER_ENABLED", false),
		MailerProvider:        env("MAILER_PROVIDER", "log"),
		MailerFrom:            env("MAILER_FROM", "noreply@example.local"),
		MailerSMTPHost:        env("MAILER_SMTP_HOST", ""),
		MailerSMTPPort:        boundedIntEnv("MAILER_SMTP_PORT", 587, 1, 65535),
		MailerSMTPUser:        env("MAILER_SMTP_USER", ""),
		MailerSMTPPass:        env("MAILER_SMTP_PASS", ""),
		MailerSMTPTLSRequired: BoolEnv("MAILER_SMTP_TLS_REQUIRED", true),
		MailerMaxWorkers:      boundedIntEnv("MAILER_MAX_WORKERS", 1, 1, 2),
		MailerRatePerMin:      boundedIntEnv("MAILER_RATE_PER_MIN", 30, 1, 1000),
	}
	if cfg.MailerProvider != "log" && cfg.MailerProvider != "smtp" {
		cfg.MailerProvider = "log"
	}
	return cfg
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func loadDotEnv(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		if key != "" {
			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, value)
			}
		}
	}
}

func durationEnv(key, def string) time.Duration {
	v := env(key, def)
	d, err := time.ParseDuration(v)
	if err != nil {
		d, _ = time.ParseDuration(def)
	}
	return d
}

func durationMinEnv(key, def string, min time.Duration) time.Duration {
	d := durationEnv(key, def)
	if d < min {
		return min
	}
	return d
}

func durationRangeEnv(key, def string, min, max time.Duration) time.Duration {
	d := durationEnv(key, def)
	if d < min {
		return min
	}
	if d > max {
		return max
	}
	return d
}

func intEnv(key string, def, min, max int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}

func boundedIntEnv(key string, def, min, max int) int {
	return intEnv(key, def, min, max)
}

func capacityPercentEnv(primary, alias string, def int) int {
	if v := os.Getenv(primary); v != "" {
		return boundedIntFromString(v, def)
	}
	if v := os.Getenv(alias); v != "" {
		return boundedIntFromString(v, def)
	}
	return def
}

func boundedIntFromString(v string, def int) int {
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	if n < 1 {
		return 1
	}
	if n > 100 {
		return 100
	}
	return n
}

// BoolEnv membaca boolean dari env.
func BoolEnv(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}
