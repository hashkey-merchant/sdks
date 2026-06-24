// Copyright 2025 Google LLC
// Modifications Copyright 2026 HashKey Merchant
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package types

import (
	"fmt"
	"time"
)

const (
	CartMandateDataKey    = "ap2.mandates.CartMandate"
	IntentMandateDataKey  = "ap2.mandates.IntentMandate"
	PaymentMandateDataKey = "ap2.mandates.PaymentMandate"
)

// PaymentCurrencyAmount represents a currency amount
type PaymentCurrencyAmount struct {
	Currency string `json:"currency"`
	Value    string `json:"value"`
}

// PaymentItem represents a payment line item
type PaymentItem struct {
	Label        string                `json:"label"`
	Amount       PaymentCurrencyAmount `json:"amount"`
	Pending      *bool                 `json:"pending,omitempty"`
	RefundPeriod int                   `json:"refund_period,omitempty"`
}

// PaymentShippingOption represents a shipping option
type PaymentShippingOption struct {
	ID       string                `json:"id"`
	Label    string                `json:"label"`
	Amount   PaymentCurrencyAmount `json:"amount"`
	Selected *bool                 `json:"selected,omitempty"`
}

// PaymentOptions represents payment options
type PaymentOptions struct {
	RequestPayerName  *bool   `json:"request_payer_name,omitempty"`
	RequestPayerEmail *bool   `json:"request_payer_email,omitempty"`
	RequestPayerPhone *bool   `json:"request_payer_phone,omitempty"`
	RequestShipping   *bool   `json:"request_shipping,omitempty"`
	ShippingType      *string `json:"shipping_type,omitempty"`
}

// PaymentMethodData represents payment method data
type PaymentMethodData struct {
	SupportedMethods string                 `json:"supported_methods"`
	Data             map[string]interface{} `json:"data,omitempty"`
}

// PaymentDetailsModifier represents payment details modifier
type PaymentDetailsModifier struct {
	SupportedMethods       string                 `json:"supported_methods"`
	Total                  *PaymentItem           `json:"total,omitempty"`
	AdditionalDisplayItems []PaymentItem          `json:"additional_display_items,omitempty"`
	Data                   map[string]interface{} `json:"data,omitempty"`
}

// PaymentDetailsInit represents payment details initialization
type PaymentDetailsInit struct {
	ID              string                   `json:"id"` //[ID2]
	DisplayItems    []PaymentItem            `json:"display_items"`
	ShippingOptions []PaymentShippingOption  `json:"shipping_options,omitempty"`
	Modifiers       []PaymentDetailsModifier `json:"modifiers,omitempty"`
	Total           PaymentItem              `json:"total"`
}

// PaymentRequest represents a payment request
type PaymentRequest struct {
	MethodData      []PaymentMethodData `json:"method_data"`
	Details         PaymentDetailsInit  `json:"details"`
	Options         *PaymentOptions     `json:"options,omitempty"`
	ShippingAddress *ContactAddress     `json:"shipping_address,omitempty"`
}

// PaymentResponse represents a payment response
type PaymentResponse struct {
	RequestID       string                 `json:"request_id"` //[ID2]
	MethodName      string                 `json:"method_name"`
	Details         map[string]interface{} `json:"details,omitempty"`
	ShippingAddress *ContactAddress        `json:"shipping_address,omitempty"`
	ShippingOption  *PaymentShippingOption `json:"shipping_option,omitempty"`
	PayerName       *string                `json:"payer_name,omitempty"`
	PayerEmail      *string                `json:"payer_email,omitempty"`
	PayerPhone      *string                `json:"payer_phone,omitempty"`
}

// ContactAddress represents a contact address
type ContactAddress struct {
	City              *string  `json:"city,omitempty"`
	Country           *string  `json:"country,omitempty"`
	DependentLocality *string  `json:"dependent_locality,omitempty"`
	Organization      *string  `json:"organization,omitempty"`
	PhoneNumber       *string  `json:"phone_number,omitempty"`
	PostalCode        *string  `json:"postal_code,omitempty"`
	Recipient         *string  `json:"recipient,omitempty"`
	Region            *string  `json:"region,omitempty"`
	SortingCode       *string  `json:"sorting_code,omitempty"`
	AddressLine       []string `json:"address_line,omitempty"`
}

// CartContents represents cart contents
type CartContents struct {
	ID                           string         `json:"id"` //[ID1]
	UserCartConfirmationRequired bool           `json:"user_cart_confirmation_required"`
	PaymentRequest               PaymentRequest `json:"payment_request"`
	CartExpiry                   string         `json:"cart_expiry"`
	MerchantName                 string         `json:"merchant_name"`
}

// AP2CartMandate represents an AP2 cart mandate
type AP2CartMandate struct {
	Contents              CartContents `json:"contents"`
	MerchantAuthorization *string      `json:"merchant_authorization,omitempty"`
}

// PaymentMandateContents represents payment mandate contents
type PaymentMandateContents struct {
	PaymentMandateID    string          `json:"payment_mandate_id"` // payment_request_id [ID2=ID4]
	PaymentDetailsID    string          `json:"payment_details_id"` // frontend random request_id [ID5]
	PaymentDetailsTotal PaymentItem     `json:"payment_details_total"`
	PaymentResponse     PaymentResponse `json:"payment_response"`
	MerchantAgent       string          `json:"merchant_agent"`
	Timestamp           string          `json:"timestamp,omitempty"`
}

// NewPaymentMandateContents creates a new PaymentMandateContents with current timestamp
func NewPaymentMandateContents() *PaymentMandateContents {
	return &PaymentMandateContents{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

// AP2PaymentMandate represents an AP2 payment mandate
// This is the structure expected by the API endpoint
type AP2PaymentMandate struct {
	PaymentMandateContents PaymentMandateContents `json:"payment_mandate_contents"`
	// UserAuthorization is a base64_url-encoded verifiable presentation of a verifiable
	// credential signing over the cart_mandate and payment_mandate_hashes.
	UserAuthorization *string `json:"user_authorization,omitempty"`
}

// ValidateRequiredFields validates that all required fields are present
func (pm AP2PaymentMandate) ValidateRequiredFields() error {
	contents := pm.PaymentMandateContents
	if contents.PaymentMandateID == "" {
		return fmt.Errorf("payment_mandate_id is required")
	}
	if contents.PaymentDetailsID == "" {
		return fmt.Errorf("payment_details_id is required")
	}
	if contents.MerchantAgent == "" {
		return fmt.Errorf("merchant_agent is required")
	}
	if contents.PaymentDetailsTotal.Label == "" {
		return fmt.Errorf("payment_details_total is required")
	}
	if contents.PaymentResponse.RequestID == "" {
		return fmt.Errorf("payment_response is required")
	}
	return nil
}
