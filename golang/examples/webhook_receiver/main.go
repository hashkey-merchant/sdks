// webhook_receiver 演示如何在商户服务器端接收并验证网关 Webhook 回调。
//
// 运行方式：
//
//	go run ./examples/webhook_receiver/main.go
//
// 然后使用 send_test_webhook 发送一条模拟回调（见文件底部 sendTestWebhook）。
//
// 关键验证流程：
//  1. 读取请求 body（原始字节，不得提前 decode）
//  2. 取 X-Signature 请求头
//  3. 调用 webhook.VerifyAndParseWebhook —— 内部完成时间戳防重放 + HMAC-SHA256 签名校验
//  4. 根据 notification.Status 处理业务逻辑
package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/hashkey-caas/hp2-go-sdk/types"
	sdkwebhook "github.com/hashkey-caas/hp2-go-sdk/webhook"
)

// appSecret 是创建应用时获得的 app_secret，用于验证网关签名。
// 生产环境请从环境变量或配置文件读取，切勿硬编码。
const appSecret = "my-app-secret-for-demo-32chars!!"

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/webhook/payment", handlePaymentWebhook)

	addr := ":18080"
	log.Printf("Webhook receiver 启动，监听 %s/webhook/payment", addr)
	log.Printf("使用 app_secret: %q 验证签名", appSecret)

	go func() {
		// 服务器启动后自动发送一条测试回调，模拟网关推送
		time.Sleep(300 * time.Millisecond)
		sendTestWebhook(fmt.Sprintf("http://localhost%s/webhook/payment", addr))
	}()

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}

// handlePaymentWebhook 是商户实现的 Webhook 接收端点。
func handlePaymentWebhook(w http.ResponseWriter, r *http.Request) {
	// 1. 读取原始 body（必须在任何解码前读取，签名校验依赖原始字节）
	rawBody, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("[WARN] 读取 body 失败: %v", err)
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	sigHeader := r.Header.Get("X-Signature")
	log.Printf("[INFO] 收到回调  X-Signature=%q  body=%s", sigHeader, rawBody)

	// 2. 签名验证 + 解析（VerifyAndParseWebhook 一步完成）
	//    appSecret 与 X-Signature 都必须非空且签名匹配，任一缺失都会直接报错，
	//    防止攻击者通过省略请求头或商户误配置空 secret 绕过验签产生虚假上账。
	notification, err := sdkwebhook.VerifyAndParseWebhook(rawBody, sigHeader, appSecret, 0)
	if err != nil {
		log.Printf("[ERROR] Webhook 验证失败: %v", err)
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// 3. 处理业务逻辑
	switch notification.Status {
	case types.StatusPaymentSuccessful:
		log.Printf("[INFO] 支付成功 ✓")
		log.Printf("  payment_request_id : %s", notification.PaymentRequestID)
		log.Printf("  request_id         : %s", notification.RequestID)
		log.Printf("  cart_mandate_id    : %s", notification.CartMandateID)
		log.Printf("  payer_address      : %s", notification.PayerAddress)
		log.Printf("  amount             : %s %s", notification.Amount, notification.Token)
		log.Printf("  network            : %s", notification.Network)
		log.Printf("  tx_signature       : %s", notification.TxSignature)
		log.Printf("  completed_at       : %s", notification.CompletedAt)
		// TODO: 更新订单状态、发货、记录账单等业务操作

	case types.StatusPaymentFailed:
		log.Printf("[INFO] 支付失败 ✗")
		log.Printf("  payment_request_id : %s", notification.PaymentRequestID)
		log.Printf("  request_id         : %s", notification.RequestID)
		log.Printf("  status_reason      : %s", notification.StatusReason)
		// TODO: 通知用户、回滚预占库存等业务操作

	default:
		log.Printf("[WARN] 未知 status=%q，忽略", notification.Status)
	}

	// 4. 必须在 10 秒内返回 HTTP 2xx，否则网关会判定失败并重试
	w.WriteHeader(http.StatusOK)
}

// ---------------------------------------------------------------------------
// 以下为测试辅助函数，模拟网关推送回调（仅用于本地演示）
// ---------------------------------------------------------------------------

// sendTestWebhook 构造一条带有合法 HMAC-SHA256 签名的模拟回调请求。
func sendTestWebhook(targetURL string) {
	payload := types.PaymentNotification{
		EventType:        types.EventPayment,
		PaymentRequestID: "demo_payment_001",
		RequestID:        "demo_request_abc123",
		CartMandateID:    "demo_cart_merchant001",
		PayerAddress:     "0xaF96A09E265f4C04B018F99E86D0D62A5b518755",
		Amount:           "4000000",
		Token:            "USDC",
		Network:          "sepolia",
		Status:           types.StatusPaymentSuccessful,
		CreatedAt:        time.Now().UTC().Format(time.RFC3339),
		TxSignature:      "0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890ab",
		CompletedAt:      time.Now().UTC().Format(time.RFC3339),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		log.Fatalf("序列化 payload 失败: %v", err)
	}

	// 计算签名（与网关侧逻辑完全一致）
	ts := time.Now().Unix()
	sigHeader := buildSignatureHeader(appSecret, ts, body)

	req, err := http.NewRequest(http.MethodPost, targetURL, bytes.NewReader(body))
	if err != nil {
		log.Fatalf("构造请求失败: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Signature", sigHeader)

	log.Printf("[SENDER] 发送测试回调 → %s", targetURL)
	log.Printf("[SENDER] X-Signature: %s", sigHeader)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatalf("发送请求失败: %v", err)
	}
	defer resp.Body.Close()

	log.Printf("[SENDER] 响应状态: %s", resp.Status)
}

// buildSignatureHeader 按照网关的签名算法生成 X-Signature 头的值：
//
//	message   = "<unix_sec>.<raw_body>"
//	signature = hex(HMAC-SHA256(appSecret, message))
//	header    = "t=<unix_sec>,v1=<signature>"
func buildSignatureHeader(secret string, ts int64, body []byte) string {
	msg := fmt.Sprintf("%d.%s", ts, body)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(msg))
	sig := hex.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("t=%d,v1=%s", ts, sig)
}
