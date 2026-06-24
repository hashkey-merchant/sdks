import { test } from "node:test";
import assert from "node:assert/strict";
import { CartMandateBuilder, PaymentMethods } from "../dist/esm/index.js";

function validInput(overrides = {}) {
  return {
    cartID: "cart_1",
    paymentRequestID: "pr_1",
    expiresInSeconds: 3600,
    total: { currency: "USD", value: "1.00" },
    displayItems: [{ label: "Item", amount: { currency: "USD", value: "1.00" } }],
    paymentMethods: [PaymentMethods.testnet.sepoliaUSDC("0xPayTo")],
    ...overrides,
  };
}

test("fromCreateOrderInput builds contents", () => {
  const { contents } = CartMandateBuilder.fromCreateOrderInput(validInput(), "Default Store");
  assert.equal(contents.id, "cart_1");
  assert.equal(contents.merchant_name, "Default Store");
  assert.equal(contents.payment_request.details.id, "pr_1");
  assert.equal(contents.payment_request.details.display_items.length, 1);
  assert.equal(contents.payment_request.method_data.length, 1);
  assert.equal(contents.payment_request.method_data[0].data.chain_id, 11155111);
  assert.ok(contents.cart_expiry.endsWith("Z"));
});

test("merchantName override wins over default", () => {
  const { contents } = CartMandateBuilder.fromCreateOrderInput(
    validInput({ merchantName: "My Store" }),
    "Default Store"
  );
  assert.equal(contents.merchant_name, "My Store");
});

test("validation errors", () => {
  assert.throws(() => CartMandateBuilder.fromCreateOrderInput(validInput({ cartID: "" }), "S"));
  assert.throws(() => CartMandateBuilder.fromCreateOrderInput(validInput({ paymentRequestID: "" }), "S"));
  assert.throws(() => CartMandateBuilder.fromCreateOrderInput(validInput({ displayItems: [] }), "S"));
  assert.throws(() => CartMandateBuilder.fromCreateOrderInput(validInput({ paymentMethods: [] }), "S"));
  assert.throws(() =>
    CartMandateBuilder.fromCreateOrderInput(
      validInput({ expiresInSeconds: undefined, cartExpiry: undefined }),
      "S"
    )
  );
  assert.throws(() =>
    CartMandateBuilder.fromCreateOrderInput(validInput({ expiresInSeconds: -1 }), "S")
  );
});

test("explicit cartExpiry string is passed through", () => {
  const { contents } = CartMandateBuilder.fromCreateOrderInput(
    validInput({ expiresInSeconds: undefined, cartExpiry: "2030-01-02T03:04:05.000Z" }),
    "S"
  );
  assert.equal(contents.cart_expiry, "2030-01-02T03:04:05.000Z");
});
