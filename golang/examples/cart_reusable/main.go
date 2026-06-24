package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/hashkey-caas/hp2-go-sdk/builders"
	"github.com/hashkey-caas/hp2-go-sdk/client"
	"github.com/hashkey-caas/hp2-go-sdk/config"
	"github.com/hashkey-caas/hp2-go-sdk/constants"
)

func main() {
	// Load configuration from .env file
	cfg, err := config.LoadFromEnv()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	fmt.Printf("Environment: %s\n", cfg.Environment)
	fmt.Printf("Base URL: %s\n", cfg.BaseURL)

	// Use multi-pay cart client (ecandle scenario)
	cartClient := client.NewMultiPayCartClient(cfg.BaseURL, cfg.AppKey, cfg.AppSecret, cfg.MerchantPrivateKey)

	usdcTokenInfo, ok := constants.GetTokenInfo(constants.SepoliaInfo, "USDC")
	if !ok {
		log.Fatalf("Failed to get token info")
	}

	receiverAddress := "0x99c12865b7e4e0cb8a708b448909b76aa1729afd"

	// Build cart mandate using fluent builder API
	cartMandate, err := builders.NewCartMandateBuilder().
		SetMerchantName("My MultiPay Store").
		SetCartID("YOUR_CART_ID_11").
		SetPaymentRequestID("YOUR_PAYMENT_REQUEST_ID_7").
		SetExpiry(2*time.Hour).
		AddPaymentMethod(
			constants.SepoliaInfo,
			usdcTokenInfo,
			receiverAddress,
		).
		AddDisplayItem("MultiPay Product A", "USD", "0.001").
		AddDisplayItem("MultiPay Product B", "USD", "0.002").
		SetTotal("Total", "USD", "0.004").
		SetOptions("John Doe", "john@example.com", "123 Main St").
		Build()
	if err != nil {
		log.Fatalf("Failed to build cart mandate: %v", err)
	}

	fmt.Println("\n✅ Multi-pay cart mandate built successfully!")
	fmt.Printf("Cart ID: %s\n", cartMandate.Contents.ID)

	// Create cart mandate on server (multi-pay endpoint)
	createResp, err := cartClient.CreateOrderReusable(context.Background(), cartMandate, "https://yoursite.com/redirect")
	if err != nil {
		log.Fatalf("Failed to create multi-pay cart mandate: %v", err)
	}

	fmt.Println("\n✅ Multi-pay cart mandate created successfully!")
	fmt.Printf("Payment Request ID: %s\n", createResp.PaymentRequestID)
	fmt.Printf("Payment URL: %s\n", createResp.PaymentURL)

	// Query payment records by cart_mandate_id (type=cart)
	cartMandateID := cartMandate.Contents.ID
	fmt.Printf("\n🔍 Querying payments by cart_mandate_id: %s\n", cartMandateID)
	queryByCart(cartClient, cartMandateID)

	// Query payment records by flow_id (type=flow)
	// In a real scenario, flow_id comes from the payment mandate submission response.
	// Replace with an actual flow_id to test.
	exampleFlowID := "8c1143c1-6e47-4fa0-8c67-e840a039e059"
	fmt.Printf("\n🔍 Querying payments by flow_id: %s\n", exampleFlowID)
	queryByFlow(cartClient, exampleFlowID)

	// Query a single payment record by request_id (id5)
	// In a real scenario, request_id comes from the payment mandate submission.
	exampleRequestID := "req_20240301_abc123"
	fmt.Printf("\n🔍 Querying payment by request_id: %s\n", exampleRequestID)
	queryByRequestID(cartClient, exampleRequestID)
}

// queryByCart queries all payment records under a cart_mandate_id, paginated.
func queryByCart(c *client.MultiPayCartClient, cartMandateID string) {
	page, pageSize := 1, 20
	result, err := c.GetMultiPayPaymentsByCart(context.Background(), cartMandateID, page, pageSize)
	if err != nil {
		log.Printf("Failed to query payments by cart: %v", err)
		return
	}

	fmt.Printf("Total payments: %d (page %d, page_size %d)\n", result.Total, result.Page, result.PageSize)
	for i, p := range result.List {
		fmt.Printf("  [%d] flow_id=%-40s status=%-25s amount=%s %s network=%s\n",
			i+1, p.FlowID, p.Status, p.Amount, p.Token, p.Network)
	}
	if len(result.List) == 0 {
		fmt.Println("  (no payment records found yet)")
	}
}

// queryByFlow queries payment records associated with a specific flow_id.
// A flow_id may map to multiple records (e.g. retries).
func queryByFlow(c *client.MultiPayCartClient, flowID string) {
	result, err := c.GetMultiPayPaymentsByFlow(context.Background(), flowID, 1, 20)
	if err != nil {
		log.Printf("Failed to query payments by flow: %v", err)
		return
	}

	fmt.Printf("Total payments: %d\n", result.Total)
	for i, p := range result.List {
		fmt.Printf("  [%d] flow_id=%-40s status=%-25s payer=%s\n",
			i+1, p.FlowID, p.Status, p.PayerAddress)
	}
	if len(result.List) == 0 {
		fmt.Println("  (no payment records found for this flow_id)")
	}
}

// queryByRequestID queries a single payment record by request_id (id5).
func queryByRequestID(c *client.MultiPayCartClient, requestID string) {
	payment, err := c.GetMultiPayPaymentByRequestID(context.Background(), requestID)
	if err != nil {
		log.Printf("Failed to query payment by request_id: %v", err)
		return
	}

	fmt.Printf("Payment found:\n")
	fmt.Printf("  request_id=%s flow_id=%s status=%s amount=%s %s\n",
		payment.RequestID, payment.FlowID, payment.Status, payment.Amount, payment.Token)
}
