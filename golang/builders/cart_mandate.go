package builders

import (
	"errors"
	"time"

	"github.com/hashkey-merchant/merchant-sdks/golang/constants"
	"github.com/hashkey-merchant/merchant-sdks/golang/types"
)

// CartMandateBuilder provides a fluent API for constructing cart mandates.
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

func NewCartMandateBuilder() *CartMandateBuilder {
	return &CartMandateBuilder{
		items:      make([]types.DisplayItem, 0),
		methodData: make([]types.MethodData, 0),
	}
}

func (b *CartMandateBuilder) SetMerchantName(merchantName string) *CartMandateBuilder {
	b.merchantName = merchantName
	return b
}

func (b *CartMandateBuilder) SetCartID(cartID string) *CartMandateBuilder {
	b.cartID = cartID
	return b
}

// SetExpiry sets the cart expiry as a duration from now.
func (b *CartMandateBuilder) SetExpiry(duration time.Duration) *CartMandateBuilder {
	b.expiry = time.Now().Add(duration)
	return b
}

func (b *CartMandateBuilder) SetExpiryTime(expiry time.Time) *CartMandateBuilder {
	b.expiry = expiry
	return b
}

func (b *CartMandateBuilder) AddDisplayItem(label, currency, value string) *CartMandateBuilder {
	b.items = append(b.items, types.DisplayItem{
		Label:    label,
		Currency: currency,
		Value:    value,
	})
	return b
}

func (b *CartMandateBuilder) SetTotal(label, currency, value string) *CartMandateBuilder {
	b.total = &types.DisplayItem{
		Label:    label,
		Currency: currency,
		Value:    value,
	}
	return b
}

func (b *CartMandateBuilder) SetOptions(payerName, payerEmail, shippingInfo string) *CartMandateBuilder {
	b.options = &types.CartOptions{
		PayerName:    payerName,
		PayerEmail:   payerEmail,
		ShippingInfo: shippingInfo,
	}
	return b
}

// SetPaymentRequestID sets the payment request ID (maps to details.id in AP2).
func (b *CartMandateBuilder) SetPaymentRequestID(id string) *CartMandateBuilder {
	b.paymentRequestID = id
	return b
}

func (b *CartMandateBuilder) SetUserCartConfirmationRequired(required bool) *CartMandateBuilder {
	b.userCartConfirmationRequired = required
	return b
}

// AddPaymentMethod appends an x402 payment method.
func (b *CartMandateBuilder) AddPaymentMethod(
	networkInfo constants.NetworkInfo,
	tokenInfo constants.TokenInfo,
	payTo string,
) *CartMandateBuilder {
	b.methodData = append(b.methodData, types.MethodData{
		SupportedMethods: "https://www.x402.org/",
		Data: &types.X402PaymentMethodData{
			X402Version:     2,
			Network:         string(networkInfo.Name),
			ChainID:         networkInfo.ChainID,
			ContractAddress: tokenInfo.Address,
			PayTo:           payTo,
			Coin:            tokenInfo.Symbol,
		},
	})
	return b
}

// Build constructs the AP2 CartMandate. merchant_authorization is attached later by the client.
func (b *CartMandateBuilder) Build() (*types.AP2CartMandate, error) {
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
		return nil, errors.New("merchant name is required (use SetMerchantName)")
	}
	if b.paymentRequestID == "" {
		return nil, errors.New("payment request ID is required (use SetPaymentRequestID)")
	}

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

	totalItem := types.PaymentItem{
		Label: b.total.Label,
		Amount: types.PaymentCurrencyAmount{
			Currency: b.total.Currency,
			Value:    b.total.Value,
		},
	}

	paymentDetails := types.PaymentDetailsInit{
		ID:           b.paymentRequestID,
		DisplayItems: displayItems,
		Total:        totalItem,
	}

	ap2MethodData := make([]types.PaymentMethodData, len(b.methodData))
	for i, md := range b.methodData {
		methodData := types.PaymentMethodData{SupportedMethods: md.SupportedMethods}
		if md.Data != nil {
			methodData.Data = map[string]interface{}{
				"x402Version":      md.Data.X402Version,
				"network":          md.Data.Network,
				"chain_id":         md.Data.ChainID,
				"contract_address": md.Data.ContractAddress,
				"pay_to":           md.Data.PayTo,
				"coin":             md.Data.Coin,
			}
		}
		ap2MethodData[i] = methodData
	}

	return &types.AP2CartMandate{
		Contents: types.CartContents{
			ID:                           b.cartID,
			UserCartConfirmationRequired: b.userCartConfirmationRequired,
			PaymentRequest: types.PaymentRequest{
				MethodData: ap2MethodData,
				Details:    paymentDetails,
			},
			CartExpiry:   b.expiry.UTC().Format(time.RFC3339),
			MerchantName: b.merchantName,
		},
	}, nil
}
