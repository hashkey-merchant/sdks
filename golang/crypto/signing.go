package crypto

import (
	"crypto/ecdsa"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

// LoadPrivateKeyFromHex loads an ECDSA private key from a hex string
// The hex string can optionally have a "0x" prefix
func LoadPrivateKeyFromHex(keyHex string) (*ecdsa.PrivateKey, error) {
	// Remove 0x prefix if present
	keyHex = strings.TrimPrefix(keyHex, "0x")

	// Decode hex string
	privateKey, err := crypto.HexToECDSA(keyHex)
	if err != nil {
		return nil, fmt.Errorf("decode private key: %w", err)
	}

	return privateKey, nil
}

// LoadPrivateKeyFromEnv loads a private key from an environment variable
func LoadPrivateKeyFromEnv(envVar string) (*ecdsa.PrivateKey, error) {
	keyHex := os.Getenv(envVar)
	if keyHex == "" {
		return nil, fmt.Errorf("environment variable %s not set", envVar)
	}
	return LoadPrivateKeyFromHex(keyHex)
}

// GetAddressFromPrivateKey derives the Ethereum address from a private key
func GetAddressFromPrivateKey(privateKey *ecdsa.PrivateKey) string {
	address := crypto.PubkeyToAddress(privateKey.PublicKey)
	return address.Hex()
}

// SignEIP712 signs EIP-712 typed data using a private key
// Returns signature in format: 0x + hex(r) + hex(s) + hex(v)
// where v is adjusted to 27 or 28 for EIP-155 compatibility
func SignEIP712(privateKey *ecdsa.PrivateKey, typedData *apitypes.TypedData) (string, error) {
	// Calculate EIP-712 hash
	typedDataHash, _, err := apitypes.TypedDataAndHash(*typedData)
	if err != nil {
		return "", fmt.Errorf("calculate typed data hash: %w", err)
	}

	// Sign with private key
	signature, err := crypto.Sign(typedDataHash, privateKey)
	if err != nil {
		return "", fmt.Errorf("sign message: %w", err)
	}

	// Extract v, r, s components
	// Signature format: [R || S || V] (65 bytes)
	if len(signature) != 65 {
		return "", fmt.Errorf("invalid signature length: %d", len(signature))
	}

	r := signature[0:32]
	s := signature[32:64]
	v := signature[64]

	// CRITICAL: Adjust v value for EIP-155/EIP-712 compatibility
	// crypto.Sign returns v as recovery ID (0 or 1)
	// EIP-712 expects v as 27 or 28
	// Backend will normalize to 0/1 for ecrecover
	// SDK adds 27 to match wallet behavior
	if v < 27 {
		v += 27
	}

	// Format as hex string: 0x + r + s + v
	sigHex := fmt.Sprintf("0x%s%s%02x",
		hex.EncodeToString(r),
		hex.EncodeToString(s),
		v,
	)

	return sigHex, nil
}

// GenerateRandomNonce generates a cryptographically secure 32-byte nonce
func GenerateRandomNonce() (string, error) {
	nonce := make([]byte, 32)
	_, err := rand.Read(nonce)
	if err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	return "0x" + hex.EncodeToString(nonce), nil
}

// VerifyEIP712Signature verifies a signature locally before submission
// This is optional but useful for debugging
func VerifyEIP712Signature(
	signerAddress string,
	signature string,
	typedData *apitypes.TypedData,
) (bool, error) {
	// Parse signature
	sigBytes, err := hex.DecodeString(strings.TrimPrefix(signature, "0x"))
	if err != nil {
		return false, fmt.Errorf("decode signature: %w", err)
	}

	if len(sigBytes) != 65 {
		return false, fmt.Errorf("invalid signature length: %d", len(sigBytes))
	}

	// Normalize v (27/28 -> 0/1)
	if sigBytes[64] >= 27 {
		sigBytes[64] -= 27
	}

	// Calculate typed data hash
	typedDataHash, _, err := apitypes.TypedDataAndHash(*typedData)
	if err != nil {
		return false, fmt.Errorf("calculate hash: %w", err)
	}

	// Recover public key from signature
	pubKey, err := crypto.SigToPub(typedDataHash, sigBytes)
	if err != nil {
		return false, fmt.Errorf("recover public key: %w", err)
	}

	// Derive address from public key
	recoveredAddr := crypto.PubkeyToAddress(*pubKey)
	expectedAddr := common.HexToAddress(signerAddress)

	return recoveredAddr == expectedAddr, nil
}

// BuildEIP3009TypedData constructs EIP-712 typed data for EIP-3009 TransferWithAuthorization
func BuildEIP3009TypedData(
	tokenName string,
	tokenVersion string,
	chainID *big.Int,
	verifyingContract string,
	from string,
	to string,
	value string,
	validAfter string,
	validBefore string,
	nonce string,
) (*apitypes.TypedData, error) {
	return &apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": []apitypes.Type{
				{Name: "name", Type: "string"},
				{Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"},
				{Name: "verifyingContract", Type: "address"},
			},
			"TransferWithAuthorization": []apitypes.Type{
				{Name: "from", Type: "address"},
				{Name: "to", Type: "address"},
				{Name: "value", Type: "uint256"},
				{Name: "validAfter", Type: "uint256"},
				{Name: "validBefore", Type: "uint256"},
				{Name: "nonce", Type: "bytes32"},
			},
		},
		PrimaryType: "TransferWithAuthorization",
		Domain: apitypes.TypedDataDomain{
			Name:              tokenName,
			Version:           tokenVersion,
			ChainId:           (*math.HexOrDecimal256)(chainID),
			VerifyingContract: verifyingContract,
		},
		Message: apitypes.TypedDataMessage{
			"from":        from,
			"to":          to,
			"value":       value,
			"validAfter":  validAfter,
			"validBefore": validBefore,
			"nonce":       nonce,
		},
	}, nil
}

