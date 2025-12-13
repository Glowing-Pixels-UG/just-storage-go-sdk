package sdk

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient_Health(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			t.Errorf("Expected path /health, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy","service":"activestorage"}`))
	}))
	defer server.Close()

	client, err := NewClientWithoutAuth(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	health, err := client.Health(context.Background())
	if err != nil {
		t.Fatalf("Health check failed: %v", err)
	}

	if health.Status != "healthy" {
		t.Errorf("Expected status 'healthy', got '%s'", health.Status)
	}
}

func TestClient_Upload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("Expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/v1/objects" {
			t.Errorf("Expected path /v1/objects, got %s", r.URL.Path)
		}

		// Read body
		body, _ := io.ReadAll(r.Body)
		if len(body) == 0 {
			t.Error("Expected non-empty body")
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{
			"id":"550e8400-e29b-41d4-a716-446655440000",
			"namespace":"test",
			"tenant_id":"demo",
			"key":"test-key",
			"status":"COMMITTED",
			"storage_class":"hot",
			"size_bytes":13,
			"content_hash":"sha256:abc123",
			"created_at":"2025-12-13T00:00:00Z",
			"updated_at":"2025-12-13T00:00:00Z",
			"metadata":{}
		}`))
	}))
	defer server.Close()

	client, err := NewClientWithoutAuth(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	data := bytes.NewBufferString("Hello, World!")
	obj, err := client.Upload(context.Background(), data, UploadOptions{
		Namespace: "test",
		TenantID:  "demo",
		Key:       "test-key",
	})
	if err != nil {
		t.Fatalf("Upload failed: %v", err)
	}

	if obj.ID != "550e8400-e29b-41d4-a716-446655440000" {
		t.Errorf("Expected ID '550e8400-e29b-41d4-a716-446655440000', got '%s'", obj.ID)
	}
}

func TestClient_Download(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET, got %s", r.Method)
		}

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", "13")
		w.Header().Set("X-Content-Hash", "sha256:abc123")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, World!"))
	}))
	defer server.Close()

	client, err := NewClientWithoutAuth(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	reader, metadata, err := client.Download(context.Background(), "test-id", "demo")
	if err != nil {
		t.Fatalf("Download failed: %v", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("Failed to read data: %v", err)
	}

	if string(data) != "Hello, World!" {
		t.Errorf("Expected 'Hello, World!', got '%s'", string(data))
	}

	if metadata.ContentHash != "sha256:abc123" {
		t.Errorf("Expected hash 'sha256:abc123', got '%s'", metadata.ContentHash)
	}
}

func TestClient_List(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET, got %s", r.Method)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"objects":[
				{
					"id":"550e8400-e29b-41d4-a716-446655440000",
					"namespace":"test",
					"tenant_id":"demo",
					"key":"test-key",
					"status":"COMMITTED",
					"storage_class":"hot",
					"size_bytes":13,
					"created_at":"2025-12-13T00:00:00Z",
					"updated_at":"2025-12-13T00:00:00Z",
					"metadata":{}
				}
			],
			"total":1,
			"limit":50,
			"offset":0
		}`))
	}))
	defer server.Close()

	client, err := NewClientWithoutAuth(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	limit := int64(50)
	response, err := client.List(context.Background(), ListOptions{
		Namespace: "test",
		TenantID:  "demo",
		Limit:     &limit,
	})
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}

	if len(response.Objects) != 1 {
		t.Errorf("Expected 1 object, got %d", len(response.Objects))
	}

	if response.Total != 1 {
		t.Errorf("Expected total 1, got %d", response.Total)
	}
}

func TestClient_Delete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" {
			t.Errorf("Expected DELETE, got %s", r.Method)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client, err := NewClientWithoutAuth(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	err = client.Delete(context.Background(), "test-id", "demo")
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
}

func TestErrorHandling(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":{"code":"NOT_FOUND","message":"Object not found"}}`))
	}))
	defer server.Close()

	client, err := NewClientWithoutAuth(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	_, _, err = client.Download(context.Background(), "nonexistent", "demo")
	if err == nil {
		t.Fatal("Expected error, got nil")
	}

	if !IsNotFound(err) {
		t.Errorf("Expected NotFound error, got %v", err)
	}
}

