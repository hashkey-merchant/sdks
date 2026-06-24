import unittest

from hashkeymerchant import build_app_auth_headers
from hashkeymerchant.crypto import hmac_sha256_hex, sha256_hex


class AppAuthTest(unittest.TestCase):
    def test_deterministic_with_fixed_ts_and_nonce(self):
        headers = build_app_auth_headers(
            method="post",
            path="/api/v1/merchant/orders",
            raw_query="",
            raw_body='{"a":1}',
            app_key="app_key",
            app_secret="app_secret",
            timestamp=1700000000,
            nonce="nonce123",
        )
        self.assertEqual(headers["X-App-Key"], "app_key")
        self.assertEqual(headers["X-Timestamp"], "1700000000")
        self.assertEqual(headers["X-Nonce"], "nonce123")

        body_hash = sha256_hex('{"a":1}')
        signing_string = "\n".join(
            ["POST", "/api/v1/merchant/orders", "", body_hash, "1700000000", "nonce123"]
        )
        self.assertEqual(headers["X-Signature"], hmac_sha256_hex("app_secret", signing_string))

    def test_empty_body_hash_segment(self):
        headers = build_app_auth_headers(
            method="GET",
            path="/api/v1/merchant/payments",
            raw_query="payment_request_id=pr_1",
            app_key="k",
            app_secret="s",
            timestamp=1,
            nonce="n",
        )
        signing_string = "\n".join(
            ["GET", "/api/v1/merchant/payments", "payment_request_id=pr_1", "", "1", "n"]
        )
        self.assertEqual(headers["X-Signature"], hmac_sha256_hex("s", signing_string))

    def test_random_nonce_when_absent(self):
        a = build_app_auth_headers(method="GET", path="/p", app_key="k", app_secret="s")
        b = build_app_auth_headers(method="GET", path="/p", app_key="k", app_secret="s")
        self.assertNotEqual(a["X-Nonce"], b["X-Nonce"])


class MerchantJWTTest(unittest.TestCase):
    def test_create_merchant_authorization_jwt(self):
        try:
            import jwt  # noqa: F401
            from cryptography.hazmat.primitives.asymmetric import ec
            from cryptography.hazmat.primitives.serialization import (
                Encoding,
                NoEncryption,
                PrivateFormat,
            )
        except ImportError:
            self.skipTest("PyJWT/cryptography not installed")

        import base64
        import json
        import time

        from hashkeymerchant import create_merchant_authorization_jwt
        from hashkeymerchant.crypto import canonical_json, sha256_hex

        key = ec.generate_private_key(ec.SECP256K1())
        pem = key.private_bytes(Encoding.PEM, PrivateFormat.TraditionalOpenSSL, NoEncryption()).decode()

        contents = {"id": "cart_1", "merchant_name": "Demo Store"}
        token = create_merchant_authorization_jwt(
            contents=contents,
            issuer="Demo Store",
            subject="Demo Store",
            merchant_private_key=pem,
            expires_at=int(time.time()) + 3600,
        )
        parts = token.split(".")
        self.assertEqual(len(parts), 3)

        payload = parts[1] + "=" * (-len(parts[1]) % 4)
        claims = json.loads(base64.urlsafe_b64decode(payload))
        self.assertEqual(claims["cart_hash"], sha256_hex(canonical_json(contents)))
        self.assertEqual(claims["iss"], "Demo Store")
        self.assertEqual(claims["aud"], "HashKeyMerchant")

    def test_missing_issuer_raises(self):
        from hashkeymerchant import create_merchant_authorization_jwt

        with self.assertRaises(ValueError):
            create_merchant_authorization_jwt(
                contents={}, issuer="", subject="s", merchant_private_key="x", expires_at=9999999999
            )


if __name__ == "__main__":
    unittest.main()
