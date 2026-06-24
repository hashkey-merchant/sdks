import { test } from "node:test";
import assert from "node:assert/strict";
import {
  parseSignatureHeader,
  computeWebhookSignature,
  verifyWebhookSignature,
  validateWebhookTimestamp,
  verifyAndParseWebhook,
  parseWebhook,
} from "../dist/esm/index.js";

const SECRET = "whsec_test";

function signedHeader(secret, ts, body) {
  return `t=${ts},v1=${computeWebhookSignature(secret, ts, body)}`;
}

test("parseSignatureHeader parses t and v1", () => {
  const { timestamp, signature } = parseSignatureHeader("t=1700000000,v1=abcdef");
  assert.equal(timestamp, 1700000000);
  assert.equal(signature, "abcdef");
});

test("parseSignatureHeader rejects malformed headers", () => {
  assert.throws(() => parseSignatureHeader(""));
  assert.throws(() => parseSignatureHeader("v1=abc"));
  assert.throws(() => parseSignatureHeader("t=123"));
  assert.throws(() => parseSignatureHeader("t=notanumber,v1=abc"));
});

test("compute/verify webhook signature round trip", () => {
  const body = JSON.stringify({ event: "payment" });
  const ts = 1700000000;
  const sig = computeWebhookSignature(SECRET, ts, body);

  assert.ok(verifyWebhookSignature(SECRET, ts, body, sig));
  assert.ok(!verifyWebhookSignature(SECRET, ts, body, sig.replace(/.$/, "0")));
  assert.ok(!verifyWebhookSignature("wrong", ts, body, sig));
  assert.ok(!verifyWebhookSignature(SECRET, ts, JSON.stringify({ event: "x" }), sig));
});

test("validateWebhookTimestamp enforces window", () => {
  const now = Math.floor(Date.now() / 1000);
  assert.doesNotThrow(() => validateWebhookTimestamp(now));
  assert.throws(() => validateWebhookTimestamp(now - 10 * 60));
  assert.doesNotThrow(() => validateWebhookTimestamp(now - 10 * 60, 30 * 60));
});

test("verifyAndParseWebhook success", () => {
  const body = JSON.stringify({ event: "payment", data: { status: "payment-successful" } });
  const ts = Math.floor(Date.now() / 1000);
  const result = verifyAndParseWebhook({
    rawBody: body,
    signatureHeader: signedHeader(SECRET, ts, body),
    secret: SECRET,
  });
  assert.equal(result.event, "payment");
});

test("verifyAndParseWebhook rejects empty secret / missing header / bad sig / expired", () => {
  const body = JSON.stringify({ event: "payment" });
  const ts = Math.floor(Date.now() / 1000);
  const header = signedHeader(SECRET, ts, body);

  assert.throws(() => verifyAndParseWebhook({ rawBody: body, signatureHeader: header, secret: "" }));
  assert.throws(() => verifyAndParseWebhook({ rawBody: body, signatureHeader: "", secret: SECRET }));
  assert.throws(() =>
    verifyAndParseWebhook({ rawBody: body, signatureHeader: `t=${ts},v1=deadbeef`, secret: SECRET })
  );
  const expired = signedHeader(SECRET, ts - 10 * 60, body);
  assert.throws(() => verifyAndParseWebhook({ rawBody: body, signatureHeader: expired, secret: SECRET }));
});

test("parseWebhook throws on invalid JSON", () => {
  assert.throws(() => parseWebhook("not json"));
});
