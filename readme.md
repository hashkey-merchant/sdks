# HashKeyMerchant SDKs

This repository contains SDKs for integrating merchant backends with the
HashKeyMerchant CartMandate payment flow.

The SDKs are designed for server-side use. Merchant applications should use the
SDK APIs to create orders, obtain payment URLs, and query payment status, while
the SDK handles CartMandate construction, merchant authorization JWTs, AppAuth
HMAC signing, request routing, and response parsing internally.

## Documentation

- **[HashKey Merchant — API Documentation](https://hashkey-merchant.github.io/)** — full project introduction and API reference.

For a deeper explanation of the CartMandate flow, JWT/HMAC signing, payment
querying, and webhook handling, see the overview docs:

- [Overview (English)](docs/overview.en.md)
- [總覽（繁體中文）](docs/overview.zh-Hant.md)

## SDKs

- `golang`: Go SDK (`github.com/hashkey-merchant/merchant-sdks/golang`)
- `nodejs`: Node.js / TypeScript SDK (`hashkeymerchant-nodejs-sdk`)
- `python`: Python SDK (`hashkeymerchant-python-sdk`)

## Getting Started

### Configuration

Provide the following credentials when you construct the client:

| Credential | Description |
| --- | --- |
| `baseURL` | Merchant API base URL |
| `appKey` | Application key |
| `appSecret` | Application secret |
| `merchantPrivateKey` | Merchant private key (PEM) for JWT signing |

How you obtain these values (config file, secrets manager, environment variables, etc.) is up to your application. The examples below read them from `HASHKEY_MERCHANT_*` environment variables, but that is just the example app's choice.

### Install from Git

This repo is a **monorepo** — three SDKs live in subdirectories (`golang/`, `nodejs/`, `python/`) of one Git repository. Each package manager handles Git-subdirectory installs differently; read the section for your language.

Replace `<giturl>` below with your real remote, e.g. `https://github.com/hashkey-merchant/merchant-sdks.git` or `ssh://git@github.com/hashkey-merchant/merchant-sdks.git`.

#### Python (`python/`) — installs directly from Git

`pip` and `uv` both support the `#subdirectory=` fragment, so no clone is needed:

```bash
# uv
uv add "git+<giturl>#subdirectory=python"

# pip
pip install "git+<giturl>#subdirectory=python"
```

Pin a branch / tag / commit before the fragment:

```bash
uv add "git+<giturl>@main#subdirectory=python"
pip install "git+<giturl>@v0.1.0#subdirectory=python"
```

Import: `from hashkeymerchant import HashKeyMerchantClient`

#### Go (`golang/`) — installs directly with `go get`

The module path is `github.com/hashkey-merchant/merchant-sdks/golang`, which matches this repo (`merchant-sdks`) plus the `golang/` subdirectory, so `go get` resolves it directly:

```bash
go get github.com/hashkey-merchant/merchant-sdks/golang@latest
# pin a ref: go get github.com/hashkey-merchant/merchant-sdks/golang@main
```

For a private Git host, tell the Go toolchain to skip the public proxy/checksum DB:

```bash
export GOPRIVATE=github.com/hashkey-merchant/*
```

Import paths include the subdirectory, e.g.:

```go
import "github.com/hashkey-merchant/merchant-sdks/golang/client"
```

Offline / local development against a clone — add a `replace` in your `go.mod`:

```go
require github.com/hashkey-merchant/merchant-sdks/golang v0.0.0

replace github.com/hashkey-merchant/merchant-sdks/golang => ../merchant-sdks/golang
```

#### Node.js / TypeScript (`nodejs/`) — npm cannot install Git subdirectories

`npm install git+<giturl>` does **not** work here: npm has no Git-subdirectory support, and our `package.json` is under `nodejs/`. Use one of:

**Option A — pnpm with `#path:` (true Git install):**

pnpm natively supports Git subdirectories. The package builds automatically via its `prepare` script:

```bash
pnpm add "<giturl>#path:/nodejs"
# pin a ref: pnpm add "<giturl>#main&path:/nodejs"
```

**Option B — clone + local `file:` (works with plain npm):**

```bash
git clone <giturl> merchant-sdks
cd merchant-sdks/nodejs && npm install && npm run build
```

Then in your merchant app:

```bash
npm install "file:/absolute/path/to/merchant-sdks/nodejs"
```

or in `package.json`:

```json
{
  "dependencies": {
    "hashkeymerchant-nodejs-sdk": "file:../merchant-sdks/nodejs"
  }
}
```

Import: `import { HashKeyMerchantClient } from "hashkeymerchant-nodejs-sdk";`

## Usage

The examples below create a **reusable** payment order on Sepolia USDC testnet, then query payment status. Redirect the customer to `payment_url` / `paymentURL` to complete checkout.

### Node.js / TypeScript

```typescript
import {
  HashKeyMerchantClient,
  PaymentMethods,
} from "hashkeymerchant-nodejs-sdk";

const client = new HashKeyMerchantClient({
  baseURL: process.env.HASHKEY_MERCHANT_BASE_URL!,
  appKey: process.env.HASHKEY_MERCHANT_APP_KEY!,
  appSecret: process.env.HASHKEY_MERCHANT_APP_SECRET!,
  merchantPrivateKey: process.env.HASHKEY_MERCHANT_PRIVATE_KEY!,
  merchantID: "merchant_001",
  merchantName: "Demo Store",
});

const payTo = "0xYourMerchantReceiveAddress";

// Reusable order
const order = await client.createReusableOrder({
  cartID: "cart_demo_001",
  paymentRequestID: "payreq_demo_001",
  expiresInSeconds: 3600,
  total: { currency: "USD", value: "0.01" },
  displayItems: [
    { label: "Demo Product", amount: { currency: "USD", value: "0.01" } },
  ],
  paymentMethods: [PaymentMethods.testnet.sepoliaUSDC(payTo)],
  redirectURL: "https://merchant.example.com/redirect",
});

console.log(order.paymentRequestID, order.paymentURL);

// Query payment
const payment = await client.queryPayment({
  paymentRequestID: order.paymentRequestID,
});

// Query reusable payment records
const records = await client.queryReusablePayments({
  cartMandateID: "cart_demo_001",
  page: 1,
  pageSize: 20,
});
```

Runnable example: `nodejs/examples/cart-mandate-paylink/`, `nodejs/examples/query-payment/`.

### Go

```go
import (
	"context"
	"time"

	"github.com/hashkey-merchant/merchant-sdks/golang/builders"
	"github.com/hashkey-merchant/merchant-sdks/golang/client"
	"github.com/hashkey-merchant/merchant-sdks/golang/constants"
)

// Pass credentials in directly (read them from your own config/env as you wish).
baseURL := "https://merchant-api.example.com"
appKey := "your_app_key"
appSecret := "your_app_secret"
merchantPrivateKey := "-----BEGIN EC PRIVATE KEY-----\n...\n-----END EC PRIVATE KEY-----"

usdc, ok := constants.GetTokenInfo(constants.SepoliaInfo, "USDC")
if !ok {
	panic("token not found")
}

payTo := "0xYourMerchantReceiveAddress"

cartMandate, err := builders.NewCartMandateBuilder().
	SetMerchantName("Demo Store").
	SetCartID("cart_demo_001").
	SetPaymentRequestID("payreq_demo_001").
	SetExpiry(1 * time.Hour).
	AddPaymentMethod(constants.SepoliaInfo, usdc, payTo).
	AddDisplayItem("Demo Product", "USD", "0.01").
	SetTotal("Total", "USD", "0.01").
	Build()
if err != nil {
	panic(err)
}

apiClient := client.NewCartClient(
	baseURL, appKey, appSecret, merchantPrivateKey,
)
multiPay := client.NewMultiPayCartClient(
	baseURL, appKey, appSecret, merchantPrivateKey,
)

resp, err := multiPay.CreateOrderReusable(
	context.Background(),
	cartMandate,
	"https://merchant.example.com/redirect",
)
if err != nil {
	panic(err)
}
// resp.PaymentRequestID, resp.PaymentURL

payment, err := apiClient.QueryPaymentByPaymentRequestID(
	context.Background(), resp.PaymentRequestID,
)
```

Single-use orders use `client.NewCartClient` and `CreateOrder`. Runnable examples: `golang/examples/cart_mandate_paylink/`, `golang/examples/cart_reusable/`.

### Python

```python
import os

from hashkeymerchant import HashKeyMerchantClient, PaymentMethods

client = HashKeyMerchantClient(
    base_url=os.environ["HASHKEY_MERCHANT_BASE_URL"],
    app_key=os.environ["HASHKEY_MERCHANT_APP_KEY"],
    app_secret=os.environ["HASHKEY_MERCHANT_APP_SECRET"],
    merchant_private_key=os.environ["HASHKEY_MERCHANT_PRIVATE_KEY"],
    merchant_id="merchant_001",
    merchant_name="Demo Store",
)

pay_to = "0xYourMerchantReceiveAddress"

order = client.create_reusable_order(
    {
        "cart_id": "cart_demo_001",
        "payment_request_id": "payreq_demo_001",
        "expires_in_seconds": 3600,
        "total": {"currency": "USD", "value": "0.01"},
        "display_items": [
            {"label": "Demo Product", "amount": {"currency": "USD", "value": "0.01"}},
        ],
        "payment_methods": [PaymentMethods.testnet.sepolia_usdc(pay_to)],
        "redirect_url": "https://merchant.example.com/redirect",
    }
)

print(order["payment_request_id"], order["payment_url"])

payment = client.query_payment(payment_request_id=order["payment_request_id"])

records = client.query_reusable_payments(
    cart_mandate_id="cart_demo_001",
    page=1,
    page_size=20,
)
```

Single-use orders use `client.create_order(...)`. Install from `python/` with `pip install -e .`.

### Webhooks

All SDKs can verify payment webhooks with the shared `X-Signature` format (`t=<unix>,v1=<hmac>`). See `golang/examples/webhook_receiver/` and the `webhook` modules in each SDK.

## Common Capabilities

### CartMandate Construction

The SDKs help build CartMandate payloads for merchant orders, including:

- cart ID
- payment request ID
- display items
- total amount
- payment method data
- cart expiry
- merchant name
- optional payer and shipping options

### Merchant Authorization JWT

The SDKs generate `merchant_authorization` JWTs for CartMandate requests.

The JWT flow includes:

- ES256K signing
- stable CartMandate contents hashing
- `cart_hash` claim generation
- `iss`, `sub`, `aud`, `iat`, `exp`, and `jti` claims
- private key based merchant authorization

Merchant private keys are intended for backend use only and must never be used
in browser-side code.

### AppAuth HMAC Signing

Merchant API requests are signed with AppAuth HMAC headers.

The SDKs encapsulate:

- timestamp generation
- nonce generation
- request body hashing
- signing string construction
- HMAC-SHA256 signature generation
- required AppAuth request headers

Merchants should not manually construct AppAuth signatures or route-specific
signing payloads.

### Order Creation

The SDKs support creating payment orders through the Merchant API:

- single-use orders
- reusable / multi-payment orders

The response is normalized so merchant applications can work with the payment
request ID, payment URL, and multi-payment flag without parsing raw response
envelopes.

### Payment Querying

The SDKs support querying payment status through the Merchant API:

- query single-use payments
- query reusable payment records
- query by supported identifiers such as payment request ID, cart mandate ID,
  flow ID, or reusable request ID, depending on the API endpoint

### Payment Method Helpers

The SDKs provide helpers for constructing payment method data from supported
chain and token configurations.

These helpers reduce merchant integration code to the values the merchant
actually owns, such as the receiving `payTo` address, while the SDK fills in
chain ID, network name, token symbol, and token contract address.

Supported configurations are separated into:

- mainnet payment methods
- testnet payment methods

### Webhook Verification and Parsing

The SDKs provide utilities for handling payment webhooks:

- parse webhook payloads
- parse `X-Signature` headers
- compute webhook HMAC signatures
- verify signatures with constant-time comparison
- validate timestamp tolerance for replay protection
- verify and parse webhook payloads in one step

Webhook signature format:

```text
X-Signature: t=<unix_seconds>,v1=<hmac_sha256_hex>
message = timestamp + "." + rawBody
signature = HMAC-SHA256(secret, message)
```

### Error Handling

The SDKs convert HTTP and API envelope failures into structured SDK errors where
possible. Merchant applications should handle SDK errors instead of relying on
raw HTTP response parsing.

## Security Notes

- Use the SDKs only from merchant backend services.
- Do not expose `appSecret` or merchant private keys to browsers or mobile apps.
- Keep merchant authorization JWTs short-lived.
- Use unique payment request IDs.
- Use random nonces for AppAuth requests.
- Do not log full private keys, app secrets, JWTs, signatures, or signing
  strings in production logs.

## Primary Merchant Flow

1. Configure a backend SDK client with base URL, app credentials, merchant
   private key, merchant ID, and merchant name.
2. Build a CartMandate order request.
3. Let the SDK generate `merchant_authorization`.
4. Let the SDK sign the Merchant API request with AppAuth HMAC.
5. Create a single-use or reusable order.
6. Redirect the customer to the returned payment URL.
7. Query payment status or process signed webhooks.

## License

This project is licensed under the [Apache License, Version 2.0](LICENSE).

Portions of `golang/types/ap2.go` are derived from Google AP2 reference material
and retain the original copyright and license notices in that file.

