# 07. Hướng Dẫn Chi Tiết Từng Ngân Hàng (16 Ngân Hàng)

Tài liệu này mô tả chi tiết **đối tượng hỗ trợ (Cá nhân / Hộ kinh doanh / Doanh nghiệp)**, **cơ chế hoạt động**, **cách thêm (liên kết)**, **cách xóa (hủy liên kết)** và **lưu ý vận hành** cho từng ngân hàng trên Tingee Open API.

---

## Gợi Ý Chọn Ngân Hàng Nhanh Theo Nhu Cầu

| Nhu cầu triển khai | Ngân hàng khuyến nghị | Lý do |
| :--- | :--- | :--- |
| **Cá nhân muốn thêm nhanh nhất (1–2 phút, tự động gạch nợ chuẩn)** | **MBBank**, **ACB**, **VPBank**, **BIDV** | Hỗ trợ Cá nhân, xác thực OTP nhanh, trả đầy đủ nội dung chuyển khoản |
| **Muốn nhận biến động trực tiếp trên STK gốc (không bắt buộc VA)** | **ACB**, **TPBank**, **PGBank**, **Co-opBank** | Hỗ trợ chế độ `original_only` / `both` ngay trên tài khoản Cá nhân |
| **Muốn xóa / đổi tài khoản nhanh không cần OTP** | **MBBank**, **BIDV**, **Vietcombank**, **VPBank**, **Agribank**, **Co-opBank** | Hỗ trợ hủy liên kết tức thì (`instant`) qua 1 lệnh API |
| **Doanh nghiệp cần VA gắn tiền tố/hậu tố thương hiệu & QR động** | **MBBank**, **BIDV**, **VPBank**, **OCB**, **Vietcombank**, **HDBank** | Hỗ trợ cấu hình doanh nghiệp và/hoặc QR động |

### Endpoint Cấu Hình Trước Cho Nhóm Doanh Nghiệp / HKD
- **ACB (Hộ kinh doanh & Doanh nghiệp):** `POST /v1/merchant/config-account-business`
- **BIDV, Vietcombank, VietinBank, VPBank, OCB, Shinhan Bank, HDBank (Doanh nghiệp / HKD):** `POST /v1/merchant/create-or-update-config`

---

## 1. MBBank — Mã BIN `970422`

- **Đối tượng hỗ trợ:** Cá nhân (`personal-account`), Hộ kinh doanh (`business-household-account`), Doanh nghiệp (`business-account`).
- **Cơ chế hoạt động:**
  - Chỉ nhận biến động qua **Tài khoản định danh (VA)** (`va_only`).
  - Hỗ trợ **QR động** (`/v1/generate-dynamic-qr`) trên cả 3 loại tài khoản.
  - Tiền chuyển vào số VA được ghi có tức thì vào tài khoản gốc và đẩy Webhook kèm đầy đủ nội dung chuyển khoản.
- **Cách thêm (Liên kết):**
  - Trường bắt buộc (Cá nhân): `accountNumber`, `accountName`, `identity`, `mobile`.
  - Trường bổ sung (HKD / Doanh nghiệp): `taxCode`.
  - Quy trình: Gọi `POST /v1/create-va` → nhận `confirmId` và SMS/SmartOTP từ MBBank → gọi `POST /v1/confirm-va` để kích hoạt VA.
- **Cách xóa (Hủy liên kết):**
  - **Xóa tức thì** (`instant`): Chỉ cần gọi `POST /v1/delete-va?bankBin=970422&vaAccountNumber=...&merchantId=...`, không yêu cầu nhập OTP.

---

## 2. ACB — Mã BIN `970416`

- **Đối tượng hỗ trợ:** Cá nhân, Hộ kinh doanh, Doanh nghiệp.
- **Cơ chế hoạt động:**
  - Hỗ trợ **cả STK gốc và VA** (`both`, mặc định nhận qua STK gốc `original_only`).
  - Không hỗ trợ QR động từ API (khuyến nghị tự sinh VietQR tĩnh theo STK/VA).
  - Hỗ trợ nhận cả biến động ghi nợ (nếu kích hoạt).
