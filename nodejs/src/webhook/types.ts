export const EventPayment = "payment";
export const StatusPaymentSuccessful = "payment-successful";
export const StatusPaymentFailed = "payment-failed";

export interface PaymentNotification {
  event_type: string;
  payment_request_id: string;
  request_id: string;
  cart_mandate_id: string;
  payer_address: string;
  amount: string;
  token: string;
  token_address: string;
  network: string;
  status: string;
  created_at: string;
  tx_signature?: string;
  completed_at?: string;
  status_reason?: string;
}

export interface ParsedSignatureHeader {
  timestamp: number;
  signature: string;
}
