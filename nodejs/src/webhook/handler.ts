import { createHmac, timingSafeEqual } from "node:crypto";
import type { ParsedSignatureHeader, PaymentNotification } from "./types.js";

export const DEFAULT_WEBHOOK_MAX_AGE_SECONDS = 5 * 60;

export function parseWebhook(
  rawBody: string | Buffer | Uint8Array
): PaymentNotification {
  const body = toUtf8String(rawBody);
  try {
    return JSON.parse(body) as PaymentNotification;
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    throw new Error(`parse webhook JSON: ${message}`);
  }
}

export function parseSignatureHeader(headerValue: string): ParsedSignatureHeader {
  if (!headerValue) throw new Error("X-Signature header is missing");

  let timestamp: number | undefined;
  let signature = "";
  for (const part of headerValue.split(",")) {
    const trimmed = part.trim();
    if (trimmed.startsWith("t=")) {
      timestamp = Number(trimmed.slice(2));
    } else if (trimmed.startsWith("v1=")) {
      signature = trimmed.slice(3);
    }
  }

  if (timestamp === undefined || !Number.isInteger(timestamp) || timestamp <= 0) {
    throw new Error("missing or invalid timestamp (t=) in X-Signature");
  }
  if (!signature) {
    throw new Error("missing signature (v1=) in X-Signature");
  }

  return { timestamp, signature };
}

export function computeWebhookSignature(
  secret: string,
  timestamp: number,
  rawBody: string | Buffer | Uint8Array
): string {
  const message = `${timestamp}.${toUtf8String(rawBody)}`;
  return createHmac("sha256", secret).update(message).digest("hex");
}

export function verifyWebhookSignature(
  secret: string,
  timestamp: number,
  rawBody: string | Buffer | Uint8Array,
  receivedSignature: string
): boolean {
  const expected = computeWebhookSignature(secret, timestamp, rawBody);
  const expectedBytes = Buffer.from(expected, "hex");
  const receivedBytes = Buffer.from(receivedSignature, "hex");

  if (expectedBytes.length !== receivedBytes.length) return false;
  return timingSafeEqual(expectedBytes, receivedBytes);
}

export function validateWebhookTimestamp(
  timestamp: number,
  maxAgeSeconds = DEFAULT_WEBHOOK_MAX_AGE_SECONDS
): void {
  if (!Number.isInteger(timestamp) || timestamp <= 0) {
    throw new Error("webhook timestamp must be a positive unix timestamp");
  }

  const maxAge = maxAgeSeconds > 0 ? maxAgeSeconds : DEFAULT_WEBHOOK_MAX_AGE_SECONDS;
  const age = Math.abs(Math.floor(Date.now() / 1000) - timestamp);
  if (age > maxAge) {
    throw new Error(`timestamp out of tolerance: age=${age}s, max=${maxAge}s`);
  }
}

/**
 * Verify a gateway webhook signature and parse the payload.
 *
 * Security:
 *   - `secret` MUST be a non-empty string. An empty/missing secret is rejected
 *     to prevent a misconfigured deployment from silently disabling signature
 *     verification.
 *   - `signatureHeader` MUST be present and the signature MUST verify. A
 *     missing `X-Signature` header is treated as an attack and rejected,
 *     closing the bypass where an attacker omits the header to skip
 *     verification and forge fake payment notifications.
 */
export function verifyAndParseWebhook(input: {
  rawBody: string | Buffer | Uint8Array;
  signatureHeader?: string;
  secret?: string;
  maxAgeSeconds?: number;
}): PaymentNotification {
  if (!input.secret) {
    throw new Error(
      "webhook secret is required: refusing to skip signature verification"
    );
  }
  if (!input.signatureHeader) {
    throw new Error(
      "webhook signature verification required: X-Signature header is missing"
    );
  }

  const { timestamp, signature } = parseSignatureHeader(input.signatureHeader);
  validateWebhookTimestamp(timestamp, input.maxAgeSeconds);
  if (!verifyWebhookSignature(input.secret, timestamp, input.rawBody, signature)) {
    throw new Error("webhook signature mismatch");
  }

  return parseWebhook(input.rawBody);
}

function toUtf8String(rawBody: string | Buffer | Uint8Array): string {
  return typeof rawBody === "string"
    ? rawBody
    : Buffer.from(rawBody).toString("utf8");
}
