# 08. TinoPay — Tài Liệu Tích Hợp BIDV Open API (Tino)

Tài liệu kỹ thuật hướng dẫn tích hợp **BIDV Open API** thông qua dịch vụ **TinoPay** (`api.tino.vn`) cho **Cá nhân**, **Hộ kinh doanh** và **Doanh nghiệp**: liên kết tài khoản BIDV, quản lý tài khoản ảo (Virtual Account — VA), cấu hình trích mã thanh toán (`pay-codes`), nhận Webhook biến động số dư và đối soát lịch sử giao dịch.

---

## 1. Kiến Trúc & Phạm Vi Theo Loại Tài Khoản BIDV

```mermaid
sequenceDiagram
    autonumber
    participant Customer as Người chuyển khoản
    participant BIDV as BIDV Open API (970418)
    participant TinoPay as TinoPay (api.tino.vn)
    participant Backend as Hệ thống Tích hợp

    Backend->>TinoPay: 1. Liên kết BIDV (POST /bank-links/bidv-personal)
    TinoPay->>BIDV: 2. Kích hoạt gửi mã OTP về SĐT đăng ký ngân hàng
    Backend->>TinoPay: 3. Xác nhận OTP (POST /bank-links/bidv-personal/confirm)
    TinoPay-->>Backend: 4. Trả về tài khoản active + số VA đầu tiên (963988...)
    Customer->>BIDV: 5. Quét VietQR chuyển khoản vào số VA kèm mã đơn
    BIDV->>TinoPay: 6. Đồng bộ giao dịch ghi có qua Open API
    TinoPay->>Backend: 7. Gửi POST JSON kèm header Authorization: Apikey <token>
    Backend->>Backend: 8. Đối chiếu token hằng thời gian, chống trùng transaction_id
    Backend-->>TinoPay: 9. Trả về HTTP 200 OK
```

### Bảng So Sánh BIDV Cá Nhân / Hộ Kinh Doanh và BIDV Doanh Nghiệp

| Tiêu chí | BIDV Cá nhân & Hộ kinh doanh (`is_business: false`) | BIDV Doanh nghiệp (`is_business: true`) |
| :--- | :--- | :--- |
| **Cách liên kết** | Tự động qua 2 bước OTP (`POST .../bank-links/bidv-personal` → `/confirm`) | Gửi yêu cầu (`POST .../bank-links/bidv-business`), ký hợp đồng với BIDV và nhân viên mở dịch vụ |
| **Giao dịch tiền vào (`in`)** | **Chỉ ghi nhận khoản chuyển vào số VA tạo từ TinoPay** | Ghi nhận theo phạm vi hợp đồng dịch vụ với BIDV |
| **Giao dịch tiền ra (`out`)** | **Không hỗ trợ** (`transferType` luôn là `in`) | Có hỗ trợ (`in`, `out`, `all`) |
| **Tạo thêm VA mới** | Qua 2 bước OTP (HTTP `202` + `confirm_id` → `/virtual-accounts/confirm` trả `201`) | Tạo 1 bước trực tiếp (trả ngay HTTP `201`) |
| **Độ dài số VA** | Tối đa 19 ký tự (`first_va_number` như `963988` + phần đuôi tối đa 13 ký tự `A–Z`, `0–9`) | `first_va_number` + phần đuôi tối đa 7 ký tự (`A–Z`, `0–9`) kèm `account_name` không dấu |

> [!IMPORTANT]
> **Lưu ý bắt buộc với BIDV Cá nhân & Hộ kinh doanh:**
> Hệ thống chỉ báo biến động cho giao dịch **chuyển vào số tài khoản ảo (VA) tạo trên TinoPay**. Các khoản chuyển thẳng vào số tài khoản BIDV gốc hoặc mã định danh tạo ngoài TinoPay sẽ không phát sinh sự kiện Webhook. Khi tạo mã VietQR (mã BIN BIDV `970418`), luôn truyền số `virtual_account.account_number` (ví dụ `963988SHOP1`), không truyền số tài khoản gốc.

---

## 2. Gateway, Xác Thực & Quy Tắc Gọi API

| Thành phần | Giá trị chuẩn |
| :--- | :--- |
| **Base URL trực tiếp** | `https://api.tino.vn/service/{service_id}/tinopay/...` |
| **Base URL qua Gateway v1** | `https://api.tino.vn/v1/service/{service_id}/tinopay/...` |
| **Header xác thực** | `Authorization: Bearer <token>` |
| **Định dạng dữ liệu** | `Content-Type: application/json` (kể cả phương thức `PATCH`) |
| **Giới hạn tần suất** | Tối đa `300 request / phút / merchant` (vượt ngưỡng trả HTTP `429 RATE_LIMITED`) |
| **Timeout khuyến nghị** | Đặt timeout HTTP client tối thiểu `100 giây` cho thao tác thường |

