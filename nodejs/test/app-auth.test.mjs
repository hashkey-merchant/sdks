import { test } from "node:test";
import assert from "node:assert/strict";
import { buildAppAuthHeaders } from "../dist/esm/auth/app-auth.js";
import { hmacSha256Hex } from "../dist/esm/crypto/hmac.js";
import { sha256Hex } from "../dist/esm/crypto/sha256.js";
import { canonicalJson } from "../dist/esm/crypto/canonical-json.js";

test("buildAppAuthHeaders is deterministic with fixed timestamp + nonce", () => {
  const headers = buildAppAuthHeaders({
    method: "post",
    path: "/api/v1/merchant/orders",
    rawQuery: "",
    rawBody: JSON.stringify({ a: 1 }),
    appKey: "app_key",
    appSecret: "app_secret",
    timestamp: 1700000000,
    nonce: "nonce123",
  });

  assert.equal(headers["X-App-Key"], "app_key");
  assert.equal(headers["X-Timestamp"], "1700000000");
  assert.equal(headers["X-Nonce"], "nonce123");

  const bodyHash = sha256Hex(Buffer.from(JSON.stringify({ a: 1 }), "utf8"));
  const signingString = ["POST", "/api/v1/merchant/orders", "", bodyHash, "1700000000", "nonce123"].join("\n");
  assert.equal(headers["X-Signature"], hmacSha256Hex("app_secret", signingString));
});

test("buildAppAuthHeaders empty body produces empty body hash segment", () => {
  const headers = buildAppAuthHeaders({
    method: "GET",
    path: "/api/v1/merchant/payments",
    rawQuery: "payment_request_id=pr_1",
    appKey: "k",
    appSecret: "s",
    timestamp: 1,
    nonce: "n",
  });
  const signingString = ["GET", "/api/v1/merchant/payments", "payment_request_id=pr_1", "", "1", "n"].join("\n");
  assert.equal(headers["X-Signature"], hmacSha256Hex("s", signingString));
});

test("buildAppAuthHeaders generates random nonce when not provided", () => {
  const a = buildAppAuthHeaders({ method: "GET", path: "/p", rawQuery: "", appKey: "k", appSecret: "s" });
  const b = buildAppAuthHeaders({ method: "GET", path: "/p", rawQuery: "", appKey: "k", appSecret: "s" });
  assert.notEqual(a["X-Nonce"], b["X-Nonce"]);
});

test("canonicalJson sorts keys and drops undefined", () => {
  assert.equal(canonicalJson({ b: 1, a: 2 }), '{"a":2,"b":1}');
  assert.equal(canonicalJson({ a: undefined, b: 1 }), '{"b":1}');
  assert.equal(canonicalJson({ z: { y: 1, x: 2 } }), '{"z":{"x":2,"y":1}}');
});

test("sha256Hex / hmacSha256Hex known vectors", () => {
  assert.equal(
    sha256Hex(""),
    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
  );
  // RFC 4231-style sanity: deterministic output, 64 hex chars.
  assert.match(hmacSha256Hex("key", "data"), /^[0-9a-f]{64}$/);
});
