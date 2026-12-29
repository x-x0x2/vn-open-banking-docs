# Tài Liệu Tích Hợp Open API Thu Hộ Cho Cá Nhân, Hộ Kinh Doanh & Doanh Nghiệp (Tingee Open API & TinoPay BIDV Open API)

Tài liệu kỹ thuật và mã nguồn mẫu hướng dẫn tích hợp trực tiếp **Tingee Open API (v1 — 16 ngân hàng)** và **TinoPay — BIDV Open API (Tino)** theo mô hình **Thu hộ qua Tài khoản định danh (Virtual Account — VA)**, **STK gốc** và **Webhook thời gian thực**. Phù hợp cho **Cá nhân**, **Hộ kinh doanh** và **Doanh nghiệp** triển khai độc lập trên website bán hàng, SaaS, ERP, CRM hoặc hệ thống đối soát tự động.

> [!IMPORTANT]
> **CHÍNH SÁCH MIỄN PHÍ 1 NĂM ĐẦU TIÊN KHI ĐĂNG KÝ TINGEE LẦN ĐẦU:**
> Cá nhân, Hộ kinh doanh và Doanh nghiệp đăng ký tài khoản **Tingee Open API** lần đầu tiên được **Tingee miễn phí trọn vẹn 1 năm sử dụng** gói kết nối Open API (áp dụng theo chính sách ưu đãi hiện hành của Tingee cho tài khoản đăng ký mới).
>
> - **Không cần giấy phép kinh doanh** đối với tài khoản Cá nhân (hỗ trợ trực tiếp **14/16 ngân hàng** trên Tingee, cùng **BIDV Cá nhân** trên TinoPay).
> - **Không tốn chi phí VPS / Proxy / Captcha** như các giải pháp giả lập trình duyệt Internet Banking.
> - **Đầy đủ tính năng cốt lõi trong năm miễn phí:** tạo tài khoản định danh VA, nhận Webhook biến động số dư thời gian thực (`1–3 giây`), tra cứu lịch sử giao dịch phân trang và tạo VietQR thu hộ.

---

## So Sánh Kết Nối Open API Trực Tiếp & Đọc Web/App Truyền Thống

| Tiêu chí | Kết nối trực tiếp Open API | Giải pháp đọc Web/App truyền thống |
| :--- | :--- | :--- |
| **Chi phí năm đầu (Tingee)** | **Miễn phí 1 năm** cho tài khoản đăng ký lần đầu | Tốn phí thuê VPS, Proxy dân cư, dịch vụ giải Captcha |
| **Đối tượng sử dụng** | **Cá nhân**, Hộ kinh doanh, Doanh nghiệp | Cá nhân / Doanh nghiệp |
| **Bảo mật tài khoản** | **Không cần nhập mật khẩu ngân hàng**, xác thực qua OTP / App chính chủ | Phải lưu mật khẩu đăng nhập, rủi ro khóa phiên |
| **Độ ổn định & tốc độ** | Kết nối chính thống qua Open API, Webhook đẩy về trong `1–3 giây` | Dễ gián đoạn khi ngân hàng đổi giao diện hoặc chặn IP |
| **Đối soát tự động** | Mã giao dịch chuẩn, xác thực Webhook an toàn, kèm API tra cứu bù | Phụ thuộc chu kỳ quét cron |

---

## Đối Tượng Sử Dụng

| Loại tài khoản | Đối tượng áp dụng | Phạm vi hỗ trợ |
| :--- | :--- | :--- |
| `personal-account` | **Cá nhân** | **Tingee Open API:** 14/16 ngân hàng (MBBank, ACB, BIDV, Vietcombank, VietinBank, VPBank, TPBank, OCB, VIB, Agribank, Sacombank, MSB, PGBank, Co-opBank).<br>**TinoPay (Tino):** BIDV Cá nhân (liên kết 2 bước OTP, nhận ghi có qua số VA). Chỉ cần CCCD, SĐT và STK chính chủ. |
| `business-household-account` | **Hộ kinh doanh** | **Tingee Open API:** 14/16 ngân hàng (kèm Mã số thuế).<br>**TinoPay (Tino):** BIDV Hộ kinh doanh (liên kết 2 bước OTP). |
| `business-account` | **Doanh nghiệp** | **Tingee Open API:** 15/16 ngân hàng (bao gồm Shinhan Bank và HDBank).<br>**TinoPay (Tino):** BIDV Doanh nghiệp (hỗ trợ cả tiền vào và tiền ra). |

