# 09. Mẫu Prompt Tích Hợp Cho AI Coding Agent

Tài liệu cung cấp 4 mẫu prompt kỹ thuật tương ứng với **Claude**, **ChatGPT / OpenAI Codex**, **Cursor** và **Google Antigravity** để tự động triển khai luồng thu hộ qua **Tingee Open API** (16 ngân hàng) và/hoặc **TinoPay BIDV Open API** vào mã nguồn sẵn có.

Khi sử dụng, đặt thư mục tài liệu này trong workspace của dự án (hoặc đính kèm các tệp liên quan), chọn mẫu prompt tương ứng với công cụ đang dùng và điều chỉnh mục `provider` (`tingee`, `tino-bidv`, hoặc `both`) nếu chỉ tích hợp một cổng duy nhất.

---

## 1. Claude (`Claude Code` / `Claude Desktop`)

```text
<role>
Bạn là kỹ sư tích hợp hệ thống thanh toán. Hãy khảo sát mã nguồn dự án hiện tại và triển khai luồng thu hộ chuyển khoản tự động theo đúng đặc tả trong bộ tài liệu đính kèm, kèm kiểm thử tự động.
</role>

<integration_scope>
- Cổng tích hợp (provider): both (có thể đổi thành tingee hoặc tino-bidv tùy nhu cầu dự án)
- Đối tượng tài khoản hỗ trợ: Cá nhân, Hộ kinh doanh và Doanh nghiệp
</integration_scope>

<reference_files>
Hãy đọc các tài liệu và mã nguồn mẫu sau trước khi thiết kế và viết mã:
1. Cấu hình biến môi trường: .env.example
2. Tingee Open API (16 ngân hàng):
   - docs/01-onboarding-and-environments.md đến docs/07-bank-by-bank-guide.md
   - Mã mẫu theo ngôn ngữ dự án tại examples/{python,go,nodejs,php}
3. TinoPay — BIDV Open API:
   - docs/08-tino-bidv-openapi.md
   - Mã mẫu theo ngôn ngữ dự án tại examples/tino-bidv/{python,go,nodejs,php}
</reference_files>

<technical_requirements>
1. Quy tắc chung cho toàn bộ cổng thanh toán:
   - Ràng buộc khóa duy nhất (UNIQUE) ở tầng cơ sở dữ liệu cho mã giao dịch để chống cộng tiền lặp khi nhận lại Webhook hoặc chạy đồng bộ định kỳ.
   - Cập nhật trạng thái đơn hàng / số dư bên trong Database Transaction có khóa bản ghi (FOR UPDATE).
   - Loại bỏ các trường nhạy cảm (identity, otp, secret token, webhook token, x-signature) khỏi nhật ký hệ thống (application logs).

2. Đặc tả khi tích hợp Tingee Open API (v1):
   - Base URL: https://open-api.tingee.vn (prod) và https://uat-open-api.tingee.vn (uat).
   - Chỉ sử dụng các endpoint thu hộ trong phạm vi gói miễn phí năm đầu (/v1/shop/*, /v1/create-va, /v1/confirm-va, /v1/delete-va, /v1/confirm-delete-va, /v1/get-va-paging, /v1/transaction/get-paging). Không gọi /v1/deep-link, /v1/payment-gateway, /v1/e-invoice, /v1/direct-debit, /v1/direct-link.
   - Header x-request-timestamp định dạng yyyyMMddHHmmssSSS (17 chữ số) theo múi giờ UTC+7 (Asia/Ho_Chi_Minh).
   - Header x-signature là chuỗi hex chữ thường của HMAC-SHA512(timestamp + ":" + minifiedJsonBody, TINGEE_SECRET_TOKEN), dùng "{}" khi body rỗng.
   - Ở route Webhook: bỏ kiểm tra CSRF, đọc nguyên bản Raw HTTP Body trước khi giải mã JSON để kiểm tra chữ ký HMAC-SHA512 bằng phép so sánh hằng thời gian và kiểm tra độ lệch timestamp trong vòng 5 phút; xử lý sự kiện eventType == "url-validation" bằng HMAC-SHA256(plainToken, TINGEE_WEBHOOK_SECRET || TINGEE_SECRET_TOKEN); phản hồi HTTP 200 {"code":"00","message":"Success"}.
   - Rẽ nhánh phản hồi /v1/create-va theo thứ tự: (a) deepLink / app_deeplink / qrCode, (b) confirmId (nhập OTP qua /v1/confirm-va), (c) kích hoạt trực tiếp khi có vaAccountNumber.
   - Tác vụ đồng bộ định kỳ gọi /v1/transaction/get-paging với khung thời gian mỗi lần không vượt quá 10 ngày.

3. Đặc tả khi tích hợp TinoPay — BIDV Open API:
   - Base URL: https://api.tino.vn/service/{TINO_SERVICE_ID}/tinopay/... (hoặc qua /v1 với token tinopat_ / tinoat_), xác thực bằng header Authorization: Bearer <TINO_API_TOKEN>, timeout HTTP client >= 100 giây cho lệnh đọc/ghi thường.
   - Không tự động retry các lệnh gửi OTP hoặc tạo API token (/bank-links/bidv-personal, /confirm, /resend-otp, tạo VA cá nhân, /api-tokens).
   - Hỗ trợ luồng liên kết BIDV cá nhân 2 bước OTP (HTTP 202 trả confirm_id -> confirm trả HTTP 200 kèm VA đầu tiên) và tạo VietQR (BIN 970418) bắt buộc dùng số virtual_account.account_number (vì BIDV cá nhân chỉ báo giao dịch tiền vào qua số VA tạo trên TinoPay).
   - Ở route Webhook TinoPay: đọc token từ header Authorization (bỏ tiền tố "Apikey ") hoặc fallback header ALLPAY-TOKEN, đối chiếu hằng thời gian với TINOPAY_WEBHOOK_TOKEN (sai trả HTTP 401), kiểm tra transferType == "in", chống trùng theo transaction_id và trả HTTP 200.
   - Tác vụ đồng bộ bù gọi GET /service/{id}/tinopay/transactions?type=in&webhook_status=failed (và webhook_status=none khi khôi phục dịch vụ).
</technical_requirements>

<workflow>
1. Khảo sát ngôn ngữ, framework, ORM, cấu trúc bảng đơn hàng và middleware của dự án.
2. Tạo migration, lớp Client, dịch vụ quản lý VA + tạo VietQR, controller nhận Webhook, và tiến trình đồng bộ bù theo kiến trúc sẵn có của dự án.
3. Viết bộ kiểm thử tự động cho chữ ký/token, url-validation, xử lý giao dịch hợp lệ, từ chối chữ ký/token sai (HTTP 401) và chống cộng tiền trùng khi gửi lặp cùng một giao dịch.
4. Chạy toàn bộ bài kiểm thử để xác nhận không có lỗi cú pháp hay logic, sau đó liệt kê các tệp đã cập nhật và đường dẫn Webhook cần khai báo.
</workflow>
```

