import hmac
import json
import os
import sqlite3
from http.server import BaseHTTPRequestHandler, HTTPServer
from typing import Optional

WEBHOOK_TOKEN = os.environ.get("TINOPAY_WEBHOOK_TOKEN", "YOUR_TINOPAY_WEBHOOK_TOKEN")
DB_PATH = os.environ.get("TINOPAY_DB_PATH", ":memory:")

conn = sqlite3.connect(DB_PATH, check_same_thread=False)
conn.execute(
    """
    CREATE TABLE IF NOT EXISTS tinopay_transactions (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        transaction_id TEXT NOT NULL UNIQUE,
        gateway TEXT NOT NULL,
        account_number TEXT,
        virtual_account TEXT,
        code TEXT,
        content TEXT,
        transfer_type TEXT NOT NULL,
        transfer_amount INTEGER NOT NULL,
        reference_code TEXT,
        transaction_date TEXT
    )
    """
)
conn.commit()


def extract_webhook_token(auth_header: Optional[str], allpay_header: Optional[str]) -> str:
    auth = (auth_header or "").strip()
    if auth.lower().startswith("apikey "):
        return auth[7:].strip()
    return (allpay_header or "").strip()


def verify_webhook_token(expected_token: str, auth_header: Optional[str], allpay_header: Optional[str]) -> bool:
    if not expected_token:
        return False
    got = extract_webhook_token(auth_header, allpay_header)
    if not got:
        return False
    return hmac.compare_digest(expected_token.encode("utf-8"), got.encode("utf-8"))


class TinoPayWebhookHandler(BaseHTTPRequestHandler):
    def do_POST(self) -> None:
        if not verify_webhook_token(
            WEBHOOK_TOKEN,
            self.headers.get("Authorization"),
            self.headers.get("ALLPAY-TOKEN"),
        ):
            self._respond(401, {"error": "invalid_token"})
            return

        length = int(self.headers.get("Content-Length", "0"))
        raw = self.rfile.read(length).decode("utf-8", errors="replace")
        try:
            payload = json.loads(raw)
        except ValueError:
            self._respond(400, {"error": "invalid_json"})
            return

        tx_id = str(payload.get("transaction_id") or payload.get("referenceCode") or "").strip()
        if not tx_id:
            self._respond(400, {"error": "missing_transaction_id"})
            return

        if str(payload.get("transferType") or "").lower() != "in":
            self._respond(200, {"success": True, "ignored": True})
            return

        cur = conn.cursor()
        cur.execute(
            """
            INSERT OR IGNORE INTO tinopay_transactions (
                transaction_id, gateway, account_number, virtual_account,
                code, content, transfer_type, transfer_amount, reference_code, transaction_date
            ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
            """,
            (
                tx_id,
                str(payload.get("gateway") or "BIDV"),
                payload.get("accountNumber"),
                payload.get("virtualAccount"),
                payload.get("code"),
                payload.get("content"),
                "in",
                int(payload.get("transferAmount") or 0),
                payload.get("referenceCode"),
                payload.get("transactionDate"),
            ),
        )
        conn.commit()
        self._respond(200, {"success": True, "duplicate": cur.rowcount == 0})

    def _respond(self, status: int, body: dict) -> None:
        data = json.dumps(body).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json; charset=utf-8")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, format: str, *args) -> None:
        return


if __name__ == "__main__":
    port = int(os.environ.get("PORT", "3000"))
    server = HTTPServer(("0.0.0.0", port), TinoPayWebhookHandler)
    server.serve_forever()
