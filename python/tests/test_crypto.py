import unittest

from hashkeymerchant import canonical_json, hmac_sha256_hex, sha256_hex


class CryptoTest(unittest.TestCase):
    def test_sha256_hex_known_vector(self):
        self.assertEqual(
            sha256_hex(""),
            "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
        )

    def test_sha256_hex_accepts_bytes(self):
        self.assertEqual(sha256_hex(b"abc"), sha256_hex("abc"))

    def test_hmac_sha256_hex_format(self):
        out = hmac_sha256_hex("key", "data")
        self.assertEqual(len(out), 64)
        self.assertTrue(all(c in "0123456789abcdef" for c in out))

    def test_canonical_json_sorts_keys(self):
        self.assertEqual(canonical_json({"b": 1, "a": 2}), '{"a":2,"b":1}')
        self.assertEqual(canonical_json({"z": {"y": 1, "x": 2}}), '{"z":{"x":2,"y":1}}')

    def test_canonical_json_no_whitespace(self):
        self.assertNotIn(" ", canonical_json({"a": 1, "b": 2}))


if __name__ == "__main__":
    unittest.main()