---

## 2. ChatGPT / OpenAI Codex

```text
Hãy đóng vai trò kỹ sư backend phụ trách tích hợp thanh toán và triển khai hệ thống thu hộ chuyển khoản tự động qua Tingee Open API (v1) và/hoặc TinoPay — BIDV Open API vào dự án của tôi.

QUY TẮC LÀM VIỆC:
- Nếu đang chạy trong môi trường có quyền truy cập thư mục mã nguồn (Codex CLI / Agent): hãy đọc trực tiếp các tệp trong docs/, examples/, .env.example và khảo sát mã nguồn dự án để thực hiện ngay.
- Nếu đang chạy trên cửa sổ chat chưa gắn mã nguồn: hãy hỏi tối đa 3 thông tin ngắn gọn (1. Ngôn ngữ/Framework và hệ quản trị CSDL; 2. Chọn tích hợp Tingee Open API, TinoPay BIDV Open API, hay cả hai; 3. Quy ước mã đơn hàng trong nội dung chuyển khoản), sau đó xuất mã nguồn đầy đủ của từng tệp, không viết tắt bằng dấu ba chấm.

YÊU CẦU KỸ THUẬT BẮT BUỘC:
1. Tingee Open API (v1 — 16 ngân hàng):
   - Môi trường: https://open-api.tingee.vn (prod) | https://uat-open-api.tingee.vn (uat).
   - Chỉ gọi nhóm endpoint thu hộ (/v1/shop/create-or-update, /v1/shop/get-paging, /v1/create-va, /v1/confirm-va, /v1/delete-va, /v1/confirm-delete-va, /v1/get-va-paging, /v1/transaction/get-paging). Không gọi /v1/deep-link, /v1/payment-gateway, /v1/e-invoice, /v1/direct-debit, /v1/direct-link.
   - Ký request: x-request-timestamp là 17 chữ số yyyyMMddHHmmssSSS theo múi giờ UTC+7; x-signature là hex chữ thường của HMAC-SHA512(timestamp + ":" + minifiedJsonBody, TINGEE_SECRET_TOKEN), dùng "{}" nếu body trống.
   - Webhook Tingee: xử lý eventType === "url-validation" trả {"plainToken", "encryptedToken": HMAC_SHA256_HEX(plainToken, TINGEE_WEBHOOK_SECRET || TINGEE_SECRET_TOKEN)}; sự kiện giao dịch phải xác thực HMAC-SHA512 trên Raw HTTP Body gốc bằng phép so sánh hằng thời gian, kiểm tra độ trễ timestamp <= 300 giây, chống trùng theo (bank_bin, transaction_code) và trả HTTP 200 {"code":"00","message":"Success"}.
   - Hỗ trợ đủ 3 nhánh tạo VA (deepLink/qrCode xác nhận trên App, confirmId xác nhận OTP, và kích hoạt ngay) cho cả personal-account, business-household-account và business-account.

2. TinoPay — BIDV Open API:
   - Endpoint: https://api.tino.vn/service/{TINO_SERVICE_ID}/tinopay/... với header Authorization: Bearer <TINO_API_TOKEN> và Content-Type: application/json.
   - Đặt timeout HTTP >= 100 giây cho truy vấn thông thường; không tự động retry các request phát sinh OTP (/bank-links/bidv-personal, /confirm, /resend-otp, tạo VA cá nhân) hoặc tạo API token.
   - Hỗ trợ liên kết BIDV cá nhân 2 bước OTP (HTTP 202 -> /confirm trả HTTP 200), tạo VA và sinh mã VietQR (BIN 970418) theo số virtual_account.account_number.
   - Webhook TinoPay: đọc token từ header Authorization ("Apikey <token>") và fallback sang header ALLPAY-TOKEN, so sánh hằng thời gian với TINOPAY_WEBHOOK_TOKEN (sai trả HTTP 401), lọc transferType === "in", chống trùng theo transaction_id trong Database Transaction, trả HTTP 200.
   - Đối soát bù định kỳ qua GET /service/{id}/tinopay/transactions?type=in&webhook_status=failed.

3. Vệ sinh log & Kiểm thử:
   - Không ghi nguyên văn CCCD/identity, mã OTP, khóa bí mật và chữ ký vào file log.
   - Cung cấp kèm bài test tự động và các lệnh curl kiểm thử thực tế cho cả luồng xác thực hợp lệ, sai chữ ký/token (HTTP 401) và gửi lặp giao dịch trùng.
```

