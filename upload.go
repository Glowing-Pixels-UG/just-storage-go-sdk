package sdk

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"strings"
)

// Upload uploads an object to storage
func (c *Client) Upload(ctx context.Context, data io.Reader, opts UploadOptions) (*Object, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is required")
	}
	if data == nil {
		return nil, fmt.Errorf("data reader is required")
	}

	// Validate required fields
	if strings.TrimSpace(opts.Namespace) == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	if strings.TrimSpace(opts.TenantID) == "" {
		return nil, fmt.Errorf("tenantID is required")
	}

	// Validate storage class if provided
	if opts.StorageClass != "" && opts.StorageClass != StorageClassHot && opts.StorageClass != StorageClassCold {
		return nil, fmt.Errorf("invalid storage class: %s (must be 'hot' or 'cold')", opts.StorageClass)
	}

	// Build query parameters
	params := url.Values{}
	params.Set("namespace", opts.Namespace)
	params.Set("tenant_id", opts.TenantID)
	if opts.Key != "" {
		params.Set("key", opts.Key)
	}
	if opts.StorageClass != "" {
		params.Set("storage_class", string(opts.StorageClass))
	}

	path := "/v1/objects?" + params.Encode()

	req, err := c.buildRequest(ctx, "POST", path, data)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/octet-stream")

	var obj Object
	if err := c.doRequest(ctx, req, &obj); err != nil {
		return nil, fmt.Errorf("upload failed: %w", err)
	}

	return &obj, nil
}

