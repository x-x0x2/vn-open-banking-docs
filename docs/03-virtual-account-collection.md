# 03. Nghiệp Vụ Thu Hộ & Tài Khoản Định Danh (VA)

## 1. Khái Niệm Mô Hình Thu Hộ

Trong mô hình Open API của Tingee (áp dụng cho cả **Cá nhân**, **Hộ kinh doanh** và **Doanh nghiệp**):
- **Tài khoản gốc (`accountNumber`):** Tài khoản ngân hàng thật nơi tiền thực tế chảy về.
- **Tài khoản định danh / Tài khoản ảo (`vaAccountNumber` — Virtual Account):** Số tài khoản phụ gắn liền với tài khoản gốc. Khi khách hàng chuyển khoản vào số VA, tiền lập tức vào tài khoản gốc và ngân hàng đẩy thông báo giao dịch sang Tingee → Webhook của bạn.
- **Cửa hàng (`shopId`):** Đơn vị quản lý các tài khoản thu hộ thuộc một `merchantId`.

### Sơ Đồ Vòng Đời Tài Khoản Thu Hộ

```mermaid
stateDiagram-v2
    [*] --> PreConfig: Nhóm DN cần cấu hình trước
    [*] --> CreateVA: Cá nhân / HKD / DN chuẩn
    PreConfig --> CreateVA: Cấu hình DN thành công
    CreateVA --> PendingOTP: Trả confirmId
    CreateVA --> PendingAppAuth: Trả deepLink (VCB, TPB)
    CreateVA --> Active: Kích hoạt ngay
    PendingOTP --> Active: POST /v1/confirm-va
    PendingAppAuth --> Active: Webhook type=bank-link
    Active --> NotifyDisabled: Tạm tắt biến động
    NotifyDisabled --> Active: POST /v1/register-notify
    Active --> Deleted: POST /v1/delete-va (tức thì)
    Active --> PendingDeleteOTP: POST /v1/delete-va (trả confirmId)
    PendingDeleteOTP --> Deleted: POST /v1/confirm-delete-va
```

### Ba Loại Tài Khoản Hỗ Trợ
| Giá trị `accountType` | Đối tượng | Ghi chú |
| :--- | :--- | :--- |
| `personal-account` | **Cá nhân** | Hỗ trợ 14/16 ngân hàng, không cần mã số thuế |
| `business-household-account` | **Hộ kinh doanh** | Hỗ trợ 14/16 ngân hàng, bắt buộc có `taxCode` |
| `business-account` | **Doanh nghiệp** | Hỗ trợ 15/16 ngân hàng, bắt buộc có `taxCode` |

### Ba Cơ Chế Nhận Biến Động Số Dư
| Cơ chế | Ý nghĩa |
| :--- | :--- |
| **Chỉ qua VA (`va_only`)** | Chỉ nhận thông báo khi người gửi chuyển khoản đúng vào số tài khoản định danh `vaAccountNumber` |
| **Chỉ qua STK gốc (`original_only`)** | Nhận thông báo trực tiếp khi có tiền chuyển vào số tài khoản gốc `accountNumber` |
| **Cả STK gốc & VA (`both`)** | Hỗ trợ chọn nhận biến động trên STK gốc hoặc qua VA tùy cấu hình ngân hàng |

---

## 2. Từ Điển Trường Dữ Liệu (Field Reference)

| Trường | Kiểu | Bắt buộc | Quy tắc & Ý nghĩa |
| :--- | :---: | :---: | :--- |
| `merchantId` | `int` | Có | Mã đơn vị quản lý cấp bởi Tingee |
| `shopId` | `int` | Có | Mã cửa hàng chứa tài khoản thu hộ (tạo qua `/v1/shop/create-or-update`) |
| `appType` | `string` | Có | Cố định giá trị `"baas"` khi gọi `/v1/create-va` |
| `bankBin` | `string` | Có | Mã BIN 6 chữ số theo chuẩn NAPAS (ví dụ `"970422"` cho MBBank) |
| `accountType` | `string` | Có | `personal-account`, `business-household-account` hoặc `business-account` |
| `accountNumber` | `string` | Có | Số tài khoản ngân hàng gốc (chỉ chữ số, không khoảng trắng) |
| `accountName` | `string` | Có | Tên chủ tài khoản **viết HOA, không dấu**, khớp hồ sơ ngân hàng |
| `identity` | `string` | Theo loại | Số CCCD/CMND chủ tài khoản (bắt buộc cho Cá nhân & Hộ kinh doanh) |
| `mobile` | `string` | Có | Số điện thoại đăng ký nhận SMS/SmartOTP tại ngân hàng |
| `taxCode` | `string` | HKD / DN | Mã số thuế hộ kinh doanh hoặc doanh nghiệp |
| `vaPrefix` | `string` | Tùy chọn | Tiền tố tài khoản ảo (chỉ áp dụng với ngân hàng doanh nghiệp hỗ trợ) |
| `vaSuffix` | `string` | Tùy chọn | Hậu tố tài khoản ảo (không được chứa chuỗi `QRD`, xem mã lỗi `1084`) |
| `merchantName` | `string` | DN đặc thù | Tên hiển thị VA, phải bắt đầu bằng đúng tên doanh nghiệp đã đăng ký ngân hàng |
| `acbUserId` | `string` | ACB HKD/DN | Mã người dùng ACB Doanh nghiệp khi cấu hình trước |
| `bankPartnerId` | `string` | BIDV DN | Mã đối tác doanh nghiệp do BIDV cấp |

