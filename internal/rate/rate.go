package rate

import (
	"context"
	"math/rand"
	"sync"
	"time"

	apperr "github.com/sportwhiz/spcli/internal/errors"
)

type Limiter struct {
	interval time.Duration
	last     time.Time
	mu       sync.Mutex
}

func NewLimiter(rpm int) *Limiter {
	if rpm <= 0 {
		rpm = 180
	}
	return &Limiter{interval: time.Minute / time.Duration(rpm)}
}

func (l *Limiter) Wait(ctx context.Context) error {
	l.mu.Lock()
	now := time.Now()
	next := l.last.Add(l.interval)
	if !next.After(now) {
		next = now
	}
	l.last = next
	l.mu.Unlock()
	wait := time.Until(next)
	if wait <= 0 {
		return nil
	}
	t := time.NewTimer(wait)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func Retry(ctx context.Context, attempts int, baseDelay time.Duration, fn func() (retryable bool, err error)) error {
	if attempts <= 0 {
		attempts = 1
	}
	if baseDelay <= 0 {
		baseDelay = 250 * time.Millisecond
	}
	for i := 0; i < attempts; i++ {
		retryable, err := fn()
		if err == nil {
			return nil
		}
		if !retryable || i == attempts-1 {
			return err
		}
		// exponential with jitter
		jitter := time.Duration(rand.Int63n(int64(baseDelay)))
		wait := baseDelay * time.Duration(1<<i)
		wait += jitter
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return &apperr.AppError{Code: apperr.CodeRateLimited, Message: "request exhausted retries", Retryable: true}
}
