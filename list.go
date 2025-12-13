package sdk

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// List lists objects with pagination
func (c *Client) List(ctx context.Context, opts ListOptions) (*ListResponse, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is required")
	}
	if strings.TrimSpace(opts.Namespace) == "" {
		return nil, fmt.Errorf("namespace is required")
	}
	if strings.TrimSpace(opts.TenantID) == "" {
		return nil, fmt.Errorf("tenantID is required")
	}

	// Validate pagination parameters
	if opts.Limit != nil && *opts.Limit < 0 {
		return nil, fmt.Errorf("limit must be non-negative")
	}
	if opts.Offset != nil && *opts.Offset < 0 {
		return nil, fmt.Errorf("offset must be non-negative")
	}

	params := url.Values{}
	params.Set("namespace", opts.Namespace)
	params.Set("tenant_id", opts.TenantID)

	if opts.Limit != nil {
		params.Set("limit", fmt.Sprintf("%d", *opts.Limit))
	}
	if opts.Offset != nil {
		params.Set("offset", fmt.Sprintf("%d", *opts.Offset))
	}

	path := "/v1/objects?" + params.Encode()

	req, err := c.buildRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}

	var response ListResponse
	if err := c.doRequest(ctx, req, &response); err != nil {
		return nil, fmt.Errorf("list failed: %w", err)
	}

	return &response, nil
}

