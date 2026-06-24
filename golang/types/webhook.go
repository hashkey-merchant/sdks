package types

// PaymentNotification represents a webhook payload for payment events sent by the gateway.
// Fields align with the server's notification payload construction.
type PaymentNotification struct {
	// Common fields (present in all event types)
	EventType        string `json:"event_type"`         // always "payment"; outcome determined by Status field
	PaymentRequestID string `json:"payment_request_id"` // Payment request ID (ID2)
	RequestID        string `json:"request_id"`         // Merchant-generated payment request ID (ID5)
	CartMandateID    string `json:"cart_mandate_id"`    // Device/product authorisation ID (ID1)
	PayerAddress     string `json:"payer_address"`      // Payer wallet address
	Amount           string `json:"amount"`             // Amount in token decimals (e.g. USDC 6 decimals)
	Token            string `json:"token"`              // Token symbol (USDC, USDT)
	TokenAddress     string `json:"token_address"`      // Token contract address
	Network          string `json:"network"`            // Network name (sepolia, base-sepolia)
	Status           string `json:"status"`             // Internal payment status string
	CreatedAt        string `json:"created_at"`         // Payment creation time (RFC 3339)

	// payment-successful only
	TxSignature string `json:"tx_signature,omitempty"` // On-chain transaction hash
	CompletedAt string `json:"completed_at,omitempty"` // Completion time (RFC 3339)

	// payment-failed only
	StatusReason string `json:"status_reason,omitempty"` // Failure reason description
}

// Event type constant – the gateway always sends "payment" as the event_type.
// Use the Status field to distinguish successful vs failed outcomes.
const (
	EventPayment = "payment"
)

// Payment status constants – match the gateway's internal status values.
const (
	StatusPaymentSuccessful = "payment-successful"
	StatusPaymentFailed     = "payment-failed"
)
