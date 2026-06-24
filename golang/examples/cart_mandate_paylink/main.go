package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hashkey-caas/hp2-go-sdk/builders"
	"github.com/hashkey-caas/hp2-go-sdk/client"
	"github.com/hashkey-caas/hp2-go-sdk/constants"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	baseURL := envOrDefault("HASHKEY_MERCHANT_BASE_URL", os.Getenv("HP2_BASE_URL"))
	appKey := envOrDefault("HASHKEY_MERCHANT_APP_KEY", os.Getenv("HP2_APP_KEY"))
	appSecret := envOrDefault("HASHKEY_MERCHANT_APP_SECRET", os.Getenv("HP2_APP_SECRET"))
	merchantPrivateKey := envOrDefault("HASHKEY_MERCHANT_PRIVATE_KEY", os.Getenv("HP2_MERCHANT_PRIVATE_KEY"))

	if baseURL == "" {
		log.Fatal("missing base URL: set HASHKEY_MERCHANT_BASE_URL or HP2_BASE_URL")
	}
	if appKey == "" {
		log.Fatal("missing app key: set HASHKEY_MERCHANT_APP_KEY or HP2_APP_KEY")
	}
	if appSecret == "" {
		log.Fatal("missing app secret: set HASHKEY_MERCHANT_APP_SECRET or HP2_APP_SECRET")
	}
	if merchantPrivateKey == "" {
		log.Fatal("missing merchant private key: set HASHKEY_MERCHANT_PRIVATE_KEY or HP2_MERCHANT_PRIVATE_KEY")
	}

	merchantName := envOrDefault("HASHKEY_MERCHANT_NAME", "Demo Store")
	payTo := envOrDefault("HASHKEY_MERCHANT_PAY_TO", "0x0000000000000000000000000000000000000000")

	usdcTokenInfo, ok := constants.GetTokenInfo(constants.SepoliaInfo, "USDC")
	if !ok {
		log.Fatal("failed to get Sepolia USDC token info")
	}
	paymentRequestID, err := randomID("payreq_demo")
	if err != nil {
		log.Fatalf("failed to generate payment request ID: %v", err)
	}

	cartMandate, err := builders.NewCartMandateBuilder().
		SetMerchantName(merchantName).
		SetCartID("cart_demo_001").
		SetPaymentRequestID(paymentRequestID).
		SetExpiry(1*time.Hour).
		AddPaymentMethod(constants.SepoliaInfo, usdcTokenInfo, payTo).
		AddDisplayItem("Demo Product", "USD", "0.01").
		SetTotal("Total", "USD", "0.01").
		Build()
	if err != nil {
		log.Fatalf("failed to build cart mandate: %v", err)
	}

	cartClient := client.NewMultiPayCartClient(baseURL, appKey, appSecret, merchantPrivateKey)
	resp, err := cartClient.CreateOrderReusable(
		context.Background(),
		cartMandate,
		"https://merchant.example.com/redirect",
	)
	if err != nil {
		log.Fatalf("failed to create reusable order: %v", err)
	}

	fmt.Printf("Payment Request ID: %s\n", resp.PaymentRequestID)
	fmt.Printf("Payment URL: %s\n", resp.PaymentURL)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func randomID(prefix string) (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b[:])), nil
}
