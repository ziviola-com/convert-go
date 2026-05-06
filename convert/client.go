// Package convert provides the Ziviola Convert SDK for Go.
package convert

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/ziviola-com/convert-go/internal/core"
)

// Client is the main entry point for the Ziviola Convert API.
type Client struct {
	transport *core.Transport
	Webhooks  *core.WebhooksClient
}

// NewClient creates a new Convert client.
// Reads ZIVIOLA_CONVERT_API_KEY from the environment if no credentials are provided.
func NewClient(opts ...Option) (*Client, error) {
	cfg := &config{
		baseURL: "https://api.ziviola.com",
		timeout: 30 * time.Second,
	}
	for _, o := range opts {
		o(cfg)
	}

	auth, err := core.FromEnvironment("ZIVIOLA_CONVERT_API_KEY", cfg.apiKey, cfg.accessToken)
	if err != nil {
		return nil, err
	}

	transport := core.NewTransport(auth, cfg.baseURL, cfg.timeout, "ziviola-convert-go/0.1.0")
	return &Client{
		transport: transport,
		Webhooks:  core.NewWebhooksClient(transport, "convert"),
	}, nil
}

// Convert synchronously converts a file to PDF and returns the PDF bytes.
func (c *Client) Convert(ctx context.Context, filePath string, opts map[string]any) ([]byte, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("convert: read file: %w", err)
	}
	return c.ConvertBytes(ctx, data, filepath.Base(filePath), opts)
}

// ConvertBytes synchronously converts raw bytes to PDF.
func (c *Client) ConvertBytes(ctx context.Context, data []byte, filename string, opts map[string]any) ([]byte, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", filename)
	if err != nil {
		return nil, err
	}
	if _, err = fw.Write(data); err != nil {
		return nil, err
	}
	w.Close()

	result, _, err := c.transport.RequestRaw(ctx, http.MethodPost, "/api/v1/convert/pdf", &buf, w.FormDataContentType())
	return result, err
}

// CreateJob creates a new async conversion job.
func (c *Client) CreateJob(ctx context.Context) (*Job, error) {
	resp, err := c.transport.Request(ctx, http.MethodPost, "/api/v1/convert/jobs", nil, "")
	if err != nil {
		return nil, err
	}
	jobID, _ := resp["id"].(string)
	return &Job{transport: c.transport, JobID: jobID}, nil
}

// Job returns a handle for an existing conversion job.
func (c *Client) Job(jobID string) *JobHandle {
	return &JobHandle{transport: c.transport, JobID: jobID}
}

// Usage returns current API usage.
func (c *Client) Usage(ctx context.Context) (*core.UsageSummary, error) {
	return core.FetchUsage(ctx, c.transport)
}
