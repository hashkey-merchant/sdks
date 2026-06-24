from __future__ import annotations

from datetime import datetime, timezone
from typing import Any, Mapping

from .payment_methods import PaymentMethods

DEFAULT_SUPPORTED_METHODS = "https://www.x402.org/"


class CartMandateBuilder:
    @staticmethod
    def sepolia_usdc(pay_to: str) -> dict[str, Any]:
        return PaymentMethods.testnet.sepolia_usdc(pay_to)

    @staticmethod
    def from_create_order_input(
        input_data: Mapping[str, Any],
        default_merchant_name: str,
    ) -> dict[str, Any]:
        _validate_create_order_input(input_data)
        cart_expiry = _get_cart_expiry(input_data)

        contents: dict[str, Any] = {
            "id": _get_required(input_data, "cart_id", "cartID"),
            "user_cart_confirmation_required": _get(
                input_data, "user_cart_confirmation_required", "userCartConfirmationRequired", default=False
            ),
            "payment_request": {
                "method_data": [_to_method_data(method) for method in _get_required(input_data, "payment_methods", "paymentMethods")],
                "details": {
                    "id": _get_required(input_data, "payment_request_id", "paymentRequestID"),
                    "display_items": [
                        _to_display_item(item)
                        for item in _get_required(input_data, "display_items", "displayItems")
                    ],
                    "total": {
                        "label": _get(input_data, "total_label", "totalLabel", default="Total"),
                        "amount": _get_required(input_data, "total"),
                    },
                },
            },
            "cart_expiry": cart_expiry,
            "merchant_name": _get(input_data, "merchant_name", "merchantName", default=default_merchant_name),
        }

        options = _to_payment_options(_get(input_data, "options"))
        if options:
            contents["payment_request"]["options"] = options

        shipping_address = _to_contact_address(_get(input_data, "shipping_address", "shippingAddress"))
        if shipping_address:
            contents["payment_request"]["shipping_address"] = shipping_address

        return {"contents": contents}

    sepoliaUSDC = sepolia_usdc
    fromCreateOrderInput = from_create_order_input


def _validate_create_order_input(input_data: Mapping[str, Any]) -> None:
    if not _get(input_data, "cart_id", "cartID"):
        raise ValueError("cart_id is required")
    if not _get(input_data, "payment_request_id", "paymentRequestID"):
        raise ValueError("payment_request_id is required")
    if not _get(input_data, "total"):
        raise ValueError("total is required")
    if not _get(input_data, "display_items", "displayItems"):
        raise ValueError("at least one display item is required")
    if not _get(input_data, "payment_methods", "paymentMethods"):
        raise ValueError("at least one payment method is required")
    if _get(input_data, "cart_expiry", "cartExpiry") is None and _get(
        input_data, "expires_in_seconds", "expiresInSeconds"
    ) is None:
        raise ValueError("cart_expiry or expires_in_seconds is required")

    expires_in_seconds = _get(input_data, "expires_in_seconds", "expiresInSeconds")
    if expires_in_seconds is not None and not _is_positive_integer(expires_in_seconds):
        raise ValueError("expires_in_seconds must be a positive integer")

    for method in _get_required(input_data, "payment_methods", "paymentMethods"):
        _validate_payment_method(method)


def _get_cart_expiry(input_data: Mapping[str, Any]) -> str:
    cart_expiry = _get(input_data, "cart_expiry", "cartExpiry")
    if isinstance(cart_expiry, datetime):
        return _format_rfc3339_millis(cart_expiry)
    if isinstance(cart_expiry, str):
        return cart_expiry

    expires_in_seconds = _get(input_data, "expires_in_seconds", "expiresInSeconds")
    if expires_in_seconds is None:
        raise ValueError("cart_expiry or expires_in_seconds is required")
    return _format_rfc3339_millis(datetime.now(timezone.utc).timestamp() + int(expires_in_seconds))


def _format_rfc3339_millis(value: datetime | float) -> str:
    if isinstance(value, datetime):
        dt = value
    else:
        dt = datetime.fromtimestamp(value, tz=timezone.utc)
    if dt.tzinfo is None:
        dt = dt.replace(tzinfo=timezone.utc)
    dt = dt.astimezone(timezone.utc)
    millis = dt.microsecond // 1000
    return dt.strftime(f"%Y-%m-%dT%H:%M:%S.{millis:03d}Z")


