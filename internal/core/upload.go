// Package core provides presigned upload functionality.
package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// PresignedUpload performs a two-step upload: POST to get a presigned URL, then PUT the bytes.
func PresignedUpload(ctx context.Context, transport *Transport, endpoint string, options map[string]any, data []byte, responseField string) (map[string]any, error) {
	body, _ := json.Marshal(options)
	resp, err := transport.Request(ctx, http.MethodPost, endpoint, bytes.NewReader(body), "application/json")
	if err != nil {
		return nil, err
	}

	uploadURL, _ := resp["uploadUrl"].(string)
	if uploadURL == "" {
		return nil, &ZiviolaError{Message: "presigned upload: no uploadUrl in response"}
	}

	// PUT the file bytes to the presigned URL
	putReq, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, bytes.NewReader(data))
	if err != nil {
		return nil, &ConnectionError{ZiviolaError: ZiviolaError{Message: err.Error()}, Cause: err}
	}
	putResp, err := http.DefaultClient.Do(putReq)
	if err != nil {
		return nil, &ConnectionError{ZiviolaError: ZiviolaError{Message: err.Error()}, Cause: err}
	}
	defer putResp.Body.Close()

	if putResp.StatusCode >= 400 {
		return nil, &ZiviolaError{Message: fmt.Sprintf("presigned PUT failed with status %d", putResp.StatusCode)}
	}

	return resp, nil
}
