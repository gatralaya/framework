package auth

import (
	"path/filepath"
	"testing"
	"time"

	framework "github.com/gatralaya/framework/internal/framework/core"
)

func benchmarkRepository(b *testing.B) *Repository {
	b.Helper()
	db, err := framework.Open(filepath.Join(b.TempDir(), "bench.db"))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = db.Close() })
	repo := NewRepository(db.DB)
	if err := repo.RunMigrations(); err != nil {
		b.Fatal(err)
	}
	return repo
}

// BenchmarkOTPRequest mengukur penerbitan OTP tanpa pengiriman email.
func BenchmarkOTPRequest(b *testing.B) {
	repo := benchmarkRepository(b)
	codeHash := "bench-code-hash"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		now := time.Now().UTC()
		if _, err := repo.CreateOTP("bench@example.com", codeHash, now, now.Add(time.Minute), 0); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkOTPVerifyConsume mengukur compare-and-consume OTP.
func BenchmarkOTPVerifyConsume(b *testing.B) {
	repo := benchmarkRepository(b)
	codeHash := "bench-code-hash"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		now := time.Now().UTC()
		if _, err := repo.CreateOTP("bench@example.com", codeHash, now, now.Add(time.Minute), 0); err != nil {
			b.Fatal(err)
		}
		consumed, err := repo.ConsumeOTP("bench@example.com", codeHash, now)
		if err != nil {
			b.Fatal(err)
		}
		if !consumed {
			b.Fatal("OTP tidak terkonsumsi")
		}
	}
}
