from __future__ import annotations

import hashlib
import hmac
import json
from typing import Any


def sha256_hex(data: str | bytes | bytearray) -> str:
    if isinstance(data, str):
        payload = data.encode("utf-8")
    else:
        payload = bytes(data)
    return hashlib.sha256(payload).hexdigest()


def hmac_sha256_hex(secret: str, data: str) -> str:
    return hmac.new(secret.encode("utf-8"), data.encode("utf-8"), hashlib.sha256).hexdigest()


def canonical_json(value: Any) -> str:
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=False)


canonicalJson = canonical_json
sha256Hex = sha256_hex
hmacSha256Hex = hmac_sha256_hex
