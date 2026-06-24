from __future__ import annotations

from typing import Any


class HashKeyMerchantAPIError(Exception):
    def __init__(
        self,
        *,
        status_code: int,
        code: int | str,
        message: str,
        request_id: str | None = None,
        data: Any = None,
    ) -> None:
        super().__init__(message)
        self.status_code = status_code
        self.code = code
        self.request_id = request_id
        self.data = data
