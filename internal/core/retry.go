// Package core provides retry logic for the Ziviola SDK.
package core

import (
	"math"
	"math/rand"
	"time"
)

// WithRetry calls fn up to maxRetries+1 times with exponential back-off.
func WithRetry(fn func() (map[string]any, error), maxRetries int) (map[string]any, error) {
	var err error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		var result map[string]any
		result, err = fn()
		if err == nil {
			return result, nil
		}
		if !isRetryable(err) || attempt == maxRetries {
			return nil, err
		}
		base := 500.0 * math.Pow(2, float64(attempt))
		jitter := base * 0.2 * rand.Float64()
		delay := time.Duration(math.Min(base+jitter, 10000)) * time.Millisecond
		time.Sleep(delay)
	}
	return nil, err
}

func isRetryable(err error) bool {
	switch err.(type) {
	case *ConnectionError, *TimeoutError, *InternalServerError:
		return true
	default:
		return false
	}
}
