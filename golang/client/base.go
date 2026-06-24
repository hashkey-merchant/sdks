package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	// APIPrefix is the common API prefix for all endpoints
	APIPrefix = "/api/v1"
)

// BaseClient provides common HTTP client functionality
type BaseClient struct {
	httpClient *http.Client
	baseURL    string
	apiPrefix  string
}

// NewBaseClient creates a new base HTTP client
func NewBaseClient(baseURL string) *BaseClient {
	return &BaseClient{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseURL:   baseURL,
		apiPrefix: APIPrefix,
	}
}

// APIError represents an API error response
type APIError struct {
	StatusCode int
	ErrorCode  string
	Message    string
	RequestID  string
}

func (e *APIError) Error() string {
	if e.ErrorCode != "" {
		return fmt.Sprintf("API error %d (%s): %s", e.StatusCode, e.ErrorCode, e.Message)
	}
	return fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
}

// ResponseEnvelope is the standard API response format
type ResponseEnvelope struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// Do performs an HTTP request and parses the response
func (c *BaseClient) Do(req *http.Request) (*http.Response, error) {
	// Set default headers
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", "github.com/hashkey-caas/hp2-go-sdk/0.1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}

	return resp, nil
}

// ParseResponse parses the response envelope and extracts data or error
func (c *BaseClient) ParseResponse(resp *http.Response, data interface{}) error {
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	// If HTTP status is not 200, try to parse as error envelope first
	// If that fails, return a more helpful error
	if resp.StatusCode != http.StatusOK {
		// Try to parse as standard envelope format
		var envelope ResponseEnvelope
		if err := json.Unmarshal(body, &envelope); err == nil {
			// Successfully parsed as envelope, return API error
			apiErr := &APIError{
				StatusCode: resp.StatusCode,
				ErrorCode:  fmt.Sprintf("%d", envelope.Code),
				Message:    envelope.Msg,
			}
			if envelope.Msg == "" {
				apiErr.Message = http.StatusText(resp.StatusCode)
			}
			return apiErr
		}
		
		// Failed to parse as envelope, return raw error with body preview
		bodyPreview := strings.TrimSpace(string(body))
		if len(bodyPreview) > 500 {
			bodyPreview = bodyPreview[:500] + "..."
		}
		return &APIError{
			StatusCode: resp.StatusCode,
			ErrorCode:  fmt.Sprintf("%d", resp.StatusCode),
			Message:    fmt.Sprintf("HTTP %d: %s", resp.StatusCode, bodyPreview),
		}
	}

	// HTTP status is 200, parse as standard envelope
	var envelope ResponseEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		// Include response body in error for debugging (truncated if too long)
		bodyPreview := strings.TrimSpace(string(body))
		if len(bodyPreview) > 500 {
			bodyPreview = bodyPreview[:500] + "..."
		}
		return fmt.Errorf("parse response envelope: %w (status: %d, body preview: %s)", err, resp.StatusCode, bodyPreview)
	}

	// Check if response indicates an error (code != 0)
	if envelope.Code != 0 {
		apiErr := &APIError{
			StatusCode: resp.StatusCode,
			ErrorCode:  fmt.Sprintf("%d", envelope.Code),
			Message:    envelope.Msg,
		}
		if envelope.Msg == "" {
			apiErr.Message = "unknown error"
		}
		return apiErr
	}

	// Parse data if provided
	if data != nil && envelope.Data != nil {
		dataBytes, err := json.Marshal(envelope.Data)
		if err != nil {
			return fmt.Errorf("marshal data: %w", err)
		}
		if err := json.Unmarshal(dataBytes, data); err != nil {
			return fmt.Errorf("unmarshal data: %w", err)
		}
	}

	return nil
}

// BuildRequest creates an HTTP request with JSON body
// The path should not include the /api/v1 prefix as it will be added automatically
func (c *BaseClient) BuildRequest(method, path string, body interface{}) (*http.Request, error) {
	// Ensure path starts with /
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	// Add API prefix if path doesn't already start with it
	fullPath := path
	if !strings.HasPrefix(path, "/api/") && !strings.HasPrefix(path, "/merchant/") && !strings.HasPrefix(path, "/checkout/") {
		fullPath = c.apiPrefix + path
	}

	// Normalize baseURL (remove trailing slash) and build URL
	baseURL := strings.TrimSuffix(c.baseURL, "/")
	url := baseURL + fullPath

	var bodyReader io.Reader
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	return req, nil
}

// BuildRequestWithFullPath creates an HTTP request with a full path (including /api/v1 if needed)
// Use this for endpoints that need the full path, like public endpoints
func (c *BaseClient) BuildRequestWithFullPath(method, fullPath string, body interface{}) (*http.Request, error) {
	// Normalize baseURL (remove trailing slash) and build URL
	baseURL := strings.TrimSuffix(c.baseURL, "/")
	url := baseURL + fullPath

	var bodyReader io.Reader
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequest(method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	return req, nil
}
