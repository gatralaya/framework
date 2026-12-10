package collectionstore

import (
	"context"
	"errors"
	"testing"
)

func TestRetryOnBusyIsBounded(t *testing.T) {
	calls := 0
	err := retryOnBusy(context.Background(), func() error {
		calls++
		return errors.New("database is locked")
	})
	if err == nil {
		t.Fatal("kontensi yang tidak selesai harus menghasilkan error")
	}
	if calls != 12 {
		t.Fatalf("jumlah percobaan = %d, want 12", calls)
	}
}

func TestRetryOnBusyDoesNotRetryOtherErrors(t *testing.T) {
	sentinel := errors.New("error lain")
	calls := 0
	err := retryOnBusy(context.Background(), func() error {
		calls++
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("error = %v, want %v", err, sentinel)
	}
	if calls != 1 {
		t.Fatalf("jumlah percobaan = %d, want 1", calls)
	}
}

func TestRetryOnBusyHonorsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	err := retryOnBusy(ctx, func() error {
		calls++
		return errors.New("database is locked")
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
	if calls != 1 {
		t.Fatalf("jumlah percobaan = %d, want 1", calls)
	}
}
