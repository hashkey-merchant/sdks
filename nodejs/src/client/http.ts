import { HashKeyMerchantAPIError } from "../errors.js";
import type { ResponseEnvelope } from "../cartmandate/types.js";

const DEFAULT_TIMEOUT_MS = 30_000;
const SDK_VERSION = "0.1.0";

export class HttpClient {
  readonly baseURL: string;
  private readonly timeoutMs: number;

  constructor(baseURL: string, timeoutMs = DEFAULT_TIMEOUT_MS) {
    this.baseURL = baseURL.replace(/\/+$/, "");
    this.timeoutMs = timeoutMs;
  }

  async request<T>(input: {
    method: string;
    path: string;
    rawQuery?: string;
    headers?: Record<string, string>;
    rawBody?: string;
  }): Promise<T> {
    const query = input.rawQuery ? `?${input.rawQuery}` : "";
    const url = `${this.baseURL}${input.path}${query}`;
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), this.timeoutMs);

    let response: Response;
    try {
      response = await fetch(url, {
        method: input.method,
        headers: {
          "User-Agent": `hashkeymerchant-nodejs-sdk/${SDK_VERSION}`,
          ...input.headers,
        },
        body: input.rawBody,
        signal: controller.signal,
      });
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error);
      throw new Error(`HashKeyMerchant request failed: ${message}`);
    } finally {
      clearTimeout(timer);
    }

    const text = await response.text();
    const envelope = parseEnvelope(text, response.status);

    if (!response.ok || envelope.code !== 0) {
      throw new HashKeyMerchantAPIError({
        statusCode: response.status,
        code: envelope.code ?? response.status,
        message: envelope.msg || response.statusText || "HashKeyMerchant API error",
        requestId: response.headers.get("x-request-id") ?? undefined,
        data: envelope.data,
      });
    }

    return envelope.data as T;
  }
}

function parseEnvelope(text: string, statusCode: number): ResponseEnvelope {
  try {
    return JSON.parse(text) as ResponseEnvelope;
  } catch {
    throw new HashKeyMerchantAPIError({
      statusCode,
      code: statusCode,
      message: "HashKeyMerchant API returned invalid JSON",
    });
  }
}
