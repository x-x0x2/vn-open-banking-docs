# 06. Bảng Mã Lỗi & Kiểm Tra Trước Khi Vận Hành

## 1. Bảng Mã Lỗi Chuẩn Tingee Open API

| Mã lỗi | Nhóm | Ý nghĩa & Nguyên nhân | Hướng xử lý khuyến nghị |
| :---: | :--- | :--- | :--- |
| `00` | Thành công | Yêu cầu được xử lý thành công | Tiếp tục luồng nghiệp vụ |
| `90` – `92` | Hệ thống | Lỗi cấu hình hoặc trạng thái dịch vụ | Kiểm tra trạng thái tài khoản đối tác trên Tingee Portal |
| `94` | Xác thực | Timestamp quá hạn hoặc sai định dạng | Đồng bộ NTP server và đảm bảo định dạng `yyyyMMddHHmmssSSS` (UTC+7) |
| `97` | Bảo mật | Chữ ký `x-signature` không hợp lệ | Kiểm tra lại `SECRET_TOKEN`, chuỗi `timestamp:minifiedJson` và Raw Body |
| `99` | Ngân hàng | Hệ thống ngân hàng phản hồi chậm | Thử lại sau vài giây với cơ chế backoff |
| `400` | Dữ liệu | Thiếu trường bắt buộc hoặc sai định dạng | Kiểm tra lại schema payload (`bankBin`, `mobile`, `identity`, `accountNumber`) |
| `402` | Tài khoản | Gói dịch vụ hết hạn hoặc vượt hạn mức | Kiểm tra trạng thái gói trên Tingee Portal |
| `500` | Hệ thống | Lỗi nội bộ phía ngân hàng / cổng kết nối | Ghi log `x-request-id` và thử lại sau |
| `1001` / `1131` | Giới hạn | Gửi yêu cầu quá nhanh (Rate Limit) | Giãn khoảng cách gọi API và áp dụng retry backoff |
| `1006` | Tài khoản | STK, tên chủ TK hoặc SĐT không khớp | Đối chiếu đúng tên không dấu và SĐT đăng ký ngân hàng |
| `1011` / `1022` / `1048` | Trùng lặp | Tài khoản hoặc số VA đã tồn tại | Kiểm tra danh sách VA qua `/v1/get-va-paging` |
| `1013` – `1016` / `1090` | Doanh nghiệp | Chưa thiết lập cấu hình doanh nghiệp | Hoàn tất cấu hình doanh nghiệp trước khi gọi `/v1/create-va` |
| `1065` / `1077` / `1080` | Phiên OTP | Mã OTP hoặc `confirmId` đã hết hạn | Khởi tạo lại phiên liên kết và nhập OTP mới |
| `1081` | Liên kết | STK ngân hàng đã gắn ở hồ sơ khác | Hủy liên kết cũ trước khi tạo mới |
| `1084` | Định dạng VA | Số VA chứa chuỗi không hợp lệ (ví dụ `QRD`) | Đổi hậu tố / tiền tố VA khác |
| `1106` / `1107` | Tra cứu | Khoảng thời gian tra cứu vượt quá 10 ngày | Chia nhỏ khoảng `startTime` – `endTime` mỗi đợt tối đa 10 ngày |
| `1128` | Giới hạn | Vượt quá 5 lần tắt nhận biến động trong tháng | Chờ chu kỳ tháng mới hoặc liên hệ hỗ trợ Tingee |

---

## 2. Nguyên Tắc Bảo Mật Khi Tích Hợp

1. **Che dữ liệu nhạy cảm trong Log (Log Redaction):**
   Không ghi nguyên văn các trường sau ra file log ứng dụng: `identity`, `cccd`, `otpNumber`, `secretToken`, `x-signature`, `password`.
2. **Xác thực chữ ký bắt buộc 100% ở Webhook:**
   Không bao giờ tin tưởng dữ liệu Webhook chỉ dựa vào địa chỉ IP nguồn; bắt buộc xác minh `HMAC-SHA512` trên Raw Body bằng so sánh hằng thời gian.
3. **Chống tấn công Replay Attack:**
   Từ chối Webhook có `x-request-timestamp` lệch quá 5 phút so với thời gian hiện tại (UTC+7), kết hợp `UNIQUE INDEX` trên `transactionCode`.
4. **Phân tách môi trường & Xoay vòng khóa (Secret Rotation):**
   Không dùng chung khóa UAT và Production; hỗ trợ kiểm tra song song khóa cũ/khóa mới trong thời gian chuyển đổi khóa bí mật.

---

## 3. Danh Sách Kiểm Tra Trước Khi Vận Hành

- [ ] Đã kích hoạt tài khoản Tingee (tận dụng ưu đãi **miễn phí 1 năm** cho tài khoản đăng ký lần đầu) và chuyển cấu hình sang `https://open-api.tingee.vn`.
- [ ] Endpoint Webhook chạy `HTTPS` với chứng chỉ SSL hợp lệ và đã vượt qua bước `url-validation` (`HMAC-SHA256`).
- [ ] Đã kiểm thử thực tế giao dịch chuyển khoản thật `2.000 VND` – `10.000 VND` vào số VA và xác nhận Webhook về trong dưới 5 giây.
- [ ] Đã kiểm thử gửi lặp lại cùng một payload Webhook 2 lần liên tiếp và xác nhận đơn hàng chỉ được gạch nợ duy nhất 1 lần.
- [ ] Đã bật Cron đồng bộ bù `/v1/transaction/get-paging` định kỳ và hệ thống cảnh báo khi Webhook trả mã lỗi `4xx`/`5xx`.
- [ ] Khóa bí mật được nạp từ biến môi trường và tách riêng hoàn toàn giữa UAT và Production.
