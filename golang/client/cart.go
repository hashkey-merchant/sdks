package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"

	"github.com/hashkey-caas/hp2-go-sdk/auth"
	"github.com/hashkey-caas/hp2-go-sdk/builders"
	"github.com/hashkey-caas/hp2-go-sdk/types"
)

// CartClient handles cart mandate operations with HMAC authentication
type CartClient struct {
	baseClient            *BaseClient
	appKey                string
	appSecret             string
	merchantPrivateKeyPEM string // PEM format private key for merchant JWT signing
}

// MultiPayCartClient handles multi-pay cart mandate operations.
type MultiPayCartClient struct {
	inner *CartClient
}

// NewCartClient creates a new CartClient for the default cart-mandate endpoint.
// merchantPrivateKeyPEM is optional.
func NewCartClient(baseURL, appKey, appSecret string, merchantPrivateKeyPEM ...string) *CartClient {
	var keyPEM string
	if len(merchantPrivateKeyPEM) > 0 && merchantPrivateKeyPEM[0] != "" {
		keyPEM = merchantPrivateKeyPEM[0]
	}

	return &CartClient{
		baseClient:            NewBaseClient(baseURL),
		appKey:                appKey,
		appSecret:             appSecret,
		merchantPrivateKeyPEM: keyPEM,
	}
}

// NewMultiPayCartClient creates a client for multi-pay cart endpoints.
// merchantPrivateKeyPEM is optional.
func NewMultiPayCartClient(baseURL, appKey, appSecret string, merchantPrivateKeyPEM ...string) *MultiPayCartClient {
	return &MultiPayCartClient{
		inner: NewCartClient(baseURL, appKey, appSecret, merchantPrivateKeyPEM...),
	}
}

// CreateCartMandateRequest represents the request to create a cart mandate
type CreateCartMandateRequest struct {
	CartMandate types.AP2CartMandate `json:"cart_mandate"`
	RedirectURL string               `json:"redirect_url,omitempty"`
	WebhookURL  string               `json:"webhook_url,omitempty"`
}

// CreateOrder creates an order (single-pay) via the merchant API (POST /merchant/orders).
func (c *CartClient) CreateOrder(ctx context.Context, cartMandate *types.AP2CartMandate, redirectURL string) (*types.CreateCartMandateResponse, error) {
	return c.createOrderWithPath(ctx, cartMandate, redirectURL, routeMerchantOrders)
}

