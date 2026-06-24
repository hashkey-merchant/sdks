package types

// CartMandateBuilderContents represents cart contents for builder (simplified structure)
// This will be converted to AP2 CartContents format
type CartMandateBuilderContents struct {
	CartID  string        `json:"cart_id"`
	Expiry  string        `json:"expiry"` // ISO 8601 format
	Items   []DisplayItem `json:"items"`
	Total   *DisplayItem  `json:"total"`
	Options *CartOptions  `json:"options,omitempty"`
}

// CartMandateBuilderPaymentRequest represents payment request for builder (simplified structure)
// This will be converted to AP2 PaymentRequest format
type CartMandateBuilderPaymentRequest struct {
	MethodData []MethodData `json:"method_data"`
}

// DisplayItem represents a line item in the cart
type DisplayItem struct {
	Label    string `json:"label"`
	Currency string `json:"currency"`
	Value    string `json:"value"`
}

// CartOptions represents optional cart configuration
type CartOptions struct {
	PayerName    string `json:"payer_name,omitempty"`
	PayerEmail   string `json:"payer_email,omitempty"`
	ShippingInfo string `json:"shipping_info,omitempty"`
}

// MethodData represents x402 payment method data (for builder)
type MethodData struct {
	SupportedMethods string                 `json:"supported_methods"` // "https://www.x402.org/"
	Data             *X402PaymentMethodData `json:"data"`
}

// X402PaymentMethodData represents x402 v2 payment method data
type X402PaymentMethodData struct {
	X402Version     int    `json:"x402Version"` // 2
	Network         string `json:"network"`
	ChainID         int64  `json:"chain_id"`
	ContractAddress string `json:"contract_address"`
	PayTo           string `json:"pay_to"`
	Coin            string `json:"coin"`
	ValidAfter      string `json:"valid_after"`  // Unix timestamp as string
	ValidBefore     string `json:"valid_before"` // Unix timestamp as string
}
