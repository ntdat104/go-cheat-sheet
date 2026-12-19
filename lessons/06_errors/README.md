# Chặng 06 — Errors, defer, panic, recover

**Vì sao chặng này quan trọng?** Trong Go, lỗi là **giá trị** được trả về tường minh — không có
exception. Khoảng 1/3 code Go production là xử lý lỗi; làm tốt thì log dễ đọc, debug nhanh, hệ thống
bền; làm ẩu thì lỗi bị nuốt, log trùng lặp, file không được đóng, server sập vì một panic. Chặng này
đi từ `errors.New` tới các pattern thực tế: wrap, `errors.Is/As/Join`, defer đóng tài nguyên,
chuyển panic thành error ở ranh giới.

## Mục tiêu

Sau chặng này bạn có thể:

- Tạo, trả về, wrap lỗi với ngữ cảnh có ý nghĩa (`%w`), kiểm tra bằng `errors.Is`/`errors.As`.
- Thiết kế sentinel error, kiểu lỗi tuỳ biến, behavior interface — và biết chọn cái nào.
- Dùng `defer` đúng: LIFO, đánh giá đối số, vòng lặp, sửa named return, gộp lỗi Close.
- Phân biệt error vs panic; dùng `recover` ở ranh giới (goroutine, middleware).
- Áp dụng `errors.Join`, errWriter, retry lỗi tạm thời.

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [Errors](01_errors/main.go) | `errors.New`, sentinel, `%w`, `errors.Is`, `Unwrap` | [errors](https://gobyexample.com/errors) |
| 02 | [Custom errors](02_custom_errors/main.go) | `Error()`, `errors.As`, `Unwrap()`, `Is()` tuỳ biến | [custom-errors](https://gobyexample.com/custom-errors) |
| 03 | [Defer](03_defer/main.go) | LIFO, đánh giá đối số, defer trong loop, named return | [defer](https://gobyexample.com/defer) |
| 04 | [Panic](04_panic/main.go) | runtime panic, `MustXxx`, khi nào panic (**exit code 2 có chủ đích**) | [panic](https://gobyexample.com/panic) |
| 05 | [Recover](05_recover/main.go) | `recover` trong defer, panic→error, bảo vệ goroutine | [recover](https://gobyexample.com/recover) |
| 06 | [Error handling patterns](06_error_handling_patterns/main.go) | `errors.Join`, wrap có ý nghĩa, không log+return, errWriter, retry | bổ sung |

Chạy một bài: `go run ./lessons/06_errors/01_errors`

## Tóm tắt lý thuyết

### Tạo & kiểm tra lỗi

```go
var ErrNotFound = errors.New("not found")           // sentinel

func Get(id int) (User, error) {
    u, err := db.Find(id)
    if err != nil {
        return User{}, fmt.Errorf("get user %d: %w", id, err) // wrap + ngữ cảnh
    }
    return u, nil
}

if errors.Is(err, ErrNotFound) { ... }   // so khớp GIÁ TRỊ trong chuỗi lỗi
var pe *fs.PathError
if errors.As(err, &pe) { pe.Path }       // so khớp KIỂU trong chuỗi lỗi
errors.Unwrap(err)                       // bóc 1 lớp
errors.Join(e1, e2)                      // gộp (nil bị bỏ qua; toàn nil => nil)
fmt.Errorf("x: %w, %w", e1, e2)          // nhiều %w (Go 1.20)
```

| Cần gì? | Dùng |
|---------|------|
| Caller phân biệt tình huống, không cần dữ liệu thêm | sentinel + `errors.Is` |
| Lỗi mang dữ liệu (field, path, code) | kiểu lỗi + `errors.As` |
| Caller chỉ cần biết hành vi (tạm thời? retry?) | behavior interface |
| Không cần phân biệt / muốn ẩn chi tiết | `fmt.Errorf("...: %v", err)` |

### Kiểu lỗi tuỳ biến

```go
type QueryError struct{ Query string; Err error }
func (e *QueryError) Error() string { return "query " + e.Query + ": " + e.Err.Error() }
func (e *QueryError) Unwrap() error { return e.Err } // tham gia chuỗi lỗi
```

### Defer

```go
f, err := os.Open(p)
if err != nil { return err }
defer f.Close()                 // chạy khi HÀM kết thúc, thứ tự LIFO

defer fmt.Println(x)            // x được đánh giá NGAY
defer func() { fmt.Println(x) }() // x đọc lúc chạy

func write(p string) (err error) {        // named return
    f, err := os.Create(p)
    if err != nil { return err }
    defer func() { err = errors.Join(err, f.Close()) }() // không mất lỗi Close
    _, err = f.Write(data)
    return err
}
```

### Panic & recover

```go
func Safe(f func()) (err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("panic: %v", r)
        }
    }()
    f()
    return nil
}
```

- `panic`: dừng luồng, chạy các defer, không ai recover → in stack trace, exit code 2.
- `recover()` chỉ có tác dụng khi gọi **trực tiếp** trong hàm defer, cùng goroutine.
- Dùng panic cho bug/invariant/khởi tạo (`regexp.MustCompile`); dùng error cho mọi thứ dự đoán được.

## Gotchas

1. So sánh `err == ErrX` thất bại khi lỗi bị wrap → dùng `errors.Is`.
2. `%v` cắt đứt chuỗi lỗi; `%w` biến lỗi gốc thành một phần API của bạn.
3. `errors.As(err, target)` cần **con trỏ** tới biến đích, đúng kiểu (`*MyErr` chứ không phải `MyErr`).
4. Bẫy nil interface: trả về biến `*MyErr` nil dưới dạng `error` → `err != nil`.
5. Thông điệp lỗi: viết thường, không chấm câu, không "failed to"/"error:" lặp đi lặp lại.
6. **Không vừa log vừa return** — chỉ tầng trên cùng log.
7. `defer` trong vòng lặp chỉ chạy khi hàm kết thúc → tách thân vòng lặp ra hàm.
8. Bỏ qua lỗi `Close()` của file **ghi** có thể mất dữ liệu.
9. `os.Exit` / `log.Fatal` **không** chạy defer.
10. Panic trong goroutine không recover được từ goroutine khác → mỗi goroutine tự bảo vệ.
11. Không recover được: `concurrent map writes`, deadlock, out of memory (fatal error).

## Câu hỏi tự kiểm tra

<details>
<summary>1. Khác nhau giữa <code>errors.Is</code> và <code>errors.As</code>?</summary>

`Is` so khớp theo **giá trị** (hoặc method `Is` tuỳ biến) trong chuỗi lỗi; `As` tìm lỗi đầu tiên có
**kiểu** khớp và gán vào biến đích.
</details>

<details>
<summary>2. <code>fmt.Errorf("ctx: %v", err)</code> và <code>%w</code> khác gì?</summary>

Cùng thông điệp, nhưng `%w` giữ liên kết tới lỗi gốc (Unwrap được, `errors.Is/As` thấy được); `%v` chỉ
nhúng chuỗi.
</details>

<details>
<summary>3. Chương trình in gì? <code>for i := range 3 { defer fmt.Print(i) }</code></summary>

`210` — defer chạy theo LIFO, đối số `i` được đánh giá tại thời điểm defer.
</details>

<details>
<summary>4. Làm sao để lỗi của <code>f.Close()</code> trong defer không bị mất?</summary>

Dùng named return `(err error)` và trong defer: `err = errors.Join(err, f.Close())` (hoặc chỉ gán khi `err == nil`).
</details>

<details>
<summary>5. Khi nào hợp lý dùng <code>panic</code>?</summary>

Lỗi lập trình/invariant bị vi phạm, khởi tạo với dữ liệu hằng (`MustCompile`). Không dùng cho I/O,
input người dùng, lỗi mạng — những thứ đó trả về error.
</details>

<details>
<summary>6. Vì sao <code>recover()</code> trong <code>main</code> không bắt được panic từ goroutine khác?</summary>

Panic lan theo stack của chính goroutine đó; recover chỉ hoạt động trong defer của cùng goroutine.
Goroutine panic không được recover sẽ làm chết cả chương trình.
</details>

<details>
<summary>7. Vì sao không nên vừa log vừa return lỗi?</summary>

Mỗi tầng log lại cùng một lỗi → log trùng lặp, nhiễu. Hoặc xử lý (log + không trả lỗi), hoặc trả về
(wrap thêm ngữ cảnh) để tầng trên cùng log một lần.
</details>

<details>
<summary>8. <code>errors.Join()</code> không có đối số hoặc toàn nil trả về gì?</summary>

`nil` — nên an toàn để `return errors.Join(errs...)` khi validate.
</details>

## Bài tập

Thư mục: [`exercises/06_errors`](../../exercises/06_errors) — 8 bài: Divide (sentinel), ParseAge (wrap),
ValidationError/FieldOf (errors.As), Validate (errors.Join), SafeCall (recover), CloseAll/WriteAndClose
(defer + gộp lỗi Close), Retry (lỗi tạm thời), RunAll (tổng hợp).

```bash
go test ./exercises/06_errors/                  # chấm bài của bạn
go test -tags solution ./exercises/06_errors/   # chạy lời giải mẫu
```

## Checklist hoàn thành

- [ ] Chạy và đọc hiểu cả 6 bài học (bài 04 cố ý kết thúc bằng panic, exit code 2).
- [ ] Viết được hàm wrap lỗi nhiều tầng có thông điệp dễ đọc.
- [ ] Biết chọn giữa sentinel, kiểu lỗi và behavior interface.
- [ ] Viết được idiom named return + defer để gộp lỗi Close.
- [ ] Viết được wrapper chuyển panic thành error cho goroutine/handler.
- [ ] `go test ./exercises/06_errors/` PASS toàn bộ.
