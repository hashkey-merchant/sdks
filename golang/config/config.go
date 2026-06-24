package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Environment represents the deployment environment
type Environment int

const (
	// EnvDev is the development environment
	EnvDev Environment = iota
	// EnvTest is the test environment
	EnvTest
	// EnvProd is the production environment
	EnvProd
)

// String returns the string representation of the environment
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

// BaseURL returns the base URL for the environment
func (e Environment) BaseURL() string {
	switch e {
	case EnvDev:
		return "http://localhost:8999"
	case EnvTest:
		return "https://hp2gateway.epotter-qa.io"
	case EnvProd:
		return "https://api.hgatepay.com"
	default:
		return "http://localhost:8999"
	}
}

// Config holds SDK configuration
type Config struct {
	Environment        Environment
	AppKey             string
	AppSecret          string
	PrivateKey         string // Optional, for payment signing
	MerchantPrivateKey string // Optional, for merchant JWT signing (PEM format)
	BaseURL            string
}

// LoadFromEnv loads configuration from environment variables or .env file
// It first tries to load from .env file, then falls back to environment variables
func LoadFromEnv() (*Config, error) {
	// Try to load .env file (ignore error if file doesn't exist)
	_ = godotenv.Load()

	// Determine environment
	envStr := getEnvOrDefault("HP2_ENV", "dev")
	var env Environment
	switch envStr {
	case "dev":
		env = EnvDev
	case "test":
		env = EnvTest
	case "prod":
		env = EnvProd
	default:
		env = EnvDev
	}

	appKey := getEnvOrDefault("HP2_APP_KEY", "")
	appSecret := getEnvOrDefault("HP2_APP_SECRET", "")
	privateKey := getEnvOrDefault("HP2_PRIVATE_KEY", "")                  // Optional, for payment signing
	merchantPrivateKey := getEnvOrDefault("HP2_MERCHANT_PRIVATE_KEY", "") // Optional, for merchant JWT signing

	cfg := &Config{
		Environment:        env,
		AppKey:             appKey,
		AppSecret:          appSecret,
		PrivateKey:         privateKey,
		MerchantPrivateKey: merchantPrivateKey,
		BaseURL:            env.BaseURL(),
	}

	return cfg, nil
}

// ValidateForCartClient validates that configuration has required fields for CartClient
func (c *Config) ValidateForCartClient() error {
	if c.AppKey == "" {
		return fmt.Errorf("app key is required for CartClient")
	}
	if c.AppSecret == "" {
		return fmt.Errorf("app secret is required for CartClient")
	}
	return nil
}

// ValidateForPaymentSigning validates that configuration has private key for payment signing
func (c *Config) ValidateForPaymentSigning() error {
	if c.PrivateKey == "" {
		return fmt.Errorf("private key is required for payment signing (set HP2_PRIVATE_KEY)")
	}
	return nil
}

// getEnvOrDefault gets an environment variable or returns a default value
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
