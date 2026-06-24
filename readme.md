# HashKeyMerchant SDKs

This repository contains SDKs for integrating merchant backends with the
HashKeyMerchant CartMandate payment flow.

The SDKs are designed for server-side use. Merchant applications should use the
SDK APIs to create orders, obtain payment URLs, and query payment status, while
the SDK handles CartMandate construction, merchant authorization JWTs, AppAuth
HMAC signing, request routing, and response parsing internally.

## SDKs

- `golang`: Go SDK
- `nodejs`: Node.js / TypeScript SDK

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

