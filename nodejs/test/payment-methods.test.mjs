import { test } from "node:test";
import assert from "node:assert/strict";
import { PaymentMethods, createPaymentMethod } from "../dist/esm/index.js";

test("sepoliaUSDC factory returns expected config", () => {
  const m = PaymentMethods.testnet.sepoliaUSDC("0xPayTo");
  assert.equal(m.network, "sepolia");
  assert.equal(m.chainID, 11155111);
  assert.equal(m.coin, "USDC");
  assert.equal(m.contractAddress, "0x1c7D4B196Cb0C7B01d743Fbc6116a902379C7238");
  assert.equal(m.payTo, "0xPayTo");
  assert.equal(m.supportedMethods, "https://www.x402.org/");
});

test("mainnet ethereumUSDC factory", () => {
  const m = PaymentMethods.mainnet.ethereumUSDC("0xabc");
  assert.equal(m.network, "ethereum");
  assert.equal(m.chainID, 1);
  assert.equal(m.coin, "USDC");
});

test("createPaymentMethod requires payTo", () => {
  assert.throws(() => createPaymentMethod({ environment: "testnet", chain: "sepolia", coin: "USDC", payTo: "" }));
});

test("createPaymentMethod rejects unsupported coin/chain", () => {
  assert.throws(() =>
    createPaymentMethod({ environment: "testnet", chain: "sepolia", coin: "DOGE", payTo: "0x1" })
  );
});