---

## 3. Cursor

```text
Hãy đọc các tài liệu đặc tả và mã nguồn mẫu trong workspace để tích hợp luồng thu hộ chuyển khoản tự động vào dự án hiện tại:
@README.md
@.env.example
@docs/01-onboarding-and-environments.md
@docs/02-authentication-and-signing.md
@docs/03-virtual-account-collection.md
@docs/04-webhook-integration.md
@docs/05-transactions-and-qr.md
@docs/06-error-codes-and-security.md
@docs/07-bank-by-bank-guide.md
@docs/08-tino-bidv-openapi.md
@examples/

Yêu cầu thực thi:
1. Nhận diện ngôn ngữ, framework, ORM và luồng thanh toán đơn hàng hiện có của dự án; đối chiếu trực tiếp thuật toán ký và xác thực trong @examples/ của ngôn ngữ tương ứng.
2. Cập nhật .env.example với các biến cấu hình cho cổng thanh toán sử dụng trong dự án (Tingee Open API và/hoặc TinoPay BIDV Open API).
3. Với Tingee Open API:
   - Sinh x-request-timestamp chuẩn UTC+7 (yyyyMMddHHmmssSSS) và x-signature = hex chữ thường HMAC-SHA512(timestamp + ":" + minifiedJson, TINGEE_SECRET_TOKEN).
   - Chỉ gọi các endpoint thu hộ (/v1/shop/*, /v1/create-va, /v1/confirm-va, /v1/delete-va, /v1/confirm-delete-va, /v1/get-va-paging, /v1/transaction/get-paging, khung tra cứu <= 10 ngày); không gọi các route ngoài phạm vi thu hộ (/v1/deep-link, /v1/payment-gateway, /v1/e-invoice, /v1/direct-debit, /v1/direct-link).
   - Route Webhook loại trừ CSRF, giữ nguyên Raw Body bytes để xác minh HMAC-SHA512 hằng thời gian, xử lý url-validation bằng HMAC-SHA256 và trả HTTP 200 {"code":"00","message":"Success"}.
4. Với TinoPay — BIDV Open API:
   - Gọi https://api.tino.vn/service/{TINO_SERVICE_ID}/tinopay/... bằng Authorization: Bearer <TINO_API_TOKEN>, timeout >= 100s cho truy vấn thường và không auto-retry các endpoint gửi OTP; rẽ nhánh lỗi theo mã error[0].
   - Hỗ trợ liên kết BIDV cá nhân 2 bước OTP, quản lý VA và sinh mã VietQR (BIN 970418) theo số virtual_account.account_number.
   - Route Webhook đọc header Authorization ("Apikey <token>") kèm fallback ALLPAY-TOKEN, so sánh hằng thời gian với TINOPAY_WEBHOOK_TOKEN, kiểm tra transferType == "in" và trả HTTP 200.
5. Thiết lập bảng lưu giao dịch có UNIQUE index chống cộng tiền trùng, khóa bản ghi đơn hàng trong Transaction khi gạch nợ, tạo tiến trình đồng bộ bù định kỳ và ẩn toàn bộ trường nhạy cảm (identity, otp, token, chữ ký) khi ghi log.
6. Viết Unit/Feature Test và chạy kiểm tra cú pháp, linter, test trực tiếp trong terminal cho tới khi toàn bộ bài test đều đạt.
```

