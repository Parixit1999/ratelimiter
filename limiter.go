package ratelimit

import (
	"context"
	"sync"
	"time"
)

type Clock interface {
	Now() time.Time
	Sleep(d time.Duration)
}

type realClock struct{}

func (realClock) Now() time.Time        { return time.Now() }
func (realClock) Sleep(d time.Duration) { time.Sleep(d) }

type Limiter struct {
	mu     sync.Mutex
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
	clock  Clock
}

func NewLimiter(rate float64, burst int) *Limiter {
	if rate <= 0 {
		panic("ratelimit: rate must be > 0")
	}
	if burst < 1 {
		panic("ratelimit: burst must be >= 1")
	}
	rc := realClock{}
	return &Limiter{
		rate:   rate,
		burst:  float64(burst),
		tokens: float64(burst),
		last:   rc.Now(),
		clock:  rc,
	}
}

func (l *Limiter) WithClock(c Clock) *Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.clock = c
	l.last = c.Now()
	return l
}

func (l *Limiter) refillLocked(now time.Time) {
	elapsed := now.Sub(l.last).Seconds()
	if elapsed <= 0 {
		return
	}
	l.tokens += elapsed * l.rate
	if l.tokens > l.burst {
		l.tokens = l.burst
	}
	l.last = now
}

func (l *Limiter) Allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refillLocked(l.clock.Now())
	if l.tokens >= 1 {
		l.tokens -= 1
		return true
	}
	return false
}

func (l *Limiter) Reserve() time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.refillLocked(l.clock.Now())
	if l.tokens >= 1 {
		return 0
	}
	need := 1 - l.tokens
	seconds := need / l.rate
	if seconds < 0 {
		seconds = 0
	}
	return time.Duration(seconds * float64(time.Second))
}

func (l *Limiter) Wait(ctx context.Context) error {
	for {
		delay := l.Reserve()
		if delay <= 0 {
			l.mu.Lock()
			l.refillLocked(l.clock.Now())
			if l.tokens >= 1 {
				l.tokens -= 1
				l.mu.Unlock()
				return nil
			}
			l.mu.Unlock()
			continue
		}
		const maxChunk = 50 * time.Millisecond
		for remaining := delay; remaining > 0; {
			chunk := remaining
			if chunk > maxChunk {
				chunk = maxChunk
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
				l.mu.Lock()
				c := l.clock
				l.mu.Unlock()
				c.Sleep(chunk)
				remaining -= chunk
			}
		}
	}
}
