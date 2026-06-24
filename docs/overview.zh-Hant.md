# HashKeyMerchant SDK 總覽

HashKeyMerchant SDK 是一套 **僅供商戶後端使用** 的 Server-Side 整合套件，用於
對接 HashKeyMerchant CartMandate 支付閘道。SDK 封裝了與閘道通訊所需的所有底層
細節，商戶應用可專注於業務邏輯，無需處理加密原語、簽名字串拼接或原始回應封套
解析。

## 1. 能力總覽

- **CartMandate 構造** — 組裝完整訂單載荷，內建必填欄位校驗。
- **商戶授權 JWT** — 簽發 ES256K 簽名的 `merchant_authorization`，並綁定
  CartMandate `contents` 的穩定 `cart_hash`。
- **AppAuth HMAC 請求簽名** — 以 HMAC-SHA256 與確定性簽名字串為每筆 Merchant
  API 請求自動加簽。
- **訂單創建** — 創建一次性訂單或可重用 / 多次付款訂單，取得 `payment_url` 並
  重定向使用者完成支付。
- **支付查詢** — 依 `payment_request_id`、`cart_mandate_id`、`flow_id`、可重用
  `request_id` 等識別碼查詢支付。
- **支付方式工廠** — 內建主網 / 測試網支付方式工廠，覆蓋 Ethereum、HashKey
  Chain、Sepolia、Base Sepolia、HashKey Testnet 的 USDC / USDT / HSK。
- **Webhook 驗簽與解析** — 一鍵完成驗簽 + 解析，採零信任契約，拒絕空 secret
  或缺失簽名標頭的請求。
- **結構化錯誤處理** — HTTP 與 API envelope 失敗統一轉換為帶有狀態碼、業務碼、
  訊息、request id 與原始資料快照的型別化錯誤。

## 2. CartMandate 構造

構造完整 CartMandate 載荷：`cart_id`、`payment_request_id`、`display_items`、
`total`、`payment_method_data`、`cart_expiry`、`merchant_info`，並可選掛入
`payer`、`shipping_options`。SDK 在送出前會自動進行必填欄位校驗，避免半成品
訂單流入閘道。

## 3. 商戶授權 JWT

- 演算法：**ES256K**（secp256k1 + ECDSA），商戶私鑰僅在後端使用。
- 對 CartMandate `contents` 做穩定（canonical）JSON 序列化後計算 `cart_hash`，
  寫入 JWT claims；任何對 cart 內容的改動都會使 JWT 失效。
- 標準 claims：`iss`、`sub`、`aud`、`iat`、`exp`、`jti`。
- JWT 預設過期時間為 cart expiry，可顯式覆寫。

## 4. AppAuth HMAC 請求簽名

每筆 Merchant API 請求 SDK 會自動添加：

- `X-App-Key`
- `X-Timestamp`
- `X-Nonce`
- `X-Signature`

簽名字串：

```text
HMAC-SHA256(
  app_secret,
  method + "\n" + path + "\n" + raw_query + "\n" + sha256_hex(raw_body) + "\n" + timestamp + "\n" + nonce
)
```

SDK 為每筆請求重新組裝簽名字串，商戶無需手動拼接。

## 5. 訂單創建

- **一次性訂單**：付款成功後該訂單即終結。
- **可重用 / 多次付款訂單**：同一筆 CartMandate 可被多次付款，常用於訂閱、長效
  paylink 等場景。

回應已正規化：

- `payment_request_id`
- `payment_url`
- `multi_pay`

## 6. 支付查詢

依識別碼查詢：

- `payment_request_id` → 單筆支付記錄。
- `cart_mandate_id` → 該 cart 維度下所有支付記錄。
- `flow_id` → 該 flow 維度下所有支付記錄。
- 可重用 `request_id` → 該可重用訂單下的單筆支付。

回應統一為單筆記錄或分頁列表結構，包含付款狀態、鏈上 `tx_signature`、付款人
地址、金額、代幣、網路、時間戳等欄位。

## 7. 支付方式工廠

商戶僅需傳入 `pay_to` 收款地址；SDK 自動填入 `chainId`、CAIP-2 `network`、代幣
合約地址與 `supported_methods` 集合。

| 環境 | 鏈 | 支援代幣 |
| --- | --- | --- |
| mainnet | Ethereum | HSK / USDT / USDC |
| mainnet | HashKey Chain | USDC / USDT |
| testnet | Sepolia | USDC / USDT / HSK |
| testnet | Base Sepolia | USDC |
| testnet | HashKey Testnet | USDC / USDT |

## 8. Webhook 驗簽與解析

簽名格式：

```text
X-Signature: t=<unix_seconds>,v1=<hmac_sha256_hex>
message    = "<unix_seconds>.<raw_body>"
signature  = HMAC-SHA256(app_secret, message)
```

- 預設防重放視窗：±5 分鐘（可自訂）。
- 一鍵驗簽 + 解析採 **零信任契約**：
  - Webhook secret 必須為非空字串。
  - `X-Signature` 標頭必須存在且通過驗簽。
  - 任一缺失即直接拋錯——以阻斷攻擊者透過剝除標頭繞過驗簽偽造上賬的攻擊路徑。

## 9. 結構化錯誤

所有 HTTP 與 API envelope 失敗會被轉換為型別化 SDK 錯誤，包含：

- HTTP 狀態碼
- 業務錯誤碼
- 可讀訊息
- `request_id`（取自 `x-request-id` 回應標頭）
- 原始回應資料快照

商戶基於型別做分支處理，不需自行解析 raw response。

## 10. 安全建議

- SDK 僅供 **商戶後端服務** 使用；`app_secret`、商戶私鑰、
  `merchant_authorization` JWT 嚴禁出現在瀏覽器或行動端程式碼中。
- `merchant_authorization` JWT 建議短壽命（分鐘級）。
- 每筆訂單使用唯一 `payment_request_id`，AppAuth 請求使用隨機 `nonce`。
- 生產日誌嚴禁完整輸出私鑰、`app_secret`、JWT、簽名與簽名字串。
- Webhook 端點必須讀取 `X-Signature` 並交給 SDK 驗簽；請確認反向代理或 API
  Gateway 不會剝除、改寫或大小寫處理錯誤該標頭。
- Webhook 驗簽器對空 secret 與空簽名標頭採拒絕策略，請勿在自身程式碼中
  `try/catch` 後忽略這些錯誤。

## 11. 推薦商戶整合流程

1. 設定後端 SDK Client：base URL、app 憑證、商戶私鑰、merchant ID、merchant
   name，任一欄位缺失應在啟動時 fail-fast。
2. 透過 CartMandate builder 構造訂單。
3. 交由 SDK 簽發 `merchant_authorization` JWT 並進行 AppAuth HMAC 簽名。
4. 創建一次性或可重用訂單，取得 `payment_url` 並重定向使用者。
5. 透過 Webhook（推薦）或主動查詢 API 處理付款結果。
6. 於 Webhook handler 內先完成驗簽 + 解析，驗簽通過後再進入業務邏輯。
