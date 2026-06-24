import { randomBytes } from "node:crypto";
import { hmacSha256Hex } from "../crypto/hmac.js";
import { sha256Hex } from "../crypto/sha256.js";

export interface AppAuthHeadersInput {
  method: string;
  path: string;
  rawQuery: string;
  rawBody?: string;
  appKey: string;
  appSecret: string;
  timestamp?: number;
  nonce?: string;
}

export function buildAppAuthHeaders(
  input: AppAuthHeadersInput
): Record<string, string> {
  const method = input.method.toUpperCase();
  const timestamp = input.timestamp ?? Math.floor(Date.now() / 1000);
  const nonce = input.nonce ?? randomBytes(16).toString("hex");
  const bodyHash = input.rawBody ? sha256Hex(Buffer.from(input.rawBody, "utf8")) : "";

  const signingString = [
    method,
    input.path,
    input.rawQuery,
    bodyHash,
    String(timestamp),
    nonce,
  ].join("\n");

  return {
    "Content-Type": "application/json",
    "X-App-Key": input.appKey,
    "X-Timestamp": String(timestamp),
    "X-Nonce": nonce,
    "X-Signature": hmacSha256Hex(input.appSecret, signingString),
  };
}
