from __future__ import annotations

import hashlib
import hmac
import json
import time
from typing import Any

DEFAULT_WEBHOOK_MAX_AGE_SECONDS = 5 * 60
EVENT_PAYMENT = "payment"
STATUS_PAYMENT_SUCCESSFUL = "payment-successful"
STATUS_PAYMENT_FAILED = "payment-failed"


def parse_webhook(raw_body: str | bytes | bytearray) -> dict[str, Any]:
    body = _to_utf8_string(raw_body)
    try:
        parsed = json.loads(body)
    except json.JSONDecodeError as exc:
        raise ValueError(f"parse webhook JSON: {exc}") from exc
    if not isinstance(parsed, dict):
        raise ValueError("parse webhook JSON: expected object")
    return parsed


def parse_signature_header(header_value: str) -> dict[str, Any]:
    if not header_value:
        raise ValueError("X-Signature header is missing")

    timestamp: int | None = None
    signature = ""
    for part in header_value.split(","):
        trimmed = part.strip()
        if trimmed.startswith("t="):
            try:
                timestamp = int(trimmed[2:])
            except ValueError:
                timestamp = None
        elif trimmed.startswith("v1="):
            signature = trimmed[3:]

    if timestamp is None or timestamp <= 0:
        raise ValueError("missing or invalid timestamp (t=) in X-Signature")
    if not signature:
        raise ValueError("missing signature (v1=) in X-Signature")
    return {"timestamp": timestamp, "signature": signature}


def compute_webhook_signature(
    secret: str,
    timestamp: int,
    raw_body: str | bytes | bytearray,
) -> str:
    message = f"{timestamp}.{_to_utf8_string(raw_body)}"
    return hmac.new(secret.encode("utf-8"), message.encode("utf-8"), hashlib.sha256).hexdigest()


def verify_webhook_signature(
    secret: str,
    timestamp: int,
    raw_body: str | bytes | bytearray,
    received_signature: str,
) -> bool:
    expected = compute_webhook_signature(secret, timestamp, raw_body)
    return hmac.compare_digest(expected, received_signature)


def validate_webhook_timestamp(
    timestamp: int,
    max_age_seconds: int = DEFAULT_WEBHOOK_MAX_AGE_SECONDS,
) -> None:
    if not isinstance(timestamp, int) or timestamp <= 0:
        raise ValueError("webhook timestamp must be a positive unix timestamp")

    max_age = max_age_seconds if max_age_seconds > 0 else DEFAULT_WEBHOOK_MAX_AGE_SECONDS
    age = abs(int(time.time()) - timestamp)
    if age > max_age:
        raise ValueError(f"timestamp out of tolerance: age={age}s, max={max_age}s")


def verify_and_parse_webhook(
    *,
    raw_body: str | bytes | bytearray,
    signature_header: str | None = None,
    secret: str | None = None,
    max_age_seconds: int = DEFAULT_WEBHOOK_MAX_AGE_SECONDS,
) -> dict[str, Any]:
    """Verify a webhook signature and parse the payload.

    Security:
        * ``secret`` MUST be a non-empty string. An empty/None secret is
          rejected to prevent a misconfigured deployment from silently
          disabling signature verification.
        * ``signature_header`` MUST be present and MUST verify; a missing
          ``X-Signature`` header is treated as an attack and rejected. This
          closes the bypass where an attacker omits the header to skip
          verification and forge fake payment notifications.
    """
    if not secret:
        raise ValueError(
            "webhook secret is required: refusing to skip signature verification"
        )
    if not signature_header:
        raise ValueError(
            "webhook signature verification required: X-Signature header is missing"
        )
    parsed_header = parse_signature_header(signature_header)
    validate_webhook_timestamp(parsed_header["timestamp"], max_age_seconds)
    if not verify_webhook_signature(
        secret,
        parsed_header["timestamp"],
        raw_body,
        parsed_header["signature"],
    ):
        raise ValueError("webhook signature mismatch")
    return parse_webhook(raw_body)


def _to_utf8_string(raw_body: str | bytes | bytearray) -> str:
    if isinstance(raw_body, str):
        return raw_body
    return bytes(raw_body).decode("utf-8")


EventPayment = EVENT_PAYMENT
StatusPaymentSuccessful = STATUS_PAYMENT_SUCCESSFUL
StatusPaymentFailed = STATUS_PAYMENT_FAILED
parseWebhook = parse_webhook
parseSignatureHeader = parse_signature_header
computeWebhookSignature = compute_webhook_signature
verifyWebhookSignature = verify_webhook_signature
validateWebhookTimestamp = validate_webhook_timestamp
verifyAndParseWebhook = verify_and_parse_webhook
