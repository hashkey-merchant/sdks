package client

const (
	// Merchant API (HMAC auth)
	routeMerchantOrders           = "/api/v1/merchant/orders"
	routeMerchantOrdersReusable   = "/api/v1/merchant/orders/reusable"
	routeMerchantPayments         = "/api/v1/merchant/payments"
	routeMerchantPaymentsReusable = "/api/v1/merchant/payments/reusable"

	// Checkout API (no auth, for flow order info)
	routeCheckoutOrderByFlow = "/api/v1/checkout/orders/%s"
)
