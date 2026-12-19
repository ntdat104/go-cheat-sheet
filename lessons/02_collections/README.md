# Chặng 02 — Collections (Array, Slice, Map, String)

Slice và map là hai cấu trúc dữ liệu bạn sẽ dùng **hằng ngày** trong Go — và cũng là nguồn của nhiều bug khó thấy nhất: aliasing khi chia sẻ backing array, ghi vào nil map, phụ thuộc thứ tự duyệt map, cắt đôi ký tự UTF-8. Hiểu đúng mô hình bộ nhớ (slice header = pointer + len + cap) là thứ phân biệt người "biết Go" với người "master Go", và là chủ đề phỏng vấn rất hay gặp.

## Mục tiêu

Sau chặng này bạn có thể:

- Giải thích array là value type, slice là "cửa sổ" nhìn vào backing array.
- Dự đoán chính xác kết quả của `append`, re-slice, `copy`, full slice expression `s[a:b:c]`.
- Phân biệt nil slice / empty slice, nil map / empty map.
- Dùng idiom comma-ok, map làm set/counter, duyệt map theo thứ tự ổn định.
- Dùng package `slices` và `maps` (Go 1.21+, iterator Go 1.23).
- Xử lý chuỗi UTF-8 đúng: byte vs rune, `len` vs `utf8.RuneCountInString`.

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [Arrays](01_arrays) | độ dài là một phần của kiểu, value type, `[...]`, index literal, array làm key, slice→array | [arrays](https://gobyexample.com/arrays) |
| 02 | [Slices](02_slices) | len/cap, append tăng cap, aliasing, `s[a:b:c]`, copy/clone, nil vs empty, package `slices` | [slices](https://gobyexample.com/slices) |
| 03 | [Maps](03_maps) | comma-ok, `delete`/`clear`, nil map, thứ tự ngẫu nhiên, không an toàn concurrent, package `maps` | [maps](https://gobyexample.com/maps) |
| 04 | [Range over built-in types](04_range_over_built_in_types) | range slice/array/map/string/chan/int, value là bản sao, biểu thức range tính 1 lần | [range-over-built-in-types](https://gobyexample.com/range-over-built-in-types) |
| 05 | [Strings and runes](05_strings_and_runes) | byte vs rune, UTF-8, `len` vs `RuneCountInString`, `DecodeRuneInString`, `strings.Builder` | [strings-and-runes](https://gobyexample.com/strings-and-runes) |

## Tóm tắt lý thuyết

```go
// Array: kích thước cố định, value type (gán = copy)
a := [3]int{1, 2, 3}; b := [...]int{1, 3: 9}   // [1 0 0 9]

// Slice: header {ptr, len, cap} trỏ vào backing array
s := make([]int, 0, 10)       // len 0, cap 10
s = append(s, 1, 2)           // LUÔN gán lại kết quả append
t := s[1:2]                   // chia sẻ backing array với s
u := s[1:2:2]                 // cap = 1 → append vào u sẽ cấp phát mới
c := slices.Clone(s)          // bản sao độc lập
n := copy(dst, src)           // copy min(len(dst), len(src))
len(s) == 0                   // kiểm tra rỗng (đừng dùng s == nil)

// Package slices (1.21+)
slices.Sort(s); slices.Contains(s, v); slices.Index(s, v)
slices.Insert(s, i, v...); slices.Delete(s, i, j); slices.DeleteFunc(s, pred)
slices.SortFunc(s, func(a, b T) int { return cmp.Compare(a.X, b.X) })

// Map
m := map[string]int{"a": 1}
v, ok := m["k"]               // comma-ok
m["k"]++                      // zero value giúp đếm
delete(m, "k"); clear(m)
for _, k := range slices.Sorted(maps.Keys(m)) {}  // duyệt có thứ tự (1.23)
maps.Clone(m); maps.Copy(dst, src); maps.Equal(a, b)

// String
len("Việt")                        // 6 byte
utf8.RuneCountInString("Việt")     // 4 rune
for i, r := range s {}             // i = byte offset, r = rune
[]rune(s); []byte(s); string(rs)   // chuyển đổi (copy)
var sb strings.Builder; sb.WriteString("x")
```

**Mô hình bộ nhớ slice:**

```
arr:  [ 0 | 1 | 2 | 3 | 4 | 5 ]
           ^-------^             sub := arr[1:3]  → len 2, cap 5
           ^---------------^     sub[:4] hợp lệ (re-slice tới cap)
```

## Gotchas

1. **Quên gán kết quả `append`** (`append(s, x)` không có `s =`) — compiler báo lỗi "value not used", nhưng `append` trong hàm thì caller không thấy phần tử mới.
2. **Aliasing**: `t := s[1:3]; t = append(t, 99)` có thể ghi đè `s[3]` nếu còn cap. Dùng `s[1:3:3]` hoặc `slices.Clone`.
3. **`make([]int, n)` rồi `append`** → n số 0 ở đầu. Muốn cấp phát trước dùng `make([]int, 0, n)`.
4. **Ghi vào nil map → panic**. Đọc/len/delete/range trên nil map thì an toàn.
5. **Thứ tự duyệt map là ngẫu nhiên** (cố ý). Sort key nếu cần ổn định.
6. **Map không an toàn concurrent**: ghi đồng thời gây `fatal error` (không recover được). Dùng `sync.Mutex`/`sync.Map`.
7. **`for _, v := range items { v.X = 1 }`** không sửa slice — `v` là bản sao. Dùng `items[i].X`.
8. **`m["k"].Field = 1`** với map value là struct → lỗi compile (value không addressable).
9. **`s[i]` của string là byte**, `len(s)` là số byte; cắt chuỗi theo byte có thể làm hỏng UTF-8.
10. **nil slice → JSON `null`**, empty slice → `[]`.
11. **Giữ sub-slice nhỏ của slice rất lớn** làm cả backing array không được GC.
12. **`copy` vào slice len 0** không copy gì (copy dựa trên `len`, không phải `cap`).

## Câu hỏi tự kiểm tra

<details><summary>1. <code>[3]int</code> và <code>[4]int</code> có cùng kiểu không? Gán array cho biến khác thì sao?</summary>

Khác kiểu (độ dài là một phần của kiểu). Gán array là copy toàn bộ phần tử.
</details>

<details><summary>2. <code>s := []int{1,2,3,4,5}; t := s[1:3]</code>. <code>len(t)</code>, <code>cap(t)</code> là bao nhiêu? Sau <code>t = append(t, 99)</code> thì <code>s</code> là gì?</summary>

`len 2`, `cap 4`. Vì còn cap, append ghi vào backing array: `s = [1 2 3 99 5]`.
</details>

<details><summary>3. Làm sao để append vào <code>t</code> không ảnh hưởng <code>s</code>?</summary>

Dùng full slice expression `t := s[1:3:3]` (cap = 2) hoặc `t := slices.Clone(s[1:3])`.
</details>

<details><summary>4. nil slice và empty slice khác nhau ở đâu trong thực tế?</summary>

Cả hai đều có `len 0`, append/range bình thường. Khác ở `s == nil` và khi encode JSON (`null` vs `[]`). Luôn kiểm tra rỗng bằng `len(s) == 0`.
</details>

<details><summary>5. Phân biệt "key không tồn tại" và "value bằng 0" trong map thế nào?</summary>

Dùng comma-ok: `v, ok := m[k]`; `ok == false` nghĩa là không tồn tại.
</details>

<details><summary>6. Tại sao không nên viết test dựa trên thứ tự <code>for k := range m</code>?</summary>

Runtime cố ý ngẫu nhiên hóa thứ tự duyệt map để code không phụ thuộc vào nó. Cần thứ tự thì `slices.Sorted(maps.Keys(m))`.
</details>

<details><summary>7. <code>len("Hà Nội")</code> bằng bao nhiêu? Đếm ký tự thế nào?</summary>

`9` (byte). Đếm ký tự: `utf8.RuneCountInString(s)` = 6, hoặc `len([]rune(s))`.
</details>

<details><summary>8. <code>for i, r := range "aé"</code> cho ra những cặp (i, r) nào?</summary>

`(0, 'a')`, `(1, 'é')` — `i` là byte offset; nếu có rune tiếp theo nó sẽ bắt đầu ở offset 3 vì `é` chiếm 2 byte.
</details>

## Bài tập

Thư mục: [`exercises/02_collections`](../../exercises/02_collections) — 7 bài (Reverse, Unique, ReverseString, WordFreq, Chunk, Transpose, TopKWords).

```bash
go test ./exercises/02_collections/                 # chấm bài của bạn
go test -v -run TestChunk ./exercises/02_collections/  # chấm một bài
go test -tags solution ./exercises/02_collections/  # chạy lời giải mẫu
```

## Checklist hoàn thành

- [ ] Chạy được cả 5 bài và tự dự đoán output trước khi chạy.
- [ ] Vẽ được sơ đồ slice header + backing array cho một ví dụ aliasing.
- [ ] Biết khi nào dùng `s[a:b:c]`, `slices.Clone`, `make([]T, 0, n)`.
- [ ] Thuộc các hàm hay dùng của `slices` và `maps`.
- [ ] Xử lý chuỗi tiếng Việt đúng (đảo chuỗi, cắt theo ký tự).
- [ ] `go test ./exercises/02_collections/` PASS toàn bộ (kể cả test aliasing của `Chunk`).
