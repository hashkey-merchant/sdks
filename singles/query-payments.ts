/**
 * Merchant API 查询测试（单付/多付）
 * 用法:
 *   单付: npx tsx query-payments.ts --cart-mandate-id=ORDER-xxx
 *         npx tsx query-payments.ts --payment-request-id=REQ-xxx
 *         npx tsx query-payments.ts --flow-id=flow-uuid
 *   多付: npx tsx query-payments.ts --reusable --cart-mandate-id=ORDER-xxx [--page=1] [--page-size=20]
 *         npx tsx query-payments.ts --reusable --flow-id=flow-uuid [--page=1] [--page-size=20]
 *         npx tsx query-payments.ts --reusable --request-id=req_xxx
 */
process.env.NODE_TLS_REJECT_UNAUTHORIZED = "0";
import { createHmac, createHash, randomBytes } from "node:crypto";
import "dotenv/config";

function computeHMAC(
  method: string,
  path: string,
  query: string,
  body: Buffer | Uint8Array | null,
  timestamp: number,
  nonce: string,
  secret: string
): string {
  const bodyHashHex = body && body.length > 0 ? createHash("sha256").update(body).digest("hex") : "";
  const message = nonce
    ? `${method}\n${path}\n${query}\n${bodyHashHex}\n${timestamp}\n${nonce}`
    : `${method}\n${path}\n${query}\n${bodyHashHex}\n${timestamp}`;
  return createHmac("sha256", secret).update(message).digest("hex");
}

function buildAuthHeaders(
  method: string,
  path: string,
  query: string,
  appKey: string,
  appSecret: string
): Record<string, string> {
  const timestamp = Math.floor(Date.now() / 1000);
  const nonce = randomBytes(16).toString("hex");
  const signature = computeHMAC(method, path, query, null, timestamp, nonce, appSecret);
  return {
    "X-App-Key": appKey,
    "X-Signature": signature,
    "X-Timestamp": String(timestamp),
    "X-Nonce": nonce,
  };
}

function parseArgs(): { reusable: boolean; params: Record<string, string> } {
  const args = process.argv.slice(2);
  const reusable = args.includes("--reusable");
  const params: Record<string, string> = {};
  for (const arg of args) {
    if (arg.startsWith("--cart-mandate-id=")) params.cart_mandate_id = arg.slice(18);
    else if (arg.startsWith("--payment-request-id=")) params.payment_request_id = arg.slice(21);
    else if (arg.startsWith("--flow-id=")) params.flow_id = arg.slice(10);
    else if (arg.startsWith("--request-id=")) params.request_id = arg.slice(13);
    else if (arg.startsWith("--page=")) params.page = arg.slice(7);
    else if (arg.startsWith("--page-size=")) params.page_size = arg.slice(12);
  }
  return { reusable, params };
}

function buildQuery(params: Record<string, string>): string {
  return new URLSearchParams(params).toString();
}

async function main() {
  const appKey = process.env.HP2_APP_KEY ?? "";
  const appSecret = process.env.HP2_APP_SECRET ?? "";
  if (!appKey || !appSecret) {
    console.error("缺少 HP2_APP_KEY 或 HP2_APP_SECRET，请在 .env 中配置");
    process.exit(1);
  }

  const env = process.env.HP2_ENV ?? "dev";
  const baseURLMap: Record<string, string> = {
    dev: "http://localhost:8999",
    test: "https://hp2gateway.epotter-qa.io",
    qa: "https://merchant-qa.hashkeymerchant.com",
    prod: "",
  };
  const baseURL = baseURLMap[env] ?? baseURLMap.dev;

  const { reusable, params } = parseArgs();
  const path = reusable ? "/api/v1/merchant/payments/reusable" : "/api/v1/merchant/payments";
  const query = buildQuery(params);

  if (!query) {
    console.error("请指定查询参数，例如:");
    console.error("  单付: --cart-mandate-id=ORDER-xxx | --payment-request-id=REQ-xxx | --flow-id=uuid");
    console.error("  多付: --reusable --cart-mandate-id=ORDER-xxx | --reusable --flow-id=uuid | --reusable --request-id=req_xxx");
    process.exit(1);
  }

  const url = `${baseURL}${path}${query ? `?${query}` : ""}`;
  const authHeaders = buildAuthHeaders("GET", path, query, appKey, appSecret);

  console.log("GET", url);
  const resp = await fetch(url, {
    method: "GET",
    headers: { "Content-Type": "application/json", ...authHeaders },
  });

  const text = await resp.text();
  let json: unknown;
  try {
    json = JSON.parse(text);
  } catch {
    json = { raw: text };
  }
  console.log(JSON.stringify(json, null, 2));
  if (!resp.ok) process.exit(1);
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});
