from __future__ import annotations

import time
import uuid
from pathlib import Path
from secrets import token_hex
from typing import Any

from .crypto import canonical_json, hmac_sha256_hex, sha256_hex

DEFAULT_AUDIENCE = "HashKeyMerchant"


def build_app_auth_headers(
    *,
    method: str,
    path: str,
    raw_query: str = "",
    raw_body: str | None = None,
    app_key: str,
    app_secret: str,
    timestamp: int | None = None,
    nonce: str | None = None,
) -> dict[str, str]:
    issued_at = timestamp if timestamp is not None else int(time.time())
    request_nonce = nonce or token_hex(16)
    body_hash = sha256_hex(raw_body) if raw_body else ""
    signing_string = "\n".join(
        [method.upper(), path, raw_query, body_hash, str(issued_at), request_nonce]
    )

    return {
        "Content-Type": "application/json",
        "X-App-Key": app_key,
        "X-Timestamp": str(issued_at),
        "X-Nonce": request_nonce,
        "X-Signature": hmac_sha256_hex(app_secret, signing_string),
    }


def create_merchant_authorization_jwt(
    *,
    contents: dict[str, Any],
    issuer: str,
    subject: str,
    merchant_private_key: str,
    expires_at: int,
) -> str:
    if not issuer:
        raise ValueError("merchant authorization issuer is required")
    if not subject:
        raise ValueError("merchant authorization subject is required")
    if not merchant_private_key:
        raise ValueError("merchant_private_key is required")

    now = int(time.time())
    if not isinstance(expires_at, int) or expires_at <= now:
        raise ValueError("merchant authorization expires_at must be a future unix timestamp")

    payload = {
        "cart_hash": sha256_hex(canonical_json(contents)),
        "iss": issuer,
        "sub": subject,
        "aud": DEFAULT_AUDIENCE,
        "iat": now,
        "exp": expires_at,
        "jti": str(uuid.uuid4()),
    }
    import jwt

    return jwt.encode(payload, _load_private_key(merchant_private_key), algorithm="ES256K")


def _load_private_key(private_key: str) -> Any:
    from cryptography.hazmat.primitives.serialization import load_pem_private_key

    normalized = _normalize_private_key_input(private_key)
    if "-----BEGIN" not in normalized:
        raise ValueError("merchant_private_key must be a PEM encoded private key or a PEM file path")
    return load_pem_private_key(normalized.encode("utf-8"), password=None)


def _normalize_private_key_input(value: str) -> str:
    trimmed = value.strip()
    if "-----BEGIN" in trimmed:
        return trimmed.replace("\\n", "\n")

    try:
        return Path(trimmed).read_text(encoding="utf-8").strip()
    except OSError as exc:
        raise ValueError(f"failed to read merchant_private_key file: {exc}") from exc


buildAppAuthHeaders = build_app_auth_headers
createMerchantAuthorizationJWT = create_merchant_authorization_jwt