- **Cách thêm (Liên kết):**
  - **Cá nhân:** Nhập `accountNumber`, `accountName`, `identity`, `mobile` → gọi `POST /v1/create-va` → nhập OTP qua `POST /v1/confirm-va`.
  - **Hộ kinh doanh / Doanh nghiệp:** Phải gọi trước `POST /v1/merchant/config-account-business` với `taxCode`, `acbUserId` (tùy chọn `vaPrefix`, `vaSuffix`) → sau đó mới gọi `POST /v1/create-va` và xác nhận OTP qua `POST /v1/confirm-va`.
- **Cách xóa (Hủy liên kết):**
  - **Xóa qua OTP** (`otp`): Gọi `POST /v1/delete-va` → nhận `confirmId` + mã OTP về điện thoại → gọi `POST /v1/confirm-delete-va`.
- **Lưu ý vận hành:** Mỗi tài khoản ACB có giới hạn tối đa **5 lần tắt nhận biến động trong một tháng** (vượt quá trả mã lỗi `1128`).

---

## 3. BIDV — Mã BIN `970418`

- **Đối tượng hỗ trợ:** Cá nhân, Hộ kinh doanh, Doanh nghiệp.
- **Cơ chế hoạt động:**
  - Chỉ nhận biến động qua **VA** (`va_only`).
  - QR động chỉ hỗ trợ trên tài khoản **Doanh nghiệp**.
- **Cách thêm (Liên kết):**
  - **Cá nhân:** `accountNumber`, `accountName`, `identity`, `mobile` → `POST /v1/create-va` → xác nhận OTP (`POST /v1/confirm-va`).
  - **Hộ kinh doanh:** Thêm `taxCode` → `POST /v1/create-va` → xác nhận OTP.
  - **Doanh nghiệp:** Gọi trước `POST /v1/merchant/create-or-update-config` với `taxCode`, `bankPartnerId`, `merchantName` (tùy chọn `vaPrefix`, `vaSuffix`) → sau đó gọi `POST /v1/create-va` → xác nhận OTP.
- **Cách xóa (Hủy liên kết):**
  - **Xóa tức thì** (`instant`): Gọi `POST /v1/delete-va`, không cần OTP.
- **Lưu ý vận hành:** Với BIDV Doanh nghiệp, `merchantName` phải khớp đúng tên doanh nghiệp đăng ký tại BIDV; hồ sơ mới có thể cần duyệt trong khoảng 24 giờ.

---

## 4. Vietcombank (VCB) — Mã BIN `970436`

- **Đối tượng hỗ trợ:** Cá nhân, Hộ kinh doanh, Doanh nghiệp.
- **Cơ chế hoạt động:**
  - Chỉ nhận biến động qua **VA** (`va_only`).
  - QR động hỗ trợ cho Hộ kinh doanh và Doanh nghiệp.
- **Cách thêm (Liên kết):**
  - **Cá nhân:** Nhập `accountNumber`, `accountName`, `identity`, `mobile` → gọi `POST /v1/create-va` → hệ thống trả về **`deepLink` / `app_deeplink`**. Mở ứng dụng **VCB Digibank** để xác nhận liên kết **trong vòng 5 phút**. Sau khi duyệt trên app, Tingee đẩy Webhook `type: "bank-link"` kèm số VA.
  - **Hộ kinh doanh:** Thêm `taxCode` (tùy chọn `vaPrefix`), cũng xác thực qua **App Deeplink** trên VCB Digibank.
  - **Doanh nghiệp:** Cấu hình trước qua `POST /v1/merchant/create-or-update-config` (`taxCode`, `vaPrefix`) → gọi `POST /v1/create-va` → xác nhận **OTP** (`POST /v1/confirm-va`).
- **Cách xóa (Hủy liên kết):**
  - **Xóa tức thì** (`instant`): Gọi `POST /v1/delete-va`, không cần OTP.
- **Lưu ý vận hành:** Tên chủ tài khoản, STK, SĐT và CCCD phải trùng khớp chính xác với hồ sơ trên VCB Digibank, nếu lệch phiên sẽ hết hạn hoặc bị từ chối.

---

## 5. VietinBank (CTG) — Mã BIN `970415`