### Các Loại Token Hỗ Trợ
1. **Token đăng nhập chủ dịch vụ:** Gọi trực tiếp `https://api.tino.vn/service/{service_id}/tinopay/...`.
2. **Token API cá nhân (`tinopat_`):** Tạo tại `https://auth.tino.vn` (hỗ trợ giới hạn IP và quyền `tinopay:read`, `tinopay:write`, `tinopay:owner`), gọi qua gateway `/v1`. Các thao tác liên kết tài khoản ngân hàng và quản lý API token yêu cầu quyền `tinopay:owner`.
3. **Token ứng dụng OAuth (`tinoat_`):** Cấp qua luồng OAuth 2.0 + PKCE cho phần mềm tích hợp bên thứ ba (`tinopay:read`, `tinopay:write`).

### Nhận Diện `service_id` & Kiểm Tra Trạng Thái Merchant
- Tìm dịch vụ TinoPay: gọi `GET https://api.tino.vn/service` và lọc bản ghi có `product_type == "tinopay"` (hoặc `GET /service/{id}` có `service.ptype == "tinopaypanel"`).
- Kiểm tra trạng thái merchant: gọi `GET /service/{id}/tinopay`:
  - `data.status == "active"`: đọc và ghi bình thường.
  - `data.status == "suspended"`: chỉ đọc (`GET`), mọi lệnh ghi trả `403 MERCHANT_SUSPENDED` (giao dịch vẫn được ghi nhận nhưng tạm dừng bắn Webhook; sau khi kích hoạt lại, đối soát bù qua `GET /transactions?webhook_status=none`).
  - `data.status == "terminated"`: dịch vụ đã hủy (`403 MERCHANT_TERMINATED`).

> [!WARNING]
> **Không tự động gọi lặp (auto-retry) với các API sinh OTP hoặc tạo Token:**
> Các endpoint `POST .../bidv-personal`, `.../confirm`, `.../resend-otp`, `POST .../virtual-accounts` (tài khoản cá nhân) và `POST .../api-tokens` mỗi lần gọi đều phát sinh mã OTP mới hoặc bản ghi mới. Nếu gặp lỗi mạng hoặc `502`, cần truy vấn lại danh sách hiện tại trước khi cho người dùng thao tác lại.

---

## 3. Liên Kết Tài Khoản BIDV & Quản Lý Tài Khoản Ảo (VA)

### 3.1. Liên Kết BIDV Cá Nhân / Hộ Kinh Doanh (2 Bước OTP)

**Bước 1 — Khởi tạo liên kết:** `POST /service/{id}/tinopay/bank-links/bidv-personal`

```json
{
  "account_no": "YOUR_BIDV_ACCOUNT_NO",
  "account_holder_name": "ACCOUNT HOLDER NAME",
  "identity": "001099000111",
  "phone": "0901000200",
  "va_number": "SHOP1",
  "hint_name": "Quay thu ngan 1"
}
```

Phản hồi thành công trả **HTTP `202`**:

```json
{
  "data": {
    "confirm_id": "20261229100000123456",
    "bank_account_id": "9c1e6f2a-5b7d-4e1a-9f3c-2d8b6a4e0c11",
    "va_number": "SHOP1",
    "account_number": "963988SHOP1",
    "account_name": "ACCOUNT HOLDER NAME",
    "phone_masked": "090****200",
    "otp_resend_after": 60
  }
}
```

**Bước 2 — Xác nhận mã OTP:** `POST /service/{id}/tinopay/bank-links/bidv-personal/confirm`
- Lưu giữ `confirm_id`, `bank_account_id`, `va_number` từ Bước 1 (hệ thống không lưu session phía server) và gửi kèm chuỗi `otp` 6 chữ số (giữ nguyên số `0` ở đầu nếu có):

```json
{
  "confirm_id": "20261229100000123456",
  "bank_account_id": "9c1e6f2a-5b7d-4e1a-9f3c-2d8b6a4e0c11",
  "va_number": "SHOP1",
  "otp": "012345"
}
```

