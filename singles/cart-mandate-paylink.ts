process.env.NODE_TLS_REJECT_UNAUTHORIZED = "0";
import { createHmac, createHash, createPrivateKey, randomBytes } from "node:crypto";
import * as jose from "jose";
import "dotenv/config";

type PaymentItem = { label: string; amount: { currency: string; value: string } };
type PaymentDetailsInit = { id: string; display_items: PaymentItem[]; total: PaymentItem };
type PaymentMethodData = {
  supported_methods: string;
  data: {
    x402Version: number;
    network: string;
    chain_id: number;
    contract_address: string;
    pay_to: string;
    coin: string;
  };
};
type CartContents = {
  id: string;
  user_cart_confirmation_required: boolean;
  payment_request: { method_data: PaymentMethodData[]; details: PaymentDetailsInit };
  cart_expiry: string;
  merchant_name: string;
};
type AP2CartMandate = { contents: CartContents; merchant_authorization?: string };

function computeHMAC(
  method: string,
  path: string,
  query: string,
  body: Buffer | Uint8Array | null,
  timestamp: number,
  nonce: string,
  secret: string
): string {
  let bodyHashHex = "";
  if (body && body.length > 0) {
    bodyHashHex = createHash("sha256").update(body).digest("hex");
  }
  if (nonce && nonce.length > 0) {
      const message = `${method}\n${path}\n${query}\n${bodyHashHex}\n${timestamp}\n${nonce}`;
      return createHmac("sha256", secret).update(message).digest("hex");
  }else{
    const message = `${method}\n${path}\n${query}\n${bodyHashHex}\n${timestamp}`;
    return createHmac("sha256", secret).update(message).digest("hex");
  }
}

function buildAuthHeaders(
  method: string,
  path: string,
  query: string,
  body: Buffer | Uint8Array | null,
  appKey: string,
  appSecret: string
): Record<string, string> {
  const timestamp = Math.floor(Date.now() / 1000);
  //check env
  const env = process.env.HP2_ENV ?? "";
  console.log("env", env);
  let nonce = "";
  if (env === "qa") {
    nonce = randomBytes(16).toString("hex");
  } else {
    nonce = randomBytes(16).toString("hex");
  }
  const signature = computeHMAC(method, path, query, body, timestamp, nonce, appSecret);
  return { "X-App-Key": appKey, "X-Signature": signature, "X-Timestamp": String(timestamp), "X-Nonce": nonce };
}

async function loadPrivateKeyFromPEM(pemData: string): Promise<jose.KeyLike> {
  if (!pemData || !pemData.includes("-----BEGIN")) {
    throw new Error("failed to parse PEM block");
  }
  try {
    return (await jose.importPKCS8(pemData, "ES256K")) as jose.KeyLike;
  } catch (e) {
    if (pemData.includes("BEGIN EC PRIVATE KEY")) {
      try {
        const keyObject = createPrivateKey({ key: pemData, format: "pem", type: "sec1" });
        return keyObject as unknown as jose.KeyLike;
      } catch {
        throw new Error("failed to parse EC (SEC1) PEM, please convert to PKCS8: openssl pkcs8 -topk8 -nocrypt -in sec1.pem -out pkcs8.pem");
      }
    }
    throw new Error("failed to parse PKCS8 PEM");
  }
}

function sortKeys(val: unknown): unknown {
  if (val === null || val === undefined || typeof val !== "object") return val;
  if (Array.isArray(val)) return val.map(sortKeys);
  const obj = val as Record<string, unknown>;
  const sorted: Record<string, unknown> = {};
  for (const k of Object.keys(obj).sort()) sorted[k] = sortKeys(obj[k]);
  return sorted;
}

function hashCanonicalJSON(obj: Record<string, unknown>): string {
  const jsonStr = JSON.stringify(sortKeys(obj));
  return createHash("sha256").update(jsonStr).digest("hex");
}

class MerchantAuthJWT {
  private key: jose.KeyLike;
  constructor(key: jose.KeyLike) {
    this.key = key;
  }
  async sign(cartContents: Record<string, unknown>, merchantName: string): Promise<string> {
    const cartHash = hashCanonicalJSON(cartContents);
    const nowSec = Math.floor(Date.now() / 1000);
    const jti = `JWT-${nowSec}-${randomBytes(4).toString("hex")}`;
    return await new jose.SignJWT({ cart_hash: cartHash })
      .setProtectedHeader({ alg: "ES256K" })
      .setIssuer(merchantName)
      .setSubject(merchantName)
      .setAudience("HashkeyMerchant") //处理商固定
      .setIssuedAt(nowSec)
      .setExpirationTime(nowSec + 3600) //jwt过期时间，不影响支付链接的使用
      .setJti(jti)
      .sign(this.key);
  }
}

