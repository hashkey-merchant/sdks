import { buildAppAuthHeaders } from "../auth/app-auth.js";
import { createMerchantAuthorizationJWT } from "../auth/merchant-jwt.js";
import { CartMandateBuilder } from "../cartmandate/builder.js";
import type {
  CartMandate,
  CreateOrderInput,
  CreateOrderResponse,
  CreateOrderResponseBody,
  HashKeyMerchantClientConfig,
  PaymentRecord,
  PaymentRecordsPage,
  QueryPaymentInput,
  QueryReusablePaymentsInput,
} from "../cartmandate/types.js";
import { HttpClient } from "./http.js";

const ROUTE_MERCHANT_ORDERS = "/api/v1/merchant/orders";
const ROUTE_MERCHANT_ORDERS_REUSABLE = "/api/v1/merchant/orders/reusable";
const ROUTE_MERCHANT_PAYMENTS = "/api/v1/merchant/payments";
const ROUTE_MERCHANT_PAYMENTS_REUSABLE = "/api/v1/merchant/payments/reusable";

export class HashKeyMerchantClient {
  private readonly config: HashKeyMerchantClientConfig;
  private readonly http: HttpClient;

  constructor(config: HashKeyMerchantClientConfig) {
    validateConfig(config);
    this.config = config;
    this.http = new HttpClient(config.baseURL, config.timeoutMs);
  }

  async createOrder(input: CreateOrderInput): Promise<CreateOrderResponse> {
    return this.createOrderWithPath(input, ROUTE_MERCHANT_ORDERS);
  }

  async createReusableOrder(
    input: CreateOrderInput
  ): Promise<CreateOrderResponse> {
    return this.createOrderWithPath(input, ROUTE_MERCHANT_ORDERS_REUSABLE);
  }

  async queryPayment(input: QueryPaymentInput): Promise<PaymentRecord> {
    const rawQuery = buildQuery(undefined, [
      ["cart_mandate_id", input.cartMandateID],
      ["payment_request_id", input.paymentRequestID],
      ["flow_id", input.flowID],
    ]);

    return this.authedRequest<PaymentRecord>({
      method: "GET",
      path: ROUTE_MERCHANT_PAYMENTS,
      rawQuery,
    });
  }

  async queryReusablePayments(
    input: QueryReusablePaymentsInput
  ): Promise<PaymentRecord | PaymentRecordsPage> {
    const rawQuery = buildQuery(input, [
      ["cart_mandate_id", input.cartMandateID],
      ["flow_id", input.flowID],
      ["request_id", input.requestID],
      ["page", input.page],
      ["page_size", input.pageSize],
    ]);

    return this.authedRequest<PaymentRecord | PaymentRecordsPage>({
      method: "GET",
      path: ROUTE_MERCHANT_PAYMENTS_REUSABLE,
      rawQuery,
    });
  }

  private async createOrderWithPath(
    input: CreateOrderInput,
    path: string
  ): Promise<CreateOrderResponse> {
    const unsignedMandate = CartMandateBuilder.fromCreateOrderInput(
      input,
      this.config.merchantName
    );
    const signedMandate = await this.signCartMandate(unsignedMandate, input);
    const requestBody = {
      cart_mandate: signedMandate,
      redirect_url: input.redirectURL,
      webhook_url: input.webhookURL,
    };

    const data = await this.authedRequest<CreateOrderResponseBody>({
      method: "POST",
      path,
      rawBody: JSON.stringify(requestBody),
    });

    return {
      paymentRequestID: data.payment_request_id,
      paymentURL: data.payment_url,
      multiPay: data.multi_pay ?? path === ROUTE_MERCHANT_ORDERS_REUSABLE,
    };
  }

  private async signCartMandate(
    mandate: CartMandate,
    input: CreateOrderInput
  ): Promise<CartMandate> {
    const merchantAuthorization = await createMerchantAuthorizationJWT({
      contents: mandate.contents,
      issuer: getMerchantAuthorizationIssuer(input, this.config.merchantName),
      subject: getMerchantAuthorizationSubject(input, this.config.merchantName),
      merchantPrivateKey: this.config.merchantPrivateKey,
      expiresAt: getMerchantAuthorizationExpiresAt(mandate, input),
    });

    return {
      ...mandate,
      merchant_authorization: merchantAuthorization,
    };
  }

  private async authedRequest<T>(input: {
    method: string;
    path: string;
    rawQuery?: string;
    rawBody?: string;
  }): Promise<T> {
    const headers = buildAppAuthHeaders({
      method: input.method,
      path: input.path,
      rawQuery: input.rawQuery ?? "",
      rawBody: input.rawBody,
      appKey: this.config.appKey,
      appSecret: this.config.appSecret,
    });

    return this.http.request<T>({
      method: input.method,
      path: input.path,
      rawQuery: input.rawQuery,
      rawBody: input.rawBody,
      headers,
    });
  }
}

function getMerchantAuthorizationIssuer(
  input: CreateOrderInput,
  defaultMerchantName: string
): string {
  return input.jwtIssuer ?? input.merchantName ?? defaultMerchantName;
}

function getMerchantAuthorizationSubject(
  input: CreateOrderInput,
  defaultMerchantName: string
): string {
  return input.jwtSubject ?? input.merchantName ?? defaultMerchantName;
}

function getMerchantAuthorizationExpiresAt(
  mandate: CartMandate,
  input: CreateOrderInput
): number {
  const now = Math.floor(Date.now() / 1000);
  if (input.jwtExpiresInSeconds != null) {
    if (
      !Number.isInteger(input.jwtExpiresInSeconds) ||
      input.jwtExpiresInSeconds <= 0
    ) {
      throw new Error("jwtExpiresInSeconds must be a positive integer");
    }
    return now + input.jwtExpiresInSeconds;
  }

  const cartExpiry = Date.parse(mandate.contents.cart_expiry);
  if (Number.isNaN(cartExpiry)) {
    throw new Error("cart_expiry must be a valid RFC3339 date-time");
  }
  return Math.floor(cartExpiry / 1000);
}

function validateConfig(config: HashKeyMerchantClientConfig): void {
  if (!config.baseURL) throw new Error("baseURL is required");
  if (!config.appKey) throw new Error("appKey is required");
  if (!config.appSecret) throw new Error("appSecret is required");
  if (!config.merchantPrivateKey) {
    throw new Error("merchantPrivateKey is required");
  }
  if (!config.merchantID) throw new Error("merchantID is required");
  if (!config.merchantName) throw new Error("merchantName is required");
}

function buildQuery(
  input: { page?: number; pageSize?: number } | undefined,
  fields: Array<[string, string | number | undefined]>
): string {
  const selected = fields.filter(([, value]) => value !== undefined);
  const identityFields = selected.filter(
    ([key]) => key !== "page" && key !== "page_size"
  );

  if (identityFields.length !== 1) {
    throw new Error("exactly one query identifier is required");
  }

  const params = new URLSearchParams();
  for (const [key, value] of selected) {
    if (value !== undefined) params.set(key, String(value));
  }

  if (input) validatePagination(input);
  return params.toString();
}

function validatePagination(input: { page?: number; pageSize?: number }): void {
  for (const key of ["page", "pageSize"] as const) {
    const value = input[key];
    if (value !== undefined && (!Number.isInteger(value) || Number(value) <= 0)) {
      throw new Error(`${key} must be a positive integer`);
    }
  }
}
