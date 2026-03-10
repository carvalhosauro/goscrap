package utils

import (
	"context"
	"time"
)

// Retry runs fn up to maxAttempts times with exponential backoff between failures.
// Backoff starts at initial and doubles each time (capped at 30s). Context cancellation stops retries.
// Use this for non-HTTP retries (e.g. disk writes). HTTP retries are handled by go-retryablehttp in the CNPJa client.
func Retry(ctx context.Context, maxAttempts int, initial time.Duration, fn func() error) error {
	var err error
	backoff := initial
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err = fn(); err == nil {
			return nil
		}
		if attempt == maxAttempts-1 {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
			backoff *= 2
			if backoff > 30*time.Second {
				backoff = 30 * time.Second
			}
		}
	}
	return err
}
