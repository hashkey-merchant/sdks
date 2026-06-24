package client

import (
	"context"
	"encoding/asn1"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	ethcrypto "github.com/ethereum/go-ethereum/crypto"
	"github.com/hashkey-merchant/merchant-sdks/golang/builders"
	"github.com/hashkey-merchant/merchant-sdks/golang/constants"
	"github.com/hashkey-merchant/merchant-sdks/golang/types"
)

type sec1ECPrivateKey struct {
	Version       int
	PrivateKey    []byte
	NamedCurveOID asn1.ObjectIdentifier `asn1:"optional,explicit,tag:0"`
	PublicKey     asn1.BitString        `asn1:"optional,explicit,tag:1"`
}

func newMerchantKeyPEM(t *testing.T) string {
	t.Helper()
	key, err := ethcrypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	pub := ethcrypto.FromECDSAPub(&key.PublicKey)
	der, err := asn1.Marshal(sec1ECPrivateKey{
		Version:       1,
		PrivateKey:    ethcrypto.FromECDSA(key),
		NamedCurveOID: asn1.ObjectIdentifier{1, 3, 132, 0, 10},
		PublicKey:     asn1.BitString{Bytes: pub, BitLength: len(pub) * 8},
	})
	if err != nil {
		t.Fatalf("marshal asn1: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}))
}

func buildTestMandate(t *testing.T) *types.AP2CartMandate {
	t.Helper()
	usdc, _ := constants.GetTokenInfo(constants.SepoliaInfo, "USDC")
	m, err := builders.NewCartMandateBuilder().
		SetMerchantName("Demo Store").
		SetCartID("cart_1").
		SetPaymentRequestID("pr_1").
		SetExpiry(time.Hour).
		AddPaymentMethod(constants.SepoliaInfo, usdc, "0xPayTo").
		AddDisplayItem("Item", "USD", "1.00").
		SetTotal("Total", "USD", "1.00").
		Build()
	if err != nil {
		t.Fatalf("build mandate: %v", err)
	}
	return m
}

func TestCreateOrderReusable_Success(t *testing.T) {
	var capturedAppKey, capturedSig, capturedPath string
	var capturedBody map[string]interface{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedAppKey = r.Header.Get("X-App-Key")
		capturedSig = r.Header.Get("X-Signature")
		capturedPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&capturedBody)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"code": 0,
			"msg":  "ok",
			"data": map[string]interface{}{
				"payment_request_id": "pr_1",
				"payment_url":        "https://pay.example.com/pr_1",
			},
		})
	}))
	defer srv.Close()

	cartClient := NewMultiPayCartClient(srv.URL, "app_key", "app_secret", newMerchantKeyPEM(t))
	resp, err := cartClient.CreateOrderReusable(context.Background(), buildTestMandate(t), "https://merchant.example.com/redirect")
	if err != nil {
		t.Fatalf("create reusable order: %v", err)
	}

	if resp.PaymentRequestID != "pr_1" {
		t.Errorf("payment_request_id = %q, want pr_1", resp.PaymentRequestID)
	}
	if resp.PaymentURL != "https://pay.example.com/pr_1" {
		t.Errorf("payment_url = %q", resp.PaymentURL)
	}
	if capturedPath != routeMerchantOrdersReusable {
		t.Errorf("request path = %q, want %q", capturedPath, routeMerchantOrdersReusable)
	}
	if capturedAppKey != "app_key" {
		t.Errorf("X-App-Key = %q, want app_key", capturedAppKey)
	}
	if capturedSig == "" {
		t.Errorf("X-Signature header must be set")
	}

	// The request body must carry a signed merchant_authorization.
	cm, ok := capturedBody["cart_mandate"].(map[string]interface{})
	if !ok {
		t.Fatalf("request body missing cart_mandate object")
	}
	if cm["merchant_authorization"] == nil || cm["merchant_authorization"] == "" {
		t.Errorf("cart_mandate.merchant_authorization must be signed and present")
	}
}

func TestQueryPaymentByPaymentRequestID_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("payment_request_id"); got != "pr_1" {
			t.Errorf("query payment_request_id = %q, want pr_1", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"code": 0,
			"msg":  "ok",
			"data": map[string]interface{}{
				"payment_request_id": "pr_1",
				"status":             "payment-successful",
			},
		})
	}))
	defer srv.Close()

	cartClient := NewCartClient(srv.URL, "app_key", "app_secret", newMerchantKeyPEM(t))
	item, err := cartClient.QueryPaymentByPaymentRequestID(context.Background(), "pr_1")
	if err != nil {
		t.Fatalf("query payment: %v", err)
	}
	if item == nil {
		t.Fatalf("expected a payment item")
	}
}

func TestCreateOrder_APIErrorEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"code": 40001,
			"msg":  "invalid merchant",
		})
	}))
	defer srv.Close()

	cartClient := NewCartClient(srv.URL, "app_key", "app_secret", newMerchantKeyPEM(t))
	_, err := cartClient.CreateOrder(context.Background(), buildTestMandate(t), "https://merchant.example.com/redirect")
	if err == nil {
		t.Fatalf("expected API error for non-zero envelope code")
	}
}

func TestCreateOrder_MissingPrivateKey(t *testing.T) {
	cartClient := NewCartClient("https://example.com", "app_key", "app_secret")
	_, err := cartClient.CreateOrder(context.Background(), buildTestMandate(t), "")
	if err == nil {
		t.Fatalf("expected error when merchant private key is missing")
	}
}
