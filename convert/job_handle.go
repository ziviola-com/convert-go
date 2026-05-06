package convert

import (
	"context"
	"net/http"

	"github.com/ziviola-com/convert-go/internal/core"
)

// JobHandle allows monitoring and managing an existing conversion job.
type JobHandle struct {
	transport *core.Transport
	JobID     string
}

// Status returns the current job status.
func (h *JobHandle) Status(ctx context.Context) (map[string]any, error) {
	return h.transport.Request(ctx, http.MethodGet, "/api/v1/convert/jobs/"+h.JobID, nil, "")
}

// Results returns the job results.
func (h *JobHandle) Results(ctx context.Context) (map[string]any, error) {
	return h.transport.Request(ctx, http.MethodGet, "/api/v1/convert/jobs/"+h.JobID+"/results", nil, "")
}

// Wait polls until the job is done or context is cancelled.
func (h *JobHandle) Wait(ctx context.Context) (map[string]any, error) {
	return core.Poll(ctx, func(ctx context.Context) (map[string]any, error) {
		return h.Status(ctx)
	}, h.JobID)
}

// Cancel cancels the job.
func (h *JobHandle) Cancel(ctx context.Context) (map[string]any, error) {
	return h.transport.Request(ctx, http.MethodPost, "/api/v1/convert/jobs/"+h.JobID+"/cancel", nil, "")
}

// Delete deletes the job.
func (h *JobHandle) Delete(ctx context.Context) (map[string]any, error) {
	return h.transport.Request(ctx, http.MethodDelete, "/api/v1/convert/jobs/"+h.JobID, nil, "")
}
