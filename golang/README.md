# Hash ke y Go SDK

A type-safe, ergonomic Go SDK for integrating with the HashKey Merchant SDK payment gateway. This SDK provides a complete interface for creating cart mandates, submitting payment mandates, and handling webhook notifications.

## Features

- **Type-Safe API** - Strong typing for networks, chains, tokens, and protocols
- **Fluent Builders** - Easy-to-use builders for cart and payment mandates
- **EIP-712 Signing** - Complete implementation for EIP-3009, Permit2, and EIP-2612 protocols
- **Authentication** - HMAC-based app authentication and JWT-based user authentication
- **Webhook Support** - Utilities for receiving and verifying payment notifications
- **Network Support** - Sepolia, Base, Arbitrum, Optimism, HashKey Testnet

## Installation

```bash
go get hp2-go-sdk
```

## Quick Start

### 1. Configuration

Create a `.env` file in your project root:

```bash
cp .env.example .env
```

Fill in your credentials:

```env
HP2_ENV=dev
HP2_APP_KEY=your_app_key
HP2_APP_SECRET=your_app_secret
HP2_PRIVATE_KEY=0x your_private_key_hex
```

### 2. Create a Cart Mandate

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/hashkey-caas/hp2-go-sdk/builders"
    "github.com/hashkey-caas/hp2-go-sdk/client"
    "github.com/hashkey-caas/hp2-go-sdk/config"
    "github.com/hashkey-caas/hp2-go-sdk/constants"
)

func main() {
	// Load configuration from .env file
	cfg, err := config.LoadFromEnv()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Printf("Environment: %s\n", cfg.Environment)
	fmt.Printf("Base URL: %s\n", cfg.BaseURL)

	// Create multi-pay cart client with merchant private key
	cartClient := client.NewMultiPayCartClient(cfg.BaseURL, cfg.AppKey, cfg.AppSecret, cfg.MerchantPrivateKey)

	// Build cart mandate using fluent builder API
	cartMandate, err := builders.NewCartMandateBuilder().
		SetMerchantInfo("My Store").
		SetCartID("YOUR_CART_ID").
		SetPaymentRequestID("YOUR_PAYMENT_REQUEST_ID").
		SetExpiry(1*time.Hour).
		AddPaymentMethod(
			constants.SepoliaInfo,
			"USDC",
			"0x99c12865b7e4e0cb8a708b448909b76aa1729afd", // Pay to address
		).
		AddDisplayItem("Product A", "USD", "0.001").
		AddDisplayItem("Product B", "USD", "0.002").
		SetTotal("Total", "USD", "0.004").
		SetOptions("John Doe", "john@example.com", "123 Main St").
		Build()
	if err != nil {
		log.Fatalf("Failed to build cart mandate: %v", err)
	}

	fmt.Println("\n✅ Cart mandate built successfully!")
	fmt.Printf("Cart ID: %s\n", cartMandate.Contents.ID)

	// Create cart mandate on server
	resp, err := cartClient.CreateOrder(ctx, cartMandate, "")
	if err != nil {
		log.Fatalf("Failed to create cart mandate: %v", err)
	}

	fmt.Println("\n✅ Cart mandate created successfully!")
	fmt.Printf("Payment Request ID: %s\n", resp.PaymentRequestID)
	fmt.Printf("Payment URL: %s\n", resp.PaymentURL)
}
```

### 3. Submit a Payment Mandate (EIP-3009)

```go
package main

import (
    "fmt"
    "log"
    "math/big"
    
    "github.com/hashkey-caas/hp2-go-sdk/builders"
    "github.com/hashkey-caas/hp2-go-sdk/client"
    "github.com/hashkey-caas/hp2-go-sdk/config"
    "github.com/hashkey-caas/hp2-go-sdk/constants"
    "github.com/hashkey-caas/hp2-go-sdk/crypto"
)