Phản hồi **HTTP `200`** trả về đối tượng `bank_account` (`status: "active"`, `first_va_number: "963988"`) và `virtual_account` đầu tiên (`account_number: "963988SHOP1"`, `status: "active"`). Nếu cần gửi lại OTP liên kết sau tối thiểu 60 giây, gọi `POST /service/{id}/tinopay/bank-links/bidv-personal/resend-otp`.

### 3.2. Yêu Cầu Liên Kết BIDV Doanh Nghiệp

`POST /service/{id}/tinopay/bank-links/bidv-business`

```json
{
  "name": "CONG TY MAU",
  "phone": "0901000200",
  "has_bidv_account": true,
  "note": "Dang ky ket noi thu ho BIDV doanh nghiep"
}
```

Phản hồi trả **HTTP `201`** với `ticket_id`. Sau khi hoàn tất thủ tục mở dịch vụ với BIDV, tài khoản sẽ xuất hiện trong `GET /service/{id}/tinopay/bank-accounts` với `is_business: true`.

### 3.3. Tạo, Đóng/Mở & Xóa Tài Khoản Ảo (VA)

| Thao tác | Method & Đường dẫn | Ghi chú kỹ thuật |
| :--- | :--- | :--- |
| Danh sách VA | `GET /service/{id}/tinopay/bank-accounts/{bank}/virtual-accounts` | Lọc danh sách VA thuộc tài khoản `{bank}` |
| Tạo VA mới | `POST /service/{id}/tinopay/bank-accounts/{bank}/virtual-accounts` | Trả `201` (Doanh nghiệp: `{va_number, account_name}`) hoặc `202` chờ OTP (Cá nhân: `{va_number, hint_name}`) |
| Xác nhận OTP VA | `POST /service/{id}/tinopay/bank-accounts/{bank}/virtual-accounts/confirm` | Dùng cho BIDV cá nhân (`{confirm_id, va_number, otp, hint_name}`), trả `201` |
| Mở lại VA | `POST /service/{id}/tinopay/bank-accounts/{bank}/virtual-accounts/{va}/activate` | Kích hoạt lại VA đang tạm khóa |
| Tạm khóa VA | `POST /service/{id}/tinopay/bank-accounts/{bank}/virtual-accounts/{va}/deactivate` | Tạm ngưng nhận ghi nhận trên VA |
| Xóa VA | `DELETE /service/{id}/tinopay/bank-accounts/{bank}/virtual-accounts/{va}` | Đóng và xóa VA khỏi tài khoản |
| Hủy liên kết Bank | `DELETE /service/{id}/tinopay/bank-accounts/{bank}` | Xóa không hoàn tác tài khoản ngân hàng, toàn bộ VA, lịch sử giao dịch và cấu hình Webhook gắn kèm |

**Quy định thời hạn OTP khi tạo VA bổ sung cho BIDV cá nhân:**
- `confirm_id` có hiệu lực tối đa **10 phút** và cho phép nhập sai tối đa **5 lần** (quá hạn trả `410 OTP_EXPIRED`, quá 5 lần trả `429 OTP_LOCKED`).
- Muốn lấy mã OTP mới khi tạo VA bổ sung: chờ tối thiểu **60 giây** rồi gọi lại `POST .../virtual-accounts` để nhận `confirm_id` mới.

---

## 4. Cấu Hình Mã Thanh Toán, VietQR & Xử Lý Webhook

### 4.1. Tự Động Trích Mã Đơn Hàng (`pay-codes`) & Sinh VietQR
- Xem / cập nhật quy tắc bóc tách mã đơn hàng từ nội dung chuyển khoản:
  - `GET /service/{id}/tinopay/pay-codes`
  - `PUT /service/{id}/tinopay/pay-codes` (hoặc `PATCH /service/{id}/tinopay` với trường `pay_codes`).
- Khi khách thanh toán đơn hàng (ví dụ mã `DH12345`), sinh mã VietQR chuẩn NAPAS cho ngân hàng BIDV (`bankBin = 970418`) với số tài khoản đích là **số VA** (`virtual_account.account_number`, ví dụ `963988SHOP1`), khóa sẵn số tiền và nội dung `DH12345`.

### 4.2. Đăng Ký & Quản Lý Webhook Qua API

`POST /service/{id}/tinopay/webhooks`

```json
{
  "name": "Webhook Don Hang Chinh",
  "bank_account_id": "9c1e6f2a-5b7d-4e1a-9f3c-2d8b6a4e0c11",
  "url": "https://api.example.com/webhooks/tino-bidv",
  "event": "in",
  "skip_if_no_code": false,
  "status": "active"
}
```