---

## 3. Bảng Tóm Tắt 16 Ngân Hàng Hỗ Trợ

Xem hướng dẫn chi tiết từng ngân hàng (cách thêm, cách xóa, cơ chế hoạt động và lưu ý đặc thù) tại [07. Hướng Dẫn Chi Tiết Từng Ngân Hàng](07-bank-by-bank-guide.md).

| STT | Ngân hàng | Mã BIN | Cá nhân | HKD | Doanh nghiệp | Kênh nhận | Luồng thêm | Luồng xóa |
| :---: | :--- | :---: | :---: | :---: | :---: | :--- | :--- | :--- |
| 1 | MBBank | `970422` | Có | Có | Có | VA | OTP | Tức thì |
| 2 | ACB | `970416` | Có | Có | Có | STK gốc & VA | OTP / Cấu hình DN + OTP | OTP |
| 3 | BIDV | `970418` | Có | Có | Có | VA | OTP / Cấu hình DN + OTP | Tức thì |
| 4 | Vietcombank | `970436` | Có | Có | Có | VA | App Deeplink / OTP (DN) | Tức thì |
| 5 | VietinBank | `970415` | Có | Có | Có | STK gốc & VA | OTP / Cấu hình DN + OTP | OTP |
| 6 | VPBank | `970432` | Có | Có | Có | VA | OTP / Cấu hình DN + OTP | Tức thì |
| 7 | TPBank | `970423` | Có | Có | Có | STK gốc (DN có VA) | App Deeplink | Tức thì / App |
| 8 | OCB | `970448` | Có | Có | Có | VA (HKD/DN cả hai) | OTP / Cấu hình DN + OTP | OTP |
| 9 | VIB | `970441` | Có | Có | Có | VA | MyVIB iBusiness + OTP | OTP |
| 10 | Agribank | `970405` | Có | Có | Có | VA | OTP | Tức thì |
| 11 | Sacombank | `970403` | Có | Có | Không | VA | OTP | OTP |
| 12 | MSB | `970426` | Có | Có | Có | VA | Khai báo App MSB + OTP | Tức thì |
| 13 | PGBank | `970430` | Có | Có | Có | STK gốc | OTP | OTP |
| 14 | Co-opBank | `970446` | Có | Có | Có | STK gốc | OTP | Tức thì |
| 15 | Shinhan Bank | `970424` | Không | Không | Có | VA | Cấu hình DN + OTP | Tức thì |
| 16 | HDBank | `970437` | Không | Không | Có | VA | Cấu hình DN + OTP | Tức thì |

---

## 4. Quản Lý Cửa Hàng (Shop)

### Tạo Hoặc Cập Nhật Shop
- **Endpoint:** `POST /v1/shop/create-or-update`

```json
{
  "merchantId": 100001,
  "name": "SHOP_MAIN",
  "address": "TP. Ho Chi Minh"
}
```

### Lấy Danh Sách Shop Phân Trang
- **Endpoint:** `POST /v1/shop/get-paging`

```json
{
  "merchantId": 100001,
  "skipCount": 0,
  "maxResultCount": 100
}
```

---

## 5. Khởi Tạo & Xác Nhận Liên Kết

### Bước 1: Gửi Yêu Cầu Khởi Tạo (`POST /v1/create-va`)

**Mẫu 1 — Tài khoản Cá nhân (`personal-account`):**
```json
{
  "merchantId": 100001,
  "shopId": 200001,
  "appType": "baas",
  "bankBin": "970422",
  "accountType": "personal-account",
  "accountNumber": "YOUR_ACCOUNT_NUMBER",
  "accountName": "ACCOUNT_HOLDER_NAME",
  "identity": "YOUR_IDENTITY_NUMBER",
  "mobile": "YOUR_MOBILE_NUMBER"
}
```

