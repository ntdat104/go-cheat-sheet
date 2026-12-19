# Chặng 04 — Types: pointer, struct, method, interface

**Vì sao chặng này quan trọng?** Go không có class hay kế thừa. Toàn bộ "OOP kiểu Go" được xây
từ 4 viên gạch: **struct** (dữ liệu), **method** (hành vi gắn vào kiểu), **interface** (hợp đồng
ngầm định) và **embedding** (composition). Hiểu sai value vs pointer receiver hay bẫy nil interface
là nguồn bug và câu hỏi phỏng vấn kinh điển. Mọi chặng sau (error, generics, concurrency, I/O)
đều dựa trên những khái niệm này.

## Mục tiêu

Sau chặng này bạn có thể:

- Giải thích Go "luôn truyền theo giá trị" và khi nào cần pointer.
- Thiết kế struct có zero value hữu dụng, dùng struct tags, so sánh struct.
- Chọn đúng value/pointer receiver và hiểu method set quyết định việc thoả interface.
- Viết interface nhỏ, áp dụng "accept interfaces, return structs", tránh bẫy nil interface.
- Dùng type assertion, type switch, enum với `iota`, struct/interface embedding đúng cách.

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [Pointers](01_pointers/main.go) | `&`, `*`, `new`, nil pointer, không có pointer arithmetic | [pointers](https://gobyexample.com/pointers) |
| 02 | [Structs](02_structs/main.go) | literal, anonymous struct, so sánh, tags, zero value hữu dụng | [structs](https://gobyexample.com/structs) |
| 03 | [Methods](03_methods/main.go) | value vs pointer receiver, method set, method value | [methods](https://gobyexample.com/methods) |
| 04 | [Interfaces](04_interfaces/main.go) | implicit, Stringer/Reader, nil interface, `any` | [interfaces](https://gobyexample.com/interfaces) |
| 05 | [Type assertions & switches](05_type_assertions_and_switches/main.go) | `x.(T)`, comma-ok, type switch, interface embedding | bổ sung |
| 06 | [Enums](06_enums/main.go) | `iota`, Stringer, bit flags, validate/parse | [enums](https://gobyexample.com/enums) |
| 07 | [Struct embedding](07_struct_embedding/main.go) | promotion, shadowing, nhúng interface | [struct-embedding](https://gobyexample.com/struct-embedding) |

Chạy một bài: `go run ./lessons/04_types/01_pointers`

## Tóm tắt lý thuyết

### Pointer

```go
x := 10
p := &x        // *int
*p = 20        // x == 20
n := new(int)  // *int trỏ tới 0
var q *int     // nil — dereference sẽ panic
```

- Go **luôn sao chép** đối số. Pointer cho phép hàm sửa dữ liệu của caller.
- Trả về `&local` là an toàn (escape analysis đưa biến lên heap).
- Không có `p++`/`p+1`. Slice/map/chan/func đã là "tham chiếu" → hiếm khi cần pointer tới chúng.

### Struct

```go
type User struct {
    ID    int    `json:"id"`
    Email string `json:"email,omitempty"`
}
u := User{ID: 1}                  // literal theo tên field (nên dùng)
p := &User{ID: 2}                 // p.ID tự dereference
tmp := struct{ A int }{1}         // anonymous struct
u == User{ID: 1}                  // so sánh được nếu mọi field comparable
```

Zero value hữu dụng: `var b bytes.Buffer`, `var mu sync.Mutex` dùng ngay — hãy thiết kế struct của bạn tương tự (lazy init map bên trong method).

### Method & method set

```go
func (r Rect) Area() float64 { ... }   // value receiver: nhận bản sao
func (r *Rect) Scale(k float64) { ... } // pointer receiver: sửa bản gốc
```

| Kiểu | Method set |
|------|-----------|
| `T`  | method receiver `T` |
| `*T` | method receiver `T` **và** `*T` |

→ Nếu `Scale` dùng pointer receiver thì chỉ `*Rect` (không phải `Rect`) thoả interface có `Scale`.
Quy tắc chọn: cần sửa / struct lớn / chứa Mutex / các method khác đã là pointer → **pointer receiver**. Khi phân vân → pointer.

### Interface

```go
type Shape interface{ Area() float64 }
var _ Shape = Rect{}               // kiểm tra tại compile time
func Total(ss []Shape) float64     // accept interfaces
func NewStore() *Store             // return structs
```

- Implement **ngầm định** — không có `implements`.
- Giá trị interface = (dynamic type, dynamic value). Chỉ `== nil` khi **cả hai** đều nil.
- `any` = `interface{}`.

### Type assertion / switch

```go
s := v.(string)            // panic nếu sai
s, ok := v.(string)        // an toàn
switch x := v.(type) {
case int:    // x là int
case error:  // x là error
}
```

### Enum với iota

```go
type Color int
const (
    ColorUnknown Color = iota // 0 = "chưa đặt"
    ColorRed
    ColorGreen
)
type Perm uint8
const (Read Perm = 1 << iota; Write; Exec) // bit flags
```

### Embedding

```go
type Base struct{ ID int }
func (b Base) Key() string { ... }
type User struct {
    Base          // field & method được "promote" lên User
    Name string
}
u.ID; u.Key(); u.Base.ID
```

Embedding là **composition**, không phải kế thừa: method của `Base` luôn chạy với receiver `Base`.

## Gotchas

1. **Bẫy nil interface**: `var p *MyErr = nil; var err error = p; err != nil` → `true`! Luôn `return nil` tường minh.
2. Gán/range struct là **sao chép**: `for _, v := range items { v.X++ }` không sửa slice.
3. Không gọi được pointer method trên giá trị không addressable: `m["k"].Scale(2)`, `Rect{}.Scale(2)`.
4. Struct chứa slice/map/func **không** so sánh bằng `==` được và không làm map key được.
5. Field unexported bị `encoding/json` bỏ qua; tag sai cú pháp bị bỏ qua lặng lẽ (`go vet` bắt được).
6. Struct chứa `sync.Mutex` không được sao chép (vet: `copylocks`) → dùng pointer receiver.
7. `x.(T)` sai kiểu sẽ panic — dùng comma-ok khi không chắc chắn.
8. Type switch: case interface rộng đặt trước sẽ "nuốt" các case cụ thể phía sau.
9. Go enum không "đóng": `Color(99)` hợp lệ về kiểu → cần `IsValid()`; chèn hằng vào giữa khối iota làm đổi giá trị đã lưu.
10. Embedding không có virtual method; nhúng interface mà để nil → panic khi gọi method chưa ghi đè.
11. Nhúng `sync.Mutex` làm lộ `Lock/Unlock` ra API public.

## Câu hỏi tự kiểm tra

<details>
<summary>1. Go truyền tham số theo giá trị hay tham chiếu?</summary>

Luôn theo giá trị. Khi truyền pointer, slice, map..., giá trị được sao chép là pointer/header —
nên bên trong vẫn truy cập được cùng dữ liệu bên dưới.
</details>

<details>
<summary>2. Vì sao <code>var s Scaler = rect</code> lỗi nhưng <code>var s Scaler = &amp;rect</code> chạy được, khi <code>Scale</code> có pointer receiver?</summary>

Method set của `Rect` không chứa method có receiver `*Rect`. Interface giữ bản sao giá trị; nếu cho
phép gọi pointer method trên bản sao thì thay đổi sẽ biến mất, nên Go chặn từ compile time.
</details>

<details>
<summary>3. Hàm <code>func f() error { var e *MyErr; return e }</code> trả về gì? <code>f() == nil</code>?</summary>

Trả về interface error có dynamic type `*MyErr` và value nil, nên `f() == nil` là `false`. Sửa: `return nil`.
</details>

<details>
<summary>4. "Accept interfaces, return structs" nghĩa là gì và lợi ích?</summary>

Tham số nhận interface nhỏ nhất cần thiết (dễ test, linh hoạt); trả về kiểu cụ thể để caller dùng
đầy đủ API và tự định nghĩa interface riêng. Interface thuộc về phía người dùng.
</details>

<details>
<summary>5. Khác nhau giữa <code>v.(T)</code> và <code>v, ok := x.(T)</code>?</summary>

Dạng một giá trị panic nếu sai kiểu; dạng comma-ok trả `ok=false` và zero value của T.
</details>

<details>
<summary>6. Làm sao để zero value của enum mang nghĩa "chưa đặt"?</summary>

Đặt hằng đầu tiên `Unknown = iota` (0) hoặc `_ = iota` rồi bắt đầu từ 1, kèm `IsValid()`.
</details>

<details>
<summary>7. Dog nhúng Animal, cả hai có Speak(). Animal.Intro() gọi a.Speak(). dog.Intro() in gì?</summary>

In theo `Animal.Speak`, vì `Intro` có receiver là `Animal` — không có dispatch động như OOP.
Muốn đa hình phải dùng interface.
</details>

<details>
<summary>8. Khi nào struct dùng được làm key của map?</summary>

Khi mọi field đều comparable (không có slice, map, func).
</details>

## Bài tập

Thư mục: [`exercises/04_types`](../../exercises/04_types) — 8 bài: Swap, Rect methods, Shape interface,
Weekday enum, Perm bit flags, Describe (type switch), CountingReader (embedding), Inventory (tổng hợp).

```bash
go test ./exercises/04_types/                  # chấm bài của bạn
go test -tags solution ./exercises/04_types/   # chạy lời giải mẫu
```

## Checklist hoàn thành

- [ ] Chạy và đọc hiểu cả 7 bài học, làm phần BÀI TẬP NHỎ cuối mỗi bài.
- [ ] Giải thích được method set của `T` và `*T`.
- [ ] Tự viết lại ví dụ bẫy nil interface mà không xem bài.
- [ ] Biết khi nào dùng type switch và khi nào nên thêm method vào interface.
- [ ] `go test ./exercises/04_types/` PASS toàn bộ.
