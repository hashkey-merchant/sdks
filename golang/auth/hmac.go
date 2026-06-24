package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// ComputeHMAC computes the HMAC-SHA256 signature for app authentication.
// Signed message: method\npath\nquery\nbody_hash\ntimestamp\nnonce
// body_hash is the hex SHA256 of the raw request body (empty string when body is empty).
func ComputeHMAC(method, path, query string, body []byte, timestamp int64, nonce, secret string) string {
	bodyHashHex := ""
	if len(body) > 0 {
		bodyHash := sha256.Sum256(body)
		bodyHashHex = hex.EncodeToString(bodyHash[:])
	}

	message := fmt.Sprintf("%s\n%s\n%s\n%s\n%d\n%s",
		strings.ToUpper(method), path, query, bodyHashHex, timestamp, nonce)

	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(message))
	return hex.EncodeToString(h.Sum(nil))
}

// BuildAuthHeaders returns the X-App-Key / X-Signature / X-Timestamp / X-Nonce
// headers required for HMAC-authenticated merchant API calls.
func BuildAuthHeaders(method, path, query string, body []byte, appKey, appSecret string) (map[string]string, error) {
	timestamp := time.Now().Unix()
	nonce, err := generateNonce()
	if err != nil {
		return nil, err
	}
	signature := ComputeHMAC(method, path, query, body, timestamp, nonce, appSecret)

	headers := map[string]string{
		"X-App-Key":   appKey,
		"X-Signature": signature,
		"X-Timestamp": fmt.Sprintf("%d", timestamp),
		"X-Nonce":     nonce,
	}

	return headers, nil
}

func generateNonce() (string, error) {
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	return hex.EncodeToString(nonce), nil
}
