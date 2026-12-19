# Chặng 05 — Generics & Iterators

**Vì sao chặng này quan trọng?** Từ Go 1.18 (generics) và Go 1.23 (range-over-func iterators),
cách viết Go hiện đại thay đổi đáng kể: các package `slices`, `maps`, `cmp`, `iter` đều dựa trên
hai tính năng này. Bạn cần đọc hiểu chúng để dùng stdlib hiệu quả, viết cấu trúc dữ liệu tái sử
dụng được — và quan trọng không kém: biết khi nào **không** nên dùng generics.

## Mục tiêu

Sau chặng này bạn có thể:

- Viết hàm và kiểu generic, hiểu type inference.
- Viết constraint với `any`, `comparable`, `cmp.Ordered`, union `|` và `~T`.
- Viết iterator `iter.Seq`/`iter.Seq2`, adapter lazy (Filter/Map/Take), dùng `iter.Pull`.
- Dùng thành thạo `slices.Collect/Sorted/Values/All`, `maps.Keys/Values/Collect`.

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [Generics](01_generics/main.go) | type parameter, inference, kiểu generic `List[T]`, Map/Filter/Reduce | [generics](https://gobyexample.com/generics) |
| 02 | [Generic constraints](02_generic_constraints/main.go) | union, `~T`, `comparable`, `cmp.Ordered`, Stack/Set, khi nào không dùng | bổ sung |
| 03 | [Range over iterators](03_range_over_iterators/main.go) | `iter.Seq/Seq2`, iterator vô hạn, adapter, `iter.Pull` | [range-over-iterators](https://gobyexample.com/range-over-iterators) |

Chạy một bài: `go run ./lessons/05_generics_iterators/01_generics`

## Tóm tắt lý thuyết

### Hàm & kiểu generic

```go
func Index[S ~[]E, E comparable](s S, v E) int { ... }
Index([]string{"a"}, "a")            // suy luận S, E
Zero[int]()                          // phải ghi rõ khi T chỉ có ở kết quả

type List[T any] struct{ head *node[T] }
func (l *List[T]) Push(v T) { ... }  // receiver giữ [T]
// Method KHÔNG được có type parameter riêng.
```

### Constraint

```go
type Number interface {
    ~int | ~int64 | ~float64          // type set: chỉ dùng làm constraint
}
func Sum[T Number](xs []T) T

any            // mọi kiểu
comparable     // dùng được == (làm key map)
cmp.Ordered    // dùng được < > (số, string)

type StringLike interface { ~string; Len() int } // type set + method
```

- `~int` = mọi kiểu có underlying type `int` (vd `type Score int`).
- Built-in `min`, `max` (Go 1.21), `cmp.Compare`, `cmp.Or` (Go 1.22).

### Iterator (Go 1.23)

```go
type Seq[V any]     func(yield func(V) bool)
type Seq2[K, V any] func(yield func(K, V) bool)

func (l *List[T]) All() iter.Seq[T] {
    return func(yield func(T) bool) {
        for n := l.head; n != nil; n = n.next {
            if !yield(n.val) { return }   // BẮT BUỘC dừng khi yield trả false
        }
    }
}
for v := range l.All() { ... }

slices.Collect(seq)             // Seq -> slice
slices.Sorted(maps.Keys(m))     // key map đã sắp xếp
slices.All(s) / slices.Values(s) / slices.Backward(s)
maps.Collect(seq2)              // Seq2 -> map
strings.SplitSeq(s, ",")        // Go 1.24

next, stop := iter.Pull(seq)    // push -> pull
defer stop()
v, ok := next()
```

### Khi nào KHÔNG dùng generics

- Chỉ cần gọi method → dùng interface thường.
- Chỉ có một kiểu cụ thể dùng thực tế → đừng generic hoá sớm.
- Logic khác nhau theo kiểu (phải type switch bên trong) → sai công cụ.

## Gotchas

1. Interface có union (`Number`) không dùng làm kiểu biến: `var n Number` → compile error.
2. Thiếu `~` thì named type (`type Score int`) không thoả constraint `int`.
3. `List[int]` và `List[string]` là hai kiểu khác nhau hoàn toàn.
4. Không type-assert trực tiếp trên `T`; phải `any(v).(string)`.
5. Method không có type parameter riêng → viết thành hàm tự do.
6. `comparable` chấp nhận interface, nhưng `==` có thể **panic** lúc runtime nếu giá trị động không so sánh được.
7. Iterator gọi `yield` tiếp sau khi nhận `false` → runtime panic.
8. `maps.Keys` trả iterator theo thứ tự ngẫu nhiên → `slices.Sorted` nếu cần ổn định.
9. Quên `stop()` của `iter.Pull` khi không kéo hết → rò rỉ tài nguyên (goroutine/coroutine).

## Câu hỏi tự kiểm tra

<details>
<summary>1. <code>[S ~[]E, E comparable]</code> trong <code>slices.Index</code> nghĩa là gì?</summary>

S là bất kỳ kiểu nào có underlying type `[]E` (kể cả named slice), E phải comparable để dùng `==`.
Nhờ vậy hàm nhận `type IDs []int` và trả về đúng kiểu đó nếu cần.
</details>

<details>
<summary>2. Khi nào compiler không suy luận được type argument?</summary>

Khi type parameter không xuất hiện trong tham số (chỉ ở kết quả), vd `Zero[T]() T` — phải gọi `Zero[int]()`.
</details>

<details>
<summary>3. Khác nhau giữa <code>comparable</code> và <code>cmp.Ordered</code>?</summary>

`comparable` cho phép `==`/`!=` (gồm struct, pointer, channel...). `cmp.Ordered` cho phép `< <= > >=`,
chỉ gồm số nguyên, số thực và string.
</details>

<details>
<summary>4. Điều gì xảy ra khi thân vòng <code>for range seq</code> gặp <code>break</code>?</summary>

Lời gọi `yield` hiện tại trả về `false`; iterator phải `return` ngay. Nếu tiếp tục gọi `yield`, runtime panic.
</details>

<details>
<summary>5. Khi nào nên trả <code>iter.Seq</code> thay vì slice?</summary>

Khi dữ liệu lớn/vô hạn/tốn chi phí sinh, hoặc caller thường dừng sớm, hoặc muốn ghép pipeline lazy.
Dữ liệu nhỏ và caller cần toàn bộ → slice đơn giản hơn.
</details>

<details>
<summary>6. <code>iter.Pull</code> dùng để làm gì?</summary>

Biến iterator dạng push thành hàm `next()` để tự kéo từng giá trị — cần khi duyệt song song nhiều
iterator (zip, merge). Phải gọi `stop()` khi xong.
</details>

<details>
<summary>7. Nêu 2 trường hợp không nên dùng generics.</summary>

Khi interface thường đã đủ (chỉ gọi method); khi chỉ có một kiểu cụ thể; khi cài đặt khác nhau theo kiểu.
</details>

## Bài tập

Thư mục: [`exercises/05_generics_iterators`](../../exercises/05_generics_iterators) — 8 bài: Map, Filter,
Reduce, SumBy/MaxBy (constraint), GroupBy, Stack[T], Range/TakeWhile (iterator), Zip (iter.Pull).

```bash
go test ./exercises/05_generics_iterators/                  # chấm bài của bạn
go test -tags solution ./exercises/05_generics_iterators/   # chạy lời giải mẫu
```

## Checklist hoàn thành

- [ ] Chạy và đọc hiểu cả 3 bài học, làm phần BÀI TẬP NHỎ.
- [ ] Viết được constraint có `~` và giải thích khác biệt khi bỏ `~`.
- [ ] Viết được iterator tôn trọng `yield == false` và một adapter lazy.
- [ ] Dùng `slices.Sorted(maps.Keys(m))` thay cho vòng lặp thủ công.
- [ ] `go test ./exercises/05_generics_iterators/` PASS toàn bộ.
