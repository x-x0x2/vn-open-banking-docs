const crypto = require('crypto');

class TingeeClient {
  constructor({ clientId, secretToken, env = 'prod', merchantId = null, webhookSecret = '' }) {
    this.clientId = String(clientId || '').trim();
    this.secretToken = String(secretToken || '').trim();
    this.webhookSecret = String(webhookSecret || '').trim() || this.secretToken;
    this.merchantId = merchantId !== null ? Number(merchantId) : null;
    this.baseUrl = String(env).toLowerCase() === 'uat'
      ? 'https://uat-open-api.tingee.vn'
      : 'https://open-api.tingee.vn';
  }

  utc7Timestamp(date = new Date()) {
    const shifted = new Date(date.getTime() + 7 * 60 * 60 * 1000);
    const pad = (n, len = 2) => String(n).padStart(len, '0');
    return (
      shifted.getUTCFullYear() +
      pad(shifted.getUTCMonth() + 1) +
      pad(shifted.getUTCDate()) +
      pad(shifted.getUTCHours()) +
      pad(shifted.getUTCMinutes()) +
      pad(shifted.getUTCSeconds()) +
      pad(shifted.getUTCMilliseconds(), 3)
    );
  }

  minifyJson(body) {
    if (!body || (typeof body === 'object' && Object.keys(body).length === 0)) {
      return '{}';
    }
    return JSON.stringify(body);
  }

  signRequest(body, timestamp = null) {
    const ts = timestamp || this.utc7Timestamp();
    const bodyStr = this.minifyJson(body);
    const signature = crypto
      .createHmac('sha512', this.secretToken)
      .update(`${ts}:${bodyStr}`)
      .digest('hex')
      .toLowerCase();
    return {
      'x-request-timestamp': ts,
      'x-signature': signature,
      bodyStr,
    };
  }

  buildUrlValidationResponse(plainToken) {
    const encryptedToken = crypto
      .createHmac('sha256', this.webhookSecret)
      .update(String(plainToken))
      .digest('hex')
      .toLowerCase();
    return { plainToken, encryptedToken };
  }

  verifyWebhookSignature(timestamp, rawBody, signature) {
    if (!timestamp || !signature) {
      return false;
    }
    const incomingBuf = Buffer.from(String(signature).trim().toLowerCase(), 'utf8');
    const base = `${timestamp}:${rawBody}`;
    const secrets = [...new Set([this.secretToken, this.webhookSecret].filter(Boolean))];
    for (const sec of secrets) {
      const expectedHex = crypto.createHmac('sha512', sec).update(base).digest('hex').toLowerCase();
      const expectedBuf = Buffer.from(expectedHex, 'utf8');
      if (expectedBuf.length === incomingBuf.length && crypto.timingSafeEqual(expectedBuf, incomingBuf)) {
        return true;
      }
    }
    return false;
  }

  async send(method, path, body = null, query = {}) {
    const methodUpper = String(method).toUpperCase();
    const signBody = ['GET', 'DELETE'].includes(methodUpper) || body === null ? null : { ...body };
    if (this.merchantId !== null && signBody !== null && signBody.merchantId === undefined) {
      signBody.merchantId = this.merchantId;
    }

    const signed = this.signRequest(signBody);
    const qs = new URLSearchParams(query).toString();
    const url = `${this.baseUrl}/${String(path).replace(/^\/+/, '')}${qs ? `?${qs}` : ''}`;

    const headers = {
      Accept: 'application/json',
      'Content-Type': 'application/json',
      'x-client-id': this.clientId,
      'x-request-timestamp': signed['x-request-timestamp'],
      'x-signature': signed['x-signature'],
      'x-request-id': crypto.randomUUID(),
    };

    const options = { method: methodUpper, headers };
    if (!['GET', 'DELETE'].includes(methodUpper)) {
      options.body = signed.bodyStr;
    }

    const resp = await fetch(url, options);
    const json = await resp.json().catch(() => null);
    if (!json || typeof json !== 'object') {
      return { ok: false, httpCode: resp.status, code: String(resp.status), message: 'Invalid JSON response', data: null };
    }
    const code = String(json.code || '');
    return {
      ok: code === '00',
      httpCode: resp.status,
      code: code || String(resp.status),
      message: String(json.message || ''),
      data: json.data ?? null,
    };
  }

  createVa(payload) {
    return this.send('POST', '/v1/create-va', { ...payload, appType: 'baas' });
  }

  confirmVa(bankBin, confirmId, otpNumber) {
    return this.send('POST', '/v1/confirm-va', { bankBin, confirmId, otpNumber });
  }

  deleteVa(bankBin, vaAccountNumber) {
    const query = { bankBin, vaAccountNumber };
    if (this.merchantId !== null) {
      query.merchantId = String(this.merchantId);
    }
    return this.send('POST', '/v1/delete-va', null, query);
  }

  getTransactionsPaging(startTime, endTime, filters = {}) {
    return this.send('POST', '/v1/transaction/get-paging', {
      startTime,
      endTime,
      skipCount: 0,
      maxResultCount: 100,
      ...filters,
    });
  }
}

module.exports = { TingeeClient };
