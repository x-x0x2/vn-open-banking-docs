# 01. Khởi Tạo Tài Khoản, Ưu Đãi Miễn Phí 1 Năm & Môi Trường

## 1. Chính Sách Miễn Phí 1 Năm Khi Đăng Ký Lần Đầu

> [!IMPORTANT]
> **Miễn phí 100% năm đầu tiên:** Khách hàng (bao gồm **Cá nhân**, **Hộ kinh doanh** và **Doanh nghiệp**) khi đăng ký tài khoản **Tingee Open API** lần đầu tiên sẽ được **Tingee miễn phí 1 năm sử dụng** dịch vụ kết nối Open API (theo chính sách hiện hành của Tingee cho tài khoản mới).

### Phạm Vi Sử Dụng Trong Gói Thu Hộ Miễn Phí 1 Năm
- **Được bao gồm trong luồng thu hộ cốt lõi:**
  - Quản lý cửa hàng (`/v1/shop/create-or-update`, `/v1/shop/get-paging`).
  - Liên kết, xác nhận và hủy tài khoản nhận tiền VA / STK gốc (`/v1/create-va`, `/v1/confirm-va`, `/v1/delete-va`, `/v1/confirm-delete-va`, `/v1/get-va-paging`).
  - Nhận Webhook biến động số dư thời gian thực (`HMAC-SHA512`).
  - Tra cứu lịch sử giao dịch phân trang (`/v1/transaction/get-paging`).
  - Tự sinh mã VietQR tĩnh chuẩn NAPAS theo số VA ngay trên hệ thống tích hợp.
- **Lưu ý tránh phát sinh phí ngoài ý muốn:**
  - Các nhóm dịch vụ mở rộng khác của Tingee (như `/v1/deep-link`, `/v1/payment-gateway`, `/v1/e-invoice`, `/v1/direct-debit`, `/v1/direct-link` hoặc một số thao tác QR động tính phí riêng) có thể áp dụng biểu phí theo từng lượt gọi. Nếu chỉ làm **thu hộ tự động (nhận tiền vào)**, bạn chỉ cần sử dụng đúng bộ endpoint VA + Webhook + Transaction Paging nêu trong tài liệu này.

---

## 2. Chuẩn Bị Hồ Sơ Theo Từng Đối Tượng

| Hạng mục | Cá nhân (`personal-account`) | Hộ kinh doanh (`business-household-account`) | Doanh nghiệp (`business-account`) |
| :--- | :--- | :--- | :--- |
| **Số ngân hàng hỗ trợ** | **14 / 16 ngân hàng** | **14 / 16 ngân hàng** | **15 / 16 ngân hàng** |
| **Giấy phép kinh doanh / MST** | **Không cần** | Bắt buộc (`taxCode`) | Bắt buộc (`taxCode`) |
| **CCCD / CMND** | Bắt buộc (`identity`) | Bắt buộc (`identity`) | Tùy ngân hàng |
| **SĐT nhận OTP / App** | Bắt buộc, trùng SĐT ngân hàng | Bắt buộc, trùng SĐT ngân hàng | Bắt buộc, trùng SĐT đăng ký |
| **Thời gian kích hoạt** | Tức thì (1–3 phút qua OTP/App) | Tức thì (riêng ACB/VPB/OCB cần cấu hình trước) | Tức thì hoặc duyệt ~24h (BIDV, Shinhan, HDBank) |

---

## 3. Quy Trình 4 Bước Khởi Tạo Trên Tingee Portal

1. **Đăng ký tài khoản mới:** Truy cập cổng Tingee và tạo tài khoản lần đầu để kích hoạt ưu đãi **miễn phí 1 năm sử dụng**.
2. **Tạo ứng dụng tích hợp & lấy khóa API:**
   - `Client ID` (`x-client-id`): Mã định danh ứng dụng.
   - `Secret Token`: Khóa bí mật ký `HMAC-SHA512` cho mọi Request và xác thực Webhook.
   - `Webhook Secret`: Khóa xác thực `url-validation` (`HMAC-SHA256`) và chữ ký Webhook (nếu dùng chung thì điền trùng `Secret Token`).
   - `Merchant ID` (`merchantId`): Mã định danh đơn vị quản lý Shop và VA.
3. **Khai báo Endpoint Webhook:** Nhập URL HTTPS công khai (ví dụ `https://api.your-domain.com/webhooks/tingee`) và đảm bảo server trả về đúng cặp `plainToken` + `encryptedToken` khi Tingee gửi thử thách `url-validation`.
4. **Kiểm thử kết nối đầu tiên:** Gọi thử `POST /v1/shop/get-paging` hoặc `POST /v1/get-va-paging` ở môi trường UAT, xác nhận nhận về HTTP `200` với `"code": "00"`.

---

## 4. Danh Sách Môi Trường (Environments)

| Môi trường | Base URL | Mục đích sử dụng |
| :--- | :--- | :--- |
| **UAT (Sandbox)** | `https://uat-open-api.tingee.vn` | Kiểm thử chữ ký, tạo Shop/VA giả lập, kiểm tra Webhook trước khi chạy thật |
| **Production** | `https://open-api.tingee.vn` | Vận hành thu hộ chính thức với giao dịch chuyển khoản thật |

---

## 5. Quản Lý Biến Môi Trường & Bảo Mật Khóa

Sao chép tệp [.env.example](../.env.example) thành `.env` trên máy chủ và điền thông số thực tế:

```dotenv
TINGEE_ENV=prod
TINGEE_BASE_URL=https://open-api.tingee.vn
TINGEE_CLIENT_ID=YOUR_CLIENT_ID
TINGEE_SECRET_TOKEN=YOUR_SECRET_TOKEN
TINGEE_WEBHOOK_SECRET=YOUR_WEBHOOK_SECRET
TINGEE_MERCHANT_ID=100001
TINGEE_DEFAULT_SHOP_ID=200001
```

### Lưu Ý Bảo Mật Khóa API
- Nạp khóa từ biến môi trường, không gắn cứng trong mã nguồn.
- Tách riêng bộ khóa UAT và bộ khóa Production.
- Mã hóa `TINGEE_SECRET_TOKEN` và `TINGEE_WEBHOOK_SECRET` nếu lưu trữ trong cơ sở dữ liệu.
