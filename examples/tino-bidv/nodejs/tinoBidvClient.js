const crypto = require("node:crypto");

class TinoBidvClient {
  static BIDV_BIN = "970418";

  constructor({
    serviceId,
    apiToken,
    baseUrl = "https://api.tino.vn",
    useV1Gateway = false,
    timeoutMs = 105000,
  }) {
    this.serviceId = String(serviceId || "").trim();
    this.apiToken = String(apiToken || "").trim();
    const prefix = useV1Gateway ? "/v1/service/" : "/service/";
    this.serviceRoot = `${baseUrl.replace(/\/+$/, "")}${prefix}${this.serviceId}/tinopay`;
    this.timeoutMs = timeoutMs;
  }

  async request(method, path = "", { payload = undefined, query = undefined } = {}) {
    let url = `${this.serviceRoot}${path}`;
    if (query && typeof query === "object") {
      const qs = new URLSearchParams();
      for (const [k, v] of Object.entries(query)) {
        if (v !== undefined && v !== null && v !== "") {
          qs.set(k, String(v));
        }
      }
      const qsStr = qs.toString();
      if (qsStr) {
        url += `?${qsStr}`;
      }
    }

    const headers = {
      Accept: "application/json",
      Authorization: `Bearer ${this.apiToken}`,
    };
    let body;
    if (payload !== undefined) {
      headers["Content-Type"] = "application/json";
      body = JSON.stringify(payload);
    }

    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), this.timeoutMs);
    try {
      const res = await fetch(url, {
        method: method.toUpperCase(),
        headers,
        body,
        signal: controller.signal,
      });
      const raw = await res.text();
      let parsed = {};
      if (raw) {
        try {
          parsed = JSON.parse(raw);
        } catch {
          parsed = { raw };
        }
      }
      const errArr = Array.isArray(parsed.error) ? parsed.error : [];
      return {
        httpStatus: res.status,
        ok: res.ok,
        errorCode: errArr.length > 0 ? errArr[0] : null,
        body: parsed,
      };
    } finally {
      clearTimeout(timer);
    }
  }

  getMerchant() {
    return this.request("GET", "");
  }

  listBankAccounts() {
    return this.request("GET", "/bank-accounts");
  }

  linkBidvPersonal({ accountNo, accountHolderName, identity, phone, vaNumber, hintName = "" }) {
    const payload = {
      account_no: accountNo,
      account_holder_name: accountHolderName,
      identity,
      phone,
      va_number: vaNumber,
    };
    if (hintName) {
      payload.hint_name = hintName;
    }
    return this.request("POST", "/bank-links/bidv-personal", { payload });
  }

  confirmBidvPersonal({ confirmId, bankAccountId, vaNumber, otp }) {
    return this.request("POST", "/bank-links/bidv-personal/confirm", {
      payload: {
        confirm_id: confirmId,
        bank_account_id: bankAccountId,
        va_number: vaNumber,
        otp: String(otp).trim(),
      },
    });
  }

  resendBidvPersonalOtp({ bankAccountId, vaNumber }) {
    return this.request("POST", "/bank-links/bidv-personal/resend-otp", {
      payload: { bank_account_id: bankAccountId, va_number: vaNumber },
    });
  }

  requestBidvBusinessLink({ name, phone, hasBidvAccount = true, note = "" }) {
    return this.request("POST", "/bank-links/bidv-business", {
      payload: { name, phone, has_bidv_account: hasBidvAccount, note },
    });
  }

  listVirtualAccounts(bankAccountId) {
    return this.request("GET", `/bank-accounts/${bankAccountId}/virtual-accounts`);
  }

  createVirtualAccount(bankAccountId, { vaNumber, hintName = "", accountName = "" }) {
    const payload = { va_number: vaNumber };
    if (hintName) payload.hint_name = hintName;
    if (accountName) payload.account_name = accountName;
    return this.request("POST", `/bank-accounts/${bankAccountId}/virtual-accounts`, { payload });
  }

  confirmVirtualAccount(bankAccountId, { confirmId, vaNumber, otp, hintName = "" }) {
    const payload = {
      confirm_id: confirmId,
      va_number: vaNumber,
      otp: String(otp).trim(),
    };
    if (hintName) payload.hint_name = hintName;
    return this.request("POST", `/bank-accounts/${bankAccountId}/virtual-accounts/confirm`, { payload });
  }

  deleteVirtualAccount(bankAccountId, vaId) {
    return this.request("DELETE", `/bank-accounts/${bankAccountId}/virtual-accounts/${vaId}`);
  }

  createWebhook({ name, bankAccountId, url, event = "in", token = "", skipIfNoCode = false }) {
    const payload = {
      name,
      bank_account_id: bankAccountId,
      url,
      event,
      skip_if_no_code: skipIfNoCode,
      status: "active",
    };
    if (token) payload.token = token;
    return this.request("POST", "/webhooks", { payload });
  }

  listTransactions({
    type = "in",
    webhookStatus = "",
    virtualAccount = "",
    from = "",
    to = "",
    page = 1,
    perPage = 50,
  } = {}) {
    return this.request("GET", "/transactions", {
      query: {
        type,
        webhook_status: webhookStatus,
        virtual_account: virtualAccount,
        from,
        to,
        page,
        per_page: Math.min(perPage, 100),
      },
    });
  }

  static verifyWebhookToken(expectedToken, authHeader, allpayHeader) {
    const expected = String(expectedToken || "");
    if (!expected) return false;
    const auth = String(authHeader || "").trim();
    const got = /^apikey\s+/i.test(auth) ? auth.replace(/^apikey\s+/i, "").trim() : String(allpayHeader || "").trim();
    const a = Buffer.from(expected, "utf8");
    const b = Buffer.from(got, "utf8");
    return a.length === b.length && crypto.timingSafeEqual(a, b);
  }

  static buildVietQrImageUrl(vaAccountNumber, amount, orderCode, accountName = "", template = "compact2") {
    const qs = new URLSearchParams({ amount: String(Math.trunc(amount)), addInfo: orderCode });
    if (accountName) qs.set("accountName", accountName);
    return `https://img.vietqr.io/image/${TinoBidvClient.BIDV_BIN}-${vaAccountNumber}-${template}.png?${qs.toString()}`;
  }
}

module.exports = { TinoBidvClient };
