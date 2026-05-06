package convert

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	"github.com/ziviola-com/convert-go/internal/core"
)

// Job is a builder for an async conversion job.
type Job struct {
	transport *core.Transport
	JobID     string
	pending   []func(context.Context) error
}

// AttachFile queues a local file to be uploaded as a job input.
func (j *Job) AttachFile(filePath string) *Job {
	j.pending = append(j.pending, func(ctx context.Context) error {
		data, err := os.ReadFile(filePath)
		if err != nil {
			return err
		}
		opts := map[string]any{
			"input": map[string]any{
				"source":      "upload",
				"filename":    filepath.Base(filePath),
				"contentType": "application/octet-stream",
			},
		}
		_, err = core.PresignedUpload(ctx, j.transport, "/api/v1/convert/jobs/"+j.JobID+"/inputs", opts, data, "inputId")
		return err
	})
	return j
}

// AttachURL queues a URL as a job input.
func (j *Job) AttachURL(url string) *Job {
	j.pending = append(j.pending, func(ctx context.Context) error {
		body, _ := json.Marshal(map[string]any{"input": map[string]any{"source": "url", "url": url}})
		_, err := j.transport.Request(ctx, http.MethodPost, "/api/v1/convert/jobs/"+j.JobID+"/inputs", bytes.NewReader(body), "application/json")
		return err
	})
	return j
}

// Start processes all pending inputs and starts the job.
func (j *Job) Start(ctx context.Context) (*JobHandle, error) {
	for _, fn := range j.pending {
		if err := fn(ctx); err != nil {
			return nil, err
		}
	}
	if _, err := j.transport.Request(ctx, http.MethodPost, "/api/v1/convert/jobs/"+j.JobID+"/start", nil, ""); err != nil {
		return nil, err
	}
	return &JobHandle{transport: j.transport, JobID: j.JobID}, nil
}