- **Đối tượng hỗ trợ:** Cá nhân, Hộ kinh doanh, Doanh nghiệp.
- **Cơ chế hoạt động:**
  - **Cá nhân / Hộ kinh doanh:** Hỗ trợ cả STK gốc và VA (`both`, mặc định `original_only`).
  - **Doanh nghiệp:** Chỉ hỗ trợ **VA** (`va_only`), có hỗ trợ QR động.
- **Cách thêm (Liên kết):**
  - **Cá nhân:** `accountNumber`, `accountName`, `identity`, `mobile` → `POST /v1/create-va` → xác nhận OTP (`POST /v1/confirm-va`).
  - **Hộ kinh doanh:** Bổ sung `taxCode` → `POST /v1/create-va` → xác nhận OTP.
  - **Doanh nghiệp:** Gọi trước `POST /v1/merchant/create-or-update-config` (`taxCode`, `vaPrefix`, `vaSuffix`, `merchantName`) → gọi `POST /v1/create-va` → xác nhận OTP.
- **Cách xóa (Hủy liên kết):**
  - **Xóa qua OTP** (`otp`): Gọi `POST /v1/delete-va` → nhập OTP qua `POST /v1/confirm-delete-va`.
- **Lưu ý quan trọng:** VietinBank **không trả nội dung chuyển khoản** qua kênh biến động này trên một số loại tài khoản; nếu cần gạch nợ tự động theo mã đơn hàng, cần cân nhắc dùng số tiền định danh duy nhất hoặc sử dụng ngân hàng trả đầy đủ nội dung (như MBBank, ACB, VPBank, BIDV, VCB).

---

## 6. VPBank (VPB) — Mã BIN `970432`

- **Đối tượng hỗ trợ:** Cá nhân, Hộ kinh doanh, Doanh nghiệp.
- **Cơ chế hoạt động:**
  - Chỉ nhận biến động qua **VA** (`va_only`).
  - QR động hỗ trợ cho Hộ kinh doanh và Doanh nghiệp.
- **Cách thêm (Liên kết):**
  - **Cá nhân:** `accountNumber`, `accountName`, `identity`, `mobile` → `POST /v1/create-va` → xác nhận OTP (`POST /v1/confirm-va`).
  - **Hộ kinh doanh / Doanh nghiệp:** Cấu hình trước qua `POST /v1/merchant/create-or-update-config` (`taxCode`, tùy chọn `vaPrefix`) → gọi `POST /v1/create-va` → xác nhận OTP.
- **Cách xóa (Hủy liên kết):**
  - **Xóa tức thì** (`instant`): Gọi `POST /v1/delete-va`, không cần OTP.

---

## 7. TPBank (TPB) — Mã BIN `970423`

- **Đối tượng hỗ trợ:** Cá nhân, Hộ kinh doanh, Doanh nghiệp.
- **Cơ chế hoạt động:**
  - **Cá nhân / Hộ kinh doanh:** Nhận biến động trực tiếp trên **STK gốc** (`original_only`).
  - **Doanh nghiệp:** Hỗ trợ cả STK gốc và VA (`both`, mặc định `original_only`).
- **Cách thêm (Liên kết):**
  - Nhập `accountNumber`, `accountName`, `identity` (Cá nhân/HKD), `mobile`, `taxCode` (HKD/DN) → gọi `POST /v1/create-va`.
  - Hệ thống trả về **`deepLink`** để mở cổng xác thực trực tiếp trên ứng dụng **TPBank / TPBank Biz**. Sau khi xác nhận trên app, Tingee gửi Webhook `type: "bank-link"`.
- **Cách xóa (Hủy liên kết):**
  - **Cá nhân:** Xóa tức thì (`POST /v1/delete-va`).
  - **Hộ kinh doanh / Doanh nghiệp:** Xác thực hủy qua liên kết ứng dụng **TPBank Biz** (`app_authorize`).

---

## 8. OCB — Mã BIN `970448`