---

## Tổng Quan Kiến Trúc Thu Hộ

```mermaid
sequenceDiagram
    autonumber
    participant Customer as Người chuyển khoản
    participant Bank as Hệ thống Ngân hàng (NAPAS 24/7)
    participant Gateway as Cổng Open API (Tingee / TinoPay BIDV)
    participant Backend as Hệ thống Tích hợp

    Backend->>Gateway: 1. Khởi tạo liên kết tài khoản / VA
    Gateway->>Bank: 2. Gửi yêu cầu cấp VA / OTP / App Deeplink
    Backend->>Gateway: 3. Xác nhận OTP hoặc duyệt trên App ngân hàng
    Gateway-->>Backend: 4. Trả về số tài khoản nhận (VA / STK gốc) hoạt động
    Customer->>Bank: 5. Chuyển khoản VietQR kèm nội dung đơn hàng
    Bank->>Gateway: 6. Đồng bộ biến động số dư thời gian thực
    Gateway->>Backend: 7. Đẩy Webhook tới Endpoint HTTPS
    Backend->>Backend: 8. Xác thực chữ ký/token, chống trùng giao dịch & gạch nợ
    Backend-->>Gateway: 9. Trả về HTTP 200 xác nhận thành công
```

---

## Mục Lục Tài Liệu

| STT | Tài liệu | Nội dung chính |
| :---: | :--- | :--- |
| 01 | [Khởi Tạo, Miễn Phí 1 Năm & Môi Trường](docs/01-onboarding-and-environments.md) | Chính sách **miễn phí 1 năm lần đầu** trên Tingee cho Cá nhân/HKD/DN, quy trình lấy khóa API, môi trường UAT/Production và kiểm tra kết nối đầu tiên |
| 02 | [Xác Thực & Ký Số Request (Tingee)](docs/02-authentication-and-signing.md) | Quy tắc Header, Timestamp UTC+7, JSON Minify và thuật toán ký `HMAC-SHA512` trên đủ 4 ngôn ngữ (Python, Go, JS, PHP) |
| 03 | [Thu Hộ & Tài Khoản Định Danh VA (Tingee)](docs/03-virtual-account-collection.md) | Sơ đồ vòng đời VA, bảng chi tiết từng trường dữ liệu, payload mẫu cho Cá nhân/HKD/DN, quản lý Shop & hủy liên kết |
| 04 | [Tích Hợp Webhook Thời Gian Thực (Tingee)](docs/04-webhook-integration.md) | Thử thách `url-validation` (`HMAC-SHA256`), xác thực chữ ký (`HMAC-SHA512`), cấu trúc sự kiện, SQL Schema chống trùng & lệnh test `curl` |
| 05 | [Tra Cứu Giao Dịch & VietQR (Tingee)](docs/05-transactions-and-qr.md) | Đồng bộ lịch sử phân trang (`/v1/transaction/get-paging`), VietQR tĩnh/động và chiến lược đối soát tự động |
| 06 | [Mã Lỗi & Kiểm Tra Vận Hành (Tingee)](docs/06-error-codes-and-security.md) | Bảng mã lỗi đầy đủ, bảo mật khóa/log và danh sách kiểm tra trước khi chạy chính thức |
| 07 | [Hướng Dẫn Chi Tiết Từng Ngân Hàng (16 Bank)](docs/07-bank-by-bank-guide.md) | Bảng chọn ngân hàng và phân tích riêng từng bank: Cá nhân/HKD/DN, cách thêm, cách xóa, hoạt động và lưu ý đặc thù |
| 08 | [TinoPay — Tài Liệu Tích Hợp BIDV Open API (Tino)](docs/08-tino-bidv-openapi.md) | Liên kết BIDV Cá nhân/HKD (2 bước OTP) & Doanh nghiệp, tạo/quản lý VA, xác thực Webhook (`Apikey` / `ALLPAY-TOKEN`), đối soát bù và bảng mã lỗi `error[0]` |
| 09 | [Mẫu Prompt Tích Hợp Cho AI Coding Agent](docs/09-ai-agent-prompts.md) | 4 mẫu prompt kỹ thuật dùng cho **Claude**, **ChatGPT / OpenAI Codex**, **Cursor** và **Google Antigravity** |

