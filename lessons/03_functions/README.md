# Chặng 03 — Functions (Hàm, Closure, Đệ quy, Higher-order)

Trong Go, hàm là **first-class value**: gán cho biến, truyền làm tham số, trả về từ hàm khác, gắn method. Những idiom cốt lõi của Go — `(result, error)`, functional options, middleware HTTP, `defer` + named return, iterator của Go 1.23 — đều xây trên hàm và closure. Nắm vững chặng này là điều kiện để đọc hiểu thư viện chuẩn (`net/http`, `sort`, `slices`) và thiết kế API sạch.

## Mục tiêu

Sau chặng này bạn có thể:

- Khai báo hàm, hiểu **pass by value** (kể cả với slice/map/pointer).
- Dùng nhiều giá trị trả về, idiom `(T, error)` / `(T, bool)`, named results + `defer`.
- Viết hàm variadic, truyền `slice...`, tránh bẫy aliasing và `...any`.
- Viết closure giữ trạng thái: generator, counter, memoization, middleware.
- Viết đệ quy (kể cả closure đệ quy), tối ưu bằng memoization, biết giới hạn stack.
- Định nghĩa kiểu hàm, gắn method lên kiểu hàm (pattern `HandlerFunc`), viết Map/Filter/Reduce generic.

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [Functions](01_functions) | khai báo, gom tham số, pass by value, hàm là value, không overload/default param, `init` | [functions](https://gobyexample.com/functions) |
| 02 | [Multiple return values](02_multiple_return_values) | `(T, error)`, `(T, bool)`, named results, naked return, `defer` sửa kết quả | [multiple-return-values](https://gobyexample.com/multiple-return-values) |
| 03 | [Variadic functions](03_variadic_functions) | `...T`, `slice...`, aliasing, `...any`, functional options | [variadic-functions](https://gobyexample.com/variadic-functions) |
| 04 | [Closures](04_closures) | bắt biến theo tham chiếu, closure trong vòng lặp (1.22), generator, middleware, partial application | [closures](https://gobyexample.com/closures) |
| 05 | [Recursion](05_recursion) | base case, closure đệ quy, đệ quy trên cây, memoization, backtracking, stack | [recursion](https://gobyexample.com/recursion) |
| 06 | [Function types & higher-order](06_function_types_and_higher_order) | named func type, alias, method trên kiểu hàm, `HandlerFunc`, Compose, Map/Filter/Reduce | Nguồn: bổ sung |

## Tóm tắt lý thuyết

```go
// Khai báo
func plus(a, b int) int { return a + b }
func divmod(a, b int) (q, r int, err error) { ... }  // named results
func sum(nums ...int) int { ... }                     // nums là []int
sum(1, 2, 3); sum(xs...)                             // spread slice

// Hàm là value
op := plus                       // kiểu func(int, int) int
sq := func(n int) int { return n * n }
var f func()                     // zero value nil; gọi → panic

// Closure giữ trạng thái
func counter() func() int { i := 0; return func() int { i++; return i } }

// Closure đệ quy: khai báo var trước
var fib func(int) int
fib = func(n int) int { if n < 2 { return n }; return fib(n-1) + fib(n-2) }

// Named result + defer: bọc lỗi
func load(p string) (err error) {
    defer func() { if err != nil { err = fmt.Errorf("load %s: %w", p, err) } }()
    ...
}

// Kiểu hàm + method (giống net/http.HandlerFunc)
type HandlerFunc func(string) string
func (f HandlerFunc) Serve(r string) string { return f(r) }

// Functional options
type Option func(*Server)
func WithPort(p int) Option { return func(s *Server) { s.Port = p } }
func NewServer(opts ...Option) *Server { s := &Server{Port: 8080}; for _, o := range opts { o(s) }; return s }

// Higher-order generic
func Map[T, U any](xs []T, f func(T) U) []U
```

## Gotchas

1. **Go luôn pass by value**: slice/map "trông như" tham chiếu vì header/con trỏ nội bộ được copy; gán lại `s = ...` trong hàm caller không thấy.
2. **`append` trong hàm** không làm tăng `len` của slice ở caller — trả về slice mới.
3. **`f(xs...)` không copy** — hàm sửa `xs[i]` thì caller thấy.
4. **Quên `...` khi chuyển tiếp `args ...any`** → truyền cả slice như một đối số (`go vet` bắt được với hàm kiểu Printf).
5. **`[]string` không truyền được cho `...any`** — phải chuyển từng phần tử sang `[]any`.
6. **Closure bắt biến, không bắt giá trị**: thay đổi biến sau khi tạo closure vẫn thấy được.
7. **Biến khai báo ngoài vòng lặp** vẫn dùng chung giữa các closure (Go 1.22 chỉ sửa biến của chính câu lệnh `for`).
8. **Closure đệ quy viết bằng `:=`** → `undefined`; phải `var f func(...)` trước.
9. **Không có tail-call optimization**; đệ quy quá sâu → `fatal error: stack overflow` (không recover được).
10. **Naked return** ở hàm dài làm code khó đọc; named result bị shadow trong khối con là bug kinh điển.
11. **`defer timeTrack("x")`** (thiếu `()`) — hàm trả về không bao giờ được gọi.
12. Hàm **chỉ so sánh được với `nil`**, không so sánh hai hàm với nhau, không làm key map.

## Câu hỏi tự kiểm tra

<details><summary>1. Hàm nhận <code>[]int</code> và gán <code>s[0] = 9</code> — caller có thấy không? Nếu <code>s = append(s, 1)</code> thì sao?</summary>

Thấy `s[0] = 9` (cùng backing array). Không thấy phần tử append (len của caller không đổi; nếu còn cap thì phần tử nằm trong backing array nhưng ngoài len của caller).
</details>

<details><summary>2. Khi nào dùng <code>(T, bool)</code> thay vì <code>(T, error)</code>?</summary>

Khi "không có" là kết quả bình thường và không cần giải thích lý do (lookup map, cache). Dùng `error` khi cần mô tả nguyên nhân thất bại.
</details>

<details><summary>3. Vì sao <code>defer</code> có thể sửa giá trị trả về?</summary>

Với named results, `return x` gán `x` vào biến kết quả TRƯỚC khi các hàm defer chạy; defer đọc/ghi được biến đó trước khi hàm thực sự trả về.
</details>

<details><summary>4. <code>sum(0, nums...)</code> có hợp lệ không?</summary>

Không. Không trộn đối số rời với `slice...`. Viết `sum(append([]int{0}, nums...)...)`.
</details>

<details><summary>5. Hai lần gọi <code>intSeq()</code> có dùng chung bộ đếm không?</summary>

Không. Mỗi lần gọi tạo biến `i` mới; mỗi closure trả về có trạng thái riêng.
</details>

<details><summary>6. Fibonacci đệ quy ngây thơ có độ phức tạp bao nhiêu? Memoization đưa về bao nhiêu?</summary>

O(φ^n) ≈ O(2^n); với memoization (hoặc vòng lặp) còn O(n).
</details>

<details><summary>7. <code>type A = func(int) int</code> và <code>type B func(int) int</code> khác nhau thế nào?</summary>

`A` là alias — cùng kiểu với `func(int) int`, không gắn method được. `B` là kiểu mới (named type) — gắn được method, cần chuyển kiểu khi gán từ biến có kiểu named khác.
</details>

<details><summary>8. Trong <code>Chain(h, m1, m2)</code> với m1 là lớp ngoài cùng, request đi qua theo thứ tự nào?</summary>

`m1 → m2 → h`, còn response quay ra `h → m2 → m1`. Cài đặt: bọc ngược `h = m2(h); h = m1(h)`.
</details>

## Bài tập

Thư mục: [`exercises/03_functions`](../../exercises/03_functions) — 8 bài (Sum, DivMod, NewCounter, Memoize, Pipe, Map/Filter/Reduce, Hanoi, Chain).

```bash
go test ./exercises/03_functions/                  # chấm bài của bạn
go test -v -run TestMemoize ./exercises/03_functions/ # chấm một bài
go test -tags solution ./exercises/03_functions/   # chạy lời giải mẫu
```

## Checklist hoàn thành

- [ ] Chạy được cả 6 bài và đọc hiểu mọi `// GOTCHA`.
- [ ] Giải thích được pass by value với slice/map/pointer.
- [ ] Viết được named result + `defer` để bọc lỗi / recover panic.
- [ ] Viết được functional options và middleware từ đầu không cần xem mẫu.
- [ ] Viết closure đệ quy + memoization.
- [ ] `go test ./exercises/03_functions/` PASS toàn bộ.
