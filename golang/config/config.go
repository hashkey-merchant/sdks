package config

import (
	"fmt"
)

// Environment represents the deployment environment.
type Environment int

const (
	EnvDev Environment = iota
	EnvTest
	EnvProd
)

// String returns the string representation of the environment.
func (e Environment) String() string {
	switch e {
	case EnvDev:
		return "dev"
	case EnvTest:
		return "test"
	case EnvProd:
		return "prod"
	default:
		return "unknown"
	}
}

// Config holds SDK configuration. Callers populate these fields explicitly;
// the SDK never reads environment variables on its own.
// PrivateKey is optional and used for on-chain payment signing.
// MerchantPrivateKey is optional and used for merchant JWT signing (PEM).
type Config struct {
	Environment        Environment
	AppKey             string
	AppSecret          string
	PrivateKey         string
	MerchantPrivateKey string
	BaseURL            string
}

// ValidateForCartClient validates that BaseURL / AppKey / AppSecret are set.
func (c *Config) ValidateForCartClient() error {
	if c.BaseURL == "" {
		return fmt.Errorf("base URL is required for CartClient")
	}
	if c.AppKey == "" {
		return fmt.Errorf("app key is required for CartClient")
	}
	if c.AppSecret == "" {
		return fmt.Errorf("app secret is required for CartClient")
	}
	return nil
}

// ValidateForPaymentSigning validates that PrivateKey is set.
func (c *Config) ValidateForPaymentSigning() error {
	if c.PrivateKey == "" {
		return fmt.Errorf("private key is required for payment signing")
	}
	return nil
}
