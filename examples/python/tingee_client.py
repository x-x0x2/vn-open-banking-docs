import datetime
import hashlib
import hmac
import json
import urllib.error
import urllib.parse
import urllib.request
import uuid


class TingeeClient:
    def __init__(self, client_id, secret_token, env="prod", merchant_id=None, webhook_secret=""):
        self.client_id = str(client_id).strip()
        self.secret_token = str(secret_token).strip()
        self.webhook_secret = str(webhook_secret).strip() or self.secret_token
        self.merchant_id = int(merchant_id) if merchant_id is not None else None
        self.base_url = (
            "https://uat-open-api.tingee.vn"
            if str(env).strip().lower() == "uat"
            else "https://open-api.tingee.vn"
        )

    def utc7_timestamp(self, dt=None):
        tz = datetime.timezone(datetime.timedelta(hours=7))
        now = datetime.datetime.now(tz) if dt is None else dt.astimezone(tz)
        return now.strftime("%Y%m%d%H%M%S") + f"{now.microsecond // 1000:03d}"

    def minify_json(self, body):
        if not body:
            return "{}"
        return json.dumps(body, separators=(",", ":"), ensure_ascii=False)

    def sign_request(self, body, timestamp=None):
        ts = timestamp or self.utc7_timestamp()
        body_str = self.minify_json(body)
        sig = hmac.new(
            self.secret_token.encode("utf-8"),
            f"{ts}:{body_str}".encode("utf-8"),
            hashlib.sha512,
        ).hexdigest().lower()
        return {
            "x-request-timestamp": ts,
            "x-signature": sig,
            "body_str": body_str,
        }

    def build_url_validation_response(self, plain_token):
        encrypted = hmac.new(
            self.webhook_secret.encode("utf-8"),
            str(plain_token).encode("utf-8"),
            hashlib.sha256,
        ).hexdigest().lower()
        return {"plainToken": plain_token, "encryptedToken": encrypted}

    def verify_webhook_signature(self, timestamp, raw_body, signature):
        if not timestamp or not signature:
            return False
        sig_norm = str(signature).strip().lower()
        base = f"{timestamp}:{raw_body}".encode("utf-8")
        for sec in dict.fromkeys([s for s in [self.secret_token, self.webhook_secret] if s]):
            expected = hmac.new(sec.encode("utf-8"), base, hashlib.sha512).hexdigest().lower()
            if hmac.compare_digest(expected, sig_norm):
                return True
        return False

    def send(self, method, path, body=None, query=None, timeout=25):
        method_upper = str(method).upper()
        sign_body = None if method_upper in ("GET", "DELETE") or body is None else dict(body)
        if self.merchant_id is not None and sign_body is not None and "merchantId" not in sign_body:
            sign_body["merchantId"] = self.merchant_id

        signed = self.sign_request(sign_body)
        url = f"{self.base_url}/{str(path).lstrip('/')}"
        if query:
            url = f"{url}?{urllib.parse.urlencode(query)}"

        headers = {
            "Accept": "application/json",
            "Content-Type": "application/json",
            "x-client-id": self.client_id,
            "x-request-timestamp": signed["x-request-timestamp"],
            "x-signature": signed["x-signature"],
            "x-request-id": str(uuid.uuid4()),
        }
        data = None if method_upper in ("GET", "DELETE") else signed["body_str"].encode("utf-8")
        req = urllib.request.Request(url, data=data, headers=headers, method=method_upper)

        try:
            with urllib.request.urlopen(req, timeout=timeout) as resp:
                http_code = resp.status
                raw = resp.read().decode("utf-8", errors="replace")
        except urllib.error.HTTPError as exc:
            http_code = exc.code
            raw = exc.read().decode("utf-8", errors="replace")
        except Exception as exc:
            return {"ok": False, "http_code": 0, "code": "NETWORK", "message": str(exc), "data": None}

        try:
            parsed = json.loads(raw)
        except ValueError:
            return {"ok": False, "http_code": http_code, "code": str(http_code), "message": "Invalid JSON", "data": None}

        code = str(parsed.get("code", ""))
        return {
            "ok": code == "00",
            "http_code": http_code,
            "code": code or str(http_code),
            "message": str(parsed.get("message", "")),
            "data": parsed.get("data"),
        }

    def create_va(self, payload):
        body = dict(payload)
        body["appType"] = "baas"
        return self.send("POST", "/v1/create-va", body)

    def confirm_va(self, bank_bin, confirm_id, otp_number):
        return self.send(
            "POST",
            "/v1/confirm-va",
            {"bankBin": bank_bin, "confirmId": confirm_id, "otpNumber": otp_number},
        )

    def delete_va(self, bank_bin, va_account_number):
        query = {"bankBin": bank_bin, "vaAccountNumber": va_account_number}
        if self.merchant_id is not None:
            query["merchantId"] = str(self.merchant_id)
        return self.send("POST", "/v1/delete-va", None, query)

    def get_transactions_paging(self, start_time, end_time, filters=None):
        body = {
            "startTime": start_time,
            "endTime": end_time,
            "skipCount": 0,
            "maxResultCount": 100,
        }
        if filters:
            body.update(filters)
        return self.send("POST", "/v1/transaction/get-paging", body)
