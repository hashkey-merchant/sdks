package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hashkey-merchant/merchant-sdks/golang/builders"
	"github.com/hashkey-merchant/merchant-sdks/golang/client"
	"github.com/hashkey-merchant/merchant-sdks/golang/constants"
)

func main() {
	baseURL := os.Getenv("HASHKEY_MERCHANT_BASE_URL")
	appKey := os.Getenv("HASHKEY_MERCHANT_APP_KEY")
	appSecret := os.Getenv("HASHKEY_MERCHANT_APP_SECRET")
	merchantPrivateKey := os.Getenv("HASHKEY_MERCHANT_PRIVATE_KEY")

	if baseURL == "" || appKey == "" || appSecret == "" || merchantPrivateKey == "" {
		log.Fatal("set HASHKEY_MERCHANT_BASE_URL, HASHKEY_MERCHANT_APP_KEY, HASHKEY_MERCHANT_APP_SECRET, HASHKEY_MERCHANT_PRIVATE_KEY")
	}

	fmt.Printf("Base URL: %s\n", baseURL)

	cartClient := client.NewMultiPayCartClient(baseURL, appKey, appSecret, merchantPrivateKey)

	usdcTokenInfo, ok := constants.GetTokenInfo(constants.SepoliaInfo, "USDC")
	if !ok {
		log.Fatalf("failed to get token info")
	}

	receiverAddress := "0x99c12865b7e4e0cb8a708b448909b76aa1729afd"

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
		log.Fatalf("failed to build cart mandate: %v", err)
	}

	fmt.Println("\nMulti-pay cart mandate built")
	fmt.Printf("Cart ID: %s\n", cartMandate.Contents.ID)

	createResp, err := cartClient.CreateOrderReusable(context.Background(), cartMandate, "https://yoursite.com/redirect")
	if err != nil {
		log.Fatalf("failed to create multi-pay cart mandate: %v", err)
	}

	fmt.Println("\nMulti-pay cart mandate created")
	fmt.Printf("Payment Request ID: %s\n", createResp.PaymentRequestID)
	fmt.Printf("Payment URL: %s\n", createResp.PaymentURL)

	cartMandateID := cartMandate.Contents.ID
	fmt.Printf("\nQuery payments by cart_mandate_id: %s\n", cartMandateID)
	queryByCart(cartClient, cartMandateID)

	// In real usage, flow_id and request_id come from the payment mandate response.
	exampleFlowID := "8c1143c1-6e47-4fa0-8c67-e840a039e059"
	fmt.Printf("\nQuery payments by flow_id: %s\n", exampleFlowID)
	queryByFlow(cartClient, exampleFlowID)

	exampleRequestID := "req_20240301_abc123"
	fmt.Printf("\nQuery payment by request_id: %s\n", exampleRequestID)
	queryByRequestID(cartClient, exampleRequestID)
}

func queryByCart(c *client.MultiPayCartClient, cartMandateID string) {
	page, pageSize := 1, 20
	result, err := c.GetMultiPayPaymentsByCart(context.Background(), cartMandateID, page, pageSize)
	if err != nil {
		log.Printf("query payments by cart failed: %v", err)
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

func queryByFlow(c *client.MultiPayCartClient, flowID string) {
	result, err := c.GetMultiPayPaymentsByFlow(context.Background(), flowID, 1, 20)
	if err != nil {
		log.Printf("query payments by flow failed: %v", err)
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

func queryByRequestID(c *client.MultiPayCartClient, requestID string) {
	payment, err := c.GetMultiPayPaymentByRequestID(context.Background(), requestID)
	if err != nil {
		log.Printf("query payment by request_id failed: %v", err)
		return
	}

	fmt.Printf("Payment found:\n")
	fmt.Printf("  request_id=%s flow_id=%s status=%s amount=%s %s\n",
		payment.RequestID, payment.FlowID, payment.Status, payment.Amount, payment.Token)
}