func TestClient_Readiness(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health/ready" {
			t.Errorf("Expected path /health/ready, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ready","service":"activestorage","database":"connected"}`))
	}))
	defer server.Close()

	client, err := NewClientWithoutAuth(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	readiness, err := client.Readiness(context.Background())
	if err != nil {
		t.Fatalf("Readiness check failed: %v", err)
	}

	if readiness.Status != "ready" {
		t.Errorf("Expected status 'ready', got '%s'", readiness.Status)
	}
	if readiness.Database != "connected" {
		t.Errorf("Expected database 'connected', got '%s'", readiness.Database)
	}
}

func TestClient_DownloadByKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("Expected GET, got %s", r.Method)
		}

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", "13")
		w.Header().Set("X-Content-Hash", "sha256:abc123")
		w.Header().Set("X-Object-Id", "550e8400-e29b-41d4-a716-446655440000")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, World!"))
	}))
	defer server.Close()

	client, err := NewClientWithoutAuth(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	reader, metadata, err := client.DownloadByKey(context.Background(), "test", "demo", "test-key")
	if err != nil {
		t.Fatalf("DownloadByKey failed: %v", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("Failed to read data: %v", err)
	}

	if string(data) != "Hello, World!" {
		t.Errorf("Expected 'Hello, World!', got '%s'", string(data))
	}

	if metadata.ContentHash != "sha256:abc123" {
		t.Errorf("Expected hash 'sha256:abc123', got '%s'", metadata.ContentHash)
	}

	if metadata.ObjectID != "550e8400-e29b-41d4-a716-446655440000" {
		t.Errorf("Expected object ID '550e8400-e29b-41d4-a716-446655440000', got '%s'", metadata.ObjectID)
	}
}

func TestClient_DownloadToWriter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", "13")
		w.Header().Set("X-Content-Hash", "sha256:abc123")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, World!"))
	}))
	defer server.Close()

	client, err := NewClientWithoutAuth(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	var buf bytes.Buffer
	metadata, err := client.DownloadToWriter(context.Background(), "test-id", "demo", &buf)
	if err != nil {
		t.Fatalf("DownloadToWriter failed: %v", err)
	}

	if buf.String() != "Hello, World!" {
		t.Errorf("Expected 'Hello, World!', got '%s'", buf.String())
	}

	if metadata.ContentHash != "sha256:abc123" {
		t.Errorf("Expected hash 'sha256:abc123', got '%s'", metadata.ContentHash)
	}
}

func TestClient_DownloadByKeyToWriter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", "13")
		w.Header().Set("X-Content-Hash", "sha256:abc123")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello, World!"))
	}))
	defer server.Close()

	client, err := NewClientWithoutAuth(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	var buf bytes.Buffer
	metadata, err := client.DownloadByKeyToWriter(context.Background(), "test", "demo", "test-key", &buf)
	if err != nil {
		t.Fatalf("DownloadByKeyToWriter failed: %v", err)
	}

	if buf.String() != "Hello, World!" {
		t.Errorf("Expected 'Hello, World!', got '%s'", buf.String())
	}

	if metadata.ContentHash != "sha256:abc123" {
		t.Errorf("Expected hash 'sha256:abc123', got '%s'", metadata.ContentHash)
	}
}

func TestClient_Authentication(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			t.Error("Expected Authorization header")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// Test Bearer token
	client, err := NewClientWithBearerToken(server.URL, "test-token")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	req, _ := client.buildRequest(context.Background(), "GET", "/test", nil)
	if req.Header.Get("Authorization") != "Bearer test-token" {
		t.Errorf("Expected 'Bearer test-token', got '%s'", req.Header.Get("Authorization"))
	}

	// Test API key
	client2, err := NewClientWithAPIKey(server.URL, "test-key")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	req2, _ := client2.buildRequest(context.Background(), "GET", "/test", nil)
	if req2.Header.Get("Authorization") != "ApiKey test-key" {
		t.Errorf("Expected 'ApiKey test-key', got '%s'", req2.Header.Get("Authorization"))
	}
}

func TestClient_UserAgent(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua := r.Header.Get("User-Agent")
		if ua != DefaultUserAgent {
			t.Errorf("Expected User-Agent '%s', got '%s'", DefaultUserAgent, ua)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client, err := NewClientWithoutAuth(server.URL)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	req, _ := client.buildRequest(context.Background(), "GET", "/test", nil)
	if req.Header.Get("User-Agent") != DefaultUserAgent {
		t.Errorf("Expected User-Agent '%s', got '%s'", DefaultUserAgent, req.Header.Get("User-Agent"))
	}
}

func TestClient_Validation(t *testing.T) {
	client, err := NewClientWithoutAuth("http://localhost:8080")
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	// Test nil context
	_, err = client.Upload(nil, bytes.NewBufferString("test"), UploadOptions{Namespace: "test", TenantID: "test"})
	if err == nil {
		t.Error("Expected error for nil context")
	}

	// Test empty namespace
	_, err = client.Upload(context.Background(), bytes.NewBufferString("test"), UploadOptions{TenantID: "test"})
	if err == nil {
		t.Error("Expected error for empty namespace")
	}

	// Test empty tenantID
	_, err = client.Upload(context.Background(), bytes.NewBufferString("test"), UploadOptions{Namespace: "test"})
	if err == nil {
		t.Error("Expected error for empty tenantID")
	}

	// Test nil reader
	_, err = client.Upload(context.Background(), nil, UploadOptions{Namespace: "test", TenantID: "test"})
	if err == nil {
		t.Error("Expected error for nil reader")
	}

	// Test invalid storage class
	_, err = client.Upload(context.Background(), bytes.NewBufferString("test"), UploadOptions{
		Namespace:    "test",
		TenantID:     "test",
		StorageClass: StorageClass("invalid"),
	})
	if err == nil {
		t.Error("Expected error for invalid storage class")
	}

	// Test empty objectID for download
	_, _, err = client.Download(context.Background(), "", "test")
	if err == nil {
		t.Error("Expected error for empty objectID")
	}

	// Test empty tenantID for download
	_, _, err = client.Download(context.Background(), "test-id", "")
	if err == nil {
		t.Error("Expected error for empty tenantID")
	}

	// Test empty namespace for list
	_, err = client.List(context.Background(), ListOptions{TenantID: "test"})
	if err == nil {
		t.Error("Expected error for empty namespace")
	}

	// Test negative limit
	limit := int64(-1)
	_, err = client.List(context.Background(), ListOptions{Namespace: "test", TenantID: "test", Limit: &limit})
	if err == nil {
		t.Error("Expected error for negative limit")
	}

	// Test negative offset
	offset := int64(-1)
	_, err = client.List(context.Background(), ListOptions{Namespace: "test", TenantID: "test", Offset: &offset})
	if err == nil {
		t.Error("Expected error for negative offset")
	}
}

func TestErrorHelpers(t *testing.T) {
	// Test Unauthorized
	server1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":{"code":"UNAUTHORIZED","message":"Unauthorized"}}`))
	}))
	defer server1.Close()

	client1, _ := NewClientWithoutAuth(server1.URL)
	_, _, err := client1.Download(context.Background(), "test", "test")
	if !IsUnauthorized(err) {
		t.Error("Expected Unauthorized error")
	}

	// Test Forbidden
	server2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"error":{"code":"FORBIDDEN","message":"Forbidden"}}`))
	}))
	defer server2.Close()

	client2, _ := NewClientWithoutAuth(server2.URL)
	_, _, err = client2.Download(context.Background(), "test", "test")
	if !IsForbidden(err) {
		t.Error("Expected Forbidden error")
	}

	// Test BadRequest
	server3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"code":"BAD_REQUEST","message":"Bad Request"}}`))
	}))
	defer server3.Close()

	client3, _ := NewClientWithoutAuth(server3.URL)
	_, _, err = client3.Download(context.Background(), "test", "test")
	if !IsBadRequest(err) {
		t.Error("Expected BadRequest error")
	}

	// Test Conflict
	server4 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		w.Write([]byte(`{"error":{"code":"CONFLICT","message":"Conflict"}}`))
	}))
	defer server4.Close()

	client4, _ := NewClientWithoutAuth(server4.URL)
	_, err = client4.Upload(context.Background(), bytes.NewBufferString("test"), UploadOptions{Namespace: "test", TenantID: "test"})
	if err == nil {
		t.Error("Expected error")
	}
	if !IsConflict(err) {
		t.Errorf("Expected Conflict error, got: %v", err)
	}

	// Test InternalServerError
	server5 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":{"code":"INTERNAL_ERROR","message":"Internal Error"}}`))
	}))
	defer server5.Close()

	client5, _ := NewClientWithoutAuth(server5.URL)
	_, _, err = client5.Download(context.Background(), "test", "test")
	if !IsInternalServerError(err) {
		t.Error("Expected InternalServerError")
	}

	// Test Retryable
	if !IsRetryable(err) {
		t.Error("Expected retryable error")
	}
}

