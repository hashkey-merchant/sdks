package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

func TestComputeHMAC_DeterministicWithEmptyBody(t *testing.T) {
	got := ComputeHMAC("get", "/api/v1/merchant/payments", "payment_request_id=pr_1", nil, 1700000000, "nonce123", "secret")

	// Recompute the expected signature independently.
	message := "GET\n/api/v1/merchant/payments\npayment_request_id=pr_1\n\n1700000000\nnonce123"
	h := hmac.New(sha256.New, []byte("secret"))
	h.Write([]byte(message))
	want := hex.EncodeToString(h.Sum(nil))

	if got != want {
		t.Fatalf("signature mismatch:\n got=%s\nwant=%s", got, want)
	}
}

func TestComputeHMAC_BodyHashIncluded(t *testing.T) {
	body := []byte(`{"a":1}`)
	bodyHash := sha256.Sum256(body)
	bodyHashHex := hex.EncodeToString(bodyHash[:])

	message := fmt.Sprintf("POST\n/api/v1/merchant/orders\n\n%s\n1700000000\nnonce", bodyHashHex)
	h := hmac.New(sha256.New, []byte("secret"))
	h.Write([]byte(message))
	want := hex.EncodeToString(h.Sum(nil))

	got := ComputeHMAC("POST", "/api/v1/merchant/orders", "", body, 1700000000, "nonce", "secret")
	if got != want {
		t.Fatalf("signature with body mismatch:\n got=%s\nwant=%s", got, want)
	}
}

func TestComputeHMAC_MethodIsUppercased(t *testing.T) {
	lower := ComputeHMAC("post", "/p", "", nil, 1, "n", "s")
	upper := ComputeHMAC("POST", "/p", "", nil, 1, "n", "s")
	if lower != upper {
		t.Fatalf("method case should not affect signature")
	}
}

func TestBuildAuthHeaders_AllHeadersPresent(t *testing.T) {
	headers, err := BuildAuthHeaders("POST", "/api/v1/merchant/orders", "", []byte(`{}`), "app_key", "app_secret")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, key := range []string{"X-App-Key", "X-Signature", "X-Timestamp", "X-Nonce"} {
		if headers[key] == "" {
			t.Errorf("missing header %s", key)
		}
	}
	if headers["X-App-Key"] != "app_key" {
		t.Errorf("X-App-Key = %q, want app_key", headers["X-App-Key"])
	}
	if len(headers["X-Nonce"]) != 32 {
		t.Errorf("X-Nonce should be 16 bytes hex (32 chars), got %d", len(headers["X-Nonce"]))
	}
}

func TestBuildAuthHeaders_NonceIsRandom(t *testing.T) {
	h1, _ := BuildAuthHeaders("GET", "/p", "", nil, "k", "s")
	h2, _ := BuildAuthHeaders("GET", "/p", "", nil, "k", "s")
	if h1["X-Nonce"] == h2["X-Nonce"] {
		t.Fatalf("nonce should differ between calls")
	}
}

func TestBuildAuthHeaders_SignatureMatchesComputeHMAC(t *testing.T) {
	headers, err := BuildAuthHeaders("GET", "/api/v1/merchant/payments", "flow_id=f1", nil, "k", "s")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var ts int64
	fmt.Sscanf(headers["X-Timestamp"], "%d", &ts)
	want := ComputeHMAC("GET", "/api/v1/merchant/payments", "flow_id=f1", nil, ts, headers["X-Nonce"], "s")
	if !strings.EqualFold(headers["X-Signature"], want) {
		t.Fatalf("X-Signature does not match ComputeHMAC")
	}
}
