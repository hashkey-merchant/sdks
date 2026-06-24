import unittest

from hashkeymerchant import PaymentMethods, create_payment_method


class PaymentMethodsTest(unittest.TestCase):
    def test_sepolia_usdc(self):
        m = PaymentMethods.testnet.sepolia_usdc("0xPayTo")
        self.assertEqual(m["network"], "sepolia")
        self.assertEqual(m["chain_id"], 11155111)
        self.assertEqual(m["coin"], "USDC")
        self.assertEqual(m["contract_address"], "0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238")
        self.assertEqual(m["pay_to"], "0xPayTo")
        self.assertEqual(m["supported_methods"], "https://www.x402.org/")

    def test_camelcase_alias(self):
        a = PaymentMethods.testnet.sepoliaUSDC("0x1")
        b = PaymentMethods.testnet.sepolia_usdc("0x1")
        self.assertEqual(a, b)

    def test_mainnet_ethereum_usdc(self):
        m = PaymentMethods.mainnet.ethereum_usdc("0xabc")
        self.assertEqual(m["network"], "ethereum")
        self.assertEqual(m["chain_id"], 1)

    def test_requires_pay_to(self):
        with self.assertRaises(ValueError):
            create_payment_method(environment="testnet", chain="sepolia", coin="USDC", pay_to="")

    def test_unsupported_coin(self):
        with self.assertRaises(ValueError):
            create_payment_method(environment="testnet", chain="sepolia", coin="DOGE", pay_to="0x1")


if __name__ == "__main__":
    unittest.main()
