package sdk

import (
	"time"
)

// StorageClass represents the storage tier
type StorageClass string

const (
	StorageClassHot  StorageClass = "hot"
	StorageClassCold StorageClass = "cold"
)

// ObjectStatus represents the state of an object
type ObjectStatus string

const (
	ObjectStatusWriting  ObjectStatus = "WRITING"
	ObjectStatusCommitted ObjectStatus = "COMMITTED"
	ObjectStatusDeleting ObjectStatus = "DELETING"
	ObjectStatusDeleted  ObjectStatus = "DELETED"
)

// Object represents a stored object
type Object struct {
	ID           string                 `json:"id"`
	Namespace    string                 `json:"namespace"`
	TenantID     string                 `json:"tenant_id"`
	Key          *string                `json:"key,omitempty"`
	Status       ObjectStatus           `json:"status"`
	StorageClass StorageClass           `json:"storage_class"`
	ContentHash  *string                `json:"content_hash,omitempty"`
	SizeBytes    *int64                 `json:"size_bytes,omitempty"`
	ContentType  *string                `json:"content_type,omitempty"`
	Metadata     map[string]interface{} `json:"metadata"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// ListResponse represents a paginated list of objects
type ListResponse struct {
	Objects []Object `json:"objects"`
	Total   int      `json:"total"`
	Limit   int64    `json:"limit"`
	Offset  int64    `json:"offset"`
}

// UploadOptions configures an upload operation
type UploadOptions struct {
	Namespace    string
	TenantID     string
	Key          string
	StorageClass StorageClass
}

// ListOptions configures a list operation
type ListOptions struct {
	Namespace string
	TenantID  string
	Limit     *int64
	Offset    *int64
}

// DownloadMetadata contains metadata about a downloaded object
type DownloadMetadata struct {
	ObjectID    string
	ContentHash string
	SizeBytes   int64
	ContentType string
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service,omitempty"`
	Version string `json:"version,omitempty"`
}

// ReadinessResponse represents the readiness check response
type ReadinessResponse struct {
	Status   string `json:"status"`
	Service  string `json:"service,omitempty"`
	Database string `json:"database,omitempty"`
	Error    string `json:"error,omitempty"`
}