// BuildPermit2TypedData constructs EIP-712 typed data for Permit2 PermitTransferFrom
func BuildPermit2TypedData(
	chainID *big.Int,
	permit2Contract string,
	token string,
	amount string,
	nonce string,
	deadline string,
	spender string,
) (*apitypes.TypedData, error) {
	return &apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": []apitypes.Type{
				{Name: "name", Type: "string"},
				{Name: "chainId", Type: "uint256"},
				{Name: "verifyingContract", Type: "address"},
			},
			"PermitTransferFrom": []apitypes.Type{
				{Name: "permitted", Type: "TokenPermissions"},
				{Name: "spender", Type: "address"},
				{Name: "nonce", Type: "uint256"},
				{Name: "deadline", Type: "uint256"},
			},
			"TokenPermissions": []apitypes.Type{
				{Name: "token", Type: "address"},
				{Name: "amount", Type: "uint256"},
			},
		},
		PrimaryType: "PermitTransferFrom",
		Domain: apitypes.TypedDataDomain{
			Name:              "Permit2",
			ChainId:           (*math.HexOrDecimal256)(chainID),
			VerifyingContract: permit2Contract,
		},
		Message: apitypes.TypedDataMessage{
			"permitted": map[string]interface{}{
				"token":  token,
				"amount": amount,
			},
			"spender":  spender,
			"nonce":    nonce,
			"deadline": deadline,
		},
	}, nil
}

// BuildEIP2612TypedData constructs EIP-712 typed data for EIP-2612 Permit
func BuildEIP2612TypedData(
	tokenName string,
	chainID *big.Int,
	verifyingContract string,
	owner string,
	spender string,
	value string,
	nonce string,
	deadline string,
) (*apitypes.TypedData, error) {
	return &apitypes.TypedData{
		Types: apitypes.Types{
			"EIP712Domain": []apitypes.Type{
				{Name: "name", Type: "string"},
				{Name: "version", Type: "string"},
				{Name: "chainId", Type: "uint256"},
				{Name: "verifyingContract", Type: "address"},
			},
			"Permit": []apitypes.Type{
				{Name: "owner", Type: "address"},
				{Name: "spender", Type: "address"},
				{Name: "value", Type: "uint256"},
				{Name: "nonce", Type: "uint256"},
				{Name: "deadline", Type: "uint256"},
			},
		},
		PrimaryType: "Permit",
		Domain: apitypes.TypedDataDomain{
			Name:              tokenName,
			Version:           "1",
			ChainId:           (*math.HexOrDecimal256)(chainID),
			VerifyingContract: verifyingContract,
		},
		Message: apitypes.TypedDataMessage{
			"owner":    owner,
			"spender":  spender,
			"value":    value,
			"nonce":    nonce,
			"deadline": deadline,
		},
	}, nil
}

// ValidateAddress validates that a string is a valid Ethereum address
func ValidateAddress(addr string) error {
	if !common.IsHexAddress(addr) {
		return errors.New("invalid Ethereum address format")
	}
	return nil
}
