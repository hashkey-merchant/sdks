import { test } from "node:test";
import assert from "node:assert/strict";
import http from "node:http";
import { generateKeyPairSync } from "node:crypto";
import { HashKeyMerchantClient, PaymentMethods } from "../dist/esm/index.js";

function merchantKeyPEM() {
  const { privateKey } = generateKeyPairSync("ec", { namedCurve: "secp256k1" });
  return privateKey.export({ format: "pem", type: "sec1" }).toString();
}

function startServer(handler) {
  return new Promise((resolve) => {
    const server = http.createServer((req, res) => {
      const chunks = [];
      req.on("data", (c) => chunks.push(c));
      req.on("end", () => handler(req, res, Buffer.concat(chunks).toString("utf8")));
    });
    server.listen(0, "127.0.0.1", () => {
      const { port } = server.address();
      resolve({ server, baseURL: `http://127.0.0.1:${port}` });
    });
  });
}

function newClient(baseURL) {
  return new HashKeyMerchantClient({
    baseURL,
    appKey: "app_key",
    appSecret: "app_secret",
    merchantPrivateKey: merchantKeyPEM(),
    merchantID: "merchant_001",
    merchantName: "Demo Store",
  });
}

const orderInput = {
  cartID: "cart_1",
  paymentRequestID: "pr_1",
  expiresInSeconds: 3600,
  total: { currency: "USD", value: "1.00" },
  displayItems: [{ label: "Item", amount: { currency: "USD", value: "1.00" } }],
  paymentMethods: [PaymentMethods.testnet.sepoliaUSDC("0xPayTo")],
  redirectURL: "https://merchant.example.com/redirect",
};

test("createReusableOrder signs request and parses response", async () => {
  let captured = {};
  const { server, baseURL } = await startServer((req, res, body) => {
    captured.path = req.url;
    captured.appKey = req.headers["x-app-key"];
    captured.signature = req.headers["x-signature"];
    captured.body = JSON.parse(body);
    res.setHeader("Content-Type", "application/json");
    res.end(
      JSON.stringify({
        code: 0,
        msg: "ok",
        data: { payment_request_id: "pr_1", payment_url: "https://pay.example.com/pr_1", multi_pay: true },
      })
    );
  });

  try {
    const client = newClient(baseURL);
    const resp = await client.createReusableOrder(orderInput);

    assert.equal(resp.paymentRequestID, "pr_1");
    assert.equal(resp.paymentURL, "https://pay.example.com/pr_1");
    assert.equal(resp.multiPay, true);

    assert.equal(captured.path, "/api/v1/merchant/orders/reusable");
    assert.equal(captured.appKey, "app_key");
    assert.ok(captured.signature, "X-Signature must be present");
    assert.ok(
      captured.body.cart_mandate.merchant_authorization,
      "merchant_authorization must be signed and present"
    );
  } finally {
    server.close();
  }
});

test("queryPayment sends identifier and returns record", async () => {
  const { server, baseURL } = await startServer((req, res) => {
    const url = new URL(req.url, baseURL);
    assert.equal(url.pathname, "/api/v1/merchant/payments");
    assert.equal(url.searchParams.get("payment_request_id"), "pr_1");
    res.setHeader("Content-Type", "application/json");
    res.end(JSON.stringify({ code: 0, msg: "ok", data: { payment_request_id: "pr_1", status: "payment-successful" } }));
  });

  try {
    const client = newClient(baseURL);
    const record = await client.queryPayment({ paymentRequestID: "pr_1" });
    assert.equal(record.status, "payment-successful");
  } finally {
    server.close();
  }
});

test("API error envelope surfaces as HashKeyMerchantAPIError", async () => {
  const { server, baseURL } = await startServer((req, res) => {
    res.statusCode = 400;
    res.setHeader("Content-Type", "application/json");
    res.end(JSON.stringify({ code: 40001, msg: "invalid merchant" }));
  });

  try {
    const client = newClient(baseURL);
    await assert.rejects(() => client.createReusableOrder(orderInput), /invalid merchant/);
  } finally {
    server.close();
  }
});

test("constructor validates required config", () => {
  assert.throws(
    () =>
      new HashKeyMerchantClient({
        baseURL: "",
        appKey: "k",
        appSecret: "s",
        merchantPrivateKey: "x",
        merchantID: "m",
        merchantName: "n",
      })
  );
});
