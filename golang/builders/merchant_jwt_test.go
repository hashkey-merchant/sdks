package builders

import (
	"encoding/asn1"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"strings"
	"testing"

	ethcrypto "github.com/ethereum/go-ethereum/crypto"
)

// sec1ECPrivateKey mirrors the ASN.1 structure parsed by LoadPrivateKeyFromPEM.
type sec1ECPrivateKey struct {
	Version       int
	PrivateKey    []byte
	NamedCurveOID asn1.ObjectIdentifier `asn1:"optional,explicit,tag:0"`
	PublicKey     asn1.BitString        `asn1:"optional,explicit,tag:1"`
}

// newSecp256k1PEM generates a fresh secp256k1 key and returns it as a SEC1 PEM string.
func newSecp256k1PEM(t *testing.T) string {
	t.Helper()
	key, err := ethcrypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	der, err := asn1.Marshal(sec1ECPrivateKey{
		Version:       1,
		PrivateKey:    ethcrypto.FromECDSA(key),
		NamedCurveOID: asn1.ObjectIdentifier{1, 3, 132, 0, 10},
		PublicKey: asn1.BitString{
			Bytes:     ethcrypto.FromECDSAPub(&key.PublicKey),
			BitLength: len(ethcrypto.FromECDSAPub(&key.PublicKey)) * 8,
		},
	})
	if err != nil {
		t.Fatalf("marshal asn1: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}))
}

func TestLoadPrivateKeyFromPEM_RoundTrip(t *testing.T) {
	pemStr := newSecp256k1PEM(t)
	key, err := LoadPrivateKeyFromPEM(pemStr)
	if err != nil {
		t.Fatalf("load key: %v", err)
	}
	if key.Curve.Params().P.Cmp(ethcrypto.S256().Params().P) != 0 {
		t.Errorf("expected secp256k1 curve")
	}
}

func TestMerchantAuthJWT_Sign(t *testing.T) {
	pemStr := newSecp256k1PEM(t)
	key, err := LoadPrivateKeyFromPEM(pemStr)
	if err != nil {
		t.Fatalf("load key: %v", err)
	}

	contents := map[string]interface{}{
		"id":            "cart_1",
		"merchant_name": "Demo Store",
	}
	token, err := NewMerchantAuthJWT(key).Sign(contents, "Demo Store")
	if err != nil {
		t.Fatalf("sign: %v", err)
	}

	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("JWT should have 3 segments, got %d", len(parts))
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	var claims map[string]interface{}
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		t.Fatalf("unmarshal claims: %v", err)
	}

	wantHash, err := hashCanonicalJSON(contents)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	if claims["cart_hash"] != wantHash {
		t.Errorf("cart_hash = %v, want %v", claims["cart_hash"], wantHash)
	}
	if claims["iss"] != "Demo Store" || claims["sub"] != "Demo Store" {
		t.Errorf("iss/sub = %v/%v, want Demo Store", claims["iss"], claims["sub"])
	}
	if claims["aud"] != "HashkeyMerchant" {
		t.Errorf("aud = %v, want HashkeyMerchant", claims["aud"])
	}
}

func TestMerchantAuthJWT_Errors(t *testing.T) {
	pemStr := newSecp256k1PEM(t)
	key, _ := LoadPrivateKeyFromPEM(pemStr)

	if _, err := NewMerchantAuthJWT(nil).Sign(map[string]interface{}{}, "S"); err == nil {
		t.Error("nil private key must error")
	}
	if _, err := NewMerchantAuthJWT(key).Sign(map[string]interface{}{}, ""); err == nil {
		t.Error("empty merchant name must error")
	}
}

func TestLoadPrivateKeyFromPEM_Invalid(t *testing.T) {
	if _, err := LoadPrivateKeyFromPEM("not a pem"); err == nil {
		t.Error("invalid PEM must error")
	}
}
