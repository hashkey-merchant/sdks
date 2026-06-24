/// <reference types="node" />

import {
  HashKeyMerchantClient,
  PaymentMethods,
} from "../../dist/esm/index.js";

const baseURL = process.env.HASHKEY_MERCHANT_BASE_URL ?? "";
const appKey = process.env.HASHKEY_MERCHANT_APP_KEY ?? "";
const appSecret = process.env.HASHKEY_MERCHANT_APP_SECRET ?? "";
const merchantPrivateKey = process.env.HASHKEY_MERCHANT_PRIVATE_KEY ?? "";
const merchantID = "merchant_001";
const merchantName = "Demo Store";
const payTo = "0xeA7E";

async function main() {
  if (!baseURL) {
    throw new Error("missing HASHKEY_MERCHANT_BASE_URL");
  }

  const client = new HashKeyMerchantClient({
    baseURL,
    appKey,
    appSecret,
    merchantPrivateKey,
    merchantID,
    merchantName,
  });

  const resp = await client.createReusableOrder({
    cartID: "cart_demo_001",
    paymentRequestID: "payreq_demo_001",
    expiresInSeconds: 3600,
    total: { currency: "USD", value: "0.01" },
    displayItems: [
      {
        label: "Demo Product",
        amount: { currency: "USD", value: "0.01" },
      },
    ],
    paymentMethods: [PaymentMethods.testnet.sepoliaUSDC(payTo)],
    redirectURL: "https://merchant.example.com/redirect",
  });

  console.log(`Payment Request ID: ${resp.paymentRequestID}`);
  console.log(`Payment URL: ${resp.paymentURL}`);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});

