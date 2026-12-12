package sync

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

const (
	sleepTime = time.Millisecond
)

type MutexWait struct {
	mu     sync.Mutex
	locked atomic.Bool
}

func (m *MutexWait) TryLock() bool {
	if m.mu.TryLock() {
		m.locked.Store(true)
		return true
	}
	return false
}

func (m *MutexWait) IsLocked() bool {
	return m.locked.Load()
}

func (m *MutexWait) LockInfinite() {
	m.mu.Lock()
	m.locked.Store(true)
}

func (m *MutexWait) Lock(timeout time.Duration) bool {
	// Fast path: avoid allocating a timer and a ticker when uncontended.
	if m.TryLock() {
		return true
	}

	if timeout <= 0 {
		return false
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	ticker := time.NewTicker(sleepTime)
	defer ticker.Stop()

	for {
		select {
		case <-timer.C:
			return false
		case <-ticker.C:
		}

		if m.TryLock() {
			return true
		}
	}
}

func (m *MutexWait) LockContext(ctx context.Context) bool {
	// Fast path: avoid allocating a ticker when uncontended.
	if m.TryLock() {
		return true
	}

	ticker := time.NewTicker(sleepTime)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}

		if m.TryLock() {
			return true
		}
	}
}

// Unlock releases the mutex.
//
// As with sync.Mutex, it is a programming error to call Unlock on a mutex
// that is not locked, and Unlock panics in that case. Unlock must only be
// called by the goroutine that currently holds the lock: a stale or duplicate
// Unlock issued after another goroutine has acquired the mutex cannot be
// detected and would release that goroutine's lock.
func (m *MutexWait) Unlock() {
	if !m.locked.CompareAndSwap(true, false) {
		panic("sync: unlock of unlocked MutexWait")
	}
	m.mu.Unlock()
}
