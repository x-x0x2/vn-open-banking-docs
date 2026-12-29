# 05. Tra Cứu Giao Dịch, VietQR & Đối Soát Tự Động

## 1. Tra Cứu Lịch Sử Giao Dịch Phân Trang

API tra cứu lịch sử dùng để đồng bộ bù (fallback khi Webhook bị gián đoạn) và đối soát cuối ngày.

- **Endpoint:** `POST /v1/transaction/get-paging`
- **Giới hạn khoảng thời gian:** Mỗi lần truy vấn tối đa **10 ngày** (vượt quá sẽ trả mã lỗi `1106`).

### Payload Yêu Cầu
```json
{
  "merchantId": 100001,
  "startTime": "2026-12-29T00:00:00+07:00",
  "endTime": "2026-12-29T23:59:59+07:00",
  "bankBin": "970422",
  "vaAccountNumber": "VA0000000000",
  "skipCount": 0,
  "maxResultCount": 100
}
```

### Phản Hồi Mẫu
```json
{
  "code": "00",
  "message": "Success",
  "data": {
    "totalCount": 2,
    "items": [
      {
        "transactionCode": "FT26363000123456",
        "amount": 250000,
        "content": "THANH TOAN DH10248",
        "bankBin": "970422",
        "vaAccountNumber": "VA0000000000",
        "transactionDate": "2026-12-29T15:32:10+07:00",
        "type": "IN"
      }
    ]
  }
}
```

---

## 2. Triển Khai Mã QR Thu Hộ (VietQR Tĩnh & QR Động)

### A. VietQR Chuẩn EMVCo (Tĩnh / Tự Sinh Theo Số VA — Khuyến Nghị)
Khi đã có số tài khoản định danh `vaAccountNumber` và `bankBin`, hệ thống của bạn có thể tự sinh mã VietQR chuẩn NAPAS ngay trên Backend hoặc Frontend cho từng đơn hàng bằng cách nhúng:
- Mã ngân hàng (`bankBin`, ví dụ `970422`)
- Số tài khoản nhận (`vaAccountNumber`, ví dụ `VA0000000000`)
- Số tiền chính xác (`amount`)
- Nội dung chuyển khoản chứa mã đơn hàng duy nhất (ví dụ `DH10248`)

**Ưu điểm:** Không tốn thêm lượt gọi API tạo QR, độ trễ bằng 0, hiển thị tức thì kể cả khi lưu lượng truy cập tăng đột biến.

### B. Tạo QR Động Qua Tingee API (Tùy Chọn)
Đối với một số ngân hàng hỗ trợ QR động (như MBBank, BIDV Doanh nghiệp):
- **Endpoint:** `POST /v1/generate-dynamic-qr`
- **Payload mẫu:**
  ```json
  {
    "merchantId": 100001,
    "bankBin": "970422",
    "vaAccountNumber": "VA0000000000",
    "amount": 250000,
    "content": "DH10248",
    "expiredTime": 900
  }
  ```

---

## 3. Quy Trình Đối Soát & Gạch Nợ Tự Động

1. **Quy ước mã đơn hàng không nhập nhằng:**
   - Sử dụng tiền tố cố định kết hợp mã số hoặc ký tự in hoa không dấu, không chứa ký tự đặc biệt (ví dụ: `DH10248`, `INV90421`).
   - Tránh đặt mã quá ngắn dễ trùng với chuỗi kỹ thuật do ngân hàng tự chèn (`FT`, `GD`, `TRACE`, `MBVCB`).
2. **Xác thực 3 điều kiện khi gạch nợ tự động:**
   - Đúng `vaAccountNumber` (hoặc `accountNumber` đã cấu hình nhận) và đúng `bankBin`.
   - Loại giao dịch là tiền vào (`IN`) và `amount >= order.expected_amount` (hoặc khớp chính xác theo quy định của hệ thống).
   - Mã giao dịch `transactionCode` chưa từng được xử lý trước đó.
3. **Xử lý trường hợp lệch số tiền / sai nội dung:**
   - Ghi nhận giao dịch vào bảng `unmatched_transactions` (trạng thái `pending_review`) và gửi cảnh báo cho bộ phận vận hành kiểm tra thủ công, tránh bỏ sót dữ liệu.
