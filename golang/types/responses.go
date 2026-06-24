package types

// LoginResponse represents the response from user login
type LoginResponse struct {
	UserID       string `json:"user_id"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// RefreshTokenResponse represents the response from token refresh
type RefreshTokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// UserInfoResponse represents user profile information
type UserInfoResponse struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	// Add other fields as needed
}

// CreateCartMandateResponse represents the response from creating a cart mandate
type CreateCartMandateResponse struct {
	PaymentRequestID string `json:"payment_request_id"`
	PaymentURL       string `json:"payment_url"`
}

// GetCartMandateByFlowIDResponse represents the response from getting cart mandate by flow ID
type GetCartMandateByFlowIDResponse struct {
	PaymentRequestID string                 `json:"payment_request_id"`
	CartMandate      map[string]interface{} `json:"cartmandate"`
	Status           string                 `json:"status"`
	Amount           string                 `json:"amount"`
}

// CartMandatePaymentRecord represents one record returned by cart mandate payment query APIs.
// The server may evolve this payload, so map is used to preserve forward compatibility.
type CartMandatePaymentRecord map[string]interface{}

// PaymentItemResponse represents a single-pay payment record (merchant API and public API).
type PaymentItemResponse struct {
	PaymentRequestID string  `json:"payment_request_id"`
	RequestID        string  `json:"request_id"`
	TokenAddress    string  `json:"token_address"`
	FlowID          string  `json:"flow_id"`
	AppKey          string  `json:"app_key"`
	Amount          string  `json:"amount"`
	USDAmount       string  `json:"usd_amount,omitempty"`
	Token           string  `json:"token"`
	Chain           string  `json:"chain"`
	Network         string  `json:"network"`
	ExtraProtocol   string  `json:"extra_protocol,omitempty"`
	Status          string  `json:"status"`
	StatusReason    *string `json:"status_reason,omitempty"`
	PayerAddress   string  `json:"payer_address"`
	ToPayAddress   string  `json:"to_pay_address"`
	TxSignature    string  `json:"tx_signature,omitempty"`
	BroadcastAt    *string `json:"broadcast_at,omitempty"`
	GasLimit       uint64  `json:"gas_limit,omitempty"`
	GasFeeAmount   string  `json:"gas_fee_amount,omitempty"`
	GasFee         string  `json:"gas_fee,omitempty"`
	DeadlineTime   string  `json:"deadline_time,omitempty"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
	CompletedAt    string  `json:"completed_at,omitempty"`
	IncludedAt     string  `json:"included_at,omitempty"`
}

// PaymentChainConfigResponse represents the chain configuration response
type PaymentChainConfigResponse struct {
	Networks []NetworkConfig `json:"networks"`
	Tokens   []TokenConfig   `json:"tokens"`
}

// NetworkConfig represents network configuration
type NetworkConfig struct {
	ChainID     int64  `json:"chain_id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	IsTestnet   bool   `json:"is_testnet"`
	IconURL     string `json:"icon_url,omitempty"`
}

// TokenConfig represents token configuration
type TokenConfig struct {
	ChainID         int64  `json:"chain_id"`
	Symbol          string `json:"symbol"`
	Name            string `json:"name"`
	Address         string `json:"address"`
	Decimals        int32  `json:"decimals"`
	Version         string `json:"version"`
	PaymentProtocol string `json:"payment_protocol"`
	IconURL         string `json:"icon_url,omitempty"`
	Permit2Spender  string `json:"permit2_spender,omitempty"`
}

// EstimateGasFeeResponse represents the gas fee estimation response
type EstimateGasFeeResponse struct {
	GasFee           string `json:"gas_fee"`
	GasLimit         string `json:"gas_limit"`
	NativeTokenPrice string `json:"native_token_price"`
	ChainID          int64  `json:"chain_id"`
}

// SubmitPaymentMandateResponse represents the response from submitting a payment mandate
type SubmitPaymentMandateResponse struct {
	FlowID      string                 `json:"flow_id"`
	TxSignature string                 `json:"tx_signature,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// GetPaymentByFlowIDResponse represents the payment status response
type GetPaymentByFlowIDResponse struct {
	PaymentID      string  `json:"payment_id"`
	AppKey         string  `json:"app_key"`
	Amount         string  `json:"amount"`
	Token          string  `json:"token"`
	Network        string  `json:"network"`
	ExtraProtocol  string  `json:"extra_protocol"`
	Status         string  `json:"status"`
	StatusReason   string  `json:"status_reason,omitempty"`
	PayerAddress   string  `json:"payer_address"`
	ToPayAddress   string  `json:"to_pay_address"`
	TxSignature    string  `json:"tx_signature,omitempty"`
	GasLimit       *uint64 `json:"gas_limit,omitempty"` // Use pointer to handle null values
	GasFee         string  `json:"gas_fee,omitempty"`
	DeadlineTime   string  `json:"deadline_time,omitempty"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
	CompletedAt    string  `json:"completed_at,omitempty"`
}

// MultiPayPaymentRecord represents a single payment record in paginated multi-pay response.
type MultiPayPaymentRecord struct {
	RequestID      string  `json:"request_id"`
	FlowID         string  `json:"flow_id"`
	AppKey         string  `json:"app_key"`
	Amount         string  `json:"amount"`
	Token          string  `json:"token"`
	Network        string  `json:"network"`
	ExtraProtocol  string  `json:"extra_protocol,omitempty"`
	Status         string  `json:"status"`
	StatusReason   *string `json:"status_reason,omitempty"`
	PayerAddress   string  `json:"payer_address"`
	ToPayAddress   string  `json:"to_pay_address"`
	TxSignature    string  `json:"tx_signature,omitempty"`
	BroadcastAt    *string `json:"broadcast_at,omitempty"`
	GasLimit       uint64  `json:"gas_limit,omitempty"`
	GasFee         string  `json:"gas_fee,omitempty"`
	DeadlineTime   string  `json:"deadline_time,omitempty"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
	CompletedAt    *string `json:"completed_at,omitempty"`
}

// GetMultiPayPaymentsResponse represents the paginated multi-pay payments response.
type GetMultiPayPaymentsResponse struct {
	List     []MultiPayPaymentRecord `json:"list"`
	Total    int64                   `json:"total"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
}

// MerchantPaymentsRecordsResponse is the paginated response for GET /merchant/payments/reusable (by cart_mandate_id or flow_id).
type MerchantPaymentsRecordsResponse struct {
	List     []PaymentItemResponse `json:"list"`
	Total    int64                 `json:"total"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"page_size"`
}

// AppDetailResponse represents the app detail response
type AppDetailResponse struct {
	AppID     string `json:"app_id"`     // 应用ID
	AppKey    string `json:"app_key"`    // 应用密钥
	AppName   string `json:"app_name"`   // 应用名称
	AppSecret string `json:"app_secret"` // 应用密钥
	CreatedAt int64  `json:"created_at"` // 创建时间（Unix时间戳）
}

// ListAppsResponse represents the app list response
type ListAppsResponse struct {
	Apps []AppSummary `json:"apps"` // 应用列表
}

// AppSummary represents a single app summary
type AppSummary struct {
	AppID     string `json:"app_id"`     // 应用ID
	AppKey    string `json:"app_key"`    // 应用密钥
	AppName   string `json:"app_name"`   // 应用名称
	CreatedAt int64  `json:"created_at"` // 创建时间（Unix时间戳）
}
