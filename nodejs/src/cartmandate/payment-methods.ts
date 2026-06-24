import type { PaymentMethod } from "./types.js";

const SUPPORTED_METHODS = "https://www.x402.org/";

export type PaymentEnvironment = "mainnet" | "testnet";
export type PaymentChain =
  | "ethereum"
  | "hashkey"
  | "sepolia"
  | "base-sepolia"
  | "hashkey-testnet";
export type PaymentCoin = "HSK" | "USDC" | "USDT";

interface MethodConfig {
  network: PaymentChain;
  chainID: number;
  coin: PaymentCoin;
  contractAddress: string;
}

export interface CreatePaymentMethodInput {
  environment: PaymentEnvironment;
  chain: PaymentChain;
  coin: PaymentCoin;
  payTo: string;
}

const PAYMENT_METHODS = {
  mainnet: {
    ethereum: {
      HSK: {
        network: "ethereum",
        chainID: 1,
        coin: "HSK",
        contractAddress: "0xe7c6bf469e97eeb0bfb74c8dbff5bd47d4c1c98a",
      },
      USDT: {
        network: "ethereum",
        chainID: 1,
        coin: "USDT",
        contractAddress: "0xdac17f958d2ee523a2206206994597c13d831ec7",
      },
      USDC: {
        network: "ethereum",
        chainID: 1,
        coin: "USDC",
        contractAddress: "0xa0b86991c6218b36c1d19d4a2e9eb0ce3606eb48",
      },
    },
    hashkey: {
      USDC: {
        network: "hashkey",
        chainID: 177,
        coin: "USDC",
        contractAddress: "0x054ed45810DbBAb8B27668922D110669c9D88D0a",
      },
      USDT: {
        network: "hashkey",
        chainID: 177,
        coin: "USDT",
        contractAddress: "0xf1b50ed67a9e2cc94ad3c477779e2d4cbfff9029",
      },
    },
  },
  testnet: {
    sepolia: {
      USDC: {
        network: "sepolia",
        chainID: 11155111,
        coin: "USDC",
        contractAddress: "0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238",
      },
      USDT: {
        network: "sepolia",
        chainID: 11155111,
        coin: "USDT",
        contractAddress: "0xff5588b3b38dff1b4b49bfdcbf985e84d8751a0e",
      },
      HSK: {
        network: "sepolia",
        chainID: 11155111,
        coin: "HSK",
        contractAddress: "0x31bdac8e4b897e470b70ebe286f94245baa793c2",
      },
    },
    "base-sepolia": {
      USDC: {
        network: "base-sepolia",
        chainID: 84532,
        coin: "USDC",
        contractAddress: "0x036CbD53842c5426634e7929541eC2318f3dCF7e",
      },
    },
    "hashkey-testnet": {
      USDC: {
        network: "hashkey-testnet",
        chainID: 133,
        coin: "USDC",
        contractAddress: "0x8FE3cB719Ee4410E236Cd6b72ab1fCDC06eF53c6",
      },
      USDT: {
        network: "hashkey-testnet",
        chainID: 133,
        coin: "USDT",
        contractAddress: "0x372325443233fEbaC1F6998aC750276468c83CC6",
      },
    },
  },
} as const;

export function createPaymentMethod(input: CreatePaymentMethodInput): PaymentMethod {
  if (!input.payTo) throw new Error("payTo is required");

  const config = getMethodConfig(input);
  return {
    ...config,
    payTo: input.payTo,
    supportedMethods: SUPPORTED_METHODS,
  };
}

export const PaymentMethods = {
  mainnet: {
    ethereumHSK: (payTo: string): PaymentMethod =>
      createPaymentMethod({ environment: "mainnet", chain: "ethereum", coin: "HSK", payTo }),
    ethereumUSDT: (payTo: string): PaymentMethod =>
      createPaymentMethod({ environment: "mainnet", chain: "ethereum", coin: "USDT", payTo }),
    ethereumUSDC: (payTo: string): PaymentMethod =>
      createPaymentMethod({ environment: "mainnet", chain: "ethereum", coin: "USDC", payTo }),
    hashkeyUSDC: (payTo: string): PaymentMethod =>
      createPaymentMethod({ environment: "mainnet", chain: "hashkey", coin: "USDC", payTo }),
    hashkeyUSDT: (payTo: string): PaymentMethod =>
      createPaymentMethod({ environment: "mainnet", chain: "hashkey", coin: "USDT", payTo }),
  },
  testnet: {
    sepoliaUSDC: (payTo: string): PaymentMethod =>
      createPaymentMethod({ environment: "testnet", chain: "sepolia", coin: "USDC", payTo }),
    sepoliaUSDT: (payTo: string): PaymentMethod =>
      createPaymentMethod({ environment: "testnet", chain: "sepolia", coin: "USDT", payTo }),
    sepoliaHSK: (payTo: string): PaymentMethod =>
      createPaymentMethod({ environment: "testnet", chain: "sepolia", coin: "HSK", payTo }),
    baseSepoliaUSDC: (payTo: string): PaymentMethod =>
      createPaymentMethod({ environment: "testnet", chain: "base-sepolia", coin: "USDC", payTo }),
    hashkeyTestnetUSDC: (payTo: string): PaymentMethod =>
      createPaymentMethod({ environment: "testnet", chain: "hashkey-testnet", coin: "USDC", payTo }),
    hashkeyTestnetUSDT: (payTo: string): PaymentMethod =>
      createPaymentMethod({ environment: "testnet", chain: "hashkey-testnet", coin: "USDT", payTo }),
  },
} as const;

function getMethodConfig(input: CreatePaymentMethodInput): MethodConfig {
  const environmentConfig = PAYMENT_METHODS[input.environment];
  const chainConfig = environmentConfig[input.chain as keyof typeof environmentConfig];
  const methodConfig = chainConfig?.[input.coin as keyof typeof chainConfig];

  if (!methodConfig) {
    throw new Error(
      `${input.coin} is not supported on ${input.environment}/${input.chain}`
    );
  }

  return methodConfig;
}
