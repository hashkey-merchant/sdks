import unittest

from hashkeymerchant import CartMandateBuilder, PaymentMethods


def valid_input(**overrides):
    base = {
        "cart_id": "cart_1",
        "payment_request_id": "pr_1",
        "expires_in_seconds": 3600,
        "total": {"currency": "USD", "value": "1.00"},
        "display_items": [{"label": "Item", "amount": {"currency": "USD", "value": "1.00"}}],
        "payment_methods": [PaymentMethods.testnet.sepolia_usdc("0xPayTo")],
    }
    base.update(overrides)
    return base


class BuilderTest(unittest.TestCase):
    def test_builds_contents(self):
        result = CartMandateBuilder.from_create_order_input(valid_input(), "Default Store")
        contents = result["contents"]
        self.assertEqual(contents["id"], "cart_1")
        self.assertEqual(contents["merchant_name"], "Default Store")
        self.assertEqual(contents["payment_request"]["details"]["id"], "pr_1")
        self.assertEqual(len(contents["payment_request"]["details"]["display_items"]), 1)
        self.assertEqual(len(contents["payment_request"]["method_data"]), 1)
        self.assertEqual(contents["payment_request"]["method_data"][0]["data"]["chain_id"], 11155111)
        self.assertTrue(contents["cart_expiry"].endswith("Z"))

    def test_merchant_name_override(self):
        result = CartMandateBuilder.from_create_order_input(
            valid_input(merchant_name="My Store"), "Default Store"
        )
        self.assertEqual(result["contents"]["merchant_name"], "My Store")

    def test_explicit_cart_expiry(self):
        result = CartMandateBuilder.from_create_order_input(
            valid_input(expires_in_seconds=None, cart_expiry="2030-01-02T03:04:05.000Z"), "S"
        )
        self.assertEqual(result["contents"]["cart_expiry"], "2030-01-02T03:04:05.000Z")

    def test_validation_errors(self):
        for overrides in (
            {"cart_id": ""},
            {"payment_request_id": ""},
            {"display_items": []},
            {"payment_methods": []},
            {"expires_in_seconds": None, "cart_expiry": None},
            {"expires_in_seconds": -1},
        ):
            with self.assertRaises(ValueError):
                CartMandateBuilder.from_create_order_input(valid_input(**overrides), "S")


if __name__ == "__main__":
    unittest.main()
