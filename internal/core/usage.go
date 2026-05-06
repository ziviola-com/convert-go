// Package core provides usage fetching.
package core

import (
	"context"
	"net/http"
)

// UsageSummary holds API usage data.
type UsageSummary struct {
	Used      int
	Limit     *int
	Remaining *int
}

// FetchUsage retrieves usage from the Ziviola API.
func FetchUsage(ctx context.Context, transport *Transport) (*UsageSummary, error) {
	data, err := transport.Request(ctx, http.MethodGet, "/api/v1/auth/usage", nil, "")
	if err != nil {
		return nil, err
	}

	used := 0
	if v, ok := data["count"].(float64); ok {
		used = int(v)
	} else if v, ok := data["used"].(float64); ok {
		used = int(v)
	}

	var limit *int
	if v, ok := data["limit"].(float64); ok {
		lv := int(v)
		limit = &lv
	}

	var remaining *int
	if limit != nil {
		r := *limit - used
		remaining = &r
	}

	return &UsageSummary{Used: used, Limit: limit, Remaining: remaining}, nil
}
