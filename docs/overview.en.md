# HashKeyMerchant SDK Overview

The HashKeyMerchant SDK is a **server-side library** for integrating merchant
backends with the HashKeyMerchant CartMandate payment flow. It encapsulates
every low-level detail required to talk to the gateway, so merchant applications
focus on business logic instead of cryptographic primitives, signing strings, or
raw envelope parsing.

## 1. Capabilities

- **CartMandate construction** — assemble the full order payload with required
  field validation.
- **Merchant authorization JWT** — issue ES256K-signed `merchant_authorization`
  tokens bound to a stable `cart_hash` of the CartMandate `contents`.
- **AppAuth HMAC request signing** — sign every Merchant API call with
  HMAC-SHA256 using a deterministic signing string.
- **Order creation** — create single-use orders or reusable / multi-pay orders
  and obtain a `payment_url` to redirect customers.
- **Payment lookup** — query payments by `payment_request_id`,
  `cart_mandate_id`, `flow_id`, or reusable `request_id`.
- **Payment method factories** — pre-configured mainnet and testnet payment
  method builders covering Ethereum, HashKey Chain, Sepolia, Base Sepolia, and
  HashKey Testnet for USDC / USDT / HSK.
- **Webhook verification and parsing** — one-shot verify + parse with a
  zero-trust contract that rejects empty secrets or missing signature headers.
- **Structured error handling** — HTTP and API-envelope failures surface as a
  typed error carrying status, business code, message, request id, and raw
  data snapshot.

## 2. CartMandate Construction

Build the full CartMandate payload including `cart_id`, `payment_request_id`,
`display_items`, `total`, `payment_method_data`, `cart_expiry`,
`merchant_info`, and optional `payer` / `shipping_options`. The SDK validates
required fields before submission, preventing malformed mandates from reaching
the gateway.

## 3. Merchant Authorization JWT

- Algorithm: **ES256K** (secp256k1 + ECDSA). Merchant private keys are server
  side only.
- The CartMandate `contents` are canonicalized (stable JSON) and hashed into
  the `cart_hash` claim, so any tampering with the cart payload invalidates
  the JWT.
- Standard claims emitted: `iss`, `sub`, `aud`, `iat`, `exp`, `jti`.
- JWT lifetime defaults to the cart expiry and can be overridden explicitly.

## 4. AppAuth HMAC Request Signing

Every Merchant API call is signed transparently with the following headers:

- `X-App-Key`
- `X-Timestamp`
- `X-Nonce`
- `X-Signature`

Signing string:

```text
HMAC-SHA256(
  app_secret,
  method + "\n" + path + "\n" + raw_query + "\n" + sha256_hex(raw_body) + "\n" + timestamp + "\n" + nonce
)
```

The SDK assembles the signing string on every request; merchants never build
it manually.

## 5. Order Creation

- **Single-use orders** — finalized after one successful payment.
- **Reusable / multi-pay orders** — the same CartMandate accepts multiple
  payments; useful for subscriptions, durable paylinks, and similar flows.

Normalized response fields:

- `payment_request_id`
- `payment_url`
- `multi_pay`

## 6. Payment Lookup

Lookup a payment by identifier:

- `payment_request_id` → a single payment record.
- `cart_mandate_id` → all payments under a cart.
- `flow_id` → all payments under a flow.
- Reusable `request_id` → a single payment under a reusable order.

Responses are normalized to a single-record or paginated-list shape with
status, on-chain `tx_signature`, payer address, amount, token, network, and
timestamps.

## 7. Payment Method Factories

Merchants supply only the receiving `pay_to` address; the SDK fills in
`chainId`, the CAIP-2 `network`, the token contract address, and the
`supported_methods` set.

| Environment | Chain | Tokens |
| --- | --- | --- |
| mainnet | Ethereum | HSK / USDT / USDC |
| mainnet | HashKey Chain | USDC / USDT |
| testnet | Sepolia | USDC / USDT / HSK |
| testnet | Base Sepolia | USDC |
| testnet | HashKey Testnet | USDC / USDT |

## 8. Webhook Verification and Parsing

Signature format:

```text
X-Signature: t=<unix_seconds>,v1=<hmac_sha256_hex>
message    = "<unix_seconds>.<raw_body>"
signature  = HMAC-SHA256(app_secret, message)
```

- Default replay-protection window: ±5 minutes (configurable).
- One-shot verify + parse helper enforces a **zero-trust contract**:
  - The webhook secret must be a non-empty string.
  - The `X-Signature` header must be present and verify.
  - Either being missing causes an immediate error — closing the bypass where
    an attacker forges payments by stripping the header.

## 9. Structured Errors

HTTP and API-envelope failures are converted into a typed SDK error containing:

- HTTP status code
- Business error code
- Human-readable message
- `request_id` (from the `x-request-id` response header)
- Raw response data snapshot

Merchants branch on the error type instead of parsing raw responses.

## 10. Security Notes

- Use the SDK only from a **merchant backend**. Never expose `app_secret`,
  merchant private keys, or `merchant_authorization` JWTs to browsers or
  mobile clients.
- Keep `merchant_authorization` JWTs short-lived (minute-scale recommended).
- Use a unique `payment_request_id` per order and a random `nonce` per
  AppAuth request.
- Do not log full private keys, `app_secret`, JWTs, signatures, or signing
  strings in production.
- Webhook endpoints must read `X-Signature` and pass it through to the SDK.
  Confirm that no reverse proxy or API gateway strips, rewrites, or
  case-mangles the header.
- The webhook verifier rejects empty secrets and empty signature headers by
  design — do not catch and swallow these errors.

## 11. Recommended Integration Flow

1. Configure a backend SDK client with base URL, app credentials, merchant
   private key, merchant ID, and merchant name. Fail-fast at startup if any
   value is missing.
2. Construct an order via the CartMandate builder.
3. Let the SDK issue the `merchant_authorization` JWT and sign the Merchant
   API call with AppAuth HMAC.
4. Create a single-use or reusable order and redirect the customer to the
   returned `payment_url`.
5. Receive payment results via webhook (recommended) or by polling the lookup
   API.
6. Inside the webhook handler, verify and parse first; only proceed with
   business logic after successful verification.
