/// <reference types="node" />

import { HashKeyMerchantClient } from "../../dist/esm/index.js";

const baseURL = process.env.HASHKEY_MERCHANT_BASE_URL ?? "";
const appKey = process.env.HASHKEY_MERCHANT_APP_KEY ?? "";
const appSecret = process.env.HASHKEY_MERCHANT_APP_SECRET ?? "";
const merchantPrivateKey = process.env.HASHKEY_MERCHANT_PRIVATE_KEY ?? "";
const merchantID = "merchant_001";
const merchantName = "Demo Store";

const paymentRequestID =
  process.env.HASHKEY_MERCHANT_QUERY_PAYMENT_REQUEST_ID ?? "payreq_demo_001";
const reusableCartMandateID =
  process.env.HASHKEY_MERCHANT_QUERY_CART_MANDATE_ID ?? "cart_demo_001";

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

  const payment = await client.queryPayment({
    paymentRequestID,
  });
  console.log("Payment record:");
  console.log(JSON.stringify(payment, null, 2));

  const reusablePayments = await client.queryReusablePayments({
    cartMandateID: reusableCartMandateID,
    page: 1,
    pageSize: 20,
  });
  console.log("Reusable payment records:");
  console.log(JSON.stringify(reusablePayments, null, 2));
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
