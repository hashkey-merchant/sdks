from __future__ import annotations

from typing import Any

SUPPORTED_METHODS = "https://www.x402.org/"

PAYMENT_METHODS: dict[str, dict[str, dict[str, dict[str, Any]]]] = {
    "mainnet": {
        "ethereum": {
            "HSK": {
                "network": "ethereum",
                "chain_id": 1,
                "coin": "HSK",
                "contract_address": "0xe7c6bf469e97eeb0bfb74c8dbff5bd47d4c1c98a",
            },
            "USDT": {
                "network": "ethereum",
                "chain_id": 1,
                "coin": "USDT",
                "contract_address": "0xdac17f958d2ee523a2206206994597c13d831ec7",
            },
            "USDC": {
                "network": "ethereum",
                "chain_id": 1,
                "coin": "USDC",
                "contract_address": "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
            },
        },
        "hashkey": {
            "USDC": {
                "network": "hashkey",
                "chain_id": 177,
                "coin": "USDC",
                "contract_address": "0x054ed45810DbBAb8B27668922D110669c9D88D0a",
            },
            "USDT": {
                "network": "hashkey",
                "chain_id": 177,
                "coin": "USDT",
                "contract_address": "0xf1b50ed67a9e2cc94ad3c477779e2d4cbfff9029",
            },
        },
    },
    "testnet": {
        "sepolia": {
            "USDC": {
                "network": "sepolia",
                "chain_id": 11155111,
                "coin": "USDC",
                "contract_address": "0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238",
            },
            "USDT": {
                "network": "sepolia",
                "chain_id": 11155111,
                "coin": "USDT",
                "contract_address": "0xff5588b3b38dff1b4b49bfdcbf985e84d8751a0e",
            },
            "HSK": {
                "network": "sepolia",
                "chain_id": 11155111,
                "coin": "HSK",
                "contract_address": "0x31bdac8e4b897e470b70ebe286f94245baa793c2",
            },
        },
        "base-sepolia": {
            "USDC": {
                "network": "base-sepolia",
                "chain_id": 84532,
                "coin": "USDC",
                "contract_address": "0x036CbD53842c5426634e7929541eC2318f3dCF7e",
            },
        },
        "hashkey-testnet": {
            "USDC": {
                "network": "hashkey-testnet",
                "chain_id": 133,
                "coin": "USDC",
                "contract_address": "0x8FE3cB719Ee4410E236Cd6b72ab1fCDC06eF53c6",
            },
            "USDT": {
                "network": "hashkey-testnet",
                "chain_id": 133,
                "coin": "USDT",
                "contract_address": "0x372325443233fEbaC1F6998aC750276468c83CC6",
            },
        },
    },
}


def create_payment_method(
    *,
    environment: str,
    chain: str,
    coin: str,
    pay_to: str,
) -> dict[str, Any]:
    if not pay_to:
        raise ValueError("pay_to is required")

    method_config = PAYMENT_METHODS.get(environment, {}).get(chain, {}).get(coin)
    if not method_config:
        raise ValueError(f"{coin} is not supported on {environment}/{chain}")

    return {
        **method_config,
        "pay_to": pay_to,
        "supported_methods": SUPPORTED_METHODS,
    }


class PaymentMethods:
    class mainnet:
        ethereum_hsk = staticmethod(
            lambda pay_to: create_payment_method(
                environment="mainnet", chain="ethereum", coin="HSK", pay_to=pay_to
            )
        )
        ethereum_usdt = staticmethod(
            lambda pay_to: create_payment_method(
                environment="mainnet", chain="ethereum", coin="USDT", pay_to=pay_to
            )
        )
        ethereum_usdc = staticmethod(
            lambda pay_to: create_payment_method(
                environment="mainnet", chain="ethereum", coin="USDC", pay_to=pay_to
            )
        )
        hashkey_usdc = staticmethod(
            lambda pay_to: create_payment_method(
                environment="mainnet", chain="hashkey", coin="USDC", pay_to=pay_to
            )
        )
        hashkey_usdt = staticmethod(
            lambda pay_to: create_payment_method(
                environment="mainnet", chain="hashkey", coin="USDT", pay_to=pay_to
            )
        )

    class testnet:
        sepolia_usdc = staticmethod(
            lambda pay_to: create_payment_method(
                environment="testnet", chain="sepolia", coin="USDC", pay_to=pay_to
            )
        )
        sepolia_usdt = staticmethod(
            lambda pay_to: create_payment_method(
                environment="testnet", chain="sepolia", coin="USDT", pay_to=pay_to
            )
        )
        sepolia_hsk = staticmethod(
            lambda pay_to: create_payment_method(
                environment="testnet", chain="sepolia", coin="HSK", pay_to=pay_to
            )
        )
        base_sepolia_usdc = staticmethod(
            lambda pay_to: create_payment_method(
                environment="testnet", chain="base-sepolia", coin="USDC", pay_to=pay_to
            )
        )
        hashkey_testnet_usdc = staticmethod(
            lambda pay_to: create_payment_method(
                environment="testnet", chain="hashkey-testnet", coin="USDC", pay_to=pay_to
            )
        )
        hashkey_testnet_usdt = staticmethod(
            lambda pay_to: create_payment_method(
                environment="testnet", chain="hashkey-testnet", coin="USDT", pay_to=pay_to
            )
        )


PaymentMethods.mainnet.ethereumHSK = PaymentMethods.mainnet.ethereum_hsk
PaymentMethods.mainnet.ethereumUSDT = PaymentMethods.mainnet.ethereum_usdt
PaymentMethods.mainnet.ethereumUSDC = PaymentMethods.mainnet.ethereum_usdc
PaymentMethods.mainnet.hashkeyUSDC = PaymentMethods.mainnet.hashkey_usdc
PaymentMethods.mainnet.hashkeyUSDT = PaymentMethods.mainnet.hashkey_usdt
PaymentMethods.testnet.sepoliaUSDC = PaymentMethods.testnet.sepolia_usdc
PaymentMethods.testnet.sepoliaUSDT = PaymentMethods.testnet.sepolia_usdt
PaymentMethods.testnet.sepoliaHSK = PaymentMethods.testnet.sepolia_hsk
PaymentMethods.testnet.baseSepoliaUSDC = PaymentMethods.testnet.base_sepolia_usdc
PaymentMethods.testnet.hashkeyTestnetUSDC = PaymentMethods.testnet.hashkey_testnet_usdc
PaymentMethods.testnet.hashkeyTestnetUSDT = PaymentMethods.testnet.hashkey_testnet_usdt

createPaymentMethod = create_payment_method
