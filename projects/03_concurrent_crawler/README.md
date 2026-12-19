# Project 03 — concurrent_crawler: BFS song song có giới hạn

Crawler duyệt "web" theo chiều rộng (BFS), fetch nhiều trang **song song** nhưng **không quá N request cùng lúc**, không thăm trùng trang, dừng ngay khi hết thời gian. Bài toán kinh điển (biến thể của bài *Web Crawler* trong Tour of Go) và câu hỏi phỏng vấn concurrency rất phổ biến.

Không truy cập Internet: "web" là một **map trong bộ nhớ** có độ trễ giả lập, hoặc một **`httptest` server local** phục vụ HTML.

```bash
go run ./projects/03_concurrent_crawler                     # concurrency=4, depth=3
go run ./projects/03_concurrent_crawler -concurrency 1      # chậm hơn ~3 lần
go run ./projects/03_concurrent_crawler -depth -1           # không giới hạn độ sâu
go run ./projects/03_concurrent_crawler -max-pages 5
go run ./projects/03_concurrent_crawler -timeout 50ms       # bị hủy giữa chừng, exit 1
go run ./projects/03_concurrent_crawler -http               # qua HTTP thật trên loopback
go test -race ./projects/03_concurrent_crawler
```

Output mẫu:

```
DEPTH  LINKS  URL                              LỖI
0      4      https://go.dev/
1      4      https://go.dev/blog/
...
2      0      https://go.dev/blog/removed      fetch https://go.dev/blog/removed: not found
...
17 trang, concurrency=4, 187ms
```

## Đề bài

### Cấp 1 — Crawler tuần tự đúng

- [ ] Định nghĩa `Fetcher` interface: `Fetch(ctx, url) ([]string, error)`.
- [ ] `MapFetcher` trả link từ `map[string][]string`, URL không có → lỗi bọc `ErrNotFound`.
- [ ] BFS tuần tự bằng hàng đợi, đánh dấu đã thăm, giới hạn độ sâu; ghi lại `Depth` (khoảng cách ngắn nhất) cho từng trang.
- [ ] Kết quả sắp theo `(Depth, URL)` để in và test ổn định.

### Cấp 2 — Song song an toàn

- [ ] Fetch các trang trong cùng một tầng song song bằng goroutine + `sync.WaitGroup`.
- [ ] Giới hạn concurrency bằng **semaphore** (`chan struct{}` có buffer N).
- [ ] Dedupe an toàn: `map + sync.Mutex` với thao tác *check-and-set* nguyên tử (hoặc `sync.Map.LoadOrStore`).
- [ ] Test chứng minh: mỗi URL chỉ fetch **đúng 1 lần**; số fetch đồng thời **không vượt** N (đếm bằng `atomic`).
- [ ] `go test -race` sạch.

### Cấp 3 — Hủy & thực tế

- [ ] `context.WithTimeout`: Fetch tôn trọng `ctx.Done()`; Crawl trả kết quả một phần + `ctx.Err()`; không goroutine nào bị treo.
- [ ] `-max-pages` giới hạn tổng số trang.
- [ ] `HTTPFetcher`: `http.NewRequestWithContext`, giới hạn body bằng `io.LimitReader`, trích `href` bằng `regexp`, resolve link tương đối bằng `url.ResolveReference`, bỏ link khác host.
- [ ] Test end-to-end với `httptest.NewServer`.

### Mở rộng (tuỳ chọn)

- Thay BFS theo tầng bằng **worker pool** cố định + đếm `pending` để biết khi nào xong (khó hơn: phải tránh deadlock khi workers vừa nhận vừa đẩy việc).
- Rate limit theo host (`time.Ticker` hoặc token bucket), tôn trọng `robots.txt`.
- Retry với exponential backoff cho lỗi tạm thời (5xx), không retry 404.
- Dùng `golang.org/x/sync/errgroup` với `SetLimit` (thư viện ngoài, so sánh với tự viết).
- Xuất đồ thị dạng Graphviz DOT.

## Kiến thức dùng tới

| Kiến thức | Ở đâu | Chặng liên quan |
|---|---|---|
| interface, nhiều implementation | `Fetcher`, `MapFetcher`, `HTTPFetcher` | [04_types](../../lessons/04_types/) |
| goroutine, `WaitGroup.Go`, `Mutex`, `atomic` | `Crawl`, test | [07_concurrency_basics](../../lessons/07_concurrency_basics/) |
| semaphore, `select`, context timeout/cancel | `Crawl`, `MapFetcher.Fetch` | [08_concurrency_patterns](../../lessons/08_concurrency_patterns/) |
| `sync.Map` | `SyncMapSet` | [08_concurrency_patterns](../../lessons/08_concurrency_patterns/) |
| sentinel error, `%w`, `errors.Is` | `ErrNotFound` | [06_errors](../../lessons/06_errors/) |
| `net/http`, `net/url`, `httptest` | `HTTPFetcher`, `SiteHandler` | [13_networking](../../lessons/13_networking/) |
| `regexp` | `hrefRe` | [09_text_processing](../../lessons/09_text_processing/) |
| `slices.SortFunc`, `cmp.Or`, `slices.Clone` | sắp xếp kết quả | [05_generics_iterators](../../lessons/05_generics_iterators/) |
| `flag`, `text/tabwriter` | `run` | [12_cli_os](../../lessons/12_cli_os/) |
| test concurrency, `-race`, `t.Parallel` | `crawler_test.go` | [14_testing](../../lessons/14_testing/) |
| happens-before, G-M-P | toàn bộ | [15_mastery](../../lessons/15_mastery/) |

## Ghi chú thiết kế

- **Vì sao BFS theo tầng?** `wg.Wait()` giữa các tầng là "hàng rào" bảo đảm mọi trang ở độ sâu `d` xong trước khi bắt đầu `d+1` → `Depth` luôn là khoảng cách ngắn nhất và kết quả xác định. Đánh đổi: tầng sau phải chờ trang chậm nhất của tầng trước.
- **Check-then-act**: `if !seen[u] { seen[u] = true }` phải nằm trong **cùng một** `Lock()`. Tách thành hai lần khoá (đọc rồi ghi) sẽ có hai goroutine cùng thấy "chưa thăm".
- **Ai giữ semaphore?** Goroutine chính chiếm slot *trước khi* `go` — nên số goroutine đang sống cũng bị giới hạn, không chỉ số request; goroutine trả slot bằng `defer`.
- **Hủy sạch**: chờ slot semaphore nằm trong `select` với `ctx.Done()`; Fetch cũng `select` trên ctx → khi timeout mọi goroutine thoát nhanh, `wg.Wait()` không treo.