async function main() {
  const env = process.env.HP2_ENV ?? "dev";
  const appKey = process.env.HP2_APP_KEY ?? "";
  const appSecret = process.env.HP2_APP_SECRET ?? "";
  const merchantPEM = process.env.HP2_MERCHANT_PRIVATE_KEY ?? "";

  if (!appKey || !appSecret || !merchantPEM) {
    throw new Error("missing HP2_APP_KEY, HP2_APP_SECRET or HP2_MERCHANT_PRIVATE_KEY");
  }

  const baseURLMap: Record<string, string> = {
    dev: "http://localhost:8999",
    test: "https://hp2gateway.epotter-qa.io", //内部测试地址
    qa: "https://merchant-qa.hashkeymerchant.com",
    stg: "https://merchant-stg.hashkeymerchant.com",
    prod: "",
  };
  const baseURL = baseURLMap[env] ?? baseURLMap.dev;
  const path = "/api/v1/merchant/orders/reusable"; // 多笔下单（merchant API）

  const merchantName = "My Store2";
  //random id
  const randomID = Math.random().toString(36).substring(2, 15);
  const cartID = `YOUR_CART_ID_DEMO_${randomID}`; //自由设置不可重复
  const paymentRequestID = `YOUR_PAYMENT_REQUEST_ID_DEMO_${randomID}`; //同一个cartID, 不可重复
  const expirySec = Math.floor(Date.now() / 1000) + 365 * 24 * 3600; //支付链接：过期时间（一年后）

  const details: PaymentDetailsInit = {
    id: paymentRequestID,
    display_items: [{ label: "Demo Product", amount: { currency: "USD", value: "0.01" } }],
    total: { label: "Total", amount: { currency: "USD", value: "0.01" } },
  };

  const methodData: PaymentMethodData[] = [
    {
      supported_methods: "https://www.x402.org/", //支付协议(固定)
      data: {
        x402Version: 2, //支付协议版本(固定)
        network: "sepolia", //支付网络名称
        chain_id: 11155111, //支付网络chainid
        coin: "USDC", //合约代币名称
        contract_address: "0x1c7d4b196cb0c7b01d743fbc6116a902379c7238", //合约地址
        pay_to: "0x99c12865b7e4e0cb8a708b448909b76aa1729afd" //收款地址
      },
    //   data: {
    //     x402Version: 2, //支付协议版本(固定)
    //     network: "ethereum", //支付网络名称
    //     chain_id: 1, //支付网络chainid
    //     coin: "USDC", //合约代币名称
    //     contract_address: "0xA0b86991c6218b36c1d19D4a2e9Eb0cE3606eB48", //合约地址
    //     pay_to: "0x99c12865b7e4e0cb8a708b448909b76aa1729afd" //收款地址
    //   },
    },
    // {
    //   supported_methods: "https://www.x402.org/", //支付协议(固定)
    //   data: {
    //     x402Version: 2, //支付协议版本(固定)
    //     network: "hashkey-testnet", //支付网络名称
    //     chain_id: 133, //支付网络chainid
    //     coin: "USDC", //合约代币名称
    //     contract_address: "0x8FE3cB719Ee4410E236Cd6b72ab1fCDC06eF53c6", //合约地址
    //     pay_to: "0x99c12865b7e4e0cb8a708b448909b76aa1729afd" //收款地址
    //   },
    // },
    // {
    //   supported_methods: "https://www.x402.org/", //支付协议(固定)
    //   data: {
    //     x402Version: 2, //支付协议版本(固定)
    //     network: "hashkey-testnet", //支付网络名称
    //     chain_id: 133, //支付网络chainid
    //     coin: "USDT", //合约代币名称
    //     contract_address: "0x372325443233fEbaC1F6998aC750276468c83CC6", //合约地址
    //     pay_to: "0x99c12865b7e4e0cb8a708b448909b76aa1729afd" //收款地址
    //   }
    // },
  ];

  const contents: CartContents = {
    id: cartID,
    user_cart_confirmation_required: false,
    payment_request: { method_data: methodData, details },
    cart_expiry: new Date(expirySec * 1000).toISOString(), //支付链接过期时间
    merchant_name: merchantName,
  };

  const privateKey = await loadPrivateKeyFromPEM(merchantPEM);
  const signer = new MerchantAuthJWT(privateKey);
  const merchantAuth = await signer.sign(JSON.parse(JSON.stringify(contents)), merchantName);

  const cartMandate: AP2CartMandate = { contents, merchant_authorization: merchantAuth };
  const reqBody = { cart_mandate: cartMandate, redirect_url: "https://merchant.example.com/redirect" };
  const bodyBytes = Buffer.from(JSON.stringify(reqBody));
  const authHeaders = buildAuthHeaders("POST", path, "", bodyBytes, appKey, appSecret);

  const resp = await fetch(`${baseURL}${path}`, {
    method: "POST",
    headers: { "Content-Type": "application/json", ...authHeaders },
    body: JSON.stringify(reqBody),
  });

  const text = await resp.text();
  let json: any;
  try {
    json = JSON.parse(text);
  } catch {
    json = { raw: text };
  }
  console.log(json);
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});
