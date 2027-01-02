package services

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type RateLimiter struct {
	mu          sync.Mutex
	nextRequest time.Time
}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{}
}

func (l *RateLimiter) Wait(ctx context.Context) error {
	l.mu.Lock()
	wait := time.Until(l.nextRequest)
	l.mu.Unlock()

	if wait <= 0 {
		return nil
	}

	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (l *RateLimiter) Pause(d time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	next := time.Now().Add(d)
	if next.After(l.nextRequest) {
		l.nextRequest = next
	}
}

func (l *RateLimiter) ParseRetryAfter(value string) time.Duration {
	value = strings.TrimSpace(value)

	if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 {
		return time.Duration(seconds) * time.Second
	}
	if retryAt, err := http.ParseTime(value); err == nil {
		if d := time.Until(retryAt); d > 0 {
			return d
		}
	}
	return time.Minute
}
