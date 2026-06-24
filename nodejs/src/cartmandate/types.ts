export interface HashKeyMerchantClientConfig {
  baseURL: string;
  appKey: string;
  appSecret: string;
  merchantPrivateKey: string;
  merchantID: string;
  merchantName: string;
  timeoutMs?: number;
}

export interface Amount {
  currency: string;
  value: string;
}

export interface DisplayItem {
  label: string;
  amount: Amount;
  pending?: boolean;
  refundPeriod?: number;
}

export interface PaymentMethod {
  network: string;
  chainID: number;
  contractAddress: string;
  payTo: string;
  coin: string;
  supportedMethods?: string;
  validAfter?: number;
  validBefore?: number;
}

export interface PaymentOptions {
  requestPayerName?: boolean;
  requestPayerEmail?: boolean;
  requestPayerPhone?: boolean;
  requestShipping?: boolean;
  shippingType?: string;
}

export interface ContactAddress {
  city?: string;
  country?: string;
  dependentLocality?: string;
  organization?: string;
  phoneNumber?: string;
  postalCode?: string;
  recipient?: string;
  region?: string;
  sortingCode?: string;
  addressLine?: string[];
}

interface CreateOrderInputBase {
  cartID: string;
  paymentRequestID: string;
  total: Amount;
  displayItems: DisplayItem[];
  paymentMethods: PaymentMethod[];
  redirectURL?: string;
  merchantName?: string;
  totalLabel?: string;
  userCartConfirmationRequired?: boolean;
  options?: PaymentOptions;
  shippingAddress?: ContactAddress;
  webhookURL?: string;
  jwtExpiresInSeconds?: number;
  jwtIssuer?: string;
  jwtSubject?: string;
}

export type CreateOrderInput =
  | (CreateOrderInputBase & {
      cartExpiry: string | Date;
      expiresInSeconds?: never;
    })
  | (CreateOrderInputBase & {
      cartExpiry?: never;
      expiresInSeconds: number;
    });

export interface CreateOrderResponse {
  paymentRequestID: string;
  paymentURL: string;
  multiPay: boolean;
}

export interface QueryPaymentInput {
  cartMandateID?: string;
  paymentRequestID?: string;
  flowID?: string;
}

export interface QueryReusablePaymentsInput {
  cartMandateID?: string;
  flowID?: string;
  requestID?: string;
  page?: number;
  pageSize?: number;
}

export interface PaymentRecord {
  [key: string]: unknown;
  payment_request_id?: string;
  request_id?: string;
  flow_id?: string;
  status?: string;
}

export interface PaymentRecordsPage {
  list: PaymentRecord[];
  total: number;
  page: number;
  page_size: number;
}

export interface CartMandate {
  contents: CartMandateContents;
  merchant_authorization?: string;
}

export interface CartMandateContents {
  id: string;
  user_cart_confirmation_required: boolean;
  payment_request: {
    method_data: Array<{
      supported_methods: string;
      data: {
        x402Version: 2;
        network: string;
        chain_id: number;
        contract_address: string;
        pay_to: string;
        coin: string;
        valid_after?: number;
        valid_before?: number;
      };
    }>;
    details: {
      id: string;
      display_items: Array<{
        label: string;
        amount: Amount;
        pending?: boolean;
        refund_period?: number;
      }>;
      total: {
        label: string;
        amount: Amount;
      };
    };
    options?: {
      request_payer_name?: boolean;
      request_payer_email?: boolean;
      request_payer_phone?: boolean;
      request_shipping?: boolean;
      shipping_type?: string;
    };
    shipping_address?: {
      city?: string;
      country?: string;
      dependent_locality?: string;
      organization?: string;
      phone_number?: string;
      postal_code?: string;
      recipient?: string;
      region?: string;
      sorting_code?: string;
      address_line?: string[];
    };
  };
  cart_expiry: string;
  merchant_name: string;
}

export interface ResponseEnvelope<T = unknown> {
  code: number;
  msg: string;
  data?: T;
}

export interface CreateOrderResponseBody {
  payment_request_id: string;
  payment_url: string;
  multi_pay?: boolean;
}