---

## 4. Google Antigravity

```text
Hãy tích hợp luồng thu hộ chuyển khoản tự động dựa trên bộ tài liệu trong workspace vào dự án hiện tại và chạy kiểm chứng thực tế trước khi hoàn tất.

Bước 1 — Khảo sát mã nguồn và tài liệu (đọc song song):
- Kiểm tra cấu trúc dự án hiện tại (ngôn ngữ, framework, database/ORM, bảng đơn hàng, cấu hình route/middleware).
- Đọc song song .env.example, docs/01-onboarding-and-environments.md đến docs/08-tino-bidv-openapi.md và thư mục mã mẫu tương ứng trong examples/ (bao gồm cả examples/tino-bidv/).

Bước 2 — Triển khai kỹ thuật:
1. Lớp Client & Quản lý tài khoản định danh (VA):
   - Tingee Open API: ký số chuẩn UTC+7 (yyyyMMddHHmmssSSS) với HMAC-SHA512 hex chữ thường trên chuỗi timestamp + ":" + minifiedJsonBody (dùng "{}" khi body rỗng); chỉ gọi nhóm endpoint thu hộ (/v1/shop/*, /v1/create-va, /v1/confirm-va, /v1/delete-va, /v1/confirm-delete-va, /v1/get-va-paging, /v1/transaction/get-paging); xử lý đúng thứ tự phản hồi /v1/create-va (deepLink/qrCode -> confirmId -> vaAccountNumber).
   - TinoPay BIDV Open API: gọi https://api.tino.vn/service/{TINO_SERVICE_ID}/tinopay/... với Bearer token, timeout >= 100s cho truy vấn thường, không tự động retry các bước gửi OTP, rẽ nhánh mã lỗi theo error[0], và luôn dùng số virtual_account.account_number khi tạo mã VietQR BIDV (BIN 970418).
2. Endpoint nhận Webhook & Xử lý chống trùng:
   - Tắt kiểm tra CSRF trên các đường dẫn nhận Webhook và đảm bảo giữ nguyên Raw HTTP Body đối với Webhook Tingee.
   - Tingee Webhook: phản hồi url-validation bằng HMAC-SHA256(plainToken, TINGEE_WEBHOOK_SECRET || TINGEE_SECRET_TOKEN); xác minh sự kiện giao dịch bằng HMAC-SHA512 hằng thời gian và giới hạn lệch timestamp <= 5 phút; trả HTTP 200 {"code":"00","message":"Success"}.
   - TinoPay Webhook: xác minh token từ header Authorization ("Apikey <token>") hoặc fallback ALLPAY-TOKEN bằng phép so sánh hằng thời gian (sai trả HTTP 401); chỉ gạch nợ khi transferType == "in"; trả HTTP 200.
   - Tạo migration bảng giao dịch có UNIQUE index trên mã giao dịch, khóa dòng đơn hàng (FOR UPDATE) bên trong Database Transaction trước khi cập nhật trạng thái thanh toán.
3. Tiến trình đối soát bù & Bảo mật nhật ký:
   - Tạo job/cron định kỳ gọi /v1/transaction/get-paging (khung <= 10 ngày cho Tingee) và GET /service/{id}/tinopay/transactions?type=in&webhook_status=failed (cho TinoPay), đưa dữ liệu qua cùng bộ xử lý chống trùng.
   - Che các trường identity, otp, secretToken, webhookToken, x-signature khi ghi log.

Bước 3 — Kiểm chứng (Verification):
- Chạy kiểm tra cú pháp / typecheck / build của dự án.
- Viết và thực thi bài test tự động kiểm tra đủ các kịch bản: khớp chữ ký HMAC-SHA512 với mã mẫu, phản hồi url-validation HMAC-SHA256, xác thực header Apikey / ALLPAY-TOKEN của TinoPay, từ chối chữ ký hoặc token sai với HTTP 401, và đảm bảo gửi lặp cùng một giao dịch 2 lần liên tiếp chỉ gạch nợ đơn hàng đúng 1 lần.
- Tóm tắt danh sách tệp đã tạo/chỉnh sửa, các biến môi trường cần khai báo và đường dẫn URL Webhook.
```