func (c *CartClient) createOrderWithPath(ctx context.Context, cartMandate *types.AP2CartMandate, redirectURL, path string) (*types.CreateCartMandateResponse, error) {
	if cartMandate == nil {
		return nil, fmt.Errorf("cart mandate is required")
	}

	// Extract merchant Name from cart mandate (from contents.id or merchant info)
	merchantName := extractMerchantNameFromAP2(*cartMandate)
	if merchantName == "" {
		return nil, fmt.Errorf("merchant Name is required (should be in cart mandate contents.id)")
	}

	// Get merchant private key (from client or environment)
	merchantPrivateKeyPEM := c.merchantPrivateKeyPEM
	if merchantPrivateKeyPEM == "" {
		merchantPrivateKeyPEM = os.Getenv("HP2_MERCHANT_PRIVATE_KEY")
	}
	if merchantPrivateKeyPEM == "" {
		return nil, fmt.Errorf("merchant private key is required (set in NewCartClient or HP2_MERCHANT_PRIVATE_KEY env var)")
	}

	// Parse private key
	privateKey, err := builders.LoadPrivateKeyFromPEM(merchantPrivateKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("failed to load merchant private key: %w", err)
	}

	// Create merchant JWT signer
	jwtSigner := builders.NewMerchantAuthJWT(privateKey)

	// Convert contents to map for signing (merchant_authorization signs over contents)
	contentsBytes, err := json.Marshal(cartMandate.Contents)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal contents: %w", err)
	}
	var contentsMap map[string]interface{}
	if err := json.Unmarshal(contentsBytes, &contentsMap); err != nil {
		return nil, fmt.Errorf("failed to unmarshal contents: %w", err)
	}

	// Generate merchant authorization JWT
	merchantAuth, err := jwtSigner.Sign(contentsMap, merchantName)
	if err != nil {
		return nil, fmt.Errorf("failed to sign merchant authorization: %w", err)
	}

	// Add merchant_authorization to cart mandate
	cartMandate.MerchantAuthorization = &merchantAuth

	reqBody := CreateCartMandateRequest{
		CartMandate: *cartMandate,
		RedirectURL: redirectURL,
	}

	// Serialize request body for HMAC signing
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request body: %w", err)
	}

	// Build request (merchant endpoint, use full path)
	// Note: We need to manually build the request because we need bodyBytes for HMAC signing
	req, err := http.NewRequestWithContext(ctx, "POST", c.baseClient.baseURL+path, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	// Add HMAC authentication headers
	headers, err := auth.BuildAuthHeaders("POST", path, "", bodyBytes, c.appKey, c.appSecret)
	if err != nil {
		return nil, fmt.Errorf("build auth headers: %w", err)
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("Content-Type", "application/json")

	// Make request
	resp, err := c.baseClient.Do(req)
	if err != nil {
		return nil, err
	}

	var createResp types.CreateCartMandateResponse
	if err := c.baseClient.ParseResponse(resp, &createResp); err != nil {
		return nil, err
	}

	return &createResp, nil
}

// CreateOrderReusable creates a reusable order via the merchant API (POST /merchant/orders/reusable).
func (c *MultiPayCartClient) CreateOrderReusable(ctx context.Context, cartMandate *types.AP2CartMandate, redirectURL string) (*types.CreateCartMandateResponse, error) {
	return c.inner.createOrderWithPath(ctx, cartMandate, redirectURL, routeMerchantOrdersReusable)
}

// GetOrderByFlowID retrieves order information by flow ID (checkout API, no auth).
func (c *CartClient) GetOrderByFlowID(ctx context.Context, flowID string) (*types.GetCartMandateByFlowIDResponse, error) {
	path := fmt.Sprintf(routeCheckoutOrderByFlow, url.PathEscape(flowID))
	req, err := c.baseClient.BuildRequestWithFullPath("GET", path, nil)
	if err != nil {
		return nil, err
	}
	req = req.WithContext(ctx)
	resp, err := c.baseClient.Do(req)
	if err != nil {
		return nil, err
	}
	var getResp types.GetCartMandateByFlowIDResponse
	if err := c.baseClient.ParseResponse(resp, &getResp); err != nil {
		return nil, err
	}
	return &getResp, nil
}

// GetOrderByFlowID on MultiPayCartClient delegates to inner.
func (c *MultiPayCartClient) GetOrderByFlowID(ctx context.Context, flowID string) (*types.GetCartMandateByFlowIDResponse, error) {
	return c.inner.GetOrderByFlowID(ctx, flowID)
}

// --- Merchant API: single-pay payments (GET /merchant/payments) ---

// QueryPaymentsByCartMandateID queries single-pay payments by cart_mandate_id (merchant API).
func (c *CartClient) QueryPaymentsByCartMandateID(ctx context.Context, cartMandateID string) ([]types.PaymentItemResponse, error) {
	params := url.Values{}
	params.Set("cart_mandate_id", cartMandateID)
	path := routeMerchantPayments
	req, err := c.buildAuthedGetRequest(ctx, path, params)
	if err != nil {
		return nil, err
	}
	resp, err := c.baseClient.Do(req)
	if err != nil {
		return nil, err
	}
	var list []types.PaymentItemResponse
	if err := c.baseClient.ParseResponse(resp, &list); err != nil {
		return nil, err
	}
	return list, nil
}

// QueryPaymentByPaymentRequestID queries a single payment by payment_request_id (merchant API).
func (c *CartClient) QueryPaymentByPaymentRequestID(ctx context.Context, paymentRequestID string) (*types.PaymentItemResponse, error) {
	params := url.Values{}
	params.Set("payment_request_id", paymentRequestID)
	path := routeMerchantPayments
	req, err := c.buildAuthedGetRequest(ctx, path, params)
	if err != nil {
		return nil, err
	}
	resp, err := c.baseClient.Do(req)
	if err != nil {
		return nil, err
	}
	var item types.PaymentItemResponse
	if err := c.baseClient.ParseResponse(resp, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// QueryPaymentByFlowID queries a single payment by flow_id (merchant API).
func (c *CartClient) QueryPaymentByFlowID(ctx context.Context, flowID string) (*types.PaymentItemResponse, error) {
	params := url.Values{}
	params.Set("flow_id", flowID)
	path := routeMerchantPayments
	req, err := c.buildAuthedGetRequest(ctx, path, params)
	if err != nil {
		return nil, err
	}
	resp, err := c.baseClient.Do(req)
	if err != nil {
		return nil, err
	}
	var item types.PaymentItemResponse
	if err := c.baseClient.ParseResponse(resp, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// QueryReusablePaymentsByCartMandateID queries reusable payments by cart_mandate_id with pagination (merchant API).
func (c *CartClient) QueryReusablePaymentsByCartMandateID(ctx context.Context, cartMandateID string, page, pageSize int) (*types.MerchantPaymentsRecordsResponse, error) {
	params := url.Values{}
	params.Set("cart_mandate_id", cartMandateID)
	if page > 0 {
		params.Set("page", fmt.Sprintf("%d", page))
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	path := routeMerchantPaymentsReusable
	req, err := c.buildAuthedGetRequest(ctx, path, params)
	if err != nil {
		return nil, err
	}
	resp, err := c.baseClient.Do(req)
	if err != nil {
		return nil, err
	}
	var result types.MerchantPaymentsRecordsResponse
	if err := c.baseClient.ParseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// QueryReusablePaymentsByFlowID queries reusable payments by flow_id with pagination (merchant API).
func (c *CartClient) QueryReusablePaymentsByFlowID(ctx context.Context, flowID string, page, pageSize int) (*types.MerchantPaymentsRecordsResponse, error) {
	params := url.Values{}
	params.Set("flow_id", flowID)
	if page > 0 {
		params.Set("page", fmt.Sprintf("%d", page))
	}
	if pageSize > 0 {
		params.Set("page_size", fmt.Sprintf("%d", pageSize))
	}
	path := routeMerchantPaymentsReusable
	req, err := c.buildAuthedGetRequest(ctx, path, params)
	if err != nil {
		return nil, err
	}
	resp, err := c.baseClient.Do(req)
	if err != nil {
		return nil, err
	}
	var result types.MerchantPaymentsRecordsResponse
	if err := c.baseClient.ParseResponse(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// QueryReusablePaymentByRequestID queries a single reusable payment by request_id (merchant API).
func (c *CartClient) QueryReusablePaymentByRequestID(ctx context.Context, requestID string) (*types.PaymentItemResponse, error) {
	params := url.Values{}
	params.Set("request_id", requestID)
	path := routeMerchantPaymentsReusable
	req, err := c.buildAuthedGetRequest(ctx, path, params)
	if err != nil {
		return nil, err
	}
	resp, err := c.baseClient.Do(req)
	if err != nil {
		return nil, err
	}
	var item types.PaymentItemResponse
	if err := c.baseClient.ParseResponse(resp, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

// GetMultiPayPaymentsByFlow queries paginated reusable payments by flow_id (GET /merchant/payments/reusable).
func (c *MultiPayCartClient) GetMultiPayPaymentsByFlow(ctx context.Context, flowID string, page, pageSize int) (*types.MerchantPaymentsRecordsResponse, error) {
	return c.inner.QueryReusablePaymentsByFlowID(ctx, flowID, page, pageSize)
}

// GetMultiPayPaymentsByCart queries paginated reusable payments by cart_mandate_id (GET /merchant/payments/reusable).
func (c *MultiPayCartClient) GetMultiPayPaymentsByCart(ctx context.Context, cartMandateID string, page, pageSize int) (*types.MerchantPaymentsRecordsResponse, error) {
	return c.inner.QueryReusablePaymentsByCartMandateID(ctx, cartMandateID, page, pageSize)
}

// GetMultiPayPaymentByRequestID queries a single reusable payment by request_id (GET /merchant/payments/reusable).
func (c *MultiPayCartClient) GetMultiPayPaymentByRequestID(ctx context.Context, requestID string) (*types.PaymentItemResponse, error) {
	return c.inner.QueryReusablePaymentByRequestID(ctx, requestID)
}

func (c *CartClient) buildAuthedGetRequest(ctx context.Context, path string, query url.Values) (*http.Request, error) {
	rawQuery := query.Encode()
	fullURL := c.baseClient.baseURL + path
	if rawQuery != "" {
		fullURL = fullURL + "?" + rawQuery
	}

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	headers, err := auth.BuildAuthHeaders("GET", path, rawQuery, nil, c.appKey, c.appSecret)
	if err != nil {
		return nil, fmt.Errorf("build auth headers: %w", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	return req, nil
}

// extractMerchantNameFromAP2 extracts merchant identifier from AP2CartMandate.
func extractMerchantNameFromAP2(cartMandate types.AP2CartMandate) string {
	return cartMandate.Contents.MerchantName
}