func main() {
    // Load configuration
    cfg, err := config.LoadFromEnv()
    if err != nil {
        log.Fatal(err)
    }

    // Load private key
    privateKey, err := crypto.LoadPrivateKeyFromHex(cfg.PrivateKey)
    if err != nil {
        log.Fatal(err)
    }

    // Build and sign payment mandate
    builder, err := builders.NewEIP3009Builder(
        privateKey,
        constants.SepoliaInfo,
        "USDC",
    )
    if err != nil {
        log.Fatal(err)
    }

    amount := big.NewInt(1000000) // 1 USDC (6 decimals)
    mandate, err := builder.
        SetRecipient("0xeA7E5f87df76355ba1D9a3d86Ad5d42D04B6c376").
        SetAmount(amount).
        BuildAndSign()
    if err != nil {
        log.Fatal(err)
    }

    // Submit payment mandate via multi-pay client
    paymentClient := client.NewMultiPayPaymentClient(cfg.BaseURL)
    resp, err := paymentClient.SubmitPaymentMandate(mandate)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Flow ID: %s\n", resp.FlowID)
}
```

## Multi-Pay Clients

For ecandle multi-pay scenarios, use dedicated constructors:

- `client.NewMultiPayCartClient(...)`
- `client.NewMultiPayPaymentClient(...)`

Default constructors remain available in parallel for non-multi-pay flows:

- `client.NewCartClient(...)`
- `client.NewPaymentClient(...)`

## Architecture

The SDK is organized into several layers:

- **Client Layer** - `CartClient`, `PaymentClient`, `UserClient` for API interactions
- **Builder Layer** - Fluent builders for constructing mandates
- **Authentication Layer** - HMAC and JWT token management
- **Crypto Layer** - EIP-712 signing utilities

## Supported Networks

| Network | Chain ID | USDC Address | Protocol |
|---------|----------|--------------|----------|
| Sepolia | 11155111 | 0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238 | EIP-3009 |
| Base Sepolia | 84532 | 0x036CbD53842c5426634e7929541eC2318f3dCF7e | EIP-3009 |
| Base | 8453 | 0x833589fCD6eDb6E08f4c7C32D4f71b54bdA02913 | EIP-3009 |
| Arbitrum Sepolia | 421614 | 0x75faf114eafb1BDbe2F0316DF893fd58CE46AA4d | EIP-3009 |
| Optimism Sepolia | 11155420 | 0x5fd84259d66Cd46123540766Be93DFE6D43130D7 | EIP-3009 |
| HashKey Testnet | 133 | 0x8FE3cB719Ee4410E236Cd6b72ab1fCDC06eF53c6 | EIP-3009 |

## Payment Protocols

### EIP-3009 (TransferWithAuthorization)

Used for USDC on most networks. Supports meta-transactions with authorization signatures.

### Permit2

Used for USDT and other tokens. More flexible than EIP-3009, supports batch transfers.

### EIP-2612 (Permit)

Standard ERC-20 permit interface. Requires nonce from token contract.

## Webhook Handling

```go
import (
    "net/http"
    "github.com/hashkey-caas/hp2-go-sdk/webhook"
)

func webhookHandler(w http.ResponseWriter, r *http.Request) {
    body, _ := io.ReadAll(r.Body)
    signature := r.Header.Get("X-Signature")
    
    notification, err := webhook.VerifyAndParseWebhook(
        body,
        signature,
        appSecret,
    )
    if err != nil {
        http.Error(w, "Invalid signature", http.StatusUnauthorized)
        return
    }
    
    switch notification.EventType {
    case types.EventPaymentCompleted:
        // Handle successful payment
    case types.EventPaymentFailed:
        // Handle failed payment
    }
    
    w.WriteHeader(http.StatusOK)
}
```

## Examples

See the `examples/` directory for complete working examples:

- `cart_mandate/` - Creating cart mandates
- `payment_eip3009/` - EIP-3009 payment flow
- `payment_permit2/` - Permit2 payment flow
- `user_login/` - User authentication
- `full_flow/` - End-to-end payment flow
- `webhook_handler/` - Webhook processing

## Documentation

Full API documentation is available at [godoc.org](https://godoc.org/hp2-go-sdk).

## Troubleshooting

### Common Errors

**"HP2_APP_KEY is required"**
- Ensure your `.env` file contains `HP2_APP_KEY` and `HP2_APP_SECRET`

**"invalid signature"**
- Check that your private key is correctly formatted (hex string with or without 0x prefix)
- Verify the network and token configuration matches your private key's network

**"token not supported on network"**
- Check that the token symbol and network combination is supported
- See the Supported Networks table above

**"invalid recipient address"**
- Ensure addresses are valid Ethereum addresses (42 characters, starting with 0x)

## License

[Add license information]

## Contributing

[Add contributing guidelines]
