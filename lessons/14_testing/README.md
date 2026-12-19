# Chặng 14 — Testing

Go đưa testing vào ngay toolchain: không cần framework, không cần cấu hình. `go test`
lo unit test, benchmark, example (tài liệu chạy được), fuzzing, coverage và race
detector. Code Go "chuẩn" được đánh giá một phần qua việc nó **dễ test** đến đâu:
hàm thuần, interface nhỏ, dependency được tiêm vào. Chặng này giúp bạn viết test
như người viết stdlib, và thiết kế code để test được ngay từ đầu.

## Mục tiêu

- Viết test table-driven với `t.Run`, phân biệt `t.Error` / `t.Fatal`.
- Viết benchmark bằng `b.Loop()` (Go 1.24), đọc kết quả `ns/op`, `B/op`, `allocs/op`.
- Dùng thành thạo `t.Helper`, `t.Cleanup`, `t.TempDir`, `t.Setenv`, `t.Context`, `t.Parallel`.
- Dùng `testdata/`, golden file, Example function, fuzzing, `httptest`, `testing/synctest`.
- Thiết kế code dễ test: tiêm `Clock`, hàm `sleep`, interface nhỏ; tự viết fake/stub/spy.
- Chạy `-cover`, `-race`, `-run`, `-bench`, `-count`, `-short`.

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [testing_and_benchmarking](01_testing_and_benchmarking) | `TestXxx`, table-driven, `t.Run`, `BenchmarkXxx`, `b.Loop`, `b.Run`, `b.ReportAllocs` | [testing-and-benchmarking](https://gobyexample.com/testing-and-benchmarking) |
| 02 | [advanced_testing](02_advanced_testing) | `t.Helper/Cleanup/TempDir/Setenv/Context/Parallel`, `testdata/`, golden file, Example, fuzz, `httptest`, `synctest` | bổ sung |
| 03 | [mocking_with_interfaces](03_mocking_with_interfaces) | DI qua interface, fake/stub/spy viết tay, `MailerFunc` adapter, fake API bằng `httptest` | bổ sung |

```bash
go test ./lessons/14_testing/...                                       # toàn bộ test + fuzz seed + example
go test -v ./lessons/14_testing/01_testing_and_benchmarking
go test -bench . -benchmem ./lessons/14_testing/01_testing_and_benchmarking
go test -fuzz FuzzReverse -fuzztime 10s ./lessons/14_testing/02_advanced_testing
```

## Tóm tắt lý thuyết

### Test cơ bản & table-driven

```go
func TestIntMin(t *testing.T) {
    tests := []struct {
        name       string
        a, b, want int
    }{
        {"a nhỏ hơn", 1, 2, 1},
        {"âm", 2, -2, -2},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if got := IntMin(tt.a, tt.b); got != tt.want {
                t.Errorf("IntMin(%d, %d) = %d, want %d", tt.a, tt.b, got, tt.want)
            }
        })
    }
}
```

- `t.Errorf` báo lỗi rồi chạy tiếp; `t.Fatalf` báo lỗi và dừng test (subtest) hiện tại.
- Thông điệp theo mẫu `Func(input) = got, want want`.

### Benchmark (Go 1.24+)

```go
func BenchmarkJoin(b *testing.B) {
    parts := makeParts(100) // setup: không tính giờ
    b.ReportAllocs()
    for b.Loop() {          // tự reset timer, chống compiler tối ưu bỏ
        JoinBuilder(parts)
    }
}
// go test -run '^$' -bench Join -benchmem -count 6 ./pkg
```

### Bộ công cụ của `*testing.T`

```go
func helper(t *testing.T) { t.Helper(); ... }    // lỗi báo đúng dòng người gọi
dir := t.TempDir()                               // tự xoá
t.Cleanup(func() { srv.Close() })                // LIFO, chạy cả khi Fatal
t.Setenv("MODE", "test")                         // tự khôi phục; cấm dùng với t.Parallel
ctx := t.Context()                               // Go 1.24: hủy trước Cleanup
t.Parallel()                                     // chạy song song
if testing.Short() { t.Skip("chậm") }            // go test -short
```

### Example, fuzz, golden, httptest, synctest

```go
func ExampleReverse() {
    fmt.Println(Reverse("abc"))
    // Output: cba
}

func FuzzReverse(f *testing.F) {
    f.Add("hello")                               // seed corpus
    f.Fuzz(func(t *testing.T, s string) {
        if Reverse(Reverse(s)) != s { t.Error("không khả nghịch") }
    })
}

var update = flag.Bool("update", false, "ghi lại golden")  // go test ./pkg -update

rec := httptest.NewRecorder()
h.ServeHTTP(rec, httptest.NewRequest("GET", "/health", nil))

synctest.Test(t, func(t *testing.T) { time.Sleep(time.Hour) /* tức thì */ })  // Go 1.25
```

### Thiết kế dễ test

```go
type Clock interface{ Now() time.Time }                        // tiêm thời gian
type Mailer interface{ Send(to, subj, body string) error }     // interface nhỏ, định nghĩa ở phía DÙNG
type MailerFunc func(to, subj, body string) error              // adapter → stub 1 dòng
func (f MailerFunc) Send(to, s, b string) error { return f(to, s, b) }

func NewService(repo UserRepo, m Mailer, c Clock) *Service     // accept interfaces, return structs
var _ Mailer = (*spyMailer)(nil)                               // compile-time check
```

- **Stub**: trả kết quả soạn sẵn. **Fake**: cài đặt đơn giản chạy được (map thay DB).
  **Spy**: ghi lại lời gọi để assert. **Mock** (framework): hiếm khi cần trong Go.
- API ngoài: tiêm `baseURL` + `*http.Client`, test trỏ vào `httptest.NewServer`.

## Gotchas

1. **Tên test phải là `TestXxx` với X viết HOA** (`Testfoo` bị bỏ qua lặng lẽ); file phải kết thúc `_test.go`.
2. **`t.Fatal` chỉ được gọi từ goroutine của test**, không gọi trong goroutine con — dùng `t.Error` + return, hoặc gửi lỗi qua channel.
3. **Kết quả test bị cache** — test đọc file/env ngoài có thể "pass ảo". Dùng `-count=1` khi cần.
4. **Benchmark kiểu `b.N` bị compiler tối ưu bỏ** nếu không dùng kết quả; dùng `b.Loop()`.
5. **`t.Setenv` / `t.Chdir` + `t.Parallel`** → panic, vì env/cwd là trạng thái toàn cục.
6. **Gọi `time.Now()` / `time.Sleep` trực tiếp trong logic** → test chậm và flaky. Tiêm `Clock`/`sleep` hoặc dùng `synctest`.
7. **Example không có `// Output:`** chỉ được biên dịch, không chạy. Thứ tự không xác định → `// Unordered output:`.
8. **`go test` thường KHÔNG fuzz** — chỉ chạy seed + `testdata/fuzz/`. Fuzz thật cần `-fuzz` và chỉ 1 package mỗi lần.
9. **Coverage cao ≠ test tốt** — dòng được chạy chưa chắc đã được kiểm tra kết quả.
10. **Callback chạy trên goroutine khác** (vd `time.AfterFunc`) ghi biến thường → `-race` báo lỗi; dùng `atomic`/mutex.
11. **Interface quá to** khiến fake phải cài hàng chục method. Định nghĩa interface nhỏ tại nơi sử dụng.

## Câu hỏi tự kiểm tra

<details>
<summary>1. Khác nhau giữa <code>t.Error</code> và <code>t.Fatal</code>?</summary>

`t.Error` đánh dấu fail rồi chạy tiếp (thấy được nhiều lỗi một lần). `t.Fatal` đánh dấu
fail và gọi `runtime.Goexit` dừng test/subtest hiện tại — dùng khi các bước sau vô nghĩa
(vd không mở được file).
</details>

<details>
<summary>2. <code>b.Loop()</code> giải quyết những vấn đề gì của kiểu <code>for i := 0; i &lt; b.N; i++</code>?</summary>

Tự reset timer lần gọi đầu (không cần `b.ResetTimer`), giữ kết quả các lời gọi trong vòng
lặp để compiler không loại bỏ, và hàm benchmark chỉ chạy một lần nên setup không bị lặp lại.
</details>

<details>
<summary>3. Chạy riêng subtest "2,-2" của <code>TestIntMinTableDriven</code> thế nào?</summary>

`go test -run 'TestIntMinTableDriven/2,-2' ./pkg` — dấu `/` tách các cấp, mỗi cấp là regex.
</details>

<details>
<summary>4. <code>t.Cleanup</code> khác <code>defer</code> ở điểm nào?</summary>

Cleanup được đăng ký từ helper vẫn chạy khi TEST kết thúc (không phải khi helper return),
và chạy sau khi mọi subtest (kể cả `t.Parallel`) đã xong. `defer` trong test cha có thể chạy
trước khi subtest song song chạy.
</details>

<details>
<summary>5. Seed corpus là gì và <code>go test</code> (không <code>-fuzz</code>) làm gì với hàm Fuzz?</summary>

Seed là các input khởi đầu thêm bằng `f.Add` (và file trong `testdata/fuzz/FuzzXxx/`).
`go test` thường chạy hàm fuzz như unit test với đúng các seed đó; chỉ khi có `-fuzz` mới
sinh input mới.
</details>

<details>
<summary>6. Vì sao nên tiêm <code>Clock</code> thay vì gọi <code>time.Now()</code>?</summary>

Để test kiểm soát thời gian: kết quả xác định (không phụ thuộc giờ chạy CI), test được
các mốc biên (11:59 vs 12:00), và "tua" thời gian (TTL, timeout) mà không phải chờ thật.
</details>

<details>
<summary>7. Stub, fake, spy khác nhau thế nào?</summary>

Stub trả giá trị soạn sẵn; fake là cài đặt thật nhưng đơn giản; spy ghi lại lời gọi để
kiểm tra sau. Trong Go, cả ba thường chỉ là struct/func vài dòng thỏa một interface nhỏ.
</details>

<details>
<summary>8. Golden file là gì, rủi ro của cờ <code>-update</code>?</summary>

File chứa output mong đợi (thường trong `testdata/`), test so output thật với nó. `-update`
ghi đè bằng output hiện tại — nếu output đang SAI thì nó thành "đúng". Phải review diff golden file.
</details>

## Bài tập

Thư mục: [`exercises/14_testing`](../../exercises/14_testing) — 8 bài "viết hàm + cấu trúc dễ test":
`Clamp` (có fuzz), `IsPalindrome` (unicode, có fuzz property), `ParseKV` (sentinel error),
`TopWords`, `Greeting` (tiêm `Clock`), `Retry` (tiêm `sleep`, kiểm bằng spy), `DisplayName`
(fake `UserStore`), và bài tổng hợp `TTLCache` (đồng hồ giả + an toàn đồng thời).
Hãy đọc `exercises_test.go` — chính nó là ví dụ về cách viết test.

```bash
go test ./exercises/14_testing/                        # chấm bài của bạn
go test -race -tags solution ./exercises/14_testing/   # chạy lời giải mẫu
go test -fuzz FuzzIsPalindrome ./exercises/14_testing/ # fuzz bài của bạn
```

## Checklist hoàn thành

- [ ] Viết test table-driven + `t.Run` thành phản xạ; thông điệp lỗi rõ ràng.
- [ ] Viết và đọc được benchmark `b.Loop`, so sánh hai cài đặt bằng `-benchmem`.
- [ ] Dùng `t.Helper`, `t.Cleanup`, `t.TempDir`, `t.Parallel` đúng chỗ.
- [ ] Viết Example function có `// Output:` và hàm Fuzz có seed.
- [ ] Biết dùng golden file + `testdata/`.
- [ ] Test handler HTTP bằng `httptest.NewRecorder` và client bằng `httptest.NewServer`.
- [ ] Thiết kế code nhận interface/Clock/func để test không cần mạng, DB hay chờ thật.
- [ ] Chạy `go test -race -cover ./...` sạch.
- [ ] Làm xong 8 bài tập trong `exercises/14_testing`.
