package types

// CartMandateBuilderContents is the simplified cart shape consumed by the
// builder; it is later converted to the AP2 CartContents wire format.
type CartMandateBuilderContents struct {
	CartID  string        `json:"cart_id"`
	Expiry  string        `json:"expiry"` // ISO 8601
	Items   []DisplayItem `json:"items"`
	Total   *DisplayItem  `json:"total"`
	Options *CartOptions  `json:"options,omitempty"`
}

// CartMandateBuilderPaymentRequest is the simplified payment-request shape
// consumed by the builder; converted to AP2 PaymentRequest at build time.
type CartMandateBuilderPaymentRequest struct {
	MethodData []MethodData `json:"method_data"`
}

// DisplayItem represents a line item in the cart.
type DisplayItem struct {
	Label    string `json:"label"`
	Currency string `json:"currency"`
	Value    string `json:"value"`
}

// CartOptions represents optional cart configuration.
type CartOptions struct {
	PayerName    string `json:"payer_name,omitempty"`
	PayerEmail   string `json:"payer_email,omitempty"`
	ShippingInfo string `json:"shipping_info,omitempty"`
}

// MethodData represents x402 payment method data used by the builder.
type MethodData struct {
	SupportedMethods string                 `json:"supported_methods"`
	Data             *X402PaymentMethodData `json:"data"`
}

// X402PaymentMethodData represents x402 v2 payment method data.
// ValidAfter / ValidBefore are Unix timestamps encoded as strings.
type X402PaymentMethodData struct {
	X402Version     int    `json:"x402Version"`
	Network         string `json:"network"`
	ChainID         int64  `json:"chain_id"`
	ContractAddress string `json:"contract_address"`
	PayTo           string `json:"pay_to"`
	Coin            string `json:"coin"`
	ValidAfter      string `json:"valid_after"`
	ValidBefore     string `json:"valid_before"`
}
