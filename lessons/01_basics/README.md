# Chặng 01 — Nền tảng (Basics)

Mọi chương trình Go, từ CLI nhỏ tới hệ thống phân tán, đều được xây từ vài viên gạch: giá trị, biến, hằng số, vòng lặp, rẽ nhánh và chuyển kiểu. Go cố tình giữ phần này **nhỏ và nghiêm khắc** (một kiểu vòng lặp, không chuyển kiểu ngầm, biến không dùng là lỗi biên dịch). Hiểu chắc chặng này giúp bạn đọc được mọi code Go và tránh được những bug "im lặng" như integer overflow hay shadowing.

## Mục tiêu

Sau chặng này bạn có thể:

- Viết, chạy, build và format một chương trình Go (`go run`, `go build`, `gofmt`, `go vet`).
- Dùng thành thạo các kiểu cơ bản và hiểu **zero value**.
- Chọn đúng giữa `var` và `:=`, nhận diện **shadowing**.
- Tạo enum bằng `iota`, phân biệt hằng **typed / untyped**.
- Viết mọi dạng `for` (kể cả `range` trên số nguyên, label), `if` với câu lệnh khởi tạo, `switch`.
- Chuyển kiểu an toàn, tránh overflow, truncation và bẫy `string(int)`.

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [Hello World](01_hello_world) | `package main`, `func main`, `go run` vs `go build`, `gofmt`, `go vet` | [hello-world](https://gobyexample.com/hello-world) |
| 02 | [Values](02_values) | string/int/float/bool, họ kiểu số, `byte`/`rune`, zero value, chia nguyên, so sánh float | [values](https://gobyexample.com/values) |
| 03 | [Variables](03_variables) | `var` vs `:=`, multiple assignment, `_`, shadowing, escape analysis | [variables](https://gobyexample.com/variables) |
| 04 | [Constants](04_constants) | `const`, untyped vs typed, `iota` (enum, bit flag, KB/MB), overflow lúc compile | [constants](https://gobyexample.com/constants) |
| 05 | [For](05_for) | 4 dạng `for`, `range` int (1.22), labeled break/continue, loop var per-iteration (1.22) | [for](https://gobyexample.com/for) |
| 06 | [If/Else](06_if_else) | `if` với init statement, early return / guard clause, `min`/`max` | [if-else](https://gobyexample.com/if-else) |
| 07 | [Switch](07_switch) | nhiều giá trị/case, switch không điều kiện, `fallthrough`, type switch | [switch](https://gobyexample.com/switch) |
| 08 | [Type conversion](08_type_conversion) | `T(v)`, overflow/wrap-around, float→int truncation, `string(int)`, `strconv` | Nguồn: bổ sung |

## Tóm tắt lý thuyết

```go
// Chương trình tối thiểu
package main
import "fmt"
func main() { fmt.Println("hello") }

// Biến
var a int            // zero value: 0
var b = "x"          // suy luận kiểu
c := 3.14            // chỉ trong hàm
x, y := 1, 2
x, y = y, x          // hoán đổi

// Zero value: 0, 0.0, false, "", nil (pointer/slice/map/chan/func/interface)

// Hằng + iota
type Weekday int
const (
    Sunday Weekday = iota // 0
    Monday                // 1
)
const (
    _  = iota
    KB = 1 << (10 * iota) // 1024
    MB                    // 1048576
)

// For — vòng lặp duy nhất
for i := 0; i < n; i++ {}
for cond {}           // while
for {}                // vô hạn
for i := range 10 {}  // Go 1.22
outer:
for ... { for ... { break outer } }

// If với init statement
if v, err := strconv.Atoi(s); err != nil { ... } else { use(v) }

// Switch
switch {
case score >= 90: return "A"
default:          return "F"
}
switch v := x.(type) { case int: ...; case string: ... }

// Chuyển kiểu: luôn tường minh
f := float64(i); u := uint8(300) // 44 (wrap)
n, err := strconv.Atoi("42");  s := strconv.Itoa(42)
```

| Kiểu | Kích thước | Ghi chú |
|------|-----------|---------|
| `int`, `uint` | 32/64 bit theo nền tảng | dùng mặc định cho số nguyên |
| `int8..int64`, `uint8..uint64` | cố định | `byte` = `uint8` |
| `rune` | `int32` | một Unicode code point |
| `float32`, `float64` | IEEE 754 | literal `3.14` mặc định là `float64` |
| `string` | header 16 byte | bất biến, chứa byte UTF-8 |

## Gotchas

1. **Import / biến local không dùng là lỗi biên dịch**, không phải warning.
2. **Chia nguyên cắt phần thập phân**: `7/2 == 3`, `-7/2 == -3`; `-7 % 3 == -1`.
3. **So sánh float bằng `==`** gần như luôn sai: `0.1+0.2 != 0.3` (với biến). Dùng epsilon.
4. **Shadowing `err`**: `:=` trong khối con tạo biến mới, lỗi bên ngoài vẫn `nil`.
5. **Integer overflow im lặng lúc runtime** (`int8(127)+1 == -128`), nhưng với hằng thì lỗi compile.
6. **`int(3.99) == 3`** (cắt về 0, không làm tròn); dùng `math.Round`.
7. **`string(65) == "A"`**, không phải `"65"` — dùng `strconv.Itoa`.
8. **`break` trong `switch`/`select` không thoát `for`** — cần label.
9. Biến vòng lặp là **per-iteration từ Go 1.22** (go.mod `go >= 1.22`); code cũ có `i := i` là không còn cần.
10. Go **không tự fallthrough** giữa các case; `fallthrough` bỏ qua điều kiện của case sau.
11. `time.Sleep(n * time.Second)` lỗi nếu `n` là biến `int` — cần `time.Duration(n)`.

## Câu hỏi tự kiểm tra

<details><summary>1. Khác nhau giữa <code>go run</code> và <code>go build</code>?</summary>

`go run` biên dịch vào thư mục tạm rồi chạy ngay và không giữ binary; `go build` tạo file thực thi (static binary) để phân phối, có thể cross-compile bằng `GOOS`/`GOARCH`.
</details>

<details><summary>2. Zero value của <code>string</code>, <code>*int</code>, <code>[]int</code>, <code>map[string]int</code> là gì?</summary>

`""`, `nil`, `nil`, `nil`. Đọc nil map/slice an toàn; ghi vào nil map thì panic.
</details>

<details><summary>3. Đoạn <code>x, err := f(); y, err := g()</code> có hợp lệ không?</summary>

Có — `:=` chỉ cần ít nhất một biến mới ở vế trái (`y`), `err` được gán lại. Nhưng nếu câu thứ hai nằm trong khối con thì `err` là biến MỚI (shadowing).
</details>

<details><summary>4. Vì sao <code>var d time.Duration = 2 * time.Second</code> hợp lệ nhưng <code>n := 2; n * time.Second</code> thì không?</summary>

`2` là hằng **untyped**, tự nhận kiểu `time.Duration` theo ngữ cảnh. `n` là biến kiểu `int`, Go không chuyển kiểu ngầm giữa `int` và `time.Duration`.
</details>

<details><summary>5. Giá trị của <code>KB, MB</code> trong khối <code>const ( _ = iota; KB = 1 &lt;&lt; (10 * iota); MB )</code>?</summary>

`KB = 1 << 10 = 1024`, `MB = 1 << 20 = 1048576`. Dòng `MB` lặp lại biểu thức trước với `iota = 2`.
</details>

<details><summary>6. Làm sao thoát cả hai vòng lặp lồng nhau?</summary>

Đặt label trước vòng ngoài (`outer:`) rồi `break outer`. Hoặc tách thành hàm và `return`.
</details>

<details><summary>7. Trước và sau Go 1.22, đoạn tạo 3 closure trong <code>for i := 0; i &lt; 3; i++</code> rồi gọi chúng in ra gì?</summary>

Trước 1.22: `3 3 3` (dùng chung một biến `i`). Từ 1.22: `0 1 2` (mỗi lần lặp có biến riêng).
</details>

<details><summary>8. <code>uint8(-1)</code> với biến <code>n := -1</code> cho ra gì? Còn với hằng <code>uint8(-1)</code>?</summary>

Với biến: `255` (wrap-around). Với hằng: lỗi compile `constant -1 overflows uint8`.
</details>

## Bài tập

Thư mục: [`exercises/01_basics`](../../exercises/01_basics) — 8 bài từ dễ đến khó (Abs, FizzBuzz, Grade, SumDigits, IsPrime, ToInt8, CollatzSteps, HumanSize).

```bash
go test ./exercises/01_basics/                 # chấm bài của bạn (fail cho tới khi làm xong)
go test -v -run TestGrade ./exercises/01_basics/  # chấm một bài
go test -tags solution ./exercises/01_basics/  # chạy lời giải mẫu (luôn pass)
```

## Checklist hoàn thành

- [ ] Chạy được cả 8 bài học và đọc hiểu mọi `// GOTCHA`.
- [ ] Làm xong "BÀI TẬP NHỎ" ở cuối mỗi bài.
- [ ] Giải thích được zero value, shadowing, untyped constant cho người khác.
- [ ] Viết được enum với `iota` + method `String()`.
- [ ] `go test ./exercises/01_basics/` PASS toàn bộ.
- [ ] Trả lời được tất cả câu hỏi tự kiểm tra mà không mở đáp án.
