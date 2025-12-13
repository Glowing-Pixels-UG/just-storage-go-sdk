package sdk

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// Delete deletes an object by ID
func (c *Client) Delete(ctx context.Context, objectID, tenantID string) error {
	if ctx == nil {
		return fmt.Errorf("context is required")
	}
	if strings.TrimSpace(objectID) == "" {
		return fmt.Errorf("objectID is required")
	}
	if strings.TrimSpace(tenantID) == "" {
		return fmt.Errorf("tenantID is required")
	}

	params := url.Values{}
	params.Set("tenant_id", tenantID)

	path := fmt.Sprintf("/v1/objects/%s?%s", url.PathEscape(objectID), params.Encode())

	req, err := c.buildRequest(ctx, "DELETE", path, nil)
	if err != nil {
		return err
	}

	if err := c.doRequest(ctx, req, nil); err != nil {
		return fmt.Errorf("delete failed: %w", err)
	}

	return nil
}

