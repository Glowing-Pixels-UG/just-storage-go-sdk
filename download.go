package sdk

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
)

// Download downloads an object by ID
func (c *Client) Download(ctx context.Context, objectID, tenantID string) (io.ReadCloser, *DownloadMetadata, error) {
	if ctx == nil {
		return nil, nil, fmt.Errorf("context is required")
	}
	if strings.TrimSpace(objectID) == "" {
		return nil, nil, fmt.Errorf("objectID is required")
	}
	if strings.TrimSpace(tenantID) == "" {
		return nil, nil, fmt.Errorf("tenantID is required")
	}

	params := url.Values{}
	params.Set("tenant_id", tenantID)

	path := fmt.Sprintf("/v1/objects/%s?%s", url.PathEscape(objectID), params.Encode())

	req, err := c.buildRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		resp.Body.Close()
		return nil, nil, parseError(resp)
	}

	// Extract metadata from headers
	metadata := &DownloadMetadata{
		ObjectID:    objectID,
		ContentHash: resp.Header.Get("X-Content-Hash"),
		ContentType: resp.Header.Get("Content-Type"),
	}

	// Also check X-Object-Id header if present (for download by key)
	if objID := resp.Header.Get("X-Object-Id"); objID != "" {
		metadata.ObjectID = objID
	}

	if sizeStr := resp.Header.Get("Content-Length"); sizeStr != "" {
		if size, err := strconv.ParseInt(sizeStr, 10, 64); err == nil {
			metadata.SizeBytes = size
		}
	}

	return resp.Body, metadata, nil
}

// DownloadToWriter downloads an object and writes it to the provided writer
func (c *Client) DownloadToWriter(ctx context.Context, objectID, tenantID string, w io.Writer) (*DownloadMetadata, error) {
	reader, metadata, err := c.Download(ctx, objectID, tenantID)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	if _, err := io.Copy(w, reader); err != nil {
		return nil, fmt.Errorf("failed to write data: %w", err)
	}

	return metadata, nil
}

// DownloadByKey downloads an object by its key
func (c *Client) DownloadByKey(ctx context.Context, namespace, tenantID, key string) (io.ReadCloser, *DownloadMetadata, error) {
	if ctx == nil {
		return nil, nil, fmt.Errorf("context is required")
	}
	if strings.TrimSpace(namespace) == "" {
		return nil, nil, fmt.Errorf("namespace is required")
	}
	if strings.TrimSpace(tenantID) == "" {
		return nil, nil, fmt.Errorf("tenantID is required")
	}
	if strings.TrimSpace(key) == "" {
		return nil, nil, fmt.Errorf("key is required")
	}

	path := fmt.Sprintf("/v1/objects/by-key/%s/%s/%s", url.PathEscape(namespace), url.PathEscape(tenantID), url.PathEscape(key))

	req, err := c.buildRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.StatusCode >= 400 {
		resp.Body.Close()
		return nil, nil, parseError(resp)
	}

	// Extract metadata from headers
	metadata := &DownloadMetadata{
		ContentHash: resp.Header.Get("X-Content-Hash"),
		ContentType: resp.Header.Get("Content-Type"),
	}

	// Get object ID from header if available
	if objID := resp.Header.Get("X-Object-Id"); objID != "" {
		metadata.ObjectID = objID
	}

	if sizeStr := resp.Header.Get("Content-Length"); sizeStr != "" {
		if size, err := strconv.ParseInt(sizeStr, 10, 64); err == nil {
			metadata.SizeBytes = size
		}
	}

	return resp.Body, metadata, nil
}

// DownloadByKeyToWriter downloads an object by key and writes it to the provided writer
func (c *Client) DownloadByKeyToWriter(ctx context.Context, namespace, tenantID, key string, w io.Writer) (*DownloadMetadata, error) {
	reader, metadata, err := c.DownloadByKey(ctx, namespace, tenantID, key)
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	if _, err := io.Copy(w, reader); err != nil {
		return nil, fmt.Errorf("failed to write data: %w", err)
	}

	return metadata, nil
}

