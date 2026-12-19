# Chặng 15 — Mastery: vượt ra ngoài cú pháp

Biết cú pháp chỉ là bước đầu. Để viết Go ở mức production và trả lời được các câu hỏi phỏng vấn senior, bạn cần hiểu **code được tổ chức thế nào** (package, module), **chạy thế nào** (runtime, scheduler, GC, bộ nhớ), **viết sao cho "ra chất Go"** (idioms, thiết kế API) và **khi nào phá rào** (reflection, unsafe, cgo) một cách có ý thức. Chặng này không có trong gobyexample — tất cả là nội dung bổ sung.

## Mục tiêu

- Tổ chức code thành package/module đúng chuẩn, dùng thành thạo `go mod`, `internal/`, hiểu thứ tự khởi tạo.
- Đọc/ghi struct bằng `reflect`, đọc struct tags, và biết khi nào **không** dùng reflection.
- Đo đạc và tối ưu bộ nhớ/hiệu năng: escape analysis, preallocate, `strings.Builder`, `sync.Pool`, pprof, GOGC/GOMEMLIMIT.
- Thiết kế API kiểu Go: constructor, functional options, zero value hữu dụng, interface nhỏ ở phía consumer.
- Giải thích được mô hình G-M-P, memory model happens-before, dùng `runtime/trace`.
- Hiểu bố cục bộ nhớ struct (alignment/padding), quy tắc `unsafe.Pointer` và cái giá của cgo.

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [packages_and_modules](01_packages_and_modules/) | exported/unexported, `internal/`, `init()` & thứ tự khởi tạo, go.mod/go.sum, `go get/tidy`, `go work` | bổ sung |
| 02 | [reflection](02_reflection/) | `TypeOf/ValueOf`, Type vs Kind, struct tags, `Elem/CanSet`, `Call`, `DeepEqual` | bổ sung |
| 03 | [memory_and_performance](03_memory_and_performance/) | stack/heap, `-gcflags=-m`, prealloc, Builder, `sync.Pool`, pprof, GOGC/GOMEMLIMIT | bổ sung |
| 04 | [go_idioms_and_design](04_go_idioms_and_design/) | functional options, zero value, accept interfaces return structs, naming, Go proverbs | bổ sung |
| 05 | [runtime_and_scheduler](05_runtime_and_scheduler/) | G-M-P, `GOMAXPROCS`, `NumGoroutine`, `Gosched`, happens-before, `runtime/trace` | bổ sung |
| 06 | [unsafe_and_cgo_overview](06_unsafe_and_cgo_overview/) | `Sizeof/Alignof/Offsetof`, padding, `unsafe.Pointer`, cgo | bổ sung |

Sau chặng này, làm các **capstone project** trong [`projects/`](../../projects/).

## Tóm tắt lý thuyết

### Package & module

```go
// Viết Hoa = exported (public), viết thường = unexported (private trong package).
package geometry
func Area() float64   // geometry.Area() dùng được từ package khác
func round() float64  // chỉ dùng trong geometry
```

- Import path = `module path` + thư mục: `go-cheat-sheet/lessons/15_mastery/01_packages_and_modules/internal/geometry`.
- `a/b/internal/x` chỉ được import bởi code trong `a/b/...`.
- Khởi tạo: package phụ thuộc → biến package (theo phụ thuộc) → `init()` (theo thứ tự file, thứ tự khai báo) → `main()`.
- `go mod init`, `go get pkg@v1.2.3`, `go get pkg@none`, `go mod tidy`, `go work init ./a ./b`. Commit cả `go.mod` lẫn `go.sum`.
- Module v2+: path phải có hậu tố `/v2`. Go dùng Minimal Version Selection.

### Reflection

```go
t := reflect.TypeOf(x)                 // Type: main.Celsius; t.Kind(): float64
v := reflect.ValueOf(&u).Elem()        // phải qua pointer mới Set được
f, _ := t.FieldByName("Name"); f.Tag.Get("json")
v.FieldByName("Name").SetString("An")  // panic nếu không CanSet / sai Kind
reflect.ValueOf(u).MethodByName("Greet").Call([]reflect.Value{reflect.ValueOf("Hi")})
```

