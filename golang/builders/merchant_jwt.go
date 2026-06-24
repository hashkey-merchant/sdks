package builders

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/crypto/secp256k1"
	"github.com/golang-jwt/jwt/v5"
)

// MerchantAuthJWT handles creation of merchant authorization JWTs
type MerchantAuthJWT struct {
	privateKey *ecdsa.PrivateKey
}

// NewMerchantAuthJWT creates a new MerchantAuthJWT with a private key
// The private key should be an ECDSA private key for ES256K signing
func NewMerchantAuthJWT(privateKey *ecdsa.PrivateKey) *MerchantAuthJWT {
	return &MerchantAuthJWT{
		privateKey: privateKey,
	}
}

// LoadPrivateKeyFromPEM loads an ECDSA private key from PEM format
// Supports both standard curves (P-256, P-384, P-521) and secp256k1
func LoadPrivateKeyFromPEM(pemData string) (*ecdsa.PrivateKey, error) {
	normalized, err := normalizePrivateKeyInput(pemData)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode([]byte(normalized))
	if block == nil {
		return nil, errors.New("failed to parse PEM block")
	}

	// Try PKCS8 format first (most common for "BEGIN PRIVATE KEY")
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err == nil {
		ecdsaKey, ok := key.(*ecdsa.PrivateKey)
		if !ok {
			return nil, errors.New("private key is not ECDSA")
		}
		return ecdsaKey, nil
	}

	// Try SEC1 format (for "BEGIN EC PRIVATE KEY")
	ecdsaKey, err := x509.ParseECPrivateKey(block.Bytes)
	if err == nil {
		return ecdsaKey, nil
	}

	// Try parsing as secp256k1 private key (manual ASN.1 parsing)
	// secp256k1 is not supported by standard x509 package
	ecdsaKey, err = parseSecp256k1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	return ecdsaKey, nil
}

func normalizePrivateKeyInput(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if strings.Contains(trimmed, "-----BEGIN") {
		return strings.ReplaceAll(trimmed, `\n`, "\n"), nil
	}

	keyBytes, err := os.ReadFile(trimmed)
	if err != nil {
		return "", fmt.Errorf("failed to read merchant private key file: %w", err)
	}
	return strings.TrimSpace(string(keyBytes)), nil
}

// parseSecp256k1PrivateKey parses a secp256k1 private key from SEC1 ASN.1 format
func parseSecp256k1PrivateKey(der []byte) (*ecdsa.PrivateKey, error) {
	// SEC1 ECPrivateKey structure
	type ecPrivateKey struct {
		Version       int
		PrivateKey    []byte
		NamedCurveOID asn1.ObjectIdentifier `asn1:"optional,explicit,tag:0"`
		PublicKey     asn1.BitString        `asn1:"optional,explicit,tag:1"`
	}

	var privKey ecPrivateKey
	if _, err := asn1.Unmarshal(der, &privKey); err != nil {
		return nil, fmt.Errorf("failed to unmarshal private key: %w", err)
	}

	// Check if it's secp256k1 curve (OID: 1.3.132.0.10)
	secp256k1OID := asn1.ObjectIdentifier{1, 3, 132, 0, 10}
	if len(privKey.NamedCurveOID) == 0 || !privKey.NamedCurveOID.Equal(secp256k1OID) {
		return nil, errors.New("not a secp256k1 private key")
	}

	// Create ECDSA private key
	priv := new(ecdsa.PrivateKey)
	priv.Curve = secp256k1.S256()
	priv.D = new(big.Int).SetBytes(privKey.PrivateKey)

	// Derive public key from private key
	priv.PublicKey.Curve = secp256k1.S256()
	priv.PublicKey.X, priv.PublicKey.Y = secp256k1.S256().ScalarBaseMult(privKey.PrivateKey)

	return priv, nil
}

// hashCanonicalJSON computes SHA256 hash of canonical JSON
// Uses json.Marshal with sorted keys and no whitespace
func hashCanonicalJSON(obj interface{}) (string, error) {
	// Marshal with sorted keys and no whitespace (canonical format)
	jsonBytes, err := json.Marshal(obj)
	if err != nil {
		return "", fmt.Errorf("marshal JSON: %w", err)
	}

	// Compute SHA256 hash
	hash := sha256.Sum256(jsonBytes)
	return hex.EncodeToString(hash[:]), nil
}

// Sign creates a signed JWT for merchant authorization
// cartContents should be the CartContents JSON object (as map[string]interface{})
// merchantID is the merchant identifier
func (m *MerchantAuthJWT) Sign(cartContents map[string]interface{}, merchantName string) (string, error) {
	if m.privateKey == nil {
		return "", errors.New("private key is required")
	}
	// Validate that the curve is secp256k1 by checking curve parameters
	// secp256k1 has specific P, N, B, Gx, Gy values
	if m.privateKey.Curve == nil {
		return "", errors.New("private key curve is nil")
	}
	// Check if it's secp256k1 by comparing with known secp256k1 curve
	secp256k1Curve := secp256k1.S256()
	if m.privateKey.Curve.Params().P.Cmp(secp256k1Curve.Params().P) != 0 {
		return "", fmt.Errorf("private key must use secp256k1 curve (got curve with P=%s, expected P=%s)",
			m.privateKey.Curve.Params().P.String(),
			secp256k1Curve.Params().P.String())
	}
	if merchantName == "" {
		return "", errors.New("merchant name is required")
	}

	// Calculate cart hash
	cartHash, err := hashCanonicalJSON(cartContents)
	if err != nil {
		return "", fmt.Errorf("calculate cart hash: %w", err)
	}

	// Build JWT claims
	now := time.Now()
	claims := jwt.MapClaims{
		"iss":       merchantName,                                               // Issuer (merchant identifier)
		"sub":       merchantName,                                               // Subject (merchant identifier)
		"aud":       "HashkeyMerchant",                                          // Audience
		"iat":       now.Unix(),                                                 // Issued at
		"exp":       now.Add(1 * time.Hour).Unix(),                              // Expiration (1 hour)
		"jti":       fmt.Sprintf("JWT-%d-%s", now.Unix(), generateRandomHex(8)), // JWT ID
		"cart_hash": cartHash,                                                   // Cart contents hash
	}

	// Create token with ES256K algorithm
	token := jwt.NewWithClaims(signingMethodES256K, claims)

	// Sign token with private key
	tokenString, err := token.SignedString(m.privateKey)
	if err != nil {
		return "", fmt.Errorf("sign JWT: %w", err)
	}

	return tokenString, nil
}

// generateRandomHex generates a random hex string of specified length
func generateRandomHex(length int) string {
	bytes := make([]byte, length/2)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
