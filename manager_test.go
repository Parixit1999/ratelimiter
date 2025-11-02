package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestManager_PerKeyIsolation(t *testing.T) {
	fc := newFakeClock(time.Unix(1_700_000_300, 0))
	m := NewManager(2, 1, 2*time.Second).WithClock(fc)
	if !m.Allow("A") || !m.Allow("B") {
		t.Fatal("expected initial tokens per key")
	}
	fc.Sleep(500 * time.Millisecond)
	if !m.Allow("A") || !m.Allow("B") {
		t.Fatal("expected refills per key")
	}
}

func TestManager_SweepTTL(t *testing.T) {
	fc := newFakeClock(time.Unix(1_700_000_400, 0))
	m := NewManager(1, 1, 2*time.Second).WithClock(fc)
	_ = m.Allow("X")
	fc.Sleep(3 * time.Second)
	m.Sweep()
	_ = m.Allow("X")
}

func TestManager_WaitCtxCancel(t *testing.T) {
	fc := newFakeClock(time.Unix(1_700_000_500, 0))
	m := NewManager(1, 1, 10*time.Second).WithClock(fc)
	_ = m.Allow("Y")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- m.Wait(ctx, "Y") }()
	fc.Sleep(300 * time.Millisecond)
	cancel()
	if err := <-done; err == nil {
		t.Fatal("expected cancellation")
	}
}