- **Đối tượng hỗ trợ:** Cá nhân, Hộ kinh doanh, Doanh nghiệp.
- **Cơ chế hoạt động:**
  - **Cá nhân:** Chỉ nhận qua **VA** (`va_only`), hỗ trợ QR động.
  - **Hộ kinh doanh / Doanh nghiệp:** Hỗ trợ cả STK gốc & VA (`both`, mặc định `original_only`); Doanh nghiệp hỗ trợ QR động.
- **Cách thêm (Liên kết):**
  - **Cá nhân:** `accountNumber`, `accountName`, `identity`, `mobile` → `POST /v1/create-va` → xác nhận OTP.
  - **Hộ kinh doanh / Doanh nghiệp:** Cấu hình trước qua `POST /v1/merchant/create-or-update-config` (`taxCode`, tùy chọn `vaPrefix`, `vaSuffix`, `merchantName`) → `POST /v1/create-va` → xác nhận OTP.
- **Cách xóa (Hủy liên kết):**
  - **Xóa qua OTP** (`otp`): Gọi `POST /v1/delete-va` → xác nhận OTP qua `POST /v1/confirm-delete-va`.

---

## 9. VIB — Mã BIN `970441`

- **Đối tượng hỗ trợ:** Cá nhân, Hộ kinh doanh, Doanh nghiệp.
- **Cơ chế hoạt động:**
  - Chỉ nhận biến động qua **VA** (`va_only`).
- **Điều kiện tiên quyết (Bắt buộc trước khi thêm):**
  - Chủ tài khoản phải mở ứng dụng **MyVIB** → đăng ký gói **iBusiness** → vào **VIB iBusiness** và bật **Đăng ký nhận thông báo biến động**. Nếu bỏ qua bước này, API sẽ trả mã lỗi `1015`.
- **Cách thêm (Liên kết):**
  - Nhập `accountNumber`, `accountName`, `identity`, `mobile` (HKD/DN thêm `taxCode`, DN tùy chọn `vaPrefix`, `vaSuffix`) → gọi `POST /v1/create-va` → xác nhận OTP (`POST /v1/confirm-va`).
- **Cách xóa (Hủy liên kết):**
  - **Xóa qua OTP** (`otp`): Gọi `POST /v1/delete-va` → xác nhận OTP qua `POST /v1/confirm-delete-va`.

---

## 10. Agribank — Mã BIN `970405`

- **Đối tượng hỗ trợ:** Cá nhân, Hộ kinh doanh, Doanh nghiệp.
- **Cơ chế hoạt động:**
  - Chỉ nhận biến động qua **VA** (`va_only`).
- **Cách thêm (Liên kết):**
  - Nhập `accountNumber`, `accountName`, `identity`, `mobile` (HKD/DN thêm `taxCode`) → gọi `POST /v1/create-va` → xác nhận OTP (`POST /v1/confirm-va`).
- **Cách xóa (Hủy liên kết):**
  - **Xóa tức thì** (`instant`): Gọi `POST /v1/delete-va`, không cần OTP.

---

## 11. Sacombank (STB) — Mã BIN `970403`

- **Đối tượng hỗ trợ:** **Chỉ hỗ trợ Cá nhân và Hộ kinh doanh** (chưa hỗ trợ Doanh nghiệp trên kênh này).
- **Cơ chế hoạt động:**
  - Chỉ nhận biến động qua **VA** (`va_only`).
- **Cách thêm (Liên kết):**
  - Nhập `accountNumber`, `accountName`, `identity`, `mobile` (HKD thêm `taxCode`) → gọi `POST /v1/create-va` → xác nhận OTP (`POST /v1/confirm-va`).
- **Cách xóa (Hủy liên kết):**
  - **Xóa qua OTP** (`otp`): Gọi `POST /v1/delete-va` → xác nhận OTP qua `POST /v1/confirm-delete-va`.

---

## 12. MSB — Mã BIN `970426`

- **Đối tượng hỗ trợ:** Cá nhân, Hộ kinh doanh, Doanh nghiệp.
- **Cơ chế hoạt động:**
  - Chỉ nhận biến động qua **VA** (`va_only`).
