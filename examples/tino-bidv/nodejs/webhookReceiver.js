const http = require("node:http");
const { TinoBidvClient } = require("./tinoBidvClient");

const WEBHOOK_TOKEN = process.env.TINOPAY_WEBHOOK_TOKEN || "YOUR_TINOPAY_WEBHOOK_TOKEN";
const processedIds = new Set();

const server = http.createServer((req, res) => {
  if (req.method !== "POST") {
    res.writeHead(405, { "Content-Type": "application/json" });
    res.end(JSON.stringify({ error: "method_not_allowed" }));
    return;
  }

  const okToken = TinoBidvClient.verifyWebhookToken(
    WEBHOOK_TOKEN,
    req.headers["authorization"],
    req.headers["allpay-token"]
  );
  if (!okToken) {
    res.writeHead(401, { "Content-Type": "application/json" });
    res.end(JSON.stringify({ error: "invalid_token" }));
    return;
  }

  const chunks = [];
  req.on("data", (c) => chunks.push(c));
  req.on("end", () => {
    let payload;
    try {
      payload = JSON.parse(Buffer.concat(chunks).toString("utf8"));
    } catch {
      res.writeHead(400, { "Content-Type": "application/json" });
      res.end(JSON.stringify({ error: "invalid_json" }));
      return;
    }

    const txId = String(payload.transaction_id || payload.referenceCode || "").trim();
    if (!txId) {
      res.writeHead(400, { "Content-Type": "application/json" });
      res.end(JSON.stringify({ error: "missing_transaction_id" }));
      return;
    }

    if (String(payload.transferType || "").toLowerCase() !== "in") {
      res.writeHead(200, { "Content-Type": "application/json" });
      res.end(JSON.stringify({ success: true, ignored: true }));
      return;
    }

    const duplicate = processedIds.has(txId);
    if (!duplicate) {
      processedIds.add(txId);
    }

    res.writeHead(200, { "Content-Type": "application/json" });
    res.end(JSON.stringify({ success: true, duplicate }));
  });
});

if (require.main === module) {
  const port = Number(process.env.PORT || 3000);
  server.listen(port);
}

module.exports = { server };
