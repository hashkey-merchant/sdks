package builders

import (
	"testing"
	"time"

	"github.com/hashkey-merchant/merchant-sdks/golang/constants"
)

func validBuilder() *CartMandateBuilder {
	usdc, _ := constants.GetTokenInfo(constants.SepoliaInfo, "USDC")
	return NewCartMandateBuilder().
		SetMerchantName("Demo Store").
		SetCartID("cart_1").
		SetPaymentRequestID("pr_1").
		SetExpiry(time.Hour).
		AddPaymentMethod(constants.SepoliaInfo, usdc, "0xPayTo").
		AddDisplayItem("Item A", "USD", "1.00").
		SetTotal("Total", "USD", "1.00")
}

func TestBuild_Success(t *testing.T) {
	m, err := validBuilder().Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Contents.ID != "cart_1" {
		t.Errorf("cart ID = %q, want cart_1", m.Contents.ID)
	}
	if m.Contents.MerchantName != "Demo Store" {
		t.Errorf("merchant name = %q", m.Contents.MerchantName)
	}
	if m.Contents.PaymentRequest.Details.ID != "pr_1" {
		t.Errorf("payment request ID = %q, want pr_1", m.Contents.PaymentRequest.Details.ID)
	}
	if len(m.Contents.PaymentRequest.MethodData) != 1 {
		t.Fatalf("method data len = %d, want 1", len(m.Contents.PaymentRequest.MethodData))
	}
	if len(m.Contents.PaymentRequest.Details.DisplayItems) != 1 {
		t.Errorf("display items len = %d, want 1", len(m.Contents.PaymentRequest.Details.DisplayItems))
	}
	if m.Contents.PaymentRequest.Details.Total.Amount.Value != "1.00" {
		t.Errorf("total value = %q, want 1.00", m.Contents.PaymentRequest.Details.Total.Amount.Value)
	}
	if _, err := time.Parse(time.RFC3339, m.Contents.CartExpiry); err != nil {
		t.Errorf("cart expiry not RFC3339: %q (%v)", m.Contents.CartExpiry, err)
	}
	if m.MerchantAuthorization != nil {
		t.Errorf("merchant_authorization must be nil before signing")
	}
}

func TestBuild_PaymentMethodData(t *testing.T) {
	m, err := validBuilder().Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	md := m.Contents.PaymentRequest.MethodData[0]
	if md.SupportedMethods != "https://www.x402.org/" {
		t.Errorf("supported_methods = %q", md.SupportedMethods)
	}
	if md.Data["chain_id"].(int64) != int64(11155111) {
		t.Errorf("chain_id = %v, want 11155111", md.Data["chain_id"])
	}
	if md.Data["pay_to"] != "0xPayTo" {
		t.Errorf("pay_to = %v", md.Data["pay_to"])
	}
	if md.Data["coin"] != "USDC" {
		t.Errorf("coin = %v, want USDC", md.Data["coin"])
	}
}

func TestBuild_ValidationErrors(t *testing.T) {
	usdc, _ := constants.GetTokenInfo(constants.SepoliaInfo, "USDC")

	tests := map[string]func() *CartMandateBuilder{
		"missing cart ID": func() *CartMandateBuilder {
			b := validBuilder()
			b.cartID = ""
			return b
		},
		"missing expiry": func() *CartMandateBuilder {
			return NewCartMandateBuilder().
				SetMerchantName("S").SetCartID("c").SetPaymentRequestID("p").
				AddPaymentMethod(constants.SepoliaInfo, usdc, "0x").
				AddDisplayItem("a", "USD", "1").SetTotal("t", "USD", "1")
		},
		"missing items": func() *CartMandateBuilder {
			return NewCartMandateBuilder().
				SetMerchantName("S").SetCartID("c").SetPaymentRequestID("p").SetExpiry(time.Hour).
				AddPaymentMethod(constants.SepoliaInfo, usdc, "0x").SetTotal("t", "USD", "1")
		},
		"missing total": func() *CartMandateBuilder {
			return NewCartMandateBuilder().
				SetMerchantName("S").SetCartID("c").SetPaymentRequestID("p").SetExpiry(time.Hour).
				AddPaymentMethod(constants.SepoliaInfo, usdc, "0x").AddDisplayItem("a", "USD", "1")
		},
		"missing payment method": func() *CartMandateBuilder {
			return NewCartMandateBuilder().
				SetMerchantName("S").SetCartID("c").SetPaymentRequestID("p").SetExpiry(time.Hour).
				AddDisplayItem("a", "USD", "1").SetTotal("t", "USD", "1")
		},
		"missing merchant name": func() *CartMandateBuilder {
			return NewCartMandateBuilder().
				SetCartID("c").SetPaymentRequestID("p").SetExpiry(time.Hour).
				AddPaymentMethod(constants.SepoliaInfo, usdc, "0x").
				AddDisplayItem("a", "USD", "1").SetTotal("t", "USD", "1")
		},
		"missing payment request ID": func() *CartMandateBuilder {
			return NewCartMandateBuilder().
				SetMerchantName("S").SetCartID("c").SetExpiry(time.Hour).
				AddPaymentMethod(constants.SepoliaInfo, usdc, "0x").
				AddDisplayItem("a", "USD", "1").SetTotal("t", "USD", "1")
		},
	}

	for name, build := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := build().Build(); err == nil {
				t.Errorf("expected validation error for %q", name)
			}
		})
	}
}

func TestSetExpiryTime(t *testing.T) {
	fixed := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	m, err := validBuilder().SetExpiryTime(fixed).Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Contents.CartExpiry != "2030-01-02T03:04:05Z" {
		t.Errorf("cart expiry = %q, want 2030-01-02T03:04:05Z", m.Contents.CartExpiry)
	}
}