- **Điều kiện tiên quyết (Bắt buộc trước khi thêm):**
  - Khai báo sẵn số VA trên ứng dụng MSB và chuẩn bị bộ thông số đối tác MSB (`vaAccountNumber`, `msbMerchantId`, `msbTerminalId`, `msbAccessCode`, tùy chọn `msbReferralCode`). Nếu chưa khai báo VA trên app MSB sẽ gặp lỗi `1092`.
- **Cách thêm (Liên kết):**
  - Cấu hình bộ thông số đối tác → gọi `POST /v1/create-va` kèm `accountNumber`, `accountName`, `identity` (Cá nhân/HKD), `mobile`, `taxCode` (HKD/DN) và các tham số MSB → xác nhận OTP (`POST /v1/confirm-va`).
- **Cách xóa (Hủy liên kết):**
  - **Xóa tức thì** (`instant`): Gọi `POST /v1/delete-va`, không cần OTP.

---

## 13. PGBank (PGB) — Mã BIN `970430`

- **Đối tượng hỗ trợ:** Cá nhân, Hộ kinh doanh, Doanh nghiệp.
- **Cơ chế hoạt động:**
  - Nhận biến động trực tiếp trên **STK gốc** (`original_only`).
- **Cách thêm (Liên kết):**
  - Nhập `accountNumber`, `accountName`, `identity` (Cá nhân/HKD), `mobile`, `taxCode` (HKD/DN) → gọi `POST /v1/create-va` → xác nhận OTP (`POST /v1/confirm-va`).
- **Cách xóa (Hủy liên kết):**
  - **Xóa qua OTP** (`otp`): Gọi `POST /v1/delete-va` → xác nhận OTP qua `POST /v1/confirm-delete-va`.

---

## 14. Co-opBank (COB) — Mã BIN `970446`

- **Đối tượng hỗ trợ:** Cá nhân, Hộ kinh doanh, Doanh nghiệp.
- **Cơ chế hoạt động:**
  - Nhận biến động trực tiếp trên **STK gốc** (`original_only`).
- **Cách thêm (Liên kết):**
  - Nhập `accountNumber`, `accountName`, `identity`, `mobile` (HKD/DN thêm `taxCode`) → gọi `POST /v1/create-va` → xác nhận OTP (`POST /v1/confirm-va`).
- **Cách xóa (Hủy liên kết):**
  - **Xóa tức thì** (`instant`): Gọi `POST /v1/delete-va`, không cần OTP.

---

## 15. Shinhan Bank — Mã BIN `970424`

- **Đối tượng hỗ trợ:** **Chỉ hỗ trợ Doanh nghiệp** (`business-account`).
- **Cơ chế hoạt động:**
  - Chỉ nhận biến động qua **VA** (`va_only`).
- **Cách thêm (Liên kết):**
  - Bắt buộc gửi cấu hình doanh nghiệp qua `POST /v1/merchant/create-or-update-config` (`taxCode`, tùy chọn `vaPrefix`, `vaSuffix`, `merchantName`) và chờ duyệt khoảng 24 giờ → sau khi duyệt, gọi `POST /v1/create-va` → xác nhận OTP (`POST /v1/confirm-va`).
- **Cách xóa (Hủy liên kết):**
  - **Xóa tức thì** (`instant`): Gọi `POST /v1/delete-va`, không cần OTP.

---

## 16. HDBank (HDB) — Mã BIN `970437`

- **Đối tượng hỗ trợ:** **Chỉ hỗ trợ Doanh nghiệp** (`business-account`).
- **Cơ chế hoạt động:**
  - Chỉ nhận biến động qua **VA** (`va_only`), hỗ trợ **QR động** (`/v1/generate-dynamic-qr`).
- **Cách thêm (Liên kết):**
  - Gửi cấu hình doanh nghiệp trước qua `POST /v1/merchant/create-or-update-config` (`taxCode`, tùy chọn `vaPrefix`, `hdbMerchantId`, `hdbSecretKey`; không dùng `vaSuffix`) và chờ duyệt khoảng 24 giờ nếu chưa có Terminal ID → gọi `POST /v1/create-va` → xác nhận OTP (`POST /v1/confirm-va`).
- **Cách xóa (Hủy liên kết):**
  - **Xóa tức thì** (`instant`): Gọi `POST /v1/delete-va`, không cần OTP.