def _validate_payment_method(method: Mapping[str, Any]) -> None:
    if not _get(method, "network"):
        raise ValueError("payment method network is required")
    chain_id = _get(method, "chain_id", "chainID")
    if not _is_positive_integer(chain_id):
        raise ValueError("payment method chain_id must be a positive integer")
    if not _get(method, "contract_address", "contractAddress"):
        raise ValueError("payment method contract_address is required")
    if not _get(method, "pay_to", "payTo"):
        raise ValueError("payment method pay_to is required")
    if not _get(method, "coin"):
        raise ValueError("payment method coin is required")

    valid_after = _get(method, "valid_after", "validAfter")
    valid_before = _get(method, "valid_before", "validBefore")
    if valid_after is not None and not _is_positive_integer(valid_after):
        raise ValueError("payment method valid_after must be a positive integer")
    if valid_before is not None and not _is_positive_integer(valid_before):
        raise ValueError("payment method valid_before must be a positive integer")
    if valid_after is not None and valid_before is not None and valid_before <= valid_after:
        raise ValueError("payment method valid_before must be greater than valid_after")


def _to_method_data(method: Mapping[str, Any]) -> dict[str, Any]:
    data = {
        "x402Version": 2,
        "network": _get_required(method, "network"),
        "chain_id": _get_required(method, "chain_id", "chainID"),
        "contract_address": _get_required(method, "contract_address", "contractAddress"),
        "pay_to": _get_required(method, "pay_to", "payTo"),
        "coin": _get_required(method, "coin"),
    }
    _put_if_present(data, "valid_after", _get(method, "valid_after", "validAfter"))
    _put_if_present(data, "valid_before", _get(method, "valid_before", "validBefore"))
    return {
        "supported_methods": _get(method, "supported_methods", "supportedMethods", default=DEFAULT_SUPPORTED_METHODS),
        "data": data,
    }


def _to_display_item(item: Mapping[str, Any]) -> dict[str, Any]:
    output = {
        "label": _get_required(item, "label"),
        "amount": _get_required(item, "amount"),
    }
    _put_if_present(output, "pending", _get(item, "pending"))
    _put_if_present(output, "refund_period", _get(item, "refund_period", "refundPeriod"))
    return output


def _to_payment_options(options: Mapping[str, Any] | None) -> dict[str, Any]:
    if not options:
        return {
            "request_payer_name": True,
            "request_payer_email": True,
            "request_shipping": False,
        }

    output: dict[str, Any] = {}
    _put_if_present(output, "request_payer_name", _get(options, "request_payer_name", "requestPayerName"))
    _put_if_present(output, "request_payer_email", _get(options, "request_payer_email", "requestPayerEmail"))
    _put_if_present(output, "request_payer_phone", _get(options, "request_payer_phone", "requestPayerPhone"))
    _put_if_present(output, "request_shipping", _get(options, "request_shipping", "requestShipping"))
    _put_if_present(output, "shipping_type", _get(options, "shipping_type", "shippingType"))
    return output


def _to_contact_address(address: Mapping[str, Any] | None) -> dict[str, Any] | None:
    if not address:
        return None

    output: dict[str, Any] = {}
    mappings = [
        ("city", ("city",)),
        ("country", ("country",)),
        ("dependent_locality", ("dependent_locality", "dependentLocality")),
        ("organization", ("organization",)),
        ("phone_number", ("phone_number", "phoneNumber")),
        ("postal_code", ("postal_code", "postalCode")),
        ("recipient", ("recipient",)),
        ("region", ("region",)),
        ("sorting_code", ("sorting_code", "sortingCode")),
        ("address_line", ("address_line", "addressLine")),
    ]
    for target, keys in mappings:
        _put_if_present(output, target, _get(address, *keys))
    return output


def _get(data: Mapping[str, Any], *keys: str, default: Any = None) -> Any:
    for key in keys:
        if key in data:
            return data[key]
    return default


def _get_required(data: Mapping[str, Any], *keys: str) -> Any:
    value = _get(data, *keys)
    if value is None:
        raise ValueError(f"{keys[0]} is required")
    return value


def _put_if_present(output: dict[str, Any], key: str, value: Any) -> None:
    if value is not None:
        output[key] = value


def _is_positive_integer(value: Any) -> bool:
    return isinstance(value, int) and not isinstance(value, bool) and value > 0
