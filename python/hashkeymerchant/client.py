from __future__ import annotations

import json
import time
from datetime import datetime, timezone
from typing import Any, Mapping
from urllib.parse import urlencode

from .auth import build_app_auth_headers, create_merchant_authorization_jwt
from .builder import CartMandateBuilder
from .errors import HashKeyMerchantAPIError

ROUTE_MERCHANT_ORDERS = "/api/v1/merchant/orders"
ROUTE_MERCHANT_ORDERS_REUSABLE = "/api/v1/merchant/orders/reusable"
ROUTE_MERCHANT_PAYMENTS = "/api/v1/merchant/payments"
ROUTE_MERCHANT_PAYMENTS_REUSABLE = "/api/v1/merchant/payments/reusable"

DEFAULT_TIMEOUT_SECONDS = 30
SDK_VERSION = "0.1.0"


class HashKeyMerchantClient:
    def __init__(
        self,
        *,
        base_url: str,
        app_key: str,
        app_secret: str,
        merchant_private_key: str,
        merchant_id: str,
        merchant_name: str,
        timeout_seconds: float = DEFAULT_TIMEOUT_SECONDS,
    ) -> None:
        _validate_config(
            base_url=base_url,
            app_key=app_key,
            app_secret=app_secret,
            merchant_private_key=merchant_private_key,
            merchant_id=merchant_id,
            merchant_name=merchant_name,
        )
        self.base_url = base_url.rstrip("/")
        self.app_key = app_key
        self.app_secret = app_secret
        self.merchant_private_key = merchant_private_key
        self.merchant_id = merchant_id
        self.merchant_name = merchant_name
        self.timeout_seconds = timeout_seconds
        self.session = None

    def create_order(self, input_data: Mapping[str, Any]) -> dict[str, Any]:
        return self._create_order_with_path(input_data, ROUTE_MERCHANT_ORDERS)

    def create_reusable_order(self, input_data: Mapping[str, Any]) -> dict[str, Any]:
        return self._create_order_with_path(input_data, ROUTE_MERCHANT_ORDERS_REUSABLE)

    def query_payment(
        self,
        *,
        cart_mandate_id: str | None = None,
        payment_request_id: str | None = None,
        flow_id: str | None = None,
    ) -> dict[str, Any]:
        raw_query = _build_query(
            [
                ("cart_mandate_id", cart_mandate_id),
                ("payment_request_id", payment_request_id),
                ("flow_id", flow_id),
            ]
        )
        return self._authed_request("GET", ROUTE_MERCHANT_PAYMENTS, raw_query=raw_query)

    def query_reusable_payments(
        self,
        *,
        cart_mandate_id: str | None = None,
        flow_id: str | None = None,
        request_id: str | None = None,
        page: int | None = None,
        page_size: int | None = None,
    ) -> dict[str, Any]:
        raw_query = _build_query(
            [
                ("cart_mandate_id", cart_mandate_id),
                ("flow_id", flow_id),
                ("request_id", request_id),
                ("page", page),
                ("page_size", page_size),
            ],
            pagination={"page": page, "page_size": page_size},
        )
        return self._authed_request("GET", ROUTE_MERCHANT_PAYMENTS_REUSABLE, raw_query=raw_query)

    def _create_order_with_path(self, input_data: Mapping[str, Any], path: str) -> dict[str, Any]:
        unsigned_mandate = CartMandateBuilder.from_create_order_input(input_data, self.merchant_name)
        signed_mandate = self._sign_cart_mandate(unsigned_mandate, input_data)
        request_body: dict[str, Any] = {"cart_mandate": signed_mandate}
        _put_if_present(request_body, "redirect_url", _get(input_data, "redirect_url", "redirectURL"))
        _put_if_present(request_body, "webhook_url", _get(input_data, "webhook_url", "webhookURL"))

        data = self._authed_request(
            "POST",
            path,
            raw_body=json.dumps(request_body, separators=(",", ":"), ensure_ascii=False),
        )
        return {
            "payment_request_id": data.get("payment_request_id"),
            "payment_url": data.get("payment_url"),
            "multi_pay": data.get("multi_pay", path == ROUTE_MERCHANT_ORDERS_REUSABLE),
        }

    def _sign_cart_mandate(
        self,
        mandate: dict[str, Any],
        input_data: Mapping[str, Any],
    ) -> dict[str, Any]:
        merchant_authorization = create_merchant_authorization_jwt(
            contents=mandate["contents"],
            issuer=_get(input_data, "jwt_issuer", "jwtIssuer")
            or _get(input_data, "merchant_name", "merchantName")
            or self.merchant_name,
            subject=_get(input_data, "jwt_subject", "jwtSubject")
            or _get(input_data, "merchant_name", "merchantName")
            or self.merchant_name,
            merchant_private_key=self.merchant_private_key,
            expires_at=_get_merchant_authorization_expires_at(mandate, input_data),
        )
        return {**mandate, "merchant_authorization": merchant_authorization}

    def _authed_request(
        self,
        method: str,
        path: str,
        *,
        raw_query: str = "",
        raw_body: str | None = None,
    ) -> dict[str, Any]:
        headers = build_app_auth_headers(
            method=method,
            path=path,
            raw_query=raw_query,
            raw_body=raw_body,
            app_key=self.app_key,
            app_secret=self.app_secret,
        )
        return self._request(method, path, raw_query=raw_query, raw_body=raw_body, headers=headers)

    def _request(
        self,
        method: str,
        path: str,
        *,
        raw_query: str = "",
        raw_body: str | None = None,
        headers: Mapping[str, str] | None = None,
    ) -> dict[str, Any]:
        query = f"?{raw_query}" if raw_query else ""
        url = f"{self.base_url}{path}{query}"
        import requests

        if self.session is None:
            self.session = requests.Session()

        try:
            response = self.session.request(
                method,
                url,
                data=raw_body,
                headers={
                    "User-Agent": f"hashkeymerchant-python-sdk/{SDK_VERSION}",
                    **dict(headers or {}),
                },
                timeout=self.timeout_seconds,
            )
        except requests.RequestException as exc:
            raise RuntimeError(f"HashKeyMerchant request failed: {exc}") from exc

        envelope = _parse_envelope(response.text, response.status_code)
        if not response.ok or envelope.get("code") != 0:
            raise HashKeyMerchantAPIError(
                status_code=response.status_code,
                code=envelope.get("code", response.status_code),
                message=envelope.get("msg") or response.reason or "HashKeyMerchant API error",
                request_id=response.headers.get("x-request-id"),
                data=envelope.get("data"),
            )
        return envelope.get("data")


