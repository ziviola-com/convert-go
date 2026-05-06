// Package core provides job polling for the Ziviola SDK.
package core

import (
	"context"
	"math"
	"time"
)

// PollFunc is called each polling interval to check job status.
type PollFunc func(ctx context.Context) (map[string]any, error)

// Poll polls until the status is terminal or context is cancelled.
func Poll(ctx context.Context, fn PollFunc, jobID string) (map[string]any, error) {
	interval := 1000.0 // ms
	attempt := 0

	for {
		select {
		case <-ctx.Done():
			return nil, &TimeoutError{ZiviolaError: ZiviolaError{Message: "polling timed out for job " + jobID}}
		default:
		}

		result, err := fn(ctx)
		if err != nil {
			return nil, err
		}

		status, _ := result["status"].(string)
		switch status {
		case "completed":
			return result, nil
		case "failed":
			msg, _ := result["error"].(string)
			return nil, &JobFailedError{
				ZiviolaError: ZiviolaError{Message: "job failed: " + msg},
				JobID:        jobID,
				ErrorMessage: msg,
			}
		case "cancelled":
			return result, nil
		}

		attempt++
		if attempt <= 5 {
			// Keep at base interval
		} else if attempt <= 15 {
			interval = math.Min(interval*1.5, 5000)
		} else {
			interval = math.Min(interval*2, 5000)
		}

		select {
		case <-ctx.Done():
			return nil, &TimeoutError{ZiviolaError: ZiviolaError{Message: "polling timed out for job " + jobID}}
		case <-time.After(time.Duration(interval) * time.Millisecond):
		}
	}
}
