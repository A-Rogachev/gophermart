package services

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRateLimiterParseRetryAfter(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	limiter := NewRateLimiter()

	tests := []struct {
		name  string
		value string
		want  time.Duration
	}{
		{
			name:  "#1 seconds",
			value: "10",
			want:  10 * time.Second,
		},
		{
			name:  "#2 zero seconds",
			value: "0",
			want:  0,
		},
		{
			name:  "#3 spaces around seconds",
			value: " 10 ",
			want:  10 * time.Second,
		},
		{
			name:  "#4 past HTTP date",
			value: time.Now().Add(-2 * time.Second).UTC().Format(http.TimeFormat),
			want:  time.Minute,
		},
		{
			name:  "#5 invalid value",
			value: "invalid retry-after",
			want:  time.Minute,
		},
		{
			name:  "#6 empty value",
			value: "",
			want:  time.Minute,
		},
		{
			name:  "#7 negative seconds",
			value: "-10",
			want:  time.Minute,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := limiter.ParseRetryAfter(test.value)

			assert.Equal(t, test.want, got)
		})
	}
}

func TestRateLimiterPause(t *testing.T) {
	if testing.Short() {
		t.Skip(skipTestMessage)
	}

	limiter := NewRateLimiter()

	start := time.Now()

	limiter.Pause(200 * time.Millisecond)

	limiter.mu.Lock()
	firstRequest := limiter.nextRequest
	limiter.mu.Unlock()

	assert.GreaterOrEqual(t, firstRequest, start.Add(200*time.Millisecond))
}