### Bộ nhớ & hiệu năng

```bash
go build -gcflags=-m ./...                       # escape analysis
go test -bench=. -benchmem -cpuprofile cpu.out   # benchmark + profile
go tool pprof -http=:8080 cpu.out                # xem flame graph
GODEBUG=gctrace=1 GOGC=200 GOMEMLIMIT=512MiB ./app
```

```go
s := make([]T, 0, n)          // prealloc khi biết trước số phần tử
m := make(map[K]V, n)
var b strings.Builder; b.Grow(n)
var pool = sync.Pool{New: func() any { return new(bytes.Buffer) }}
testing.AllocsPerRun(100, f)  // đếm số lần cấp phát
```

### Idioms

```go
type Option func(*Server)
func WithTimeout(d time.Duration) Option { return func(s *Server) { s.timeout = d } }
func NewServer(addr string, opts ...Option) (*Server, error)  // return struct

type userFinder interface{ Find(id int) (string, error) }     // interface ở consumer
var _ userFinder = (*UserStore)(nil)                           // kiểm tra lúc compile
```

### Runtime

- **G** goroutine, **M** OS thread, **P** processor (số P = `GOMAXPROCS`). Work stealing, handoff khi syscall, netpoller cho I/O mạng, preemption bất đồng bộ (Go 1.14+).
- Happens-before: gửi channel → nhận xong; `close` → nhận do đóng; `Unlock` → `Lock` kế tiếp; `wg.Done` → `wg.Wait` trả về; atomic là sequentially consistent.
- `trace.Start(f)` / `go test -trace` → `go tool trace trace.out`.

### unsafe

```go
unsafe.Sizeof(x); unsafe.Alignof(x); unsafe.Offsetof(s.f)
// xếp field từ alignment lớn → nhỏ để giảm padding
unsafe.String(unsafe.SliceData(b), len(b))  // []byte → string không copy (b không được sửa sau đó)
```

## Gotchas

1. `init()` chạy ngầm, khó test — chỉ dùng cho đăng ký/khởi tạo tĩnh.
2. `replace` trong go.mod của **dependency** bị bỏ qua; chỉ main module có hiệu lực.
3. `reflect.ValueOf(x)` là bản sao → `CanSet() == false`. Phải `ValueOf(&x).Elem()`.
4. `Value.Interface()` trên field unexported → panic.
5. `make([]int, n)` rồi `append` → được `2n` phần tử.
6. Sub-slice nhỏ của slice lớn giữ cả mảng gốc → dùng `slices.Clone`.
7. Luôn `Reset()` object lấy từ `sync.Pool`; Pool không phải cache.
8. Gán giá trị vào `any`/interface thường gây escape lên heap.
9. Struct có `sync.Mutex` không được copy (go vet `copylocks`).
10. Không dùng `Sleep`/`Gosched` để đồng bộ; biến cờ `bool` thường giữa goroutine là data race.
11. `wg.Wait()` trả về không có nghĩa goroutine đã thoát hẳn khỏi runtime (chỉ là Done đã chạy).
12. Lưu `uintptr` rồi mới đổi lại `unsafe.Pointer` → GC có thể đã dời/thu hồi object.

## Câu hỏi tự kiểm tra

1. Package `a/internal/b` có thể được import từ `a/c/main.go` không? Từ `x/main.go` thì sao?
   <details><summary>Đáp án</summary>Có với <code>a/c</code> (nằm trong cây <code>a/</code>). Không với <code>x/</code> — compiler báo "use of internal package not allowed".</details>
2. Thứ tự: biến package, `init()`, `main()`, package được import — cái nào chạy trước?
   <details><summary>Đáp án</summary>Package được import (đệ quy) → biến package của package hiện tại (theo phụ thuộc) → các <code>init()</code> → <code>main()</code>. Mỗi package chỉ khởi tạo một lần.</details>
3. `go.sum` dùng để làm gì? Có nên commit không?
   <details><summary>Đáp án</summary>Chứa hash mật mã của từng version module để build tái lập và chống giả mạo. Có, luôn commit.</details>
