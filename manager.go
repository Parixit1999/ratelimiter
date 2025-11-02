package ratelimit

import (
	"context"
	"sync"
	"time"
)

type bucket struct {
	L    *Limiter
	last time.Time
}

type Manager struct {
	store sync.Map
	rate  float64
	burst int
	ttl   time.Duration
	clock Clock
}

func NewManager(rate float64, burst int, ttl time.Duration) *Manager {
	return &Manager{
		rate:  rate,
		burst: burst,
		ttl:   ttl,
		clock: realClock{},
	}
}

func (m *Manager) WithClock(c Clock) *Manager {
	m.clock = c
	return m
}

func (m *Manager) get(key string) *Limiter {
	if v, ok := m.store.Load(key); ok {
		b := v.(*bucket)
		b.last = m.clock.Now()
		return b.L
	}
	l := NewLimiter(m.rate, m.burst).WithClock(m.clock)
	b := &bucket{L: l, last: m.clock.Now()}
	actual, loaded := m.store.LoadOrStore(key, b)
	if loaded {
		return actual.(*bucket).L
	}
	return l
}

func (m *Manager) Allow(key string) bool {
	return m.get(key).Allow()
}

func (m *Manager) Wait(ctx context.Context, key string) error {
	return m.get(key).Wait(ctx)
}

func (m *Manager) Sweep() {
	now := m.clock.Now()
	m.store.Range(func(k, v any) bool {
		b := v.(*bucket)
		if now.Sub(b.last) > m.ttl {
			m.store.Delete(k)
		}
		return true
	})
}