- Nếu bỏ trống trường `token` khi tạo, hệ thống tự sinh chuỗi bí mật 50 ký tự.
- Các route quản lý khác: `GET /webhooks`, `GET|PATCH|DELETE /webhooks/{webhook}`, `GET /webhook-logs?status=failed`, `POST /webhook-logs/{log}/resend`.

### 4.3. Đặc Tả Request Webhook Gửi Về Server

TinoPay gửi `POST` JSON tới URL HTTPS đã đăng ký kèm **shared token** ở đồng thời 2 HTTP Header:

```http
POST /webhooks/tino-bidv HTTP/1.1
Content-Type: application/json
Authorization: Apikey YOUR_TINOPAY_WEBHOOK_TOKEN
ALLPAY-TOKEN: YOUR_TINOPAY_WEBHOOK_TOKEN
```

> [!TIP]
> Trên một số môi trường Apache + PHP-FPM hoặc Reverse Proxy không chuyển tiếp header `Authorization` xuống ứng dụng, hãy đọc dự phòng từ header `ALLPAY-TOKEN` (`$_SERVER['HTTP_ALLPAY_TOKEN']`) và luôn đối chiếu bằng hàm so sánh hằng thời gian (`hash_equals`, `crypto.timingSafeEqual`, `hmac.compare_digest`, `subtle.ConstantTimeCompare`).

**Cấu trúc JSON Payload:**

```json
{
  "transaction_id": "20261229083338000006",
  "gateway": "BIDV",
  "transactionDate": "2026-12-29 08:33:38",
  "accountNumber": "YOUR_BIDV_ACCOUNT_NO",
  "code": "DH12345",
  "content": "DH12345 thanh toan don hang",
  "transferType": "in",
  "transferAmount": 150000,
  "referenceCode": "0551dTCO-82LiomOss",
  "virtualAccount": "963988SHOP1"
}
```

| Trường | Kiểu | Mô tả |
| :--- | :--- | :--- |
| `transaction_id` | `string \| null` | Mã định danh giao dịch duy nhất trên TinoPay (dùng làm khóa chính chống trùng) |
| `gateway` | `string` | Mã ngân hàng (`"BIDV"`) |
| `transactionDate` | `string` | Thời điểm giao dịch (`Y-m-d H:i:s` ở Webhook; ISO 8601 ở API tra cứu) |
| `accountNumber` | `string` | Số tài khoản BIDV gốc liên kết |
| `code` | `string \| null` | Mã đơn hàng đã được trích tự động theo cấu hình `pay_codes` (`null` nếu không khớp) |
| `content` | `string` | Nội dung chuyển khoản nguyên văn từ ngân hàng |
| `transferType` | `string` | `"in"` (tiền vào) hoặc `"out"` (tiền ra) |
| `transferAmount` | `int` | Số tiền giao dịch (VND) |
| `referenceCode` | `string \| null` | Mã tham chiếu giao dịch từ hệ thống ngân hàng |
| `virtualAccount` | `string \| null` | Số tài khoản ảo nhận tiền (ví dụ `"963988SHOP1"`) |

**Quy tắc phản hồi & cơ chế gửi lại:**
- Máy chủ trả bất kỳ mã **HTTP `2xx`** (ví dụ `200 OK`): TinoPay ghi nhận thành công.
- Nếu trả `4xx`, `5xx` hoặc quá thời gian chờ: TinoPay tự lên lịch gửi lại sau **5 phút**, tối đa **3 lần**. Do đó bắt buộc ràng buộc `UNIQUE` trên `transaction_id` trong cơ sở dữ liệu; nếu gặp `transaction_id` đã xử lý thì bỏ qua bước cộng tiền và vẫn trả `200 OK`.

---

## 5. Tra Cứu Lịch Sử Giao Dịch & Đối Soát Bù

- **Lịch sử giao dịch:** `GET /service/{id}/tinopay/transactions`
  - Tham số lọc query: `bank_account_id`, `virtual_account`, `type` (`in` | `out`), `from` (`Y-m-d`), `to` (`Y-m-d`), `q` (tìm theo nội dung, mã GD, số VA, mã tham chiếu), `webhook_status` (`none` | `failed` | `success`), `page`, `per_page` (`<= 100`).
- **Thống kê tổng hợp:** `GET /service/{id}/tinopay/transactions/summary`
- **Chi tiết 1 giao dịch:** `GET /service/{id}/tinopay/transactions/{transaction}`
- **Kích hoạt bắn lại Webhook:** `POST /service/{id}/tinopay/transactions/{transaction}/resend-webhook`

