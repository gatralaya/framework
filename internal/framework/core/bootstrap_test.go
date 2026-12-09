// Package framework — tes batas tunggu bootstrap.
package framework

import (
	"errors"
	"testing"
	"time"
)

func TestWaitForStartReturnsBeforeGraceDeadline(t *testing.T) {
	done := make(chan error, 1)
	done <- errors.New("start gagal")
	err, finished := waitForStart(done, time.Second)
	if !finished || err == nil {
		t.Fatalf("waitForStart = (%v, %v), want failed result", err, finished)
	}
}

func TestWaitForStartBoundsIgnoredContext(t *testing.T) {
	done := make(chan error)
	err, finished := waitForStart(done, 10*time.Millisecond)
	if finished || err != nil {
		t.Fatalf("waitForStart = (%v, %v), want unfinished within grace", err, finished)
	}
}
