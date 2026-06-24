package constants

// PaymentProtocol represents a payment protocol
type PaymentProtocol string

const (
	// ProtocolEIP3009 is EIP-3009 TransferWithAuthorization
	ProtocolEIP3009 PaymentProtocol = "eip3009"
	// ProtocolPermit2 is Permit2 protocol
	ProtocolPermit2 PaymentProtocol = "permit2"
	// ProtocolEIP2612 is EIP-2612 Permit
	ProtocolEIP2612 PaymentProtocol = "eip2612"
)