func TestClient_NewClientValidation(t *testing.T) {
	// Test empty baseURL
	_, err := NewClient(Config{BaseURL: ""})
	if err == nil {
		t.Error("Expected error for empty baseURL")
	}

	// Test baseURL with only slashes
	_, err = NewClient(Config{BaseURL: "///"})
	if err == nil {
		t.Error("Expected error for baseURL with only slashes")
	}

	// Test auth token required when auth type is set
	_, err = NewClient(Config{
		BaseURL:   "http://localhost:8080",
		AuthType:  AuthTypeBearer,
		AuthToken: "",
	})
	if err == nil {
		t.Error("Expected error for missing auth token")
	}

	// Test valid client creation
	client, err := NewClient(Config{
		BaseURL:   "http://localhost:8080/",
		AuthType:  AuthTypeNone,
		AuthToken: "",
	})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if client.baseURL != "http://localhost:8080" {
		t.Errorf("Expected baseURL without trailing slash, got '%s'", client.baseURL)
	}
}

func TestClient_ContextCancellation(t *testing.T) {
	client, _ := NewClientWithoutAuth("http://localhost:8080")

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := client.Upload(ctx, bytes.NewBufferString("test"), UploadOptions{Namespace: "test", TenantID: "test"})
	if err == nil {
		t.Error("Expected error for cancelled context")
	}
}