def _get_merchant_authorization_expires_at(
    mandate: Mapping[str, Any],
    input_data: Mapping[str, Any],
) -> int:
    jwt_expires_in_seconds = _get(input_data, "jwt_expires_in_seconds", "jwtExpiresInSeconds")
    now = int(time.time())
    if jwt_expires_in_seconds is not None:
        if not _is_positive_integer(jwt_expires_in_seconds):
            raise ValueError("jwt_expires_in_seconds must be a positive integer")
        return now + int(jwt_expires_in_seconds)

    cart_expiry = mandate["contents"]["cart_expiry"]
    try:
        dt = datetime.fromisoformat(cart_expiry.replace("Z", "+00:00"))
    except ValueError as exc:
        raise ValueError("cart_expiry must be a valid RFC3339 date-time") from exc
    if dt.tzinfo is None:
        dt = dt.replace(tzinfo=timezone.utc)
    return int(dt.timestamp())


def _validate_config(**config: str) -> None:
    for key, value in config.items():
        if not value:
            raise ValueError(f"{key} is required")


def _build_query(
    fields: list[tuple[str, Any]],
    *,
    pagination: Mapping[str, int | None] | None = None,
) -> str:
    selected = [(key, value) for key, value in fields if value is not None]
    identity_fields = [(key, value) for key, value in selected if key not in {"page", "page_size"}]
    if len(identity_fields) != 1:
        raise ValueError("exactly one query identifier is required")

    if pagination:
        for key, value in pagination.items():
            if value is not None and not _is_positive_integer(value):
                raise ValueError(f"{key} must be a positive integer")

    return urlencode([(key, str(value)) for key, value in selected])


def _parse_envelope(text: str, status_code: int) -> dict[str, Any]:
    try:
        envelope = json.loads(text)
    except json.JSONDecodeError as exc:
        raise HashKeyMerchantAPIError(
            status_code=status_code,
            code=status_code,
            message="HashKeyMerchant API returned invalid JSON",
        ) from exc
    if not isinstance(envelope, dict):
        raise HashKeyMerchantAPIError(
            status_code=status_code,
            code=status_code,
            message="HashKeyMerchant API returned invalid JSON",
        )
    return envelope


def _get(data: Mapping[str, Any], *keys: str, default: Any = None) -> Any:
    for key in keys:
        if key in data:
            return data[key]
    return default


def _put_if_present(output: dict[str, Any], key: str, value: Any) -> None:
    if value is not None:
        output[key] = value


def _is_positive_integer(value: Any) -> bool:
    return isinstance(value, int) and not isinstance(value, bool) and value > 0


HashKeyMerchantClient.createOrder = HashKeyMerchantClient.create_order
HashKeyMerchantClient.createReusableOrder = HashKeyMerchantClient.create_reusable_order
HashKeyMerchantClient.queryPayment = HashKeyMerchantClient.query_payment
HashKeyMerchantClient.queryReusablePayments = HashKeyMerchantClient.query_reusable_payments
