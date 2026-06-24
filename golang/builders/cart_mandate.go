package builders

import (
	"errors"
	"time"

	"github.com/hashkey-caas/hp2-go-sdk/constants"
	"github.com/hashkey-caas/hp2-go-sdk/types"
)

// CartMandateBuilder provides a fluent API for constructing cart mandates
type CartMandateBuilder struct {
	cartID                       string
	merchantName                 string
	expiry                       time.Time
	items                        []types.DisplayItem
	total                        *types.DisplayItem
	options                      *types.CartOptions
	methodData                   []types.MethodData
	userCartConfirmationRequired bool
	paymentRequestID             string
}

// NewCartMandateBuilder creates a new CartMandateBuilder
func NewCartMandateBuilder() *CartMandateBuilder {
	return &CartMandateBuilder{
		items:      make([]types.DisplayItem, 0),
		methodData: make([]types.MethodData, 0),
	}
}

// SetMerchantName sets merchant information
func (b *CartMandateBuilder) SetMerchantName(merchantName string) *CartMandateBuilder {
	b.merchantName = merchantName
	return b
}

// SetCartID sets a custom cart ID
func (b *CartMandateBuilder) SetCartID(cartID string) *CartMandateBuilder {
	b.cartID = cartID
	return b
}

// SetExpiry sets the cart expiry time
func (b *CartMandateBuilder) SetExpiry(duration time.Duration) *CartMandateBuilder {
	b.expiry = time.Now().Add(duration)
	return b
}

// SetExpiryTime sets the cart expiry time explicitly
func (b *CartMandateBuilder) SetExpiryTime(expiry time.Time) *CartMandateBuilder {
	b.expiry = expiry
	return b
}

// AddDisplayItem adds a line item to the cart
func (b *CartMandateBuilder) AddDisplayItem(label, currency, value string) *CartMandateBuilder {
	b.items = append(b.items, types.DisplayItem{
		Label:    label,
		Currency: currency,
		Value:    value,
	})
	return b
}

// SetTotal sets the total amount
func (b *CartMandateBuilder) SetTotal(label, currency, value string) *CartMandateBuilder {
	b.total = &types.DisplayItem{
		Label:    label,
		Currency: currency,
		Value:    value,
	}
	return b
}

// SetOptions sets optional cart options
func (b *CartMandateBuilder) SetOptions(payerName, payerEmail, shippingInfo string) *CartMandateBuilder {
	b.options = &types.CartOptions{
		PayerName:    payerName,
		PayerEmail:   payerEmail,
		ShippingInfo: shippingInfo,
	}
	return b
}

// SetPaymentRequestID sets the payment request ID (details.id)
func (b *CartMandateBuilder) SetPaymentRequestID(id string) *CartMandateBuilder {
	b.paymentRequestID = id
	return b
}

// SetUserCartConfirmationRequired sets whether user cart confirmation is required
func (b *CartMandateBuilder) SetUserCartConfirmationRequired(required bool) *CartMandateBuilder {
	b.userCartConfirmationRequired = required
	return b
}

// AddPaymentMethod adds a payment method (x402)
func (b *CartMandateBuilder) AddPaymentMethod(
	networkInfo constants.NetworkInfo,
	tokenInfo constants.TokenInfo,
	payTo string,
) *CartMandateBuilder {
	// Get token info
	tokenAddress := tokenInfo.Address
	tokenSymbol := tokenInfo.Symbol

	methodData := types.MethodData{
		SupportedMethods: "https://www.x402.org/",
		Data: &types.X402PaymentMethodData{
			X402Version:     2,
			Network:         string(networkInfo.Name),
			ChainID:         networkInfo.ChainID,
			ContractAddress: tokenAddress,
			PayTo:           payTo,
			Coin:            tokenSymbol,
		},
	}

	b.methodData = append(b.methodData, methodData)
	return b
}

// Build constructs the CartMandate JSON structure in AP2 format
func (b *CartMandateBuilder) Build() (*types.AP2CartMandate, error) {
	// Validate required fields
	if b.cartID == "" {
		return nil, errors.New("cart ID is required (use SetCartID)")
	}
	if b.expiry.IsZero() {
		return nil, errors.New("cart expiry is required (use SetExpiry)")
	}
	if len(b.items) == 0 {
		return nil, errors.New("at least one display item is required")
	}
	if b.total == nil {
		return nil, errors.New("total is required (use SetTotal)")
	}
	if len(b.methodData) == 0 {
		return nil, errors.New("at least one payment method is required")
	}
	if b.merchantName == "" {
		return nil, errors.New("merchant name is required (use SetMerchantInfo)")
	}
	if b.paymentRequestID == "" {
		return nil, errors.New("payment request ID is required (use SetPaymentRequestID)")
	}

	// Convert display items to AP2 PaymentItem format
	displayItems := make([]types.PaymentItem, len(b.items))
	for i, item := range b.items {
		displayItems[i] = types.PaymentItem{
			Label: item.Label,
			Amount: types.PaymentCurrencyAmount{
				Currency: item.Currency,
				Value:    item.Value,
			},
		}
	}

	// Convert total to AP2 PaymentItem format
	totalItem := types.PaymentItem{
		Label: b.total.Label,
		Amount: types.PaymentCurrencyAmount{
			Currency: b.total.Currency,
			Value:    b.total.Value,
		},
	}

	// Build payment details (AP2 PaymentDetailsInit format)
	paymentDetails := types.PaymentDetailsInit{
		ID:           b.paymentRequestID,
		DisplayItems: displayItems,
		Total:        totalItem,
	}

	// Convert method data to AP2 PaymentMethodData format
	ap2MethodData := make([]types.PaymentMethodData, len(b.methodData))
	for i, md := range b.methodData {
		methodData := types.PaymentMethodData{
			SupportedMethods: md.SupportedMethods,
		}
		if md.Data != nil {
			// Convert X402PaymentMethodData to map (Data field is map[string]interface{})
			dataMap := map[string]interface{}{
				"x402Version":      md.Data.X402Version,
				"network":          md.Data.Network,
				"chain_id":         md.Data.ChainID,
				"contract_address": md.Data.ContractAddress,
				"pay_to":           md.Data.PayTo,
				"coin":             md.Data.Coin,
			}
			methodData.Data = dataMap
		}
		ap2MethodData[i] = methodData
	}

	// Build payment request (AP2 PaymentRequest format)
	paymentRequest := types.PaymentRequest{
		MethodData: ap2MethodData,
		Details:    paymentDetails,
	}

	// Build contents (AP2 CartContents format)
	contents := types.CartContents{
		ID:                           b.cartID,
		UserCartConfirmationRequired: b.userCartConfirmationRequired,
		PaymentRequest:               paymentRequest,
		CartExpiry:                   b.expiry.UTC().Format(time.RFC3339),
		MerchantName:                 b.merchantName,
	}

	// Build cart mandate (AP2 CartMandate format, without merchant_authorization - that's added separately)
	cartMandate := &types.AP2CartMandate{
		Contents: contents,
	}

	return cartMandate, nil
}
