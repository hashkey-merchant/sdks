package webhook

import (
	"strconv"
	"testing"
	"time"
)

const testSecret = "whsec_test"

func signedHeader(secret string, ts int64, body []byte) string {
	return "t=" + strconv.FormatInt(ts, 10) + ",v1=" + ComputeSignature(secret, ts, body)
}

func TestParseSignatureHeader_Valid(t *testing.T) {
	ts, sig, err := ParseSignatureHeader("t=1700000000,v1=abcdef")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ts != 1700000000 {
		t.Errorf("ts = %d, want 1700000000", ts)
	}
	if sig != "abcdef" {
		t.Errorf("sig = %q, want abcdef", sig)
	}
}

func TestParseSignatureHeader_Errors(t *testing.T) {
	cases := map[string]string{
		"empty":        "",
		"no timestamp": "v1=abc",
		"no signature": "t=123",
		"bad ts":       "t=notanumber,v1=abc",
	}
	for name, header := range cases {
		t.Run(name, func(t *testing.T) {
			if _, _, err := ParseSignatureHeader(header); err == nil {
				t.Errorf("expected error for %q", header)
			}
		})
	}
}

func TestComputeAndVerifySignature(t *testing.T) {
	body := []byte(`{"event":"payment"}`)
	ts := int64(1700000000)
	sig := ComputeSignature(testSecret, ts, body)

	if !VerifySignature(testSecret, ts, body, sig) {
		t.Fatalf("valid signature failed to verify")
	}
	if VerifySignature(testSecret, ts, body, sig+"00") {
		t.Errorf("tampered signature should not verify")
	}
	if VerifySignature("wrong_secret", ts, body, sig) {
		t.Errorf("wrong secret should not verify")
	}
	if VerifySignature(testSecret, ts, []byte(`{"event":"x"}`), sig) {
		t.Errorf("tampered body should not verify")
	}
}

func TestValidateTimestamp(t *testing.T) {
	now := time.Now().Unix()
	if err := ValidateTimestamp(now, 0); err != nil {
		t.Errorf("current timestamp should be valid: %v", err)
	}
	if err := ValidateTimestamp(now-10*60, 0); err == nil {
		t.Errorf("10-minute-old timestamp should be rejected with default 5m window")
	}
	if err := ValidateTimestamp(now-10*60, 30*time.Minute); err != nil {
		t.Errorf("10-minute-old timestamp should be valid with 30m window: %v", err)
	}
}

func TestVerifyAndParseWebhook_Success(t *testing.T) {
	body := []byte(`{"event":"payment","data":{"status":"payment-successful"}}`)
	ts := time.Now().Unix()
	header := signedHeader(testSecret, ts, body)

	n, err := VerifyAndParseWebhook(body, header, testSecret, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n == nil {
		t.Fatalf("expected a parsed notification")
	}
}

func TestVerifyAndParseWebhook_Rejections(t *testing.T) {
	body := []byte(`{"event":"payment"}`)
	ts := time.Now().Unix()
	validHeader := signedHeader(testSecret, ts, body)

	t.Run("empty secret rejected", func(t *testing.T) {
		if _, err := VerifyAndParseWebhook(body, validHeader, "", 0); err == nil {
			t.Error("empty secret must be rejected")
		}
	})
	t.Run("missing header rejected", func(t *testing.T) {
		if _, err := VerifyAndParseWebhook(body, "", testSecret, 0); err == nil {
			t.Error("missing X-Signature must be rejected")
		}
	})
	t.Run("bad signature rejected", func(t *testing.T) {
		bad := "t=" + strconv.FormatInt(ts, 10) + ",v1=deadbeef"
		if _, err := VerifyAndParseWebhook(body, bad, testSecret, 0); err == nil {
			t.Error("bad signature must be rejected")
		}
	})
	t.Run("expired timestamp rejected", func(t *testing.T) {
		old := ts - 10*60
		header := signedHeader(testSecret, old, body)
		if _, err := VerifyAndParseWebhook(body, header, testSecret, 0); err == nil {
			t.Error("expired timestamp must be rejected")
		}
	})
}

func TestParseWebhook_InvalidJSON(t *testing.T) {
	if _, err := ParseWebhook([]byte("not json")); err == nil {
		t.Errorf("expected error for invalid JSON")
	}
}
