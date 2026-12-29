# 04. Tích Hợp Webhook Thời Gian Thực

Webhook là cơ chế chủ đạo giúp hệ thống nhận thông báo giao dịch thu hộ gần như tức thì (`1–3 giây` sau khi chuyển khoản thành công).

---

## 1. Yêu Cầu Hạ Tầng Cho Endpoint Webhook

- **Bắt buộc sử dụng `HTTPS`** với chứng chỉ SSL hợp lệ (không dùng self-signed).
- Phương thức: `POST`, nhận `Content-Type: application/json`.
- Thời gian phản hồi: khuyến nghị **dưới 3 giây** (xử lý nặng đẩy vào queue bất đồng bộ).
- Luôn trả về HTTP `200` kèm JSON `{"code": "00", "message": "Success"}` ngay khi đã xác thực chữ ký và ghi nhận sự kiện thành công.

---

## 2. Bước 1: Xử Lý Thử Thách `url-validation`

Khi bạn lưu URL Webhook mới trên cổng Tingee, Tingee gửi ngay một request kiểm tra quyền sở hữu endpoint:

- **Header nhận dạng:** `webhook-type: url-validation` (hoặc trường `event: "url-validation"` trong body).
- **Request Body:**
  ```json
  {
    "event": "url-validation",
    "plainToken": "random_challenge_token_123456"
  }
  ```
- **Cách tính `encryptedToken`:** Dùng thuật toán **`HMAC-SHA256`** với khóa `WEBHOOK_SECRET` (hoặc `SECRET_TOKEN` nếu dùng chung khóa):
  ```text
  encryptedToken = lowercase(HMAC_SHA256(plainToken, WEBHOOK_SECRET))
  ```
- **Response bắt buộc (HTTP 200):**
  ```json
  {
    "plainToken": "random_challenge_token_123456",
    "encryptedToken": "a1b2c3d4e5f6..."
  }
  ```

---

## 3. Bước 2: Xác Thực Chữ Ký Webhook (`HMAC-SHA512`)

Với mọi sự kiện nghiệp vụ (giao dịch thu hộ, liên kết ngân hàng, xóa VA), Tingee gửi kèm 2 Header:
- `x-request-timestamp`: Chuỗi thời gian UTC+7 (`yyyyMMddHHmmssSSS`)
- `x-signature`: Chữ ký `HMAC-SHA512` (chữ thường hex)

### Quy Tắc Xác Minh Bắt Buộc
1. Đọc chính xác **Raw Body** gốc chưa qua `json_decode`/`json_encode` lại.
2. Tính lại chữ ký:
   ```text
   expected = lowercase(HMAC_SHA512(x-request-timestamp + ":" + rawBody, SECRET_TOKEN))
   ```
3. So sánh bằng hàm hằng thời gian (`hash_equals` trong PHP, `crypto.timingSafeEqual` trong Node.js, `hmac.compare_digest` trong Python, `hmac.Equal` trong Go).
4. Nếu không khớp → từ chối ngay với HTTP `401` (`{"code": "97", "message": "Invalid signature"}`) và ghi log cảnh báo bảo mật.

---

## 4. Cấu Trúc Chi Tiết Các Sự Kiện Webhook

### A. Sự Kiện Giao Dịch Thu Hộ (Biến Động Số Dư)
```json
{
  "transactionCode": "FT26363000123456",
  "amount": 250000,
  "content": "THANH TOAN DH10248",
  "bankBin": "970422",
  "accountNumber": "YOUR_ACCOUNT_NUMBER",
  "vaAccountNumber": "VA0000000000",
  "transactionDate": "2026-12-29T15:32:10+07:00",
  "type": "IN"
}
```

| Trường | Kiểu | Mô tả |
| :--- | :---: | :--- |
| `transactionCode` | `string` | Mã giao dịch duy nhất phía ngân hàng (dùng làm khóa chống trùng) |
| `amount` | `number` | Số tiền giao dịch (VNĐ) |
| `content` | `string` | Nội dung chuyển khoản khách hàng nhập |
| `bankBin` | `string` | Mã BIN 6 số của ngân hàng nhận |
| `accountNumber` | `string` | Số tài khoản ngân hàng gốc |
| `vaAccountNumber` | `string` | Số tài khoản định danh VA nhận tiền |
| `transactionDate` | `string` | Thời điểm phát sinh giao dịch (ISO-8601 UTC+7) |
| `type` | `string` | `IN` (tiền vào / ghi có) hoặc `OUT` (tiền ra / ghi nợ) |

### B. Sự Kiện Hoàn Tất Liên Kết Ngân Hàng (`type: "bank-link"`)
```json
{
  "type": "bank-link",
  "status": "success",
  "bankBin": "970436",
  "accountNumber": "YOUR_ACCOUNT_NUMBER",
  "vaAccountNumber": "VA0000000000",
  "accountName": "ACCOUNT_HOLDER_NAME",
  "merchantAccountNumberId": "ACC_998877",
  "shopId": "200001",
  "requestId": "REQ_20261229_001"
}
```

### C. Sự Kiện Hủy Liên Kết VA (`type: "bank-delete-va"`)
```json
{
  "type": "bank-delete-va",
  "bankBin": "970416",
  "vaAccountNumber": "VA0000000000",
  "status": "deleted"
}
```

---

## 5. SQL Schema Chống Trùng Giao Dịch (Idempotency)

Tạo `UNIQUE KEY` trên `(bank_bin, transaction_code)` để đảm bảo dù Webhook bị gửi lặp nhiều lần hay chạy đồng thời cùng cron đối soát, hệ thống không cộng tiền hai lần:

```sql
CREATE TABLE tingee_accounts (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    bank_bin VARCHAR(16) NOT NULL,
    account_type VARCHAR(40) NOT NULL,
    original_account_number VARCHAR(64) NOT NULL,
    va_account_number VARCHAR(64) NULL,
    account_name VARCHAR(150) NOT NULL,
    shop_id BIGINT UNSIGNED NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_va_lookup (bank_bin, va_account_number)
);

CREATE TABLE tingee_transactions (
    id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    bank_bin VARCHAR(16) NOT NULL,
    transaction_code VARCHAR(128) NOT NULL,
    va_account_number VARCHAR(64) NULL,
    original_account_number VARCHAR(64) NULL,
    amount DECIMAL(18, 2) NOT NULL,
    direction VARCHAR(8) NOT NULL DEFAULT 'IN',
    content TEXT NULL,
    order_code VARCHAR(64) NULL,
    reconcile_status VARCHAR(24) NOT NULL DEFAULT 'pending',
    transaction_at DATETIME NULL,
    created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uq_bank_tx (bank_bin, transaction_code),
    INDEX idx_order_code (order_code)
);
```

---

## 6. Kiểm Thử Endpoint Webhook Tại Local Bằng `curl`

Kiểm tra nhanh nhánh `url-validation` trước khi khai báo lên Tingee Portal:

```bash
curl -X POST https://api.your-domain.com/webhooks/tingee \
  -H "Content-Type: application/json" \
  -H "webhook-type: url-validation" \
  -d '{"event":"url-validation","plainToken":"test_token_001"}'
```

Kết quả đạt chuẩn phải trả HTTP `200` với đúng `plainToken` và `encryptedToken` (64 ký tự hex chữ thường của `HMAC-SHA256`).
