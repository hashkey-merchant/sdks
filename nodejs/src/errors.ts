export class HashKeyMerchantAPIError extends Error {
  readonly statusCode: number;
  readonly code: number | string;
  readonly requestId?: string;
  readonly data?: unknown;

  constructor(input: {
    statusCode: number;
    code: number | string;
    message: string;
    requestId?: string;
    data?: unknown;
  }) {
    super(input.message);
    this.name = "HashKeyMerchantAPIError";
    this.statusCode = input.statusCode;
    this.code = input.code;
    this.requestId = input.requestId;
    this.data = input.data;
  }
}
