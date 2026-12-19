# Câu hỏi phỏng vấn Go (junior → senior)

56 câu hỏi hay gặp, nhóm theo chủ đề, gắn nhãn cấp độ: `[Junior]` · `[Mid]` · `[Senior]`. Đáp án ngắn được ẩn trong `<details>` — hãy tự trả lời trước khi mở. Mỗi nhóm trỏ tới chặng học liên quan trong [`lessons/`](../lessons/).

**Mục lục:** [Cơ bản](#1-cơ-bản--kiểu-dữ-liệu) · [Collections](#2-slice-map-string) · [Hàm & kiểu](#3-hàm-struct-interface) · [Generics](#4-generics--iterators) · [Errors](#5-errors) · [Concurrency](#6-concurrency) · [Stdlib & IO](#7-stdlib-io-networking) · [Testing](#8-testing) · [Runtime & hiệu năng](#9-runtime-bộ-nhớ-hiệu-năng) · [Thiết kế](#10-thiết-kế--tooling)

---

## 1. Cơ bản & kiểu dữ liệu

→ [lessons/01_basics/](../lessons/01_basics/)

**1. `[Junior]` Zero value là gì? Kể zero value của các kiểu chính.**
<details><summary>Đáp án</summary>

Giá trị mặc định khi khai báo mà không khởi tạo: số → `0`, `bool` → `false`, `string` → `""`, con trỏ/slice/map/channel/func/interface → `nil`, struct → từng field là zero value. Go không có biến "chưa khởi tạo".
</details>

**2. `[Junior]` Khác nhau giữa `var x = 1` và `x := 1`?**
<details><summary>Đáp án</summary>

`:=` là khai báo ngắn, chỉ dùng trong hàm, phải có ít nhất một biến mới bên trái. `var` dùng được ở cấp package, cho phép khai báo không giá trị hoặc chỉ định kiểu. Cẩn thận `:=` trong block con tạo biến mới che (shadow) biến ngoài.
</details>

**3. `[Junior]` `iota` hoạt động thế nào?**
<details><summary>Đáp án</summary>

Bộ đếm trong một khối `const`, bắt đầu từ 0 và tăng 1 mỗi dòng. Dòng không có biểu thức lặp lại biểu thức trước. Hay dùng làm enum: `const (Red Color = iota; Green; Blue)` hoặc `1 << (10 * iota)`.
</details>

**4. `[Mid]` Untyped constant là gì? Vì sao `const big = 1 << 100` không lỗi?**
<details><summary>Đáp án</summary>

Hằng không có kiểu có độ chính xác tuỳ ý lúc compile; chỉ khi được dùng trong ngữ cảnh có kiểu mới bị chuyển và kiểm tra tràn. `big >> 98` vẫn dùng được như `int`, còn `var x int = big` sẽ lỗi tràn.
</details>

**5. `[Junior]` Go có truyền tham chiếu (pass by reference) không?**
<details><summary>Đáp án</summary>

Không. Mọi thứ truyền theo giá trị (copy). Slice, map, channel, con trỏ, interface là các "header" nhỏ chứa con trỏ bên trong nên copy header vẫn trỏ cùng dữ liệu — trông như tham chiếu, nhưng gán lại biến trong hàm không ảnh hưởng caller.
</details>

## 2. Slice, map, string

→ [lessons/02_collections/](../lessons/02_collections/) · [lessons/09_text_processing/](../lessons/09_text_processing/)

**6. `[Junior]` Khác nhau giữa array và slice?**
<details><summary>Đáp án</summary>

Array có kích thước cố định là một phần của kiểu (`[3]int` ≠ `[4]int`), là giá trị — gán/truyền là copy toàn bộ. Slice là descriptor `(ptr, len, cap)` trỏ vào một mảng nền, kích thước động.
</details>

**7. `[Mid]` Điều gì xảy ra khi `append` vượt `cap`? Vì sao phải gán lại `s = append(s, x)`?**
<details><summary>Đáp án</summary>

Runtime cấp phát mảng mới lớn hơn (≈ gấp đôi với slice nhỏ, ~1.25x với slice lớn), copy dữ liệu, trả slice mới trỏ vào mảng mới. Slice cũ vẫn trỏ mảng cũ. Vì `len` (và có thể `ptr`) thay đổi nên phải gán lại kết quả.
</details>

**8. `[Mid]` Đoạn sau in gì? `a := []int{1,2,3,4}; b := a[:2]; b = append(b, 99); fmt.Println(a)`**
<details><summary>Đáp án</summary>

`[1 2 99 4]`. `b` có cap 4, chia sẻ mảng nền với `a`, nên `append` ghi đè `a[2]`. Tránh bằng full slice expression `a[:2:2]` hoặc `slices.Clone`.
</details>

**9. `[Junior]` nil slice và empty slice khác nhau thế nào?**
<details><summary>Đáp án</summary>

`var s []int` là nil (`s == nil`), `s := []int{}` thì không. Cả hai `len == 0`, đều `append`/`range` được. Khác biệt lộ ra khi `json.Marshal` (`null` vs `[]`) và `reflect.DeepEqual`.
</details>

**10. `[Junior]` Thứ tự duyệt map có xác định không? Map có an toàn đồng thời không?**
<details><summary>Đáp án</summary>

Không xác định — runtime cố ý ngẫu nhiên hoá. Không an toàn: đọc/ghi đồng thời gây `fatal error: concurrent map writes` (không recover được). Dùng `sync.Mutex`/`RWMutex` hoặc `sync.Map`.
</details>

**11. `[Mid]` Kiểu nào dùng được làm key của map?**
<details><summary>Đáp án</summary>

Kiểu *comparable*: số, string, bool, con trỏ, channel, interface, array và struct chỉ gồm các kiểu comparable. Slice, map, func thì không. Interface chứa giá trị không comparable → panic lúc runtime.
</details>

**12. `[Junior]` `len("héllo")` bằng bao nhiêu? Duyệt ký tự Unicode thế nào?**
<details><summary>Đáp án</summary>

6 — `len` đếm byte UTF-8 (`é` = 2 byte). Dùng `for i, r := range s` để duyệt theo rune, `utf8.RuneCountInString` để đếm ký tự, `[]rune(s)` để truy cập theo chỉ số ký tự.
</details>

**13. `[Mid]` Vì sao nối chuỗi bằng `+=` trong vòng lặp chậm? Thay bằng gì?**
<details><summary>Đáp án</summary>

String bất biến → mỗi `+=` tạo chuỗi mới và copy, tổng O(n²). Dùng `strings.Builder` (kèm `Grow`), `strings.Join` hoặc `bytes.Buffer`.
</details>

## 3. Hàm, struct, interface

→ [lessons/03_functions/](../lessons/03_functions/) · [lessons/04_types/](../lessons/04_types/)

**14. `[Junior]` Closure là gì? Cho ví dụ ứng dụng.**
<details><summary>Đáp án</summary>

Hàm ẩn danh "bắt" biến của phạm vi bên ngoài và giữ chúng sống. Ứng dụng: generator/counter, middleware HTTP, functional options, `sort.Slice` comparator, deferred cleanup.
</details>

**15. `[Mid]` `defer` chạy khi nào, theo thứ tự nào? Đối số được đánh giá khi nào?**
<details><summary>Đáp án</summary>

Khi hàm bao quanh return (kể cả khi panic), theo thứ tự LIFO. Đối số được đánh giá **ngay lúc gặp `defer`**. Deferred closure có thể sửa named return value (hay dùng để bọc lỗi hoặc recover).
</details>

**16. `[Mid]` Khi nào dùng value receiver, khi nào pointer receiver?**
<details><summary>Đáp án</summary>

Pointer receiver khi cần sửa receiver, struct lớn (tránh copy), hoặc chứa thứ không được copy (`sync.Mutex`). Value receiver cho kiểu nhỏ, bất biến (time.Time, Point). Giữ nhất quán: một kiểu đã có pointer receiver thì nên dùng cho mọi method.
</details>

**17. `[Mid]` Method set là gì? Vì sao `T` không implement interface mà `*T` lại implement?**
<details><summary>Đáp án</summary>

Method set của `T` chỉ gồm method value receiver; của `*T` gồm cả hai loại. Nếu method của interface khai báo với pointer receiver thì chỉ `*T` thỏa mãn. (Gọi `t.M()` trên biến addressable vẫn được vì compiler tự lấy `&t`, nhưng gán vào interface thì không.)
</details>

**18. `[Senior]` Vì sao `err != nil` dù hàm "trả về nil"? (nil interface gotcha)**
<details><summary>Đáp án</summary>

Interface là cặp (type, value). `func f() error { var p *MyErr = nil; return p }` trả interface có type `*MyErr`, value nil → interface **khác nil**. Luôn `return nil` tường minh thay vì trả biến con trỏ kiểu cụ thể.
</details>

**19. `[Mid]` Embedding khác kế thừa thế nào?**
<details><summary>Đáp án</summary>

Embedding là composition: field và method của kiểu nhúng được "promote" lên kiểu ngoài, nhưng receiver vẫn là kiểu nhúng — không có override đa hình hay `super`. Kiểu ngoài không phải "là" kiểu nhúng (không gán `Admin` cho biến `Person` được).
</details>

**20. `[Junior]` Type assertion và type switch dùng khi nào?**
<details><summary>Đáp án</summary>

Lấy giá trị cụ thể từ interface: `v, ok := i.(T)` (dạng một giá trị panic nếu sai). Type switch `switch v := i.(type)` khi phân nhánh theo nhiều kiểu. Dùng `errors.As` thay cho assertion với error đã bọc.
</details>

## 4. Generics & iterators

→ [lessons/05_generics_iterators/](../lessons/05_generics_iterators/)

**21. `[Mid]` Constraint `~int` khác `int` thế nào? `any` và `comparable`?**
<details><summary>Đáp án</summary>

`int` chỉ khớp đúng kiểu `int`; `~int` khớp mọi kiểu có kiểu nền `int` (vd `type Age int`). `any` = mọi kiểu; `comparable` = kiểu dùng được `==` (làm key map). `cmp.Ordered` cho kiểu so sánh `<`.
</details>

**22. `[Senior]` Khi nào nên dùng generics, khi nào dùng interface?**
<details><summary>Đáp án</summary>

Generics khi viết thuật toán/cấu trúc dữ liệu giống hệt nhau cho nhiều kiểu (container, `Map/Filter`, cache) và cần giữ kiểu cụ thể ở output. Interface khi các kiểu có **hành vi** khác nhau qua cùng method. Đừng dùng generics chỉ để gọi method — interface đơn giản hơn.
</details>

**23. `[Senior]` Iterator (Go 1.23) hoạt động thế nào? Điều gì xảy ra khi caller `break`?**
<details><summary>Đáp án</summary>

`iter.Seq[V]` là `func(yield func(V) bool)`. `for v := range seq` được compiler biến thành gọi seq với yield là thân vòng lặp. Khi caller `break`, `yield` trả `false` — iterator **phải** dừng và return (gọi yield tiếp sẽ panic). `iter.Pull` chuyển sang dạng pull (`next, stop`).
</details>

## 5. Errors

→ [lessons/06_errors/](../lessons/06_errors/)

**24. `[Junior]` Go xử lý lỗi thế nào, vì sao không có exception?**
<details><summary>Đáp án</summary>

Lỗi là giá trị trả về cuối cùng kiểu `error` (interface `Error() string`). Caller kiểm tra `if err != nil` tường minh → luồng điều khiển rõ ràng. `panic` dành cho lỗi lập trình/không thể phục hồi.
</details>

**25. `[Mid]` `errors.Is` vs `errors.As` vs `==`? `%w` vs `%v`?**
<details><summary>Đáp án</summary>

`==` chỉ so lớp ngoài cùng. `errors.Is(err, target)` duyệt chuỗi bọc để tìm giá trị bằng target (sentinel). `errors.As(err, &ptr)` tìm lỗi theo **kiểu** và gán vào ptr. `%w` bọc giữ lỗi gốc (unwrap được); `%v` chỉ chèn text, cắt chuỗi.
</details>

**26. `[Mid]` Sentinel error, custom error type, opaque error — chọn cái nào?**
<details><summary>Đáp án</summary>

Sentinel (`var ErrNotFound`) khi caller chỉ cần biết "loại lỗi". Custom type khi cần mang thêm dữ liệu (field, status code). Opaque (chỉ trả `error`, không cam kết) khi không muốn caller phụ thuộc chi tiết — ít ràng buộc API nhất. Sentinel/type là một phần của public API.
</details>

**27. `[Mid]` `recover` hoạt động khi nào? Recover được panic của goroutine khác không?**
<details><summary>Đáp án</summary>

Chỉ có tác dụng khi gọi **trực tiếp** trong hàm deferred, trong cùng goroutine đang panic. Không bắt được panic của goroutine khác — panic không được recover ở bất kỳ goroutine nào làm sập cả chương trình. Mỗi goroutine dễ panic cần defer/recover riêng.
</details>

## 6. Concurrency

→ [lessons/07_concurrency_basics/](../lessons/07_concurrency_basics/) · [lessons/08_concurrency_patterns/](../lessons/08_concurrency_patterns/)

**28. `[Junior]` Goroutine khác OS thread thế nào?**
<details><summary>Đáp án</summary>

Goroutine do runtime Go lập lịch (M:N), stack khởi đầu vài KB tự giãn, tạo/chuyển ngữ cảnh rẻ (không qua kernel) → có thể chạy hàng trăm nghìn. Thread của OS stack ~1–8MB, chuyển ngữ cảnh đắt.
</details>

**29. `[Junior]` Buffered vs unbuffered channel?**
<details><summary>Đáp án</summary>

Unbuffered: gửi chặn tới khi có người nhận → đồng bộ hoá hai bên (rendezvous). Buffered(n): gửi chỉ chặn khi buffer đầy, nhận chặn khi rỗng → tách rời producer/consumer, giới hạn hàng đợi.
</details>

**30. `[Mid]` Hành vi của channel nil và channel đã đóng?**
<details><summary>Đáp án</summary>

Nil: gửi và nhận chặn mãi; close → panic (hữu ích để "tắt" một case trong `select`). Đã đóng: nhận trả ngay zero value với `ok=false`; gửi → panic; close lần nữa → panic.
</details>

**31. `[Mid]` Ai nên đóng channel? Có bắt buộc đóng không?**
<details><summary>Đáp án</summary>

Bên gửi (và chỉ khi chắc chắn không còn ai gửi). Nhiều sender → dùng `WaitGroup` rồi một goroutine riêng đóng. Không bắt buộc đóng — channel không còn tham chiếu sẽ được GC; chỉ đóng để báo cho receiver "hết dữ liệu" (vd `range`).
</details>

**32. `[Mid]` Goroutine leak là gì? Phát hiện và phòng tránh thế nào?**
<details><summary>Đáp án</summary>

Goroutine bị chặn vĩnh viễn (chờ channel không ai gửi/nhận, chờ lock) → không bao giờ thoát, giữ bộ nhớ. Phòng: mọi lệnh chặn nằm trong `select` với `ctx.Done()`, dùng buffered channel cho kết quả có thể bị bỏ, đảm bảo đóng channel. Phát hiện: theo dõi `runtime.NumGoroutine`, profile `/debug/pprof/goroutine`, thư viện goleak trong test.
</details>

**33. `[Mid]` Mutex hay channel?**
<details><summary>Đáp án</summary>

"Channels orchestrate; mutexes serialize." Channel cho chuyển quyền sở hữu dữ liệu, điều phối pipeline, tín hiệu. Mutex cho bảo vệ trạng thái chia sẻ đơn giản (cache, counter) — thường đơn giản và nhanh hơn. `atomic` cho counter/flag đơn lẻ.
</details>

**34. `[Mid]` `context.Context` dùng để làm gì? Quy tắc sử dụng?**
<details><summary>Đáp án</summary>

Truyền deadline, tín hiệu hủy và giá trị phạm vi request qua các tầng gọi. Quy tắc: tham số đầu tiên tên `ctx`; không lưu trong struct; luôn `defer cancel()`; không truyền nil (dùng `context.TODO()`); `WithValue` chỉ cho dữ liệu phạm vi request (request ID), key là kiểu riêng chưa export.
</details>

**35. `[Mid]` Viết worker pool giới hạn N goroutine thế nào?**
<details><summary>Đáp án</summary>

Tạo channel `jobs` và `results`; khởi N goroutine `for j := range jobs { results <- work(j) }`; producer gửi job rồi `close(jobs)`; một goroutine `wg.Wait(); close(results)`; main `range results`. Biến thể: semaphore `make(chan struct{}, N)` hoặc `errgroup.SetLimit(N)`.
</details>

**36. `[Senior]` Data race khác race condition thế nào? Race detector làm gì?**
<details><summary>Đáp án</summary>

Data race: hai goroutine truy cập cùng vùng nhớ, ít nhất một ghi, không có đồng bộ (happens-before) → hành vi không xác định. Race condition: kết quả phụ thuộc thứ tự thực thi (có thể xảy ra dù không có data race, vd check-then-act với hai lần lock). `-race` instrument truy cập bộ nhớ và báo data race **xảy ra thật trong lần chạy** — không phát hiện code không được chạy tới.
</details>

**37. `[Senior]` Memory model "happens-before" — kể các cạnh đồng bộ chính.**
<details><summary>Đáp án</summary>

`go` statement → bắt đầu goroutine; gửi channel → nhận tương ứng hoàn tất; close → nhận trả về do đóng; với unbuffered: nhận → gửi hoàn tất; nhận thứ k từ channel cap C → gửi thứ k+C hoàn tất; `Unlock` → `Lock` kế tiếp; `once.Do(f)` xong → mọi `Do` trả về; `wg.Done` → `Wait` trả về; atomic là sequentially consistent.
</details>

**38. `[Senior]` `sync.Map` khi nào tốt hơn `map + Mutex`?**
<details><summary>Đáp án</summary>

Hai trường hợp được tối ưu: key ghi một lần đọc nhiều lần (cache chỉ tăng), hoặc nhiều goroutine thao tác trên tập key rời nhau. Ngoài ra `map + RWMutex` thường nhanh hơn, có kiểu an toàn (không phải `any`) và dễ lấy `len`.
</details>

**39. `[Mid]` Loop variable capture: đoạn `for _, v := range s { go func(){ use(v) }() }` có lỗi không?**
<details><summary>Đáp án</summary>

Trước Go 1.22: có — mọi goroutine dùng chung một biến `v` nên thường thấy giá trị cuối. Từ Go 1.22 (module khai báo `go >= 1.22`): mỗi vòng lặp có biến mới, không còn lỗi. Code cũ thường thấy `v := v` để khắc phục.
</details>

## 7. Stdlib, IO, networking

→ [lessons/10_stdlib_utilities/](../lessons/10_stdlib_utilities/) · [lessons/11_files_io/](../lessons/11_files_io/) · [lessons/13_networking/](../lessons/13_networking/)

**40. `[Junior]` `io.Reader`/`io.Writer` là gì, vì sao quan trọng?**
<details><summary>Đáp án</summary>

Interface một method: `Read(p []byte) (n int, err error)` / `Write`. Mọi nguồn/đích dữ liệu (file, socket, buffer, gzip, hash, HTTP body) đều implement → kết hợp được với nhau (`io.Copy`, `bufio`, `io.MultiWriter`, `io.TeeReader`) và dễ test bằng `strings.Reader`/`bytes.Buffer`.
</details>

**41. `[Mid]` Kể các bẫy khi dùng `encoding/json`.**
<details><summary>Đáp án</summary>

Chỉ field exported mới được encode; số vào `any` thành `float64` (dùng `Decoder.UseNumber`); field thiếu giữ zero value (không phân biệt "không gửi" — dùng con trỏ); field lạ bị bỏ qua (dùng `DisallowUnknownFields`); nil slice → `null`; `omitempty` không áp dụng cho struct (Go 1.24 có `omitzero`).
</details>

**42. `[Mid]` Vì sao không nên dùng `http.Get`/`http.DefaultClient` ở production? Cần nhớ gì với response?**
<details><summary>Đáp án</summary>

Client mặc định không có timeout → request treo mãi. Tạo `&http.Client{Timeout: ...}` hoặc dùng `NewRequestWithContext`. Luôn `defer resp.Body.Close()` và đọc hết body để tái sử dụng kết nối keep-alive; kiểm tra `resp.StatusCode` (4xx/5xx không phải `err`).
</details>

**43. `[Mid]` Graceful shutdown HTTP server làm thế nào?**
<details><summary>Đáp án</summary>

Bắt SIGINT/SIGTERM bằng `signal.NotifyContext`; chạy `srv.ListenAndServe()` trong goroutine (bỏ qua `http.ErrServerClosed`); khi ctx hủy gọi `srv.Shutdown(ctxTimeout)` — ngừng nhận kết nối mới, chờ request đang chạy xong. Xem [projects/02_todo_api](../projects/02_todo_api/).
</details>

**44. `[Mid]` ServeMux của Go 1.22 có gì mới?**
<details><summary>Đáp án</summary>

Pattern có method và wildcard: `"GET /items/{id}"`, `"/files/{path...}"`, `"/{$}"` (khớp đúng `/`); đọc bằng `r.PathValue("id")`; sai method tự trả 405 + header `Allow`; pattern cụ thể hơn được ưu tiên, xung đột báo panic lúc đăng ký. Đủ dùng cho nhiều API mà không cần router bên thứ ba.
</details>

## 8. Testing

→ [lessons/14_testing/](../lessons/14_testing/)

**45. `[Junior]` Table-driven test là gì? Vì sao Go chuộng nó?**
<details><summary>Đáp án</summary>

Một slice các test case (input, expected) và một vòng lặp chạy `t.Run(tc.name, ...)` cho từng case. Thêm case dễ, thông báo lỗi đồng nhất, chạy riêng từng case bằng `-run 'Test/name'`, kết hợp `t.Parallel()`.
</details>

**46. `[Mid]` Test code phụ thuộc HTTP/DB/thời gian thế nào?**
<details><summary>Đáp án</summary>

Phụ thuộc vào interface nhỏ rồi truyền fake; `httptest.NewServer`/`NewRecorder` cho HTTP; `fstest.MapFS`/`t.TempDir` cho file; tiêm đồng hồ (`now func() time.Time`); Go 1.25 `testing/synctest` cho code dùng `time.Sleep`/timer với thời gian ảo.
</details>

**47. `[Mid]` Benchmark viết thế nào? `b.Loop` (Go 1.24) khác `b.N` gì?**
<details><summary>Đáp án</summary>

`func BenchmarkX(b *testing.B) { for b.Loop() { X() } }`, chạy `go test -bench=. -benchmem`. `b.Loop` tự reset timer ở lần đầu, chỉ chạy setup một lần, và ngăn compiler tối ưu mất lời gọi — thay cho `for i := 0; i < b.N; i++` + `b.ResetTimer()`. So sánh kết quả bằng `benchstat`.
</details>

## 9. Runtime, bộ nhớ, hiệu năng

→ [lessons/15_mastery/](../lessons/15_mastery/)

**48. `[Senior]` Giải thích mô hình G-M-P của scheduler.**
<details><summary>Đáp án</summary>

G = goroutine, M = OS thread, P = processor logic giữ run queue cục bộ (số P = `GOMAXPROCS`). M cần P để chạy G. P rảnh ăn trộm việc (work stealing) từ P khác/global queue. Syscall chặn → P được chuyển cho M khác (handoff); I/O mạng đi qua netpoller, không chiếm M. Preemption bất đồng bộ từ Go 1.14.
</details>

**49. `[Senior]` Escape analysis là gì? Làm sao biết biến nằm trên heap?**
<details><summary>Đáp án</summary>

Compiler quyết định biến đặt trên stack (rẻ, tự giải phóng) hay heap (GC quản lý) dựa trên việc nó có "thoát" khỏi hàm không: trả về con trỏ, lưu vào global/heap object, gán vào interface, closure sống lâu, kích thước động lớn. Xem bằng `go build -gcflags=-m`; đo bằng `-benchmem`/`testing.AllocsPerRun`.
</details>

**50. `[Senior]` GC của Go hoạt động thế nào? GOGC và GOMEMLIMIT?**
<details><summary>Đáp án</summary>

Concurrent tri-color mark-and-sweep, non-generational, non-moving, có write barrier; pause STW rất ngắn. `GOGC` (mặc định 100) quyết định heap được tăng bao nhiêu % so với heap sống trước khi GC tiếp. `GOMEMLIMIT` là giới hạn mềm tổng bộ nhớ — GC chạy dày hơn khi tới gần; hợp cho container. Giảm áp lực GC bằng cách giảm cấp phát.
</details>

**51. `[Senior]` Bạn tối ưu một service Go đang chậm/tốn RAM thế nào?**
<details><summary>Đáp án</summary>

Đo trước: bật `net/http/pprof`, lấy CPU profile, heap profile (`inuse_space` vs `alloc_space`), goroutine profile, execution trace. Tìm hot path → sửa thuật toán/IO trước; sau đó giảm cấp phát (prealloc, Builder, tránh `[]byte↔string`, `sync.Pool`), giảm lock contention, cân nhắc PGO. Viết benchmark để xác nhận cải thiện.
</details>

**52. `[Senior]` Struct padding là gì? Tối ưu thế nào?**
<details><summary>Đáp án</summary>

Compiler chèn byte đệm để mỗi field nằm ở địa chỉ chia hết cho alignment của nó. `struct{bool; int64; bool}` = 24 byte, xếp lại `{int64; bool; bool}` = 16 byte. Xếp field từ alignment lớn → nhỏ; kiểm tra bằng `unsafe.Sizeof` hoặc linter `fieldalignment`. Chỉ đáng làm với struct có số lượng rất lớn.
</details>

## 10. Thiết kế & tooling

→ [lessons/15_mastery/](../lessons/15_mastery/)

**53. `[Mid]` "Accept interfaces, return structs" và "interface ở phía consumer" nghĩa là gì?**
<details><summary>Đáp án</summary>

Hàm nhận interface nhỏ (linh hoạt, dễ fake) và trả kiểu cụ thể (caller có đủ method, thêm method không gây breaking). Interface do package **dùng** định nghĩa với đúng method nó cần — nhờ implicit implementation, package cung cấp không cần biết. Tránh tạo interface "phòng xa" chỉ có một implementation.
</details>

**54. `[Mid]` Functional options pattern giải quyết vấn đề gì?**
<details><summary>Đáp án</summary>

Constructor có nhiều tham số tuỳ chọn: `NewServer(addr, WithTimeout(5*time.Second), WithLogger(l))`. Mặc định hợp lý, thêm option mới không phá API, tự mô tả. Thay thế: config struct (đơn giản hơn khi nhiều tham số).
</details>

**55. `[Mid]` `internal/`, `go.mod`, `go.sum`, `replace`, `go work` dùng để làm gì?**
<details><summary>Đáp án</summary>

`internal/` giới hạn package chỉ import được trong cây cha. `go.mod` khai báo module path, phiên bản Go, dependency (MVS chọn version thấp nhất thỏa mãn). `go.sum` lưu hash để kiểm chứng. `replace` trỏ dependency sang bản local/fork (chỉ có hiệu lực ở main module). `go work` phát triển nhiều module cùng lúc mà không sửa go.mod.
</details>

**56. `[Senior]` Khi nào dùng reflection, `unsafe`, cgo? Rủi ro?**
<details><summary>Đáp án</summary>

Reflection: thư viện tổng quát (serialize, ORM, validator) — chậm, mất kiểm tra kiểu, panic lúc runtime; ưu tiên generics/type switch. `unsafe`: tối ưu cực hạn hoặc interop — phá an toàn bộ nhớ, không có cam kết tương thích. cgo: khi bắt buộc dùng thư viện C — chi phí mỗi lần gọi, mất cross-compile/static binary, khó debug. "Clear is better than clever."
</details>

---

Muốn luyện thực hành? Làm các bài trong [`exercises/`](../exercises/) và [`projects/`](../projects/), rồi tự giải thích lời giải thành tiếng như đang phỏng vấn.
