# Chặng 09 — Xử lý văn bản (Text Processing)

**Vì sao chặng này quan trọng?** Gần như mọi chương trình Go thực tế đều xử lý văn bản: in log,
định dạng báo cáo, parse input người dùng, sắp xếp kết quả, sinh email/HTML từ template, validate
bằng regex, và trên hết là **JSON** — ngôn ngữ chung của API. Nắm vững `fmt`, `strings`, `slices`,
`text/template`, `regexp`, `encoding/json`, `encoding/xml` giúp bạn viết code ngắn, đúng, và tránh
các lỗi kinh điển (UTF-8, XSS, mất chính xác số lớn, ReDoS...).

## Mục tiêu

Sau chặng này bạn có thể:

- Dùng thành thạo họ `Print/Sprint/Fprint`, mọi verb và flag của `fmt`; tự cài `Stringer`/`Formatter`.
- Xử lý chuỗi an toàn với UTF-8 bằng `strings`, `bytes`, `unicode/utf8`; dùng iterator Go 1.24.
- Sắp xếp với `slices.Sort`, `slices.SortFunc`, `cmp.Compare`, nhiều khoá với `cmp.Or`, stable sort.
- Viết template `text/template` và biết khi nào **bắt buộc** dùng `html/template`.
- Viết và hiểu giới hạn của `regexp` (RE2).
- Encode/decode JSON & XML: struct tag, custom marshaler, `RawMessage`, decode chặt, streaming.

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [fmt_package](01_fmt_package/) | Print/Println/Printf, S*/F*, Errorf, Scan/Sscan/Fscan | bổ sung |
| 02 | [string_formatting](02_string_formatting/) | verb `%b %o %x %e %g %q %U`, width/flag, `*`, `%[n]`, Stringer/GoStringer/Formatter | [gobyexample](https://gobyexample.com/string-formatting) |
| 03 | [string_functions](03_string_functions/) | strings.*, Builder, Cut/CutPrefix, SplitSeq/Lines (1.24), bytes, rune vs byte | [gobyexample](https://gobyexample.com/string-functions) |
| 04 | [sorting](04_sorting/) | slices.Sort/IsSorted/BinarySearch/Compact, Sorted(maps.Keys), package sort | [gobyexample](https://gobyexample.com/sorting) |
| 05 | [sorting_by_functions](05_sorting_by_functions/) | SortFunc, cmp.Compare, cmp.Or, SortStableFunc, BinarySearchFunc | [gobyexample](https://gobyexample.com/sorting-by-functions) |
| 06 | [text_templates](06_text_templates/) | action, if/range/with, biến, pipeline, Funcs, define, html/template autoescape | [gobyexample](https://gobyexample.com/text-templates) |
| 07 | [regular_expressions](07_regular_expressions/) | Find*/Submatch/All, named group, Replace, flag `(?i)`, RE2 không backtracking | [gobyexample](https://gobyexample.com/regular-expressions) |
| 08 | [json](08_json/) | Marshal/Unmarshal, tag omitempty/omitzero/`-`/string, RawMessage, custom marshaler, DisallowUnknownFields, streaming | [gobyexample](https://gobyexample.com/json) |
| 09 | [xml](09_xml/) | attr, chardata, innerxml, `a>b>c`, Decoder.Token streaming | [gobyexample](https://gobyexample.com/xml) |

## Tóm tắt lý thuyết

### fmt

```go
fmt.Print(a, b)        // không thêm space giữa 2 string, không xuống dòng
fmt.Println(a, b)      // luôn thêm space + "\n"
s := fmt.Sprintf(...)  // trả về string;  fmt.Fprintf(w, ...) ghi vào io.Writer
err := fmt.Errorf("load %s: %w", name, err) // %w để wrap error

%v %+v %#v %T          // giá trị / có tên field / cú pháp Go / kiểu
%d %b %o %x %X %c %U   // số nguyên ở các cơ số, ký tự, code point
%f %.2f %e %g          // số thực
%s %q %x "% x"         // chuỗi, chuỗi có nháy, hex
%6d %-6s %06.2f %*d %[1]d  // width, căn trái, đệm 0, width động, chỉ số đối số
```

Kiểu có `String() string` (fmt.Stringer) sẽ được `%v`/`%s`/`Println` dùng tự động.

### strings / bytes

```go
strings.Contains / HasPrefix / Index / Count / Split / Fields / Join / Repeat / ReplaceAll / TrimSpace
before, after, ok := strings.Cut("k=v", "=")
rest, ok := strings.CutPrefix(s, "Bearer ")
for part := range strings.SplitSeq(s, ",") {}  // Go 1.24, không cấp phát slice
var sb strings.Builder; sb.WriteString("x"); sb.String()
len(s)                      // số BYTE;  utf8.RuneCountInString(s) // số ký tự
```

### Sắp xếp

```go
slices.Sort(xs)                               // tăng dần, in-place
sorted := slices.Sorted(maps.Keys(m))         // key map có thứ tự
slices.SortFunc(people, func(a, b P) int {    // nhiều khoá
    return cmp.Or(cmp.Compare(a.Dept, b.Dept), cmp.Compare(b.Age, a.Age))
})
slices.SortStableFunc(...)                    // giữ thứ tự gốc khi bằng nhau
```

### Template

```go
var t = template.Must(template.New("x").Funcs(fm).Parse(`{{range .Items}}{{.Name | upper}}{{end}}`))
t.Execute(w, data)        // HTML? → import "html/template" (tự escape theo ngữ cảnh)
```

### Regexp

```go
var re = regexp.MustCompile(`(?P<y>\d{4})-(\d{2})`) // package level, raw string
re.MatchString(s); re.FindAllStringSubmatch(s, -1); re.ReplaceAllString(s, "${y}")
```

### JSON / XML

```go
type U struct {
    ID   int64  `json:"id,string"`
    Name string `json:"name,omitempty"`
    Pass string `json:"-"`
}
b, err := json.Marshal(v);  err = json.Unmarshal(b, &v)
dec := json.NewDecoder(r); dec.DisallowUnknownFields(); dec.Decode(&v)
json.NewEncoder(w).Encode(v)
type P struct { XMLName xml.Name `xml:"plant"`; ID int `xml:"id,attr"` }
```

## Gotchas

1. **`len(s)` là số byte**, không phải số ký tự; `s[i]` là byte; cắt `s[:n]` có thể làm hỏng UTF-8. Dùng `[]rune` hoặc `range`.
2. **`strings.TrimLeft/TrimRight` nhận tập ký tự**, không phải tiền tố: `TrimLeft("google", "go") == "le"`. Muốn bỏ tiền tố → `TrimPrefix`.
3. **`strings.Split("", ",")` trả về `[""]`** (1 phần tử), không phải slice rỗng.
4. **Nối chuỗi bằng `+=` trong vòng lặp** là O(n²) — dùng `strings.Builder`.
5. **`slices.Sort` sửa slice tại chỗ**; slice khác dùng chung mảng nền cũng thay đổi.
6. **Comparator `a - b`** có thể tràn số; dùng `cmp.Compare`. Comparator không nhất quán → kết quả sai mà không báo lỗi.
7. **String so sánh theo byte**: chữ HOA trước chữ thường; chữ có dấu sau `z`.
8. **`text/template` không escape HTML** → sinh HTML từ input người dùng phải dùng `html/template`.
9. **`regexp.MatchString` tìm ở bất kỳ đâu** — validate phải có `^...$`. `\w` chỉ là ASCII; dùng `\p{L}` cho tiếng Việt. RE2 không có `\1`, lookahead/lookbehind.
10. **Số JSON vào `any` thành `float64`** → số > 2^53 mất chính xác; dùng struct có kiểu, `UseNumber()` hoặc tag `,string`.
11. **Chỉ field exported mới vào JSON/XML**; key thừa bị bỏ qua âm thầm (dùng `DisallowUnknownFields` khi cần chặt).
12. **`omitempty` không có tác dụng với struct** (vd. `time.Time`) — dùng `omitzero` (Go 1.24) hoặc con trỏ.
13. **Method `String()` gọi `Sprintf("%v", x)` trên chính nó** → đệ quy vô hạn.

## Câu hỏi tự kiểm tra

<details><summary>1. <code>fmt.Print("a", 1, 2, "b")</code> in ra gì? Vì sao khác <code>Println</code>?</summary>

`a1 2b`. `Print` chỉ chèn space giữa hai toán hạng khi **cả hai** không phải string (1 và 2).
`Println` luôn chèn space: `a 1 2 b`.
</details>

<details><summary>2. Làm sao in bảng thẳng cột khi độ rộng cột chỉ biết lúc chạy?</summary>

Dùng width động `%-*s` và truyền width làm đối số: `fmt.Printf("%-*s|", w, cell)`. Width của `%s` đếm theo rune.
Với bảng phức tạp có thể dùng `text/tabwriter`.
</details>

<details><summary>3. Khác nhau giữa <code>%v</code>, <code>%+v</code>, <code>%#v</code> với struct?</summary>

`{1 2}` / `{x:1 y:2}` / `main.point{x:1, y:2}` — giá trị, thêm tên field, cú pháp Go (kèm tên kiểu).
`%#v` còn phân biệt `[]int(nil)` với `[]int{}`.
</details>

<details><summary>4. Lấy ký tự thứ 3 của chuỗi "Việt" thế nào cho đúng?</summary>

`string([]rune("Việt")[2])` → `"ệ"`. Không dùng `s[2]` (đó là một byte).
</details>

<details><summary>5. Sắp xếp nhân viên theo phòng ban tăng dần, lương giảm dần?</summary>

```go
slices.SortFunc(xs, func(a, b E) int {
    return cmp.Or(cmp.Compare(a.Dept, b.Dept), cmp.Compare(b.Salary, a.Salary))
})
```
</details>

<details><summary>6. Khi nào cần <code>SortStableFunc</code>?</summary>

Khi muốn các phần tử "bằng nhau" theo comparator giữ nguyên thứ tự ban đầu — ví dụ sắp xếp nhiều lượt
theo từng cột, hoặc dữ liệu đã có thứ tự phụ (theo thời gian) cần giữ lại.
</details>

<details><summary>7. Vì sao phải dùng html/template thay vì text/template cho trang web?</summary>

`html/template` tự escape dữ liệu theo ngữ cảnh (nội dung HTML, thuộc tính, URL, JS, CSS) nên chặn được XSS.
`text/template` in nguyên văn, `<script>` của kẻ tấn công sẽ chạy trong trình duyệt nạn nhân.
</details>

<details><summary>8. RE2 là gì, đánh đổi gì?</summary>

Engine regex của Go đảm bảo thời gian tuyến tính theo độ dài input (không backtracking) → miễn nhiễm ReDoS.
Đổi lại không hỗ trợ backreference `\1`, lookahead `(?=)`, lookbehind `(?<=)`.
</details>

<details><summary>9. Làm sao giải mã JSON có field <code>data</code> mà kiểu phụ thuộc field <code>type</code>?</summary>

Khai báo `Data json.RawMessage`, Unmarshal lần 1 để đọc `type`, rồi `json.Unmarshal(ev.Data, &concrete)` theo kiểu tương ứng.
</details>

<details><summary>10. API nhận config JSON — làm sao báo lỗi khi client gõ sai tên key?</summary>

`dec := json.NewDecoder(r); dec.DisallowUnknownFields()` → `json: unknown field "prot"`.
</details>

<details><summary>11. <code>json:"-"</code>, <code>omitempty</code>, <code>,string</code> làm gì?</summary>

`-`: luôn bỏ field. `omitempty`: bỏ nếu giá trị rỗng (0, "", false, nil, len 0). `,string`: mã hoá số/bool dưới dạng chuỗi JSON.
</details>

## Bài tập

Thư mục: [`exercises/09_text_processing`](../../exercises/09_text_processing/) — package `text`, 7 bài:

| # | Hàm | Kiến thức |
|---|-----|-----------|
| 1 | `Reverse` | rune vs byte |
| 2 | `TopWords` | strings.FieldsFunc, map, SortFunc + cmp.Or |
| 3 | `FormatTable` | width động `%-*s`, Builder |
| 4 | `ExtractEmails` | regexp, Sort + Compact |
| 5 | `RenderReport` | text/template, FuncMap, range-else |
| 6 | `ParseConfig` | json.Decoder, DisallowUnknownFields, validate |
| 7 | `UsersXMLToJSON` | tổng hợp: XML → sort → JSON (omitempty, `[]` vs `null`) |

```bash
go test ./exercises/09_text_processing/                 # chấm bài của bạn
go test -tags solution ./exercises/09_text_processing/  # xem lời giải mẫu chạy
```

## Checklist hoàn thành

- [ ] Chạy và đọc hiểu cả 9 bài học, làm các "BÀI TẬP NHỎ" cuối mỗi bài.
- [ ] Giải thích được Print vs Println vs Printf và nhóm S*/F*.
- [ ] Viết được một kiểu có `String()` và một kiểu có `Format()`.
- [ ] Không còn nhầm `len(s)` với số ký tự; biết khi nào dùng `[]rune`.
- [ ] Viết comparator nhiều khoá với `cmp.Or`; biết khi nào cần stable sort.
- [ ] Viết template có range/if/with/FuncMap; biết vì sao cần `html/template`.
- [ ] Biết RE2 không hỗ trợ gì; luôn `MustCompile` ở package level.
- [ ] Viết custom `MarshalJSON`/`UnmarshalJSON`; dùng `RawMessage` và `DisallowUnknownFields`.
- [ ] Pass toàn bộ `go test ./exercises/09_text_processing/`.
