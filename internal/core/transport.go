// Package core provides the HTTP transport for the Ziviola SDK.
package core

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Transport manages HTTP communication with the Ziviola API.
type Transport struct {
	client    *http.Client
	auth      *Auth
	baseURL   string
	userAgent string
}

// NewTransport creates a new Transport.
func NewTransport(auth *Auth, baseURL string, timeout time.Duration, userAgent string) *Transport {
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	return &Transport{
		client:    &http.Client{Timeout: timeout},
		auth:      auth,
		baseURL:   baseURL,
		userAgent: userAgent,
	}
}

// Request performs an HTTP request and returns the parsed JSON body.
func (t *Transport) Request(ctx context.Context, method, path string, body io.Reader, contentType string) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, method, t.baseURL+path, body)
	if err != nil {
		return nil, &ConnectionError{ZiviolaError: ZiviolaError{Message: err.Error()}, Cause: err}
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set(t.auth.HeaderName(), t.auth.HeaderValue())
	req.Header.Set("User-Agent", t.userAgent)

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, &ConnectionError{ZiviolaError: ZiviolaError{Message: err.Error()}, Cause: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errBody map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errBody)
		msg, _ := errBody["message"].(string)
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		requestID, _ := errBody["requestId"].(string)
		return nil, BuildAPIError(resp.StatusCode, msg, requestID)
	}

	if resp.StatusCode == 204 {
		return nil, nil
	}

	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, &ZiviolaError{Message: "failed to decode response: " + err.Error()}
	}
	return result, nil
}

// RequestRaw performs an HTTP request and returns the raw response body.
func (t *Transport) RequestRaw(ctx context.Context, method, path string, body io.Reader, contentType string) ([]byte, http.Header, error) {
	req, err := http.NewRequestWithContext(ctx, method, t.baseURL+path, body)
	if err != nil {
		return nil, nil, &ConnectionError{ZiviolaError: ZiviolaError{Message: err.Error()}, Cause: err}
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set(t.auth.HeaderName(), t.auth.HeaderValue())
	req.Header.Set("User-Agent", t.userAgent)

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, nil, &ConnectionError{ZiviolaError: ZiviolaError{Message: err.Error()}, Cause: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errBody map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errBody)
		msg, _ := errBody["message"].(string)
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		requestID, _ := errBody["requestId"].(string)
		return nil, nil, BuildAPIError(resp.StatusCode, msg, requestID)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, &ConnectionError{ZiviolaError: ZiviolaError{Message: err.Error()}, Cause: err}
	}
	return data, resp.Header, nil
}
