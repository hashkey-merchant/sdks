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

// MerchantAuthJWT signs merchant_authorization JWTs using ES256K.
type MerchantAuthJWT struct {
	privateKey *ecdsa.PrivateKey
}

func NewMerchantAuthJWT(privateKey *ecdsa.PrivateKey) *MerchantAuthJWT {
	return &MerchantAuthJWT{privateKey: privateKey}
}

// LoadPrivateKeyFromPEM parses an ECDSA private key in PKCS8, SEC1 or
// secp256k1 PEM formats. The input may be the PEM string or a path to a PEM file.
func LoadPrivateKeyFromPEM(pemData string) (*ecdsa.PrivateKey, error) {
	normalized, err := normalizePrivateKeyInput(pemData)
	if err != nil {
		return nil, err
	}

	block, _ := pem.Decode([]byte(normalized))
	if block == nil {
		return nil, errors.New("failed to parse PEM block")
	}

	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		ecdsaKey, ok := key.(*ecdsa.PrivateKey)
		if !ok {
			return nil, errors.New("private key is not ECDSA")
		}
		return ecdsaKey, nil
	}

	if ecdsaKey, err := x509.ParseECPrivateKey(block.Bytes); err == nil {
		return ecdsaKey, nil
	}

	// secp256k1 is not supported by crypto/x509; fall back to manual ASN.1.
	ecdsaKey, err := parseSecp256k1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("parse private key: %w", err)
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

// parseSecp256k1PrivateKey parses a secp256k1 private key from SEC1 ASN.1 DER.
func parseSecp256k1PrivateKey(der []byte) (*ecdsa.PrivateKey, error) {
	type ecPrivateKey struct {
		Version       int
		PrivateKey    []byte
		NamedCurveOID asn1.ObjectIdentifier `asn1:"optional,explicit,tag:0"`
		PublicKey     asn1.BitString        `asn1:"optional,explicit,tag:1"`
	}

	var privKey ecPrivateKey
	if _, err := asn1.Unmarshal(der, &privKey); err != nil {
		return nil, fmt.Errorf("unmarshal private key: %w", err)
	}

	// secp256k1 OID = 1.3.132.0.10
	secp256k1OID := asn1.ObjectIdentifier{1, 3, 132, 0, 10}
	if len(privKey.NamedCurveOID) == 0 || !privKey.NamedCurveOID.Equal(secp256k1OID) {
		return nil, errors.New("not a secp256k1 private key")
	}

	priv := new(ecdsa.PrivateKey)
	priv.Curve = secp256k1.S256()
	priv.D = new(big.Int).SetBytes(privKey.PrivateKey)
	priv.PublicKey.Curve = secp256k1.S256()
	priv.PublicKey.X, priv.PublicKey.Y = secp256k1.S256().ScalarBaseMult(privKey.PrivateKey)
	return priv, nil
}

// hashCanonicalJSON returns hex SHA256 over json.Marshal output. Note that
// json.Marshal already sorts map keys and emits no whitespace.
func hashCanonicalJSON(obj interface{}) (string, error) {
	jsonBytes, err := json.Marshal(obj)
	if err != nil {
		return "", fmt.Errorf("marshal JSON: %w", err)
	}
	hash := sha256.Sum256(jsonBytes)
	return hex.EncodeToString(hash[:]), nil
}

// Sign issues a 1-hour merchant_authorization JWT over cartContents using ES256K.
func (m *MerchantAuthJWT) Sign(cartContents map[string]interface{}, merchantName string) (string, error) {
	if m.privateKey == nil {
		return "", errors.New("private key is required")
	}
	if m.privateKey.Curve == nil {
		return "", errors.New("private key curve is nil")
	}
	secp256k1Curve := secp256k1.S256()
	if m.privateKey.Curve.Params().P.Cmp(secp256k1Curve.Params().P) != 0 {
		return "", fmt.Errorf("private key must use secp256k1 curve (got curve with P=%s, expected P=%s)",
			m.privateKey.Curve.Params().P.String(),
			secp256k1Curve.Params().P.String())
	}
	if merchantName == "" {
		return "", errors.New("merchant name is required")
	}

	cartHash, err := hashCanonicalJSON(cartContents)
	if err != nil {
		return "", fmt.Errorf("calculate cart hash: %w", err)
	}

	now := time.Now()
	claims := jwt.MapClaims{
		"iss":       merchantName,
		"sub":       merchantName,
		"aud":       "HashkeyMerchant",
		"iat":       now.Unix(),
		"exp":       now.Add(1 * time.Hour).Unix(),
		"jti":       fmt.Sprintf("JWT-%d-%s", now.Unix(), generateRandomHex(8)),
		"cart_hash": cartHash,
	}

	token := jwt.NewWithClaims(signingMethodES256K, claims)
	tokenString, err := token.SignedString(m.privateKey)
	if err != nil {
		return "", fmt.Errorf("sign JWT: %w", err)
	}
	return tokenString, nil
}

func generateRandomHex(length int) string {
	bytes := make([]byte, length/2)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
