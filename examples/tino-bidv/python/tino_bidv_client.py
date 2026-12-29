import json
import os
import urllib.error
import urllib.parse
import urllib.request
from typing import Any, Dict, Optional


class TinoBidvClient:
    BIDV_BIN = "970418"

    def __init__(
        self,
        service_id: int | str,
        api_token: str,
        base_url: str = "https://api.tino.vn",
        use_v1_gateway: bool = False,
        timeout: int = 105,
    ) -> None:
        self.service_id = str(service_id).strip()
        self.api_token = api_token.strip()
        prefix = "/v1/service/" if use_v1_gateway else "/service/"
        self.service_root = base_url.rstrip("/") + prefix + self.service_id + "/tinopay"
        self.timeout = timeout

    def request(
        self,
        method: str,
        path: str = "",
        payload: Optional[Dict[str, Any]] = None,
        query: Optional[Dict[str, Any]] = None,
    ) -> Dict[str, Any]:
        url = self.service_root + path
        if query:
            clean_q = {k: v for k, v in query.items() if v is not None and v != ""}
            if clean_q:
                url += "?" + urllib.parse.urlencode(clean_q)
        data_bytes = None
        headers = {
            "Accept": "application/json",
            "Authorization": f"Bearer {self.api_token}",
        }
        if payload is not None:
            data_bytes = json.dumps(payload, ensure_ascii=False).encode("utf-8")
            headers["Content-Type"] = "application/json"
        req = urllib.request.Request(url, data=data_bytes, headers=headers, method=method.upper())
        try:
            with urllib.request.urlopen(req, timeout=self.timeout) as resp:
                raw = resp.read().decode("utf-8")
                return {
                    "http_status": resp.status,
                    "ok": 200 <= resp.status < 300,
                    "body": json.loads(raw) if raw else {},
                }
        except urllib.error.HTTPError as err:
            raw = err.read().decode("utf-8", errors="replace")
            try:
                parsed = json.loads(raw) if raw else {}
            except ValueError:
                parsed = {"raw": raw}
            error_codes = parsed.get("error") if isinstance(parsed, dict) else None
            first_code = error_codes[0] if isinstance(error_codes, list) and error_codes else None
            return {
                "http_status": err.code,
                "ok": False,
                "error_code": first_code,
                "body": parsed,
            }

    def get_merchant(self) -> Dict[str, Any]:
        return self.request("GET", "")

    def list_bank_accounts(self) -> Dict[str, Any]:
        return self.request("GET", "/bank-accounts")

    def link_bidv_personal(
        self,
        account_no: str,
        account_holder_name: str,
        identity: str,
        phone: str,
        va_number: str,
        hint_name: str = "",
    ) -> Dict[str, Any]:
        body: Dict[str, Any] = {
            "account_no": account_no,
            "account_holder_name": account_holder_name,
            "identity": identity,
            "phone": phone,
            "va_number": va_number,
        }
        if hint_name:
            body["hint_name"] = hint_name
        return self.request("POST", "/bank-links/bidv-personal", payload=body)

    def confirm_bidv_personal(
        self,
        confirm_id: str,
        bank_account_id: str,
        va_number: str,
        otp: str,
    ) -> Dict[str, Any]:
        return self.request(
            "POST",
            "/bank-links/bidv-personal/confirm",
            payload={
                "confirm_id": confirm_id,
                "bank_account_id": bank_account_id,
                "va_number": va_number,
                "otp": str(otp).strip(),
            },
        )

    def resend_bidv_personal_otp(self, bank_account_id: str, va_number: str) -> Dict[str, Any]:
        return self.request(
            "POST",
            "/bank-links/bidv-personal/resend-otp",
            payload={"bank_account_id": bank_account_id, "va_number": va_number},
        )

    def request_bidv_business_link(
        self,
        name: str,
        phone: str,
        has_bidv_account: bool = True,
        note: str = "",
    ) -> Dict[str, Any]:
        return self.request(
            "POST",
            "/bank-links/bidv-business",
            payload={
                "name": name,
                "phone": phone,
                "has_bidv_account": has_bidv_account,
                "note": note,
            },
        )

    def list_virtual_accounts(self, bank_account_id: str) -> Dict[str, Any]:
        return self.request("GET", f"/bank-accounts/{bank_account_id}/virtual-accounts")

    def create_virtual_account(
        self,
        bank_account_id: str,
        va_number: str,
        hint_name: str = "",
        account_name: str = "",
    ) -> Dict[str, Any]:
        body: Dict[str, Any] = {"va_number": va_number}
        if hint_name:
            body["hint_name"] = hint_name
        if account_name:
            body["account_name"] = account_name
        return self.request("POST", f"/bank-accounts/{bank_account_id}/virtual-accounts", payload=body)

    def confirm_virtual_account(
        self,
        bank_account_id: str,
        confirm_id: str,
        va_number: str,
        otp: str,
        hint_name: str = "",
    ) -> Dict[str, Any]:
        body: Dict[str, Any] = {
            "confirm_id": confirm_id,
            "va_number": va_number,
            "otp": str(otp).strip(),
        }
        if hint_name:
            body["hint_name"] = hint_name
        return self.request("POST", f"/bank-accounts/{bank_account_id}/virtual-accounts/confirm", payload=body)

    def delete_virtual_account(self, bank_account_id: str, va_id: int | str) -> Dict[str, Any]:
        return self.request("DELETE", f"/bank-accounts/{bank_account_id}/virtual-accounts/{va_id}")

    def create_webhook(
        self,
        name: str,
        bank_account_id: str,
        url: str,
        event: str = "in",
        token: str = "",
        skip_if_no_code: bool = False,
    ) -> Dict[str, Any]:
        body: Dict[str, Any] = {
            "name": name,
            "bank_account_id": bank_account_id,
            "url": url,
            "event": event,
            "skip_if_no_code": skip_if_no_code,
            "status": "active",
        }
        if token:
            body["token"] = token
        return self.request("POST", "/webhooks", payload=body)

    def list_transactions(
        self,
        tx_type: str = "in",
        webhook_status: str = "",
        virtual_account: str = "",
        date_from: str = "",
        date_to: str = "",
        page: int = 1,
        per_page: int = 50,
    ) -> Dict[str, Any]:
        return self.request(
            "GET",
            "/transactions",
            query={
                "type": tx_type,
                "webhook_status": webhook_status,
                "virtual_account": virtual_account,
                "from": date_from,
                "to": date_to,
                "page": page,
                "per_page": min(per_page, 100),
            },
        )

    @classmethod
    def build_vietqr_image_url(
        cls,
        va_account_number: str,
        amount: int,
        order_code: str,
        account_name: str = "",
        template: str = "compact2",
    ) -> str:
        params: Dict[str, Any] = {"amount": int(amount), "addInfo": order_code}
        if account_name:
            params["accountName"] = account_name
        return f"https://img.vietqr.io/image/{cls.BIDV_BIN}-{va_account_number}-{template}.png?" + urllib.parse.urlencode(params)


if __name__ == "__main__":
    client = TinoBidvClient(
        service_id=os.environ.get("TINO_SERVICE_ID", "100001"),
        api_token=os.environ.get("TINO_API_TOKEN", "YOUR_TINO_BEARER_TOKEN"),
        base_url=os.environ.get("TINO_BASE_URL", "https://api.tino.vn"),
    )
    print(TinoBidvClient.build_vietqr_image_url("963988SHOP1", 150000, "DH12345", "ACCOUNT HOLDER NAME"))
