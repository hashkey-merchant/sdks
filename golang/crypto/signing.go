package crypto

import (
	"crypto/ecdsa"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/signer/core/apitypes"
)

// LoadPrivateKeyFromHex loads an ECDSA private key from a hex string,
// with an optional "0x" prefix.
func LoadPrivateKeyFromHex(keyHex string) (*ecdsa.PrivateKey, error) {
	keyHex = strings.TrimPrefix(keyHex, "0x")
	privateKey, err := crypto.HexToECDSA(keyHex)
	if err != nil {
		return nil, fmt.Errorf("decode private key: %w", err)
	}
	return privateKey, nil
}

// GetAddressFromPrivateKey returns the Ethereum address derived from privateKey.
func GetAddressFromPrivateKey(privateKey *ecdsa.PrivateKey) string {
	return crypto.PubkeyToAddress(privateKey.PublicKey).Hex()
}

// SignEIP712 signs EIP-712 typed data and returns "0x" + r + s + v hex,
// with v normalized to 27/28 to match wallet behaviour.
func SignEIP712(privateKey *ecdsa.PrivateKey, typedData *apitypes.TypedData) (string, error) {
	typedDataHash, _, err := apitypes.TypedDataAndHash(*typedData)
	if err != nil {
		return "", fmt.Errorf("calculate typed data hash: %w", err)
	}

	signature, err := crypto.Sign(typedDataHash, privateKey)
	if err != nil {
		return "", fmt.Errorf("sign message: %w", err)
	}
	if len(signature) != 65 {
		return "", fmt.Errorf("invalid signature length: %d", len(signature))
	}

	r := signature[0:32]
	s := signature[32:64]
	v := signature[64]
	if v < 27 {
		v += 27
	}

	return fmt.Sprintf("0x%s%s%02x", hex.EncodeToString(r), hex.EncodeToString(s), v), nil
}

// GenerateRandomNonce returns a hex-encoded 32-byte random nonce with "0x" prefix.
func GenerateRandomNonce() (string, error) {
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	return "0x" + hex.EncodeToString(nonce), nil
}

// VerifyEIP712Signature recovers the signer from signature and compares it to signerAddress.
func VerifyEIP712Signature(
	signerAddress string,
	signature string,
	typedData *apitypes.TypedData,
) (bool, error) {
	sigBytes, err := hex.DecodeString(strings.TrimPrefix(signature, "0x"))
	if err != nil {
		return false, fmt.Errorf("decode signature: %w", err)
	}
	if len(sigBytes) != 65 {
		return false, fmt.Errorf("invalid signature length: %d", len(sigBytes))
	}
	if sigBytes[64] >= 27 {
		sigBytes[64] -= 27
	}

	typedDataHash, _, err := apitypes.TypedDataAndHash(*typedData)
	if err != nil {
		return false, fmt.Errorf("calculate hash: %w", err)
	}

	pubKey, err := crypto.SigToPub(typedDataHash, sigBytes)
	if err != nil {
		return false, fmt.Errorf("recover public key: %w", err)
	}

	return crypto.PubkeyToAddress(*pubKey) == common.HexToAddress(signerAddress), nil
}

// BuildEIP3009TypedData constructs EIP-712 typed data for EIP-3009 TransferWithAuthorization.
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

// BuildPermit2TypedData constructs EIP-712 typed data for Permit2 PermitTransferFrom.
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

// BuildEIP2612TypedData constructs EIP-712 typed data for EIP-2612 Permit.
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

// ValidateAddress validates that addr is a valid Ethereum hex address.
func ValidateAddress(addr string) error {
	if !common.IsHexAddress(addr) {
		return errors.New("invalid Ethereum address format")
	}
	return nil
}
