// Package errors provides the Ziviola error hierarchy.
package core

import "fmt"

// ZiviolaError is the base error for all SDK errors.
type ZiviolaError struct {
	Message string
}

func (e *ZiviolaError) Error() string { return e.Message }

// ApiError is returned for HTTP API error responses.
type ApiError struct {
	ZiviolaError
	StatusCode int
	RequestID  string
}

func (e *ApiError) Error() string {
	return fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
}

// AuthenticationError is returned for 401 responses.
type AuthenticationError struct{ ApiError }

// ForbiddenError is returned for 403 responses.
type ForbiddenError struct{ ApiError }

// NotFoundError is returned for 404 responses.
type NotFoundError struct{ ApiError }

// ValidationError is returned for 400/422 responses.
type ValidationError struct {
	ApiError
	Fields map[string]string
}

// RateLimitError is returned for 429 responses.
type RateLimitError struct {
	ApiError
	Limit     int
	Remaining int
	ResetAt   int64
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("rate limit exceeded: %d/%d, resets at %d", e.Remaining, e.Limit, e.ResetAt)
}

// PayloadTooLargeError is returned for 413 responses.
type PayloadTooLargeError struct{ ApiError }

// InternalServerError is returned for 500 responses.
type InternalServerError struct{ ApiError }

// TimeoutError is returned when a request times out.
type TimeoutError struct{ ZiviolaError }

// ConnectionError is returned for network/connection failures.
type ConnectionError struct {
	ZiviolaError
	Cause error
}

func (e *ConnectionError) Unwrap() error { return e.Cause }

// JobFailedError is returned when an async job enters the failed state.
type JobFailedError struct {
	ZiviolaError
	JobID        string
	ErrorMessage string
}

// BuildAPIError maps an HTTP status code to a typed error.
func BuildAPIError(statusCode int, message, requestID string) error {
	base := ApiError{ZiviolaError: ZiviolaError{Message: message}, StatusCode: statusCode, RequestID: requestID}
	switch statusCode {
	case 401:
		return &AuthenticationError{base}
	case 403:
		return &ForbiddenError{base}
	case 404:
		return &NotFoundError{base}
	case 400, 422:
		return &ValidationError{ApiError: base}
	case 429:
		return &RateLimitError{ApiError: base}
	case 413:
		return &PayloadTooLargeError{base}
	case 500:
		return &InternalServerError{base}
	default:
		return &base
	}
}
