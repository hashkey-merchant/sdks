import unittest

from hashkeymerchant import HashKeyMerchantClient


def valid_config(**overrides):
    base = {
        "base_url": "https://api.example.com",
        "app_key": "app_key",
        "app_secret": "app_secret",
        "merchant_private_key": "-----BEGIN EC PRIVATE KEY-----\nx\n-----END EC PRIVATE KEY-----",
        "merchant_id": "merchant_001",
        "merchant_name": "Demo Store",
    }
    base.update(overrides)
    return base


class ClientConfigTest(unittest.TestCase):
    def test_constructs_with_valid_config(self):
        client = HashKeyMerchantClient(**valid_config())
        self.assertEqual(client.base_url, "https://api.example.com")
        self.assertEqual(client.merchant_name, "Demo Store")

    def test_trailing_slash_stripped(self):
        client = HashKeyMerchantClient(**valid_config(base_url="https://api.example.com/"))
        self.assertEqual(client.base_url, "https://api.example.com")

    def test_missing_required_fields_raise(self):
        for field in ("base_url", "app_key", "app_secret", "merchant_private_key", "merchant_id", "merchant_name"):
            with self.assertRaises(ValueError):
                HashKeyMerchantClient(**valid_config(**{field: ""}))


if __name__ == "__main__":
    unittest.main()
