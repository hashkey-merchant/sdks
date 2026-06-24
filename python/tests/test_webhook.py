import time
import unittest

from hashkeymerchant import (
    compute_webhook_signature,
    parse_signature_header,
    parse_webhook,
    validate_webhook_timestamp,
    verify_and_parse_webhook,
    verify_webhook_signature,
)

SECRET = "whsec_test"


def signed_header(secret, ts, body):
    return f"t={ts},v1={compute_webhook_signature(secret, ts, body)}"


class WebhookTest(unittest.TestCase):
    def test_parse_signature_header_valid(self):
        parsed = parse_signature_header("t=1700000000,v1=abcdef")
        self.assertEqual(parsed["timestamp"], 1700000000)
        self.assertEqual(parsed["signature"], "abcdef")

    def test_parse_signature_header_errors(self):
        for header in ("", "v1=abc", "t=123", "t=notanumber,v1=abc"):
            with self.assertRaises(ValueError):
                parse_signature_header(header)

    def test_compute_verify_round_trip(self):
        body = '{"event":"payment"}'
        ts = 1700000000
        sig = compute_webhook_signature(SECRET, ts, body)
        self.assertTrue(verify_webhook_signature(SECRET, ts, body, sig))
        self.assertFalse(verify_webhook_signature(SECRET, ts, body, sig[:-1] + "0"))
        self.assertFalse(verify_webhook_signature("wrong", ts, body, sig))
        self.assertFalse(verify_webhook_signature(SECRET, ts, '{"event":"x"}', sig))

    def test_validate_timestamp(self):
        now = int(time.time())
        validate_webhook_timestamp(now)
        with self.assertRaises(ValueError):
            validate_webhook_timestamp(now - 10 * 60)
        validate_webhook_timestamp(now - 10 * 60, 30 * 60)

    def test_verify_and_parse_success(self):
        body = '{"event":"payment","data":{"status":"payment-successful"}}'
        ts = int(time.time())
        result = verify_and_parse_webhook(
            raw_body=body, signature_header=signed_header(SECRET, ts, body), secret=SECRET
        )
        self.assertEqual(result["event"], "payment")

    def test_verify_and_parse_rejections(self):
        body = '{"event":"payment"}'
        ts = int(time.time())
        header = signed_header(SECRET, ts, body)

        with self.assertRaises(ValueError):
            verify_and_parse_webhook(raw_body=body, signature_header=header, secret="")
        with self.assertRaises(ValueError):
            verify_and_parse_webhook(raw_body=body, signature_header="", secret=SECRET)
        with self.assertRaises(ValueError):
            verify_and_parse_webhook(
                raw_body=body, signature_header=f"t={ts},v1=deadbeef", secret=SECRET
            )
        expired = signed_header(SECRET, ts - 10 * 60, body)
        with self.assertRaises(ValueError):
            verify_and_parse_webhook(raw_body=body, signature_header=expired, secret=SECRET)

    def test_parse_webhook_invalid_json(self):
        with self.assertRaises(ValueError):
            parse_webhook("not json")


if __name__ == "__main__":
    unittest.main()
