import type {
  CartMandate,
  CartMandateContents,
  ContactAddress,
  CreateOrderInput,
  DisplayItem,
  PaymentMethod,
  PaymentOptions,
} from "./types.js";
import { PaymentMethods } from "./payment-methods.js";

const DEFAULT_SUPPORTED_METHODS = "https://www.x402.org/";

export class CartMandateBuilder {
  static sepoliaUSDC(payTo: string): PaymentMethod {
    return PaymentMethods.testnet.sepoliaUSDC(payTo);
  }

  static fromCreateOrderInput(
    input: CreateOrderInput,
    defaultMerchantName: string
  ): CartMandate {
    validateCreateOrderInput(input);

    const cartExpiry = getCartExpiry(input);

    const contents: CartMandateContents = {
      id: input.cartID,
      user_cart_confirmation_required:
        input.userCartConfirmationRequired ?? false,
      payment_request: {
        method_data: input.paymentMethods.map(toMethodData),
        details: {
          id: input.paymentRequestID,
          display_items: input.displayItems.map(toDisplayItem),
          total: {
            label: input.totalLabel ?? "Total",
            amount: input.total,
          },
        },
      },
      cart_expiry: cartExpiry,
      merchant_name: input.merchantName ?? defaultMerchantName,
    };

    const options = toPaymentOptions(input.options);
    if (options) {
      contents.payment_request.options = options;
    }

    const shippingAddress = toContactAddress(input.shippingAddress);
    if (shippingAddress) {
      contents.payment_request.shipping_address = shippingAddress;
    }

    return { contents };
  }
}

function validateCreateOrderInput(input: CreateOrderInput): void {
  if (!input.cartID) throw new Error("cartID is required");
  if (!input.paymentRequestID) throw new Error("paymentRequestID is required");
  if (!input.total) throw new Error("total is required");
  if (!input.displayItems?.length) {
    throw new Error("at least one display item is required");
  }
  if (!input.paymentMethods?.length) {
    throw new Error("at least one payment method is required");
  }
  if (input.cartExpiry == null && input.expiresInSeconds == null) {
    throw new Error("cartExpiry or expiresInSeconds is required");
  }
  if (input.expiresInSeconds != null && !isPositiveInteger(input.expiresInSeconds)) {
    throw new Error("expiresInSeconds must be a positive integer");
  }

  for (const method of input.paymentMethods) {
    validatePaymentMethod(method);
  }
}

function getCartExpiry(input: CreateOrderInput): string {
  if (input.cartExpiry instanceof Date) return input.cartExpiry.toISOString();
  if (typeof input.cartExpiry === "string") return input.cartExpiry;
  if (input.expiresInSeconds == null) {
    throw new Error("cartExpiry or expiresInSeconds is required");
  }
  return new Date(Date.now() + input.expiresInSeconds * 1000).toISOString();
}

function validatePaymentMethod(method: PaymentMethod): void {
  if (!method.network) throw new Error("payment method network is required");
  if (!Number.isInteger(method.chainID) || method.chainID <= 0) {
    throw new Error("payment method chainID must be a positive integer");
  }
  if (!method.contractAddress) {
    throw new Error("payment method contractAddress is required");
  }
  if (!method.payTo) throw new Error("payment method payTo is required");
  if (!method.coin) throw new Error("payment method coin is required");

  if (method.validAfter != null && !isPositiveInteger(method.validAfter)) {
    throw new Error("payment method validAfter must be a positive integer");
  }
  if (method.validBefore != null && !isPositiveInteger(method.validBefore)) {
    throw new Error("payment method validBefore must be a positive integer");
  }
  if (
    method.validAfter != null &&
    method.validBefore != null &&
    method.validBefore <= method.validAfter
  ) {
    throw new Error("payment method validBefore must be greater than validAfter");
  }
}

function toMethodData(method: PaymentMethod): CartMandateContents["payment_request"]["method_data"][number] {
  const data: CartMandateContents["payment_request"]["method_data"][number]["data"] = {
    x402Version: 2,
    network: method.network,
    chain_id: method.chainID,
    contract_address: method.contractAddress,
    pay_to: method.payTo,
    coin: method.coin,
  };

  if (method.validAfter != null) data.valid_after = method.validAfter;
  if (method.validBefore != null) data.valid_before = method.validBefore;

  return {
    supported_methods: method.supportedMethods ?? DEFAULT_SUPPORTED_METHODS,
    data,
  };
}

function toDisplayItem(item: DisplayItem): CartMandateContents["payment_request"]["details"]["display_items"][number] {
  return {
    label: item.label,
    amount: item.amount,
    ...(item.pending == null ? {} : { pending: item.pending }),
    ...(item.refundPeriod == null ? {} : { refund_period: item.refundPeriod }),
  };
}

function toPaymentOptions(
  options?: PaymentOptions
): CartMandateContents["payment_request"]["options"] {
  if (!options) {
    return {
      request_payer_name: true,
      request_payer_email: true,
      request_shipping: false,
    };
  }

  return {
    request_payer_name: options.requestPayerName,
    request_payer_email: options.requestPayerEmail,
    request_payer_phone: options.requestPayerPhone,
    request_shipping: options.requestShipping,
    shipping_type: options.shippingType,
  };
}

function toContactAddress(
  address?: ContactAddress
): CartMandateContents["payment_request"]["shipping_address"] {
  if (!address) return undefined;

  return {
    city: address.city,
    country: address.country,
    dependent_locality: address.dependentLocality,
    organization: address.organization,
    phone_number: address.phoneNumber,
    postal_code: address.postalCode,
    recipient: address.recipient,
    region: address.region,
    sorting_code: address.sortingCode,
    address_line: address.addressLine,
  };
}

function isPositiveInteger(value: number): boolean {
  return Number.isInteger(value) && value > 0;
}