4. Khác nhau giữa `reflect.Type` và `reflect.Kind`?
   <details><summary>Đáp án</summary>Type là kiểu cụ thể (vd <code>main.Celsius</code>), Kind là loại nền (vd <code>float64</code>). Nhiều Type có thể chung một Kind.</details>
5. Vì sao biến local trả về bằng `&p` lại nằm trên heap?
   <details><summary>Đáp án</summary>Vì nó phải sống sau khi hàm return; escape analysis phát hiện con trỏ "thoát" khỏi hàm nên cấp phát trên heap.</details>
6. GOGC và GOMEMLIMIT khác nhau thế nào?
   <details><summary>Đáp án</summary>GOGC đặt tỉ lệ tăng heap trước khi GC tiếp theo (100 = gấp đôi heap sống). GOMEMLIMIT là giới hạn mềm tổng bộ nhớ — GC chạy dày hơn khi gần chạm. Trong container thường đặt GOMEMLIMIT ~90% limit.</details>
7. "Accept interfaces, return structs" nghĩa là gì?
   <details><summary>Đáp án</summary>Tham số nhận interface nhỏ (linh hoạt, dễ test); giá trị trả về là kiểu cụ thể để caller có đủ method và thêm method không gây breaking change.</details>
8. Vì sao interface nên được định nghĩa ở phía consumer?
   <details><summary>Đáp án</summary>Consumer biết mình cần method nào; interface nhỏ đúng nhu cầu, implicit implementation giúp producer không phụ thuộc consumer, dễ fake khi test.</details>
9. G, M, P là gì? Chuyện gì xảy ra khi goroutine gọi syscall chặn?
   <details><summary>Đáp án</summary>G = goroutine, M = OS thread, P = ngữ cảnh lập lịch (số lượng = GOMAXPROCS). Khi syscall chặn, M bị chặn cùng G, P được chuyển cho M khác để tiếp tục chạy G khác.</details>
10. Tại sao `for !flag {}` với `flag bool` sửa từ goroutine khác là sai?
    <details><summary>Đáp án</summary>Không có happens-before → data race; compiler có thể đưa phép đọc ra khỏi vòng lặp khiến lặp vô hạn. Dùng <code>atomic.Bool</code>, channel hoặc mutex.</details>
11. `struct{a bool; b int64; c bool}` có kích thước bao nhiêu trên 64-bit? Sắp xếp thế nào cho nhỏ hơn?
    <details><summary>Đáp án</summary>24 byte (1+7 đệm, 8, 1+7 đệm). Xếp <code>b, a, c</code> → 16 byte.</details>
12. Khi nào nên tránh cgo?
    <details><summary>Đáp án</summary>Hầu hết các trường hợp: gọi C tốn chi phí, mất cross-compile dễ dàng và static binary, khó debug/profile. Chỉ dùng khi không có giải pháp Go thuần.</details>

## Bài tập

Thư mục: [`exercises/15_mastery`](../../exercises/15_mastery/) — 7 bài: `JSONFieldNames`, `SetField`, `JoinWords` (≤1 alloc), `StructSize` (padding), functional options `NewClient`, `ParallelSum` (-race), `Validate` (tổng hợp).

```bash
go test ./exercises/15_mastery/                        # chấm bài của bạn
go test -race -tags solution ./exercises/15_mastery/   # xem lời giải chạy
```

## Checklist hoàn thành

- [ ] Tạo được package con, giải thích `internal/` và thứ tự `init()`
- [ ] Dùng được `go mod tidy`, `go get @version`, `go work`
- [ ] Đọc struct tags và set field bằng reflect; biết thay thế bằng generics/type switch
- [ ] Chạy `-gcflags=-m`, `AllocsPerRun`, ghi và đọc CPU/heap profile
- [ ] Viết constructor với functional options, kiểu có zero value hữu dụng
- [ ] Giải thích G-M-P và happens-before; mở được `go tool trace`
- [ ] Tính được kích thước struct có padding
- [ ] Hoàn thành 7 bài tập, pass `-race`
- [ ] Làm xong ít nhất 1 project trong `projects/`
