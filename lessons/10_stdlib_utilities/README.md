# Chặng 10 — Tiện ích thư viện chuẩn (Stdlib Utilities)

**Vì sao chặng này quan trọng?** Thời gian, số ngẫu nhiên, parse số, URL, hash, base64 xuất hiện
trong **mọi** service: log có timestamp, token đăng nhập, chữ ký webhook, query string, cấu hình,
cache key... Đây cũng là nơi tập trung nhiều bug "âm thầm" nhất: nhầm múi giờ, nhầm giây với
mili giây, layout `2006-02-01`, token tạo bằng `math/rand`, so sánh chữ ký bằng `==`. Nắm chắc
chặng này giúp code của bạn **đúng và an toàn** ngay từ đầu.

## Mục tiêu

Sau chặng này bạn có thể:

- Thao tác `time.Time`/`time.Duration`, múi giờ, so sánh đúng cách (`Equal`, không `==`).
- Chuyển đổi Unix timestamp các đơn vị; format/parse thời gian bằng layout tham chiếu `2006-01-02 15:04:05`.
- Sinh số ngẫu nhiên với `math/rand/v2` (có/không seed) và biết khi nào **bắt buộc** dùng `crypto/rand`.
- Parse số với `strconv` và xử lý lỗi chi tiết.
- Phân tích, xây dựng, escape URL với `net/url`.
- Tính SHA-256, ký/xác thực HMAC, so sánh constant-time; encode base64/hex.

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [time](01_time/) | Now, Date, thành phần, Before/After/Equal/Compare, Sub/Add/AddDate, Duration, Location, monotonic | [gobyexample](https://gobyexample.com/time) |
| 02 | [epoch](02_epoch/) | Unix/UnixMilli/UnixMicro/UnixNano, time.Unix*, bẫy đơn vị, giới hạn | [gobyexample](https://gobyexample.com/epoch) |
| 03 | [time_formatting_parsing](03_time_formatting_parsing/) | layout `1 2 3 4 5 6 7`, RFC3339/DateTime/DateOnly, Parse vs ParseInLocation | [gobyexample](https://gobyexample.com/time-formatting-parsing) |
| 04 | [random_numbers](04_random_numbers/) | math/rand/v2 IntN/N/Perm/Shuffle, PCG/ChaCha8 seed, crypto/rand Read/Text/Int | [gobyexample](https://gobyexample.com/random-numbers) |
| 05 | [number_parsing](05_number_parsing/) | ParseInt/ParseUint/ParseFloat/Atoi/ParseBool, base & bitSize, NumError, Format*/Append* | [gobyexample](https://gobyexample.com/number-parsing) |
| 06 | [url_parsing](06_url_parsing/) | url.Parse, User/Host/Port, url.Values, Encode, QueryEscape vs PathEscape, JoinPath, Redacted | [gobyexample](https://gobyexample.com/url-parsing) |
| 07 | [sha256_hashes](07_sha256_hashes/) | sha256.New/Sum256, io.Copy streaming, HMAC, hmac.Equal, subtle.ConstantTimeCompare | [gobyexample](https://gobyexample.com/sha256-hashes) |
| 08 | [base64_encoding](08_base64_encoding/) | Std/URL/Raw encoding, padding, NewEncoder, AppendEncode, hex, hex.Dump | [gobyexample](https://gobyexample.com/base64-encoding) |

## Tóm tắt lý thuyết

### time

```go
now := time.Now()
t := time.Date(2026, time.December, 19, 9, 0, 0, 0, time.UTC)
d := now.Sub(t)                    // time.Duration
t.Add(90 * time.Minute); t.AddDate(0, 1, 0)
t.Before(u); t.After(u); t.Equal(u); t.Compare(u)  // KHÔNG dùng ==
elapsed := time.Since(start)       // dùng monotonic clock
loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh"); t.In(loc)
time.Duration(n) * time.Second     // n là int → phải ép kiểu
```

### Epoch

```go
t.Unix(); t.UnixMilli(); t.UnixMicro(); t.UnixNano()
time.Unix(sec, nsec); time.UnixMilli(ms); time.UnixMicro(us)
```

### Format / Parse — mẹo nhớ **1 2 3 4 5 6 7**

```
Mon Jan 2 15:04:05 MST 2006     ← thời điểm tham chiếu
01/02 03:04:05PM '06 -0700       ← tháng=1 ngày=2 giờ=3(15) phút=4 giây=5 năm=6 múi=-7
```

```go
t.Format("2006-01-02 15:04:05")      // = time.DateTime
t.Format("02/01/2006")               // dd/mm/yyyy
time.Parse(time.RFC3339, s)          // không có offset → UTC
time.ParseInLocation(time.DateTime, s, loc) // không có offset → loc
```

### Random

```go
rand.IntN(100); rand.Float64(); rand.N(5*time.Second)   // math/rand/v2, auto-seed
r := rand.New(rand.NewPCG(seed1, seed2))                // lặp lại được
crand.Read(buf); crand.Text()                           // crypto/rand: token, khoá, OTP
```

### strconv

```go
strconv.Atoi("42"); strconv.ParseInt("ff", 16, 64); strconv.ParseFloat("1.5", 64)
strconv.Itoa(42); strconv.FormatInt(255, 2); strconv.FormatFloat(f, 'f', 2, 64)
errors.Is(err, strconv.ErrRange); errors.As(err, &numErr)
```

### net/url

```go
u, _ := url.Parse(s); u.Scheme; u.Hostname(); u.Port(); u.Path; u.Query().Get("k")
q := u.Query(); q.Set("k", "v"); u.RawQuery = q.Encode()
url.QueryEscape(v); url.PathEscape(seg); url.JoinPath(base, "a", "b"); u.Redacted()
```

### Hash / HMAC / Encoding

```go
sum := sha256.Sum256(data)                       // [32]byte
h := sha256.New(); io.Copy(h, r); h.Sum(nil)     // stream
mac := hmac.New(sha256.New, key); mac.Write(msg); sig := mac.Sum(nil)
hmac.Equal(a, b); subtle.ConstantTimeCompare(a, b) == 1
base64.StdEncoding / URLEncoding / RawURLEncoding .EncodeToString(b)
hex.EncodeToString(b); hex.DecodeString(s); hex.Dump(b)
```

## Gotchas

1. **So sánh `time.Time` bằng `==`** so cả Location và monotonic → sai; dùng `Equal`. Map key `time.Time` cũng có vấn đề tương tự.
2. **`AddDate` chuẩn hoá ngày tràn**: 31/01 + 1 tháng = 03/03. Cộng ngày dùng `AddDate(0,0,n)` thay vì `Add(24*time.Hour)` khi có DST.
3. **`time.Unix` trả về giờ local của máy** — gọi `.UTC()` hoặc `.In(loc)` để output ổn định.
4. **Nhầm giây/mili giây** (JS `Date.now()` là ms) → năm 55840 hoặc 1970. Đặt tên field kèm đơn vị.
5. **Layout sai không báo lỗi**: `"YYYY-MM-DD"` in nguyên văn, `"2006-02-01"` đảo tháng/ngày (`go vet` bắt được trường hợp hằng số).
6. **`time.Parse` không có offset → UTC**, không phải giờ local. Dữ liệu người dùng nhập → `ParseInLocation`.
7. **`math/rand` không dùng cho bảo mật**. Token, mật khẩu, OTP, salt → `crypto/rand`.
8. **`*rand.Rand` không an toàn cho nhiều goroutine**; hàm top-level của `math/rand/v2` thì an toàn.
9. **`ParseInt(s, 0, …)` coi `"010"` là bát phân** (= 8). Input người dùng → base 10. `strconv` không tự `TrimSpace`.
10. **`url.Parse` rất dễ dãi** — kiểm tra `Scheme`/`Host`. `u.Query()` trả về bản sao. Log URL có mật khẩu → `Redacted()`.
11. **`QueryEscape` cho path** sinh `+` thay vì `%20` — dùng `PathEscape`/`JoinPath`.
12. **So sánh chữ ký/token bằng `==` hoặc `bytes.Equal`** → timing attack. Dùng `hmac.Equal`.
13. **`sha256(password)` không phải cách lưu mật khẩu** — dùng bcrypt/argon2/pbkdf2. Không tự chế `sha256(key+msg)` — dùng HMAC.
14. **Base64/hex không phải mã hoá bảo mật**; và phải dùng đúng biến thể (Std vs URL, có/không padding).

## Câu hỏi tự kiểm tra

<details><summary>1. Vì sao <code>t1 == t2</code> có thể false dù cùng thời điểm?</summary>

`==` so sánh toàn bộ struct: wall clock, monotonic reading và con trỏ Location. Cùng thời điểm nhưng
khác múi giờ (hoặc một bên có monotonic) → false. `t1.Equal(t2)` chỉ so thời điểm.
</details>

<details><summary>2. Mẹo nhớ layout thời gian của Go?</summary>

Thời điểm tham chiếu `01/02 03:04:05PM '06 -0700` = 1 2 3 4 5 6 7 (tháng, ngày, giờ, phút, giây, năm, múi giờ).
Giờ 24h là `15`. Ví dụ `dd/mm/yyyy HH:MM` → `"02/01/2006 15:04"`.
</details>

<details><summary>3. Parse "2026-12-19 09:00:00" do người dùng VN nhập thế nào cho đúng?</summary>

`time.ParseInLocation(time.DateTime, s, hcm)` với `hcm` là `time.LoadLocation("Asia/Ho_Chi_Minh")`.
`time.Parse` sẽ hiểu là 09:00 UTC (lệch 7 tiếng).
</details>

<details><summary>4. Đo thời gian chạy một đoạn code đúng cách?</summary>

`start := time.Now(); ...; elapsed := time.Since(start)`. Dùng monotonic clock nên không bị ảnh hưởng khi
giờ hệ thống bị chỉnh (NTP). Đừng dùng hiệu hai `Unix()`.
</details>

<details><summary>5. Khi nào dùng math/rand/v2, khi nào crypto/rand?</summary>

`math/rand/v2`: mô phỏng, game, jitter, sampling, test (cần seed để lặp lại). `crypto/rand`: mọi thứ mà
kẻ tấn công không được đoán ra — session token, API key, reset link, OTP, salt, nonce, khoá.
</details>

<details><summary>6. <code>strconv.ParseInt("300", 10, 8)</code> trả về gì?</summary>

`127` và lỗi `value out of range` (`errors.Is(err, strconv.ErrRange)`). Giá trị trả về là giá trị lớn nhất vừa 8 bit.
</details>

<details><summary>7. Sửa một tham số trong query của URL có sẵn?</summary>

```go
q := u.Query(); q.Set("page", "2"); u.RawQuery = q.Encode()
```
Phải gán lại `RawQuery` vì `Query()` trả về bản sao.
</details>

<details><summary>8. Hash, HMAC và mã hoá khác nhau thế nào?</summary>

Hash (SHA-256): một chiều, ai cũng tính được → kiểm tra toàn vẹn. HMAC: hash có khoá bí mật → chứng minh
người gửi có khoá (xác thực). Mã hoá (AES-GCM): hai chiều, giấu nội dung. Base64/hex chỉ là cách biểu diễn.
</details>

<details><summary>9. Vì sao xác thực chữ ký phải dùng <code>hmac.Equal</code>?</summary>

`==`/`bytes.Equal` dừng ở byte khác đầu tiên, thời gian phản hồi lộ số byte đúng → kẻ tấn công dò dần
từng byte. `hmac.Equal` (constant-time) luôn so hết.
</details>

<details><summary>10. JWT dùng biến thể base64 nào? Vì sao?</summary>

`base64.RawURLEncoding`: bảng ký tự URL-safe (`-`, `_` thay `+`, `/`) và không padding `=`, để token
nằm được trong URL/header mà không cần escape.
</details>

## Bài tập

Thư mục: [`exercises/10_stdlib_utilities`](../../exercises/10_stdlib_utilities/) — package `utilities`, 8 bài:

| # | Hàm | Kiến thức |
|---|-----|-----------|
| 1 | `ParseIntList` | strconv, TrimSpace, lỗi |
| 2 | `FormatVN` | Format layout, Weekday |
| 3 | `BusinessDaysBetween` | Date, AddDate, Weekday |
| 4 | `SetQueryParam` | url.Parse, Query/Encode, URL tuyệt đối |
| 5 | `ShuffledCopy` | math/rand/v2 có seed, slices.Clone |
| 6 | `SignHMAC` / `VerifyHMAC` | HMAC-SHA256, hex, hmac.Equal |
| 7 | `ParseFlexibleDate` | nhiều layout, ParseInLocation, unix seconds |
| 8 | `MakeToken` / `ParseToken` | tổng hợp: JSON + base64url + HMAC + epoch → mini JWT |

```bash
go test ./exercises/10_stdlib_utilities/                 # chấm bài của bạn
go test -tags solution ./exercises/10_stdlib_utilities/  # xem lời giải mẫu chạy
```

## Checklist hoàn thành

- [ ] Chạy và đọc hiểu cả 8 bài học, làm các "BÀI TẬP NHỎ" cuối mỗi bài.
- [ ] Luôn so sánh thời gian bằng `Equal`/`Compare`; lưu trữ UTC, hiển thị theo múi giờ người dùng.
- [ ] Thuộc mẹo `1 2 3 4 5 6 7` và viết được layout dd/mm/yyyy HH:MM không cần tra.
- [ ] Phân biệt `Parse` và `ParseInLocation`.
- [ ] Biết khi nào bắt buộc `crypto/rand`; tạo được token an toàn.
- [ ] Xử lý lỗi `strconv` bằng `errors.Is(err, strconv.ErrRange)` / `*strconv.NumError`.
- [ ] Xây URL bằng `url.URL`/`url.Values`, không nối chuỗi; log URL bằng `Redacted()`.
- [ ] Ký và xác thực HMAC với `hmac.Equal`.
- [ ] Chọn đúng biến thể base64 cho URL/JWT/MIME.
- [ ] Pass toàn bộ `go test ./exercises/10_stdlib_utilities/`.
