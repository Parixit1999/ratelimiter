package ratelimit

import (
	"context"
	"testing"
	"time"
)

type fakeClock struct{ now time.Time }

func newFakeClock(t0 time.Time) *fakeClock { return &fakeClock{now: t0} }
func (f *fakeClock) Now() time.Time        { return f.now }
func (f *fakeClock) Sleep(d time.Duration) { f.now = f.now.Add(d) }

func TestLimiter_BurstAndRefill(t *testing.T) {
	fc := newFakeClock(time.Unix(1_700_000_000, 0))
	l := NewLimiter(5, 3).WithClock(fc)
	for i := 0; i < 3; i++ {
		if !l.Allow() {
			t.Fatalf("expected allow %d to be true", i+1)
		}
	}
	if l.Allow() {
		t.Fatal("expected 4th allow to be false")
	}
	fc.Sleep(200 * time.Millisecond)
	if !l.Allow() {
		t.Fatal("expected allow after 200ms")
	}
}

func TestLimiter_ContextCancel(t *testing.T) {
	fc := newFakeClock(time.Unix(1_700_000_200, 0))
	l := NewLimiter(1, 1).WithClock(fc)
	if !l.Allow() {
		t.Fatal("expected initial token")
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- l.Wait(ctx) }()
	fc.Sleep(300 * time.Millisecond)
	cancel()
	if err := <-done; err == nil {
		t.Fatal("expected context cancellation error")
	}
}
