package sdk

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// Error represents an API error
type Error struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
	Status  int    `json:"-"`
}

func (e *Error) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s (%s)", e.Code, e.Message, e.Details)
	}
	if e.Code != "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return e.Message
}

// APIError represents the error response from the API
type APIError struct {
	Error Error `json:"error"`
}

// parseError parses an error response from the API
func parseError(resp *http.Response) error {
	var apiErr APIError
	if err := json.NewDecoder(resp.Body).Decode(&apiErr); err != nil {
		// If we can't parse the error, return a generic error
		return &Error{
			Message: fmt.Sprintf("HTTP %d: %s", resp.StatusCode, resp.Status),
			Status:  resp.StatusCode,
		}
	}

	err := &apiErr.Error
	err.Status = resp.StatusCode
	return err
}

// unwrapError unwraps wrapped errors to find the underlying *Error
func unwrapError(err error) *Error {
	var sdkErr *Error
	if errors.As(err, &sdkErr) {
		return sdkErr
	}
	return nil
}

// IsNotFound checks if an error is a "not found" error
func IsNotFound(err error) bool {
	if e := unwrapError(err); e != nil {
		return e.Status == http.StatusNotFound
	}
	return false
}

// IsUnauthorized checks if an error is an "unauthorized" error
func IsUnauthorized(err error) bool {
	if e := unwrapError(err); e != nil {
		return e.Status == http.StatusUnauthorized
	}
	return false
}

// IsBadRequest checks if an error is a "bad request" error
func IsBadRequest(err error) bool {
	if e := unwrapError(err); e != nil {
		return e.Status == http.StatusBadRequest
	}
	return false
}

// IsForbidden checks if an error is a "forbidden" error
func IsForbidden(err error) bool {
	if e := unwrapError(err); e != nil {
		return e.Status == http.StatusForbidden
	}
	return false
}

// IsConflict checks if an error is a "conflict" error
func IsConflict(err error) bool {
	if e := unwrapError(err); e != nil {
		return e.Status == http.StatusConflict
	}
	return false
}

// IsInternalServerError checks if an error is an "internal server error"
func IsInternalServerError(err error) bool {
	if e := unwrapError(err); e != nil {
		return e.Status >= http.StatusInternalServerError
	}
	return false
}

// IsRetryable checks if an error is retryable (5xx errors or network errors)
func IsRetryable(err error) bool {
	if e := unwrapError(err); e != nil {
		// 5xx errors are retryable
		return e.Status >= http.StatusInternalServerError
	}
	// Network errors are typically retryable
	return err != nil
}

