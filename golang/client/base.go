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
	// APIPrefix is the common API prefix for all endpoints.
	APIPrefix = "/api/v1"
)

// BaseClient provides common HTTP client functionality.
type BaseClient struct {
	httpClient *http.Client
	baseURL    string
	apiPrefix  string
}

func NewBaseClient(baseURL string) *BaseClient {
	return &BaseClient{
		httpClient: &http.Client{Timeout: 30 * time.Second},
		baseURL:    baseURL,
		apiPrefix:  APIPrefix,
	}
}

// APIError represents an API error response.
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

// ResponseEnvelope is the standard API response format.
type ResponseEnvelope struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// Do executes the HTTP request with default headers applied.
func (c *BaseClient) Do(req *http.Request) (*http.Response, error) {
	if req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("User-Agent", "github.com/hashkey-merchant/merchant-sdks/golang/0.1.0")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	return resp, nil
}

// ParseResponse unmarshals the standard {code,msg,data} envelope into data,
// or returns an APIError when the response indicates failure.
func (c *BaseClient) ParseResponse(resp *http.Response, data interface{}) error {
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		var envelope ResponseEnvelope
		if err := json.Unmarshal(body, &envelope); err == nil {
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

		bodyPreview := truncate(string(body), 500)
		return &APIError{
			StatusCode: resp.StatusCode,
			ErrorCode:  fmt.Sprintf("%d", resp.StatusCode),
			Message:    fmt.Sprintf("HTTP %d: %s", resp.StatusCode, bodyPreview),
		}
	}

	var envelope ResponseEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		bodyPreview := truncate(string(body), 500)
		return fmt.Errorf("parse response envelope: %w (status: %d, body preview: %s)", err, resp.StatusCode, bodyPreview)
	}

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

// BuildRequest creates an HTTP request with a JSON body. The /api/v1 prefix is
// added automatically when path does not already start with /api/, /merchant/
// or /checkout/.
func (c *BaseClient) BuildRequest(method, path string, body interface{}) (*http.Request, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	fullPath := path
	if !strings.HasPrefix(path, "/api/") && !strings.HasPrefix(path, "/merchant/") && !strings.HasPrefix(path, "/checkout/") {
		fullPath = c.apiPrefix + path
	}

	url := strings.TrimSuffix(c.baseURL, "/") + fullPath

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

// BuildRequestWithFullPath creates an HTTP request when the caller already
// provides the full path (including /api/v1 if applicable).
func (c *BaseClient) BuildRequestWithFullPath(method, fullPath string, body interface{}) (*http.Request, error) {
	url := strings.TrimSuffix(c.baseURL, "/") + fullPath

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

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) > max {
		return s[:max] + "..."
	}
	return s
}
