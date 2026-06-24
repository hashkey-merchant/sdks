import { createPrivateKey, randomUUID } from "node:crypto";
import { readFile } from "node:fs/promises";
import * as jose from "jose";
import type { CartMandateContents } from "../cartmandate/types.js";
import { canonicalJson } from "../crypto/canonical-json.js";
import { sha256Hex } from "../crypto/sha256.js";

const DEFAULT_AUDIENCE = "HashKeyMerchant";

export interface MerchantAuthorizationInput {
  contents: CartMandateContents;
  issuer: string;
  subject: string;
  merchantPrivateKey: string;
  expiresAt: number;
}

export async function createMerchantAuthorizationJWT(
  input: MerchantAuthorizationInput
): Promise<string> {
  if (!input.issuer) throw new Error("merchant authorization issuer is required");
  if (!input.subject) throw new Error("merchant authorization subject is required");
  if (!input.merchantPrivateKey) {
    throw new Error("merchantPrivateKey is required");
  }

  const privateKey = await loadPrivateKey(input.merchantPrivateKey);
  const now = Math.floor(Date.now() / 1000);
  if (!Number.isInteger(input.expiresAt) || input.expiresAt <= now) {
    throw new Error("merchant authorization expiresAt must be a future unix timestamp");
  }

  return new jose.SignJWT({
    cart_hash: sha256Hex(Buffer.from(canonicalJson(input.contents), "utf8")),
  })
    .setProtectedHeader({ alg: "ES256K" })
    .setIssuer(input.issuer)
    .setSubject(input.subject)
    .setAudience(DEFAULT_AUDIENCE)
    .setIssuedAt(now)
    .setExpirationTime(input.expiresAt)
    .setJti(randomUUID())
    .sign(privateKey);
}

async function loadPrivateKey(privateKey: string): Promise<jose.KeyLike> {
  const trimmed = await normalizePrivateKeyInput(privateKey);
  if (!trimmed.includes("-----BEGIN")) {
    throw new Error(
      "merchantPrivateKey must be a PEM encoded private key or a PEM file path"
    );
  }

  if (trimmed.includes("BEGIN EC PRIVATE KEY")) {
    return createPrivateKey({
      key: trimmed,
      format: "pem",
      type: "sec1",
    }) as jose.KeyLike;
  }

  return (await jose.importPKCS8(trimmed, "ES256K")) as jose.KeyLike;
}

async function normalizePrivateKeyInput(input: string): Promise<string> {
  const trimmed = input.trim();
  if (trimmed.includes("-----BEGIN")) {
    return trimmed.replace(/\\n/g, "\n");
  }

  try {
    return (await readFile(trimmed, "utf8")).trim();
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    throw new Error(`failed to read merchantPrivateKey file: ${message}`);
  }
}
