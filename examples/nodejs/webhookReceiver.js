const http = require('http');
const { TingeeClient } = require('./tingeeClient');

const client = new TingeeClient({
  clientId: process.env.TINGEE_CLIENT_ID || '',
  secretToken: process.env.TINGEE_SECRET_TOKEN || '',
  webhookSecret: process.env.TINGEE_WEBHOOK_SECRET || '',
  env: process.env.TINGEE_ENV || 'prod',
  merchantId: process.env.TINGEE_MERCHANT_ID ? Number(process.env.TINGEE_MERCHANT_ID) : null,
});

const server = http.createServer((req, res) => {
  if (req.method !== 'POST' || req.url !== '/webhooks/tingee') {
    res.writeHead(404, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ code: '404', message: 'Not Found' }));
    return;
  }

  const chunks = [];
  req.on('data', (chunk) => chunks.push(chunk));
  req.on('end', () => {
    const rawBody = Buffer.concat(chunks).toString('utf8');
    let payload;
    try {
      payload = JSON.parse(rawBody);
    } catch {
      res.writeHead(400, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({ code: '400', message: 'Invalid JSON' }));
      return;
    }

    const webhookType = String(req.headers['webhook-type'] || '').trim().toLowerCase();
    if (webhookType === 'url-validation' || payload.event === 'url-validation') {
      const plainToken = String(payload.plainToken || '');
      if (!plainToken) {
        res.writeHead(400, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify({ code: '400', message: 'Missing plainToken' }));
        return;
      }
      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify(client.buildUrlValidationResponse(plainToken)));
      return;
    }

    const timestamp = String(req.headers['x-request-timestamp'] || '').trim();
    const signature = String(req.headers['x-signature'] || '').trim();
    if (!client.verifyWebhookSignature(timestamp, rawBody, signature)) {
      res.writeHead(401, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify({ code: '97', message: 'Invalid signature' }));
      return;
    }

    if (payload.transactionCode && Number(payload.amount) > 0) {
      console.log(JSON.stringify({
        event: 'tingee_transaction_received',
        transactionCode: payload.transactionCode,
        amount: Number(payload.amount),
        content: payload.content || '',
      }));
    }

    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ code: '00', message: 'Success' }));
  });
});

const port = Number(process.env.PORT || 3000);
server.listen(port);
