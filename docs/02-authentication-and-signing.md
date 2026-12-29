# 02. Xác Thực & Thuật Toán Ký Số Request

Mọi yêu cầu gửi tới **Tingee Open API** đều phải đính kèm đầy đủ Header định danh và chữ ký điện tử `HMAC-SHA512`. Hệ thống Tingee sẽ từ chối yêu cầu với mã lỗi `97` hoặc `94` nếu chữ ký không khớp hoặc thời gian chênh lệch quá ngưỡng cho phép.

---

## 1. Danh Sách HTTP Headers Bắt Buộc

| Header | Bắt buộc | Mô tả |
| :--- | :---: | :--- |
| `Accept` | Có | `application/json` |
| `Content-Type` | Có | `application/json` |
| `x-client-id` | Có | `Client ID` được cấp từ Tingee |
| `x-request-timestamp` | Có | Thời điểm gửi yêu cầu theo múi giờ **UTC+7**, định dạng `yyyyMMddHHmmssSSS` (17 chữ số) |
| `x-signature` | Có | Chuỗi chữ ký `HMAC-SHA512` định dạng chữ thường (`lowercase hex`) |
| `x-request-id` | Khuyến nghị | Mã UUID v4 duy nhất cho từng lần gọi để phục vụ truy vết log |

---

## 2. Quy Tắc Chuẩn Hóa Dữ Liệu Trước Khi Ký

### Bước 1: Tạo `x-request-timestamp`
- Bắt buộc dùng múi giờ `Asia/Ho_Chi_Minh` (`UTC+7`).
- Định dạng chính xác: `YYYYMMDDHHmmssSSS` (Năm 4 số, Tháng 2 số, Ngày 2 số, Giờ 24h 2 số, Phút 2 số, Giây 2 số, Mili-giây 3 số).
- Ví dụ hợp lệ: `20261229153045123`.

### Bước 2: Chuẩn Hóa Body (`body_str`)
- Đối với request `POST` / `PUT` có dữ liệu JSON:
  - Serialize JSON ở dạng **minified** (không xuống dòng, không khoảng trắng thừa).
  - Không thoát ký tự `/` và giữ nguyên Unicode (`JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE`).
  - **Quan trọng:** Chuỗi `body_str` dùng để ký **phải giống hệt từng byte** với Raw Body gửi đi trong HTTP Request.
- Đối với request `GET`, `DELETE` hoặc `POST` không có body (hoặc body rỗng):
  - Sử dụng chính xác chuỗi `{}`.

### Bước 3: Ghép Chuỗi Ký Và Tạo `HMAC-SHA512`
```text
raw_string = x-request-timestamp + ":" + body_str
x-signature = lowercase(HMAC_SHA512(raw_string, SECRET_TOKEN))
```

---

## 3. Ví Dụ Tính Chữ Ký Trên 4 Ngôn Ngữ (Python · Go · JavaScript · PHP)

Giả sử:
- `x-request-timestamp`: `20261229153045123`
- `body_str`: `{"merchantId":100001,"skipCount":0,"maxResultCount":100}`
- `SECRET_TOKEN`: `YOUR_SECRET_TOKEN`

### Python
```python
import datetime
import hashlib
import hmac
import json

tz = datetime.timezone(datetime.timedelta(hours=7))
now = datetime.datetime.now(tz)
timestamp = now.strftime('%Y%m%d%H%M%S') + f'{now.microsecond // 1000:03d}'
body_str = json.dumps(payload, separators=(',', ':'), ensure_ascii=False) if payload else '{}'
signature = hmac.new(
    secret_token.encode('utf-8'),
    f'{timestamp}:{body_str}'.encode('utf-8'),
    hashlib.sha512
).hexdigest().lower()
```

### Go
```go
package main

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

func signTingee(payload any, secretToken string) (string, string, string, error) {
	loc := time.FixedZone("UTC+7", 7*3600)
	now := time.Now().In(loc)
	timestamp := fmt.Sprintf("%s%03d", now.Format("20060102150405"), now.Nanosecond()/1e6)

	bodyStr := "{}"
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			return "", "", "", err
		}
		if string(raw) != "null" && string(raw) != "{}" {
			bodyStr = string(raw)
		}
	}

	mac := hmac.New(sha512.New, []byte(secretToken))
	mac.Write([]byte(timestamp + ":" + bodyStr))
	signature := hex.EncodeToString(mac.Sum(nil))
	return timestamp, signature, bodyStr, nil
}
```

### JavaScript (Node.js)
```javascript
const crypto = require('crypto');

function getUtc7Timestamp() {
  const now = new Date(Date.now() + 7 * 60 * 60 * 1000);
  const pad = (n, len = 2) => String(n).padStart(len, '0');
  return (
    now.getUTCFullYear() +
    pad(now.getUTCMonth() + 1) +
    pad(now.getUTCDate()) +
    pad(now.getUTCHours()) +
    pad(now.getUTCMinutes()) +
    pad(now.getUTCSeconds()) +
    pad(now.getUTCMilliseconds(), 3)
  );
}

const timestamp = getUtc7Timestamp();
const bodyStr = payload && Object.keys(payload).length > 0 ? JSON.stringify(payload) : '{}';
const signature = crypto
  .createHmac('sha512', secretToken)
  .update(`${timestamp}:${bodyStr}`)
  .digest('hex')
  .toLowerCase();
```

### PHP
```php
$tz = new \DateTimeZone('Asia/Ho_Chi_Minh');
$timestamp = (new \DateTimeImmutable('now', $tz))->format('YmdHisv');
$bodyStr = empty($payload) ? '{}' : json_encode($payload, JSON_UNESCAPED_SLASHES | JSON_UNESCAPED_UNICODE);
$signature = strtolower(hash_hmac('sha512', $timestamp . ':' . $bodyStr, $secretToken));
```

---

## 4. Các Lỗi Thường Gặp Khi Ký Số

| Triệu chứng | Nguyên nhân phổ biến | Cách khắc phục |
| :--- | :--- | :--- |
| Lỗi `97` (Invalid signature) | Serialize JSON hai lần khác nhau (1 lần để ký, 1 lần do thư viện HTTP tự encode) | Luôn gửi trực tiếp chuỗi `body_str` đã ký làm Raw Body |
| Lỗi `97` với request `GET` / `DELETE` | Dùng chuỗi rỗng `""` thay vì `"{}"` khi ký | Bắt buộc dùng `"{}"` khi không có body |
| Lỗi `97` trên ký tự tiếng Việt | JSON encoder tự chuyển tiếng Việt thành `\uXXXX` khác với body gửi đi | Dùng `ensure_ascii=False` (Python), `JSON_UNESCAPED_UNICODE` (PHP) hoặc tắt `SetEscapeHTML(false)` (Go) |
| Lỗi `94` / timeout chữ ký | Đồng hồ máy chủ bị lệch hoặc dùng UTC thay vì UTC+7 | Bật đồng bộ NTP trên server và ép múi giờ `Asia/Ho_Chi_Minh` |