**Quy trình đối soát bù khuyến nghị:** Định kỳ mỗi 5 phút gọi `GET /service/{id}/tinopay/transactions?type=in&webhook_status=failed` (và `webhook_status=none` sau khi khôi phục dịch vụ tạm ngưng), đưa từng bản ghi qua chung hàm xử lý chống trùng `transaction_id` để đảm bảo không sót đơn hàng khi đứt mạng tạm thời.

---

## 6. Bảng Mã Lỗi Kỹ Thuật (`error[0]`)

Khi xử lý lỗi từ API, luôn rẽ nhánh logic dựa theo mã cố định tại `error[0]` thay vì chuỗi tiếng Việt trong `message`, và lưu lại `request_id` để tra soát khi cần:

| HTTP | Mã lỗi (`error[0]`) | Nguyên nhân & Cách xử lý |
| :---: | :--- | :--- |
| `400` | `INVALID_REQUEST` | Sai phương thức HTTP hoặc định dạng JSON body |
| `401` | `unauthorized` / `invalid_token` / `token_expired` | Bearer token không hợp lệ hoặc đã hết hạn |
| `403` | `insufficient_scope` | Token thiếu quyền (`tinopay:read`, `tinopay:write`, `tinopay:owner`) |
| `403` | `service_not_active` / `MERCHANT_SUSPENDED` / `MERCHANT_TERMINATED` | Dịch vụ chưa kích hoạt, đang tạm ngưng hoặc đã hủy |
| `403` | `FEATURE_DISABLED` | Chức năng liên kết BIDV cá nhân đang tạm đóng |
| `404` | `BANK_ACCOUNT_NOT_FOUND` / `RESOURCE_NOT_FOUND` | Sai ID tài khoản/VA/webhook hoặc bản ghi không thuộc merchant |
| `409` | `BANK_ACCOUNT_EXISTS` / `VA_NUMBER_EXISTS` | Tài khoản ngân hàng hoặc số VA đầy đủ đã tồn tại |
| `410` | `OTP_EXPIRED` | Mã OTP hoặc `confirm_id` quá hạn 10 phút — khởi tạo phiên OTP mới |
| `422` | `VALIDATION_FAILED` | Sai trường dữ liệu (chi tiết từng trường nằm trong `details.fields`) |
| `422` | `OTP_INVALID` / `OTP_FAILED` | Nhập sai mã OTP — cho phép nhập lại trong giới hạn 5 lần |
| `422` | `BANK_REJECTED` / `IDENTITY_REQUIRED` | BIDV từ chối hồ sơ hoặc thiếu CCCD/SĐT — kiểm tra lại thông tin tại BIDV |
| `429` | `OTP_LOCKED` / `RATE_LIMITED` | Sai OTP quá 5 lần, xin lại OTP trước 60 giây (xem `details.retry_after`), hoặc vượt 300 req/phút |
| `502` / `504` | `BANK_GATEWAY_ERROR` / `NETWORK_ERROR` | Gián đoạn kết nối tạm thời tới cổng ngân hàng (không xóa token của khách; kiểm tra lại danh sách trước khi thử lại) |

---

## 7. Mã Nguồn Mẫu Đủ 4 Ngôn Ngữ Cho TinoPay BIDV Open API

| Ngôn ngữ | Client API | Webhook Receiver |
| :--- | :--- | :--- |
| **Python** | [../examples/tino-bidv/python/tino_bidv_client.py](../examples/tino-bidv/python/tino_bidv_client.py) | [../examples/tino-bidv/python/webhook_receiver.py](../examples/tino-bidv/python/webhook_receiver.py) |
| **Go** | [../examples/tino-bidv/go/tino_bidv_client.go](../examples/tino-bidv/go/tino_bidv_client.go) | [../examples/tino-bidv/go/cmd/webhook/main.go](../examples/tino-bidv/go/cmd/webhook/main.go) |
| **JavaScript (Node.js)** | [../examples/tino-bidv/nodejs/tinoBidvClient.js](../examples/tino-bidv/nodejs/tinoBidvClient.js) | [../examples/tino-bidv/nodejs/webhookReceiver.js](../examples/tino-bidv/nodejs/webhookReceiver.js) |
| **PHP** | [../examples/tino-bidv/php/TinoBidvClient.php](../examples/tino-bidv/php/TinoBidvClient.php) | [../examples/tino-bidv/php/webhook-receiver.php](../examples/tino-bidv/php/webhook-receiver.php) |