---

## Mã Nguồn Mẫu Đủ 4 Ngôn Ngữ (Python · Go · JavaScript · PHP)

### 1. Bộ Mã Mẫu Tingee Open API (16 Ngân Hàng)

| Ngôn ngữ | Client API | Webhook Receiver | Yêu cầu phiên bản |
| :--- | :--- | :--- | :--- |
| **Python** | [examples/python/tingee_client.py](examples/python/tingee_client.py) | [examples/python/webhook_receiver.py](examples/python/webhook_receiver.py) | Python 3.10+ (thư viện chuẩn) |
| **Go** | [examples/go/tingee_client.go](examples/go/tingee_client.go) | [examples/go/cmd/webhook/main.go](examples/go/cmd/webhook/main.go) | Go 1.21+ (standard library) |
| **JavaScript (Node.js)** | [examples/nodejs/tingeeClient.js](examples/nodejs/tingeeClient.js) | [examples/nodejs/webhookReceiver.js](examples/nodejs/webhookReceiver.js) | Node.js 18+ (built-in `crypto`, `http`, `fetch`) |
| **PHP** | [examples/php/TingeeClient.php](examples/php/TingeeClient.php) | [examples/php/webhook-receiver.php](examples/php/webhook-receiver.php) | PHP 8.1+ (`ext-curl`, `ext-json`) |

### 2. Bộ Mã Mẫu TinoPay — BIDV Open API (Tino)

| Ngôn ngữ | Client API | Webhook Receiver | Yêu cầu phiên bản |
| :--- | :--- | :--- | :--- |
| **Python** | [examples/tino-bidv/python/tino_bidv_client.py](examples/tino-bidv/python/tino_bidv_client.py) | [examples/tino-bidv/python/webhook_receiver.py](examples/tino-bidv/python/webhook_receiver.py) | Python 3.10+ (thư viện chuẩn) |
| **Go** | [examples/tino-bidv/go/tino_bidv_client.go](examples/tino-bidv/go/tino_bidv_client.go) | [examples/tino-bidv/go/cmd/webhook/main.go](examples/tino-bidv/go/cmd/webhook/main.go) | Go 1.21+ (standard library) |
| **JavaScript (Node.js)** | [examples/tino-bidv/nodejs/tinoBidvClient.js](examples/tino-bidv/nodejs/tinoBidvClient.js) | [examples/tino-bidv/nodejs/webhookReceiver.js](examples/tino-bidv/nodejs/webhookReceiver.js) | Node.js 18+ (built-in `crypto`, `http`, `fetch`) |
| **PHP** | [examples/tino-bidv/php/TinoBidvClient.php](examples/tino-bidv/php/TinoBidvClient.php) | [examples/tino-bidv/php/webhook-receiver.php](examples/tino-bidv/php/webhook-receiver.php) | PHP 8.1+ (`ext-curl`, `ext-json`, `pdo_sqlite`) |

- **Cấu hình mẫu:** [.env.example](.env.example)

---

## Thông Số Kỹ Thuật Cốt Lõi

| Thành phần | Tingee Open API (v1) | TinoPay — BIDV Open API |
| :--- | :--- | :--- |
| **Giao thức truyền tải** | `HTTPS` (TLS 1.2 trở lên) | `HTTPS` (TLS 1.2 trở lên) |
| **Base URL** | `https://open-api.tingee.vn` (`uat-open-api.tingee.vn`) | `https://api.tino.vn/service/{id}/tinopay/...` |
| **Xác thực gọi API** | `x-client-id`, `x-request-timestamp` (`UTC+7`), `x-signature` (`HMAC-SHA512`) | `Authorization: Bearer <token>` |
| **Xác thực nhận Webhook** | `HMAC-SHA256` (`url-validation`) & `HMAC-SHA512` (sự kiện giao dịch) | `Authorization: Apikey <token>` & `ALLPAY-TOKEN: <token>` (so sánh hằng thời gian) |
| **Khóa chống trùng giao dịch** | `(bank_bin, transaction_code)` | `transaction_id` (hoặc `referenceCode`) |
| **Phản hồi Webhook thành công** | HTTP `200` với `{"code": "00", "message": "Success"}` | HTTP `200 OK` |
