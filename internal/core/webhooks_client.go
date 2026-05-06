// Package core provides a webhooks management client.
package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// WebhooksClient manages Ziviola webhooks.
type WebhooksClient struct {
	transport *Transport
	product   string
}

// NewWebhooksClient creates a new WebhooksClient.
func NewWebhooksClient(transport *Transport, product string) *WebhooksClient {
	return &WebhooksClient{transport: transport, product: product}
}

func (c *WebhooksClient) Create(ctx context.Context, options map[string]any) (map[string]any, error) {
	body, _ := json.Marshal(options)
	return c.transport.Request(ctx, http.MethodPost, "/api/v1/auth/webhooks", bytes.NewReader(body), "application/json")
}

func (c *WebhooksClient) List(ctx context.Context) (map[string]any, error) {
	return c.transport.Request(ctx, http.MethodGet, fmt.Sprintf("/api/v1/auth/webhooks?product=%s", c.product), nil, "")
}

func (c *WebhooksClient) Get(ctx context.Context, key string) (map[string]any, error) {
	return c.transport.Request(ctx, http.MethodGet, "/api/v1/auth/webhooks/"+key, nil, "")
}

func (c *WebhooksClient) Update(ctx context.Context, key string, options map[string]any) (map[string]any, error) {
	body, _ := json.Marshal(options)
	return c.transport.Request(ctx, http.MethodPatch, "/api/v1/auth/webhooks/"+key, bytes.NewReader(body), "application/json")
}

func (c *WebhooksClient) Delete(ctx context.Context, key string) (map[string]any, error) {
	return c.transport.Request(ctx, http.MethodDelete, "/api/v1/auth/webhooks/"+key, nil, "")
}

func (c *WebhooksClient) RotateSecret(ctx context.Context, key string) (map[string]any, error) {
	return c.transport.Request(ctx, http.MethodPost, "/api/v1/auth/webhooks/"+key+"/rotate-secret", nil, "")
}

func (c *WebhooksClient) Test(ctx context.Context, key, jobID string) (map[string]any, error) {
	body, _ := json.Marshal(map[string]string{"jobId": jobID})
	return c.transport.Request(ctx, http.MethodPost, "/api/v1/auth/webhooks/"+key+"/test", bytes.NewReader(body), "application/json")
}
