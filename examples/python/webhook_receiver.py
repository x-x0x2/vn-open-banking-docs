from http.server import BaseHTTPRequestHandler, HTTPServer
import json
import os
from tingee_client import TingeeClient


client = TingeeClient(
    client_id=os.getenv("TINGEE_CLIENT_ID", ""),
    secret_token=os.getenv("TINGEE_SECRET_TOKEN", ""),
    env=os.getenv("TINGEE_ENV", "prod"),
    merchant_id=int(os.getenv("TINGEE_MERCHANT_ID")) if os.getenv("TINGEE_MERCHANT_ID") else None,
    webhook_secret=os.getenv("TINGEE_WEBHOOK_SECRET", ""),
)


class TingeeWebhookHandler(BaseHTTPRequestHandler):
    def _send_json(self, status_code, body):
        encoded = json.dumps(body, ensure_ascii=False).encode("utf-8")
        self.send_response(status_code)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(encoded)))
        self.end_headers()
        self.wfile.write(encoded)

    def do_POST(self):
        if self.path != "/webhooks/tingee":
            self._send_json(404, {"code": "404", "message": "Not Found"})
            return

        content_length = int(self.headers.get("Content-Length", "0"))
        raw_body = self.rfile.read(content_length).decode("utf-8", errors="replace")

        try:
            payload = json.loads(raw_body)
        except ValueError:
            self._send_json(400, {"code": "400", "message": "Invalid JSON"})
            return

        webhook_type = (self.headers.get("webhook-type") or "").strip().lower()
        if webhook_type == "url-validation" or payload.get("event") == "url-validation":
            plain_token = str(payload.get("plainToken") or "")
            if not plain_token:
                self._send_json(400, {"code": "400", "message": "Missing plainToken"})
                return
            self._send_json(200, client.build_url_validation_response(plain_token))
            return

        timestamp = (self.headers.get("x-request-timestamp") or "").strip()
        signature = (self.headers.get("x-signature") or "").strip()
        if not client.verify_webhook_signature(timestamp, raw_body, signature):
            self._send_json(401, {"code": "97", "message": "Invalid signature"})
            return

        tx_code = str(payload.get("transactionCode") or "").strip()
        amount = float(payload.get("amount") or 0)
        if tx_code and amount > 0:
            print(
                json.dumps(
                    {
                        "event": "tingee_transaction_received",
                        "transactionCode": tx_code,
                        "amount": amount,
                        "content": str(payload.get("content") or ""),
                    },
                    ensure_ascii=False,
                )
            )

        self._send_json(200, {"code": "00", "message": "Success"})


if __name__ == "__main__":
    port = int(os.getenv("PORT", "3000"))
    HTTPServer(("0.0.0.0", port), TingeeWebhookHandler).serve_forever()
