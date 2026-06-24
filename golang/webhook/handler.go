// Package webhook provides helpers for receiving and verifying gateway webhook callbacks.
//
// # Signature format
//
// The gateway sets the X-Signature header on every callback when the app has an app_secret
// configured. The signing key is the app_secret obtained when the application was created
// (available via GET /users/apps/:app_key).
//
//	X-Signature: t=<unix_seconds>,v1=<hmac_sha256_hex>
//
// The signed message is constructed as:
//
//	message = strconv.FormatInt(timestamp, 10) + "." + string(rawBody)
//	signature = hex(HMAC-SHA256(appSecret, message))
//
// # Replay protection
//
// The timestamp embedded in X-Signature must be within ±5 minutes of the receiver's clock.
// Requests outside this window are rejected.
package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/hashkey-merchant/merchant-sdks/golang/types"
)

const (
	// DefaultMaxAge is the replay-attack protection window (matches the gateway).
	DefaultMaxAge = 5 * time.Minute
)

// ParseWebhook deserialises webhook JSON into PaymentNotification.
func ParseWebhook(body []byte) (*types.PaymentNotification, error) {
	var n types.PaymentNotification
	if err := json.Unmarshal(body, &n); err != nil {
		return nil, fmt.Errorf("parse webhook JSON: %w", err)
	}
	return &n, nil
}

// ParseSignatureHeader parses the X-Signature header value.
//
// Expected format: "t=<unix_sec>,v1=<hmac_hex>"
// Returns the Unix timestamp and the hex-encoded HMAC-SHA256 signature.
func ParseSignatureHeader(headerValue string) (ts int64, sig string, err error) {
	if headerValue == "" {
		return 0, "", errors.New("X-Signature header is missing")
	}
	for _, part := range strings.Split(headerValue, ",") {
		part = strings.TrimSpace(part)
		switch {
		case strings.HasPrefix(part, "t="):
			ts, err = strconv.ParseInt(strings.TrimPrefix(part, "t="), 10, 64)
			if err != nil {
				return 0, "", fmt.Errorf("invalid timestamp in X-Signature: %w", err)
			}
		case strings.HasPrefix(part, "v1="):
			sig = strings.TrimPrefix(part, "v1=")
		}
	}
	if ts == 0 {
		return 0, "", errors.New("missing timestamp (t=) in X-Signature")
	}
	if sig == "" {
		return 0, "", errors.New("missing signature (v1=) in X-Signature")
	}
	return ts, sig, nil
}

// ComputeSignature recomputes the HMAC-SHA256 signature using the same algorithm as the gateway.
//
//	message   = strconv.FormatInt(ts, 10) + "." + string(rawBody)
//	signature = hex(HMAC-SHA256(secret, message))
func ComputeSignature(secret string, ts int64, rawBody []byte) string {
	msg := fmt.Sprintf("%d.%s", ts, rawBody)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(msg))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifySignature verifies the HMAC-SHA256 signature using constant-time comparison.
func VerifySignature(secret string, ts int64, rawBody []byte, receivedSig string) bool {
	expected := ComputeSignature(secret, ts, rawBody)
	return subtle.ConstantTimeCompare([]byte(expected), []byte(receivedSig)) == 1
}

// ValidateTimestamp checks that the timestamp from X-Signature is within maxAge of now.
// Pass 0 for maxAge to use DefaultMaxAge.
func ValidateTimestamp(ts int64, maxAge time.Duration) error {
	if maxAge <= 0 {
		maxAge = DefaultMaxAge
	}
	age := math.Abs(float64(time.Now().Unix() - ts))
	if age > maxAge.Seconds() {
		return fmt.Errorf("timestamp out of tolerance: age=%.0fs, max=%.0fs", age, maxAge.Seconds())
	}
	return nil
}

// VerifyAndParseWebhook is the recommended entry point for handling a gateway webhook.
//
// It:
//  1. Parses the X-Signature header (t=...,v1=... format)
//  2. Validates the timestamp is within the replay-attack window
//  3. Verifies the HMAC-SHA256 signature against rawBody
//  4. Deserialises rawBody into PaymentNotification
//
// Pass maxAge=0 to use DefaultMaxAge (5 minutes).
//
// Security:
//   - secret MUST be non-empty. An empty secret is rejected to prevent a
//     misconfigured deployment from silently disabling signature verification.
//   - signatureHeader MUST be non-empty and the signature MUST verify; a
//     missing/empty X-Signature header is treated as an attack and rejected.
//     This closes the bypass where an attacker omits the header to skip
//     verification and forge fake payment notifications.
func VerifyAndParseWebhook(
	rawBody []byte,
	signatureHeader string,
	secret string,
	maxAge time.Duration,
) (*types.PaymentNotification, error) {
	if secret == "" {
		return nil, errors.New("webhook secret is required: refusing to skip signature verification")
	}
	if signatureHeader == "" {
		return nil, errors.New("webhook signature verification required: X-Signature header is missing")
	}

	ts, sig, err := ParseSignatureHeader(signatureHeader)
	if err != nil {
		return nil, fmt.Errorf("parse X-Signature: %w", err)
	}

	if err := ValidateTimestamp(ts, maxAge); err != nil {
		return nil, fmt.Errorf("replay protection: %w", err)
	}

	if !VerifySignature(secret, ts, rawBody, sig) {
		return nil, errors.New("webhook signature mismatch")
	}

	notification, err := ParseWebhook(rawBody)
	if err != nil {
		return nil, fmt.Errorf("parse webhook: %w", err)
	}
	return notification, nil
}
