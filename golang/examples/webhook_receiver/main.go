// Example: receive and verify gateway webhook callbacks on the merchant side.
//
// Run with:
//
//	go run ./examples/webhook_receiver/main.go
//
// On startup it also fires a self-test request via sendTestWebhook.
package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/hashkey-merchant/merchant-sdks/golang/types"
	sdkwebhook "github.com/hashkey-merchant/merchant-sdks/golang/webhook"
)

// Load app_secret from env or config in production; never hardcode.
const appSecret = "my-app-secret-for-demo-32chars!!"

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/webhook/payment", handlePaymentWebhook)

	addr := ":18080"
	log.Printf("webhook receiver listening on %s/webhook/payment", addr)
	log.Printf("using app_secret: %q", appSecret)

	go func() {
		time.Sleep(300 * time.Millisecond)
		sendTestWebhook(fmt.Sprintf("http://localhost%s/webhook/payment", addr))
	}()

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server start failed: %v", err)
	}
}

func handlePaymentWebhook(w http.ResponseWriter, r *http.Request) {
	// Raw bytes must be read before any decoding; signature is over the raw body.
	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("[WARN] read body failed: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	sigHeader := r.Header.Get("X-Signature")
	log.Printf("[INFO] callback received  X-Signature=%q  body=%s", sigHeader, rawBody)

	notification, err := sdkwebhook.VerifyAndParseWebhook(rawBody, sigHeader, appSecret, 0)
	if err != nil {
		log.Printf("[ERROR] webhook verification failed: %v", err)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	switch notification.Status {
	case types.StatusPaymentSuccessful:
		log.Printf("[INFO] payment successful")
		log.Printf("  payment_request_id : %s", notification.PaymentRequestID)
		log.Printf("  request_id         : %s", notification.RequestID)
		log.Printf("  cart_mandate_id    : %s", notification.CartMandateID)
		log.Printf("  payer_address      : %s", notification.PayerAddress)
		log.Printf("  amount             : %s %s", notification.Amount, notification.Token)
		log.Printf("  network            : %s", notification.Network)
		log.Printf("  tx_signature       : %s", notification.TxSignature)
		log.Printf("  completed_at       : %s", notification.CompletedAt)
		// TODO: update order status, fulfil, record billing, etc.

	case types.StatusPaymentFailed:
		log.Printf("[INFO] payment failed")
		log.Printf("  payment_request_id : %s", notification.PaymentRequestID)
		log.Printf("  request_id         : %s", notification.RequestID)
		log.Printf("  status_reason      : %s", notification.StatusReason)
		// TODO: notify user, release reserved inventory, etc.

	default:
		log.Printf("[WARN] unknown status=%q, ignoring", notification.Status)
	}

	// Must return HTTP 2xx within 10s, otherwise the gateway will retry.
	w.WriteHeader(http.StatusOK)
}

// sendTestWebhook posts a self-signed callback to the receiver for local demo only.
func sendTestWebhook(targetURL string) {
	payload := types.PaymentNotification{
		EventType:        types.EventPayment,
		PaymentRequestID: "demo_payment_001",
		RequestID:        "demo_request_abc123",
		CartMandateID:    "demo_cart_merchant001",
		PayerAddress:     "0xaF96A09E265f4C04B018F99E86D0D62A5b518755",
		Amount:           "4000000",
		Token:            "USDC",
		Network:          "sepolia",
		Status:           types.StatusPaymentSuccessful,
		CreatedAt:        time.Now().UTC().Format(time.RFC3339),
		TxSignature:      "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890ab",
		CompletedAt:      time.Now().UTC().Format(time.RFC3339),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		log.Fatalf("marshal payload failed: %v", err)
	}

	ts := time.Now().Unix()
	sigHeader := buildSignatureHeader(appSecret, ts, body)

	req, err := http.NewRequest(http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		log.Fatalf("build request failed: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Signature", sigHeader)

	log.Printf("[SENDER] posting test callback -> %s", targetURL)
	log.Printf("[SENDER] X-Signature: %s", sigHeader)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("send request failed: %v", err)
	}
	defer resp.Body.Close()

	log.Printf("[SENDER] response status: %s", resp.Status)
}

// buildSignatureHeader returns the X-Signature value:
//
//	message   = "<unix_sec>.<raw_body>"
//	signature = hex(HMAC-SHA256(appSecret, message))
//	header    = "t=<unix_sec>,v1=<signature>"
func buildSignatureHeader(secret string, ts int64, body []byte) string {
	msg := fmt.Sprintf("%d.%s", ts, body)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(msg))
	sig := hex.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("t=%d,v1=%s", ts, sig)
}
