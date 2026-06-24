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

// ComputeHMAC computes HMAC-SHA256 signature for app authentication
// Signature format: method\npath\nquery\nbody_hash\ntimestamp\nnonce
// where body_hash is the hex-encoded SHA256 hash of the request body
func ComputeHMAC(method, path, query string, body []byte, timestamp int64, nonce, secret string) string {
	// 空 body 时使用空字符串，与服务端 buildSignData 一致
	bodyHashHex := ""
	if len(body) > 0 {
		bodyHash := sha256.Sum256(body)
		bodyHashHex = hex.EncodeToString(bodyHash[:])
	}

	// Build signature message
	message := fmt.Sprintf("%s\n%s\n%s\n%s\n%d\n%s",
		strings.ToUpper(method), path, query, bodyHashHex, timestamp, nonce)

	// Compute HMAC-SHA256
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(message))
	signature := hex.EncodeToString(h.Sum(nil))

	return signature
}

// BuildAuthHeaders builds authentication headers for HMAC-based app authentication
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