**Mẫu 2 — Tài khoản Hộ kinh doanh (`business-household-account`):**
```json
{
  "merchantId": 100001,
  "shopId": 200001,
  "appType": "baas",
  "bankBin": "970422",
  "accountType": "business-household-account",
  "accountNumber": "YOUR_ACCOUNT_NUMBER",
  "accountName": "ACCOUNT_HOLDER_NAME",
  "identity": "YOUR_IDENTITY_NUMBER",
  "mobile": "YOUR_MOBILE_NUMBER",
  "taxCode": "YOUR_TAX_CODE"
}
```

**Mẫu 3 — Tài khoản Doanh nghiệp (`business-account`):**
```json
{
  "merchantId": 100001,
  "shopId": 200001,
  "appType": "baas",
  "bankBin": "970418",
  "accountType": "business-account",
  "accountNumber": "YOUR_ACCOUNT_NUMBER",
  "accountName": "COMPANY_LEGAL_NAME",
  "mobile": "YOUR_MOBILE_NUMBER",
  "taxCode": "YOUR_TAX_CODE",
  "merchantName": "COMPANY_LEGAL_NAME"
}
```

**Phân nhánh kết quả trả về từ `/v1/create-va`:**
1. **Nhánh App Deeplink (Vietcombank Cá nhân/HKD, TPBank):** Response chứa `data.deepLink` hoặc `data.app_deeplink`. Chuyển hướng người dùng mở link hoặc hiển thị QR để xác nhận trên ứng dụng ngân hàng. Khi hoàn tất, Tingee đẩy Webhook `type: "bank-link"`.
2. **Nhánh OTP (đa số ngân hàng):** Response chứa `data.confirmId`. Chuyển sang Bước 2 để xác nhận OTP.
3. **Nhánh Kích hoạt ngay:** Response trả trực tiếp `data.vaAccountNumber` ở trạng thái hoạt động.

> **Quy tắc bắt buộc:** Luôn kiểm tra `deepLink` / `app_deeplink` **trước** `confirmId` vì một số ngân hàng trả đồng thời cả hai trường.

### Bước 2: Xác Nhận OTP Hoàn Tất Liên Kết (`POST /v1/confirm-va`)

```json
{
  "merchantId": 100001,
  "bankBin": "970422",
  "confirmId": "CONFIRM_ID_FROM_STEP_1",
  "otpNumber": "000000"
}
```

**Phản hồi thành công:**
```json
{
  "code": "00",
  "message": "Success",
  "data": {
    "vaAccountNumber": "VA0000000000",
    "accountNumber": "YOUR_ACCOUNT_NUMBER",
    "accountName": "ACCOUNT_HOLDER_NAME",
    "bankBin": "970422"
  }
}
```

---

## 6. Quản Lý Vòng Đời & Hủy Liên Kết

### Lấy Danh Sách VA Đang Liên Kết (`POST /v1/get-va-paging`)
```json
{
  "merchantId": 100001,
  "skipCount": 0,
  "maxResultCount": 100
}
```

### Đăng Ký Lại Nhận Biến Động (Nếu Đã Tạm Tắt)
- **Khởi tạo:** `POST /v1/register-notify`
  ```json
  {
    "merchantId": 100001,
    "bankBin": "970416",
    "vaAccountNumber": "VA0000000000"
  }
  ```
- **Xác nhận OTP (nếu trả `confirmId`):** `POST /v1/confirm-register-notify`
  ```json
  {
    "merchantId": 100001,
    "bankBin": "970416",
    "confirmId": "CONFIRM_ID_FROM_NOTIFY",
    "otpNumber": "000000"
  }
  ```

### Hủy Liên Kết VA
- **Bước 1 (Khởi tạo hủy):** `POST /v1/delete-va?bankBin=970422&vaAccountNumber=VA0000000000&merchantId=100001` (Body rỗng, ký trên `{}`).
  - Với ngân hàng **xóa tức thì**: tài khoản được hủy ngay lập tức sau bước này.
  - Với ngân hàng **xóa qua OTP** (ACB, VietinBank, OCB, VIB, Sacombank, PGBank): trả về `confirmId`, tiếp tục Bước 2.
  - Với ngân hàng **xóa qua App** (TPBank HKD/DN): trả về link xác thực trên ứng dụng ngân hàng.
- **Bước 2 (Xác nhận OTP hủy):** `POST /v1/confirm-delete-va`
  ```json
  {
    "merchantId": 100001,
    "bankBin": "970416",
    "confirmId": "CONFIRM_ID_DELETE",
    "otpNumber": "000000"
  }
  ```
