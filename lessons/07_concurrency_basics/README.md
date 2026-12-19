# Chặng 07 — Concurrency cơ bản

Concurrency (lập trình đồng thời) là lý do lớn nhất khiến nhiều người chọn Go. Goroutine rẻ, channel có sẵn
trong ngôn ngữ, `select` gom nhiều nguồn sự kiện vào một chỗ — nhưng cũng chính vì dễ viết nên cũng dễ viết
sai: deadlock, data race, goroutine leak. Chặng này giúp bạn nắm chắc các viên gạch nền tảng
(goroutine, channel, select, timer) và các quy tắc an toàn, trước khi sang các pattern ở chặng 08
(worker pool, mutex, context, errgroup...).

## Mục tiêu

Sau chặng này bạn có thể:

- Khởi chạy goroutine và **chờ nó đúng cách** (WaitGroup / channel), không dùng `time.Sleep`.
- Chọn giữa channel unbuffered và buffered, đọc hiểu chữ ký `chan<- T` / `<-chan T`.
- Dùng `select` cho timeout, non-blocking, vòng lặp sự kiện; dùng `close` + `range` để báo hết dữ liệu.
- Dùng Timer/Ticker (Stop, Reset) và `context.WithTimeout` ở mức cơ bản.
- Phát hiện và sửa data race bằng `-race`; thiết kế goroutine luôn có đường thoát (không leak).

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [Goroutines](01_goroutines) | `go f()`, goroutine vs thread, GOMAXPROCS, main thoát → goroutine chết, WaitGroup, `wg.Go` (1.25) | [goroutines](https://gobyexample.com/goroutines) |
| 02 | [Channels](02_channels) | gửi/nhận, unbuffered = điểm đồng bộ, deadlock "all goroutines are asleep" | [channels](https://gobyexample.com/channels) |
| 03 | [Channel Buffering](03_channel_buffering) | `make(chan T, n)`, khi nào block, len/cap, semaphore | [channel-buffering](https://gobyexample.com/channel-buffering) |
| 04 | [Channel Synchronization](04_channel_synchronization) | done channel, `chan struct{}`, close để broadcast, trả kết quả + lỗi | [channel-synchronization](https://gobyexample.com/channel-synchronization) |
| 05 | [Channel Directions](05_channel_directions) | `chan<- T`, `<-chan T`, generator, pipeline | [channel-directions](https://gobyexample.com/channel-directions) |
| 06 | [Select](06_select) | chờ nhiều channel, chọn ngẫu nhiên, for-select, `break` trong select | [select](https://gobyexample.com/select) |
| 07 | [Timeouts](07_timeouts) | `time.After`, buffer 1 tránh leak, bẫy `time.After` trong loop, `context.WithTimeout` | [timeouts](https://gobyexample.com/timeouts) |
| 08 | [Non-Blocking Channel Operations](08_non_blocking_channel_operations) | `select` + `default`, trySend/tryRecv, drop khi quá tải, busy-loop | [non-blocking-channel-operations](https://gobyexample.com/non-blocking-channel-operations) |
| 09 | [Closing Channels](09_closing_channels) | `close`, `v, ok := <-ch`, chỉ sender close, panic khi gửi vào channel đóng, nil channel trong select | [closing-channels](https://gobyexample.com/closing-channels) |
| 10 | [Range over Channels](10_range_over_channels) | `for v := range ch`, quên close → treo, channel vs `iter.Seq` | [range-over-channels](https://gobyexample.com/range-over-channels) |
| 11 | [Timers](11_timers) | `NewTimer`, `Stop`, `Reset`, `AfterFunc`, ngữ nghĩa Go 1.23 | [timers](https://gobyexample.com/timers) |
| 12 | [Tickers](12_tickers) | `NewTicker`, Stop không close C, tick bị bỏ khi chậm, `time.Tick` | [tickers](https://gobyexample.com/tickers) |
| 13 | [Goroutine leaks & data race](13_goroutine_leaks_and_race) | data race, `-race`, mutex/atomic/channel, goroutine leak, huỷ bằng ctx | bổ sung |

## Tóm tắt lý thuyết

### Goroutine & chờ đợi

```go
go f(x)                       // chạy f đồng thời; x được evaluate NGAY
var wg sync.WaitGroup
wg.Go(func() { work() })      // Go 1.25 = Add(1) + go + defer Done()
wg.Wait()                     // chờ tất cả xong — KHÔNG dùng time.Sleep
runtime.GOMAXPROCS(0)         // đọc số goroutine chạy song song tối đa (mặc định = số CPU)
```

### Channel

```go
ch := make(chan int)          // unbuffered: gửi & nhận phải "bắt tay"
bc := make(chan int, 3)       // buffered: gửi block khi đầy, nhận block khi rỗng
ch <- v                       // gửi
v := <-ch                     // nhận
v, ok := <-ch                 // ok == false: channel đã close và rỗng
close(ch)                     // chỉ sender close, chỉ một lần
for v := range ch { }         // nhận đến khi close
func producer(out chan<- int) // chỉ gửi
func consumer(in <-chan int)  // chỉ nhận
```

| Thao tác | nil channel | channel mở | channel đã đóng |
|----------|-------------|------------|-----------------|
| `ch <- v` | block mãi | gửi / block nếu đầy | **panic** |
| `<-ch` | block mãi | nhận / block nếu rỗng | giá trị còn lại, rồi `zero, false` |
| `close(ch)` | **panic** | OK | **panic** |

### Select

```go
select {
case v := <-in:               // nhận
case out <- x:                // gửi
case <-time.After(time.Second): // timeout
case <-ctx.Done():            // bị huỷ
default:                      // có default → non-blocking
}
```

- Nhiều case sẵn sàng → chọn **ngẫu nhiên**.
- Case dùng nil channel không bao giờ được chọn → gán `ch = nil` để "tắt" case.
- `break` trong select chỉ thoát select; thoát vòng `for` dùng `return` hoặc labeled break.

### Timer, Ticker, Context

```go
t := time.NewTimer(d); defer t.Stop()   // một lần; Stop/Reset được
tk := time.NewTicker(d); defer tk.Stop() // lặp lại; Stop KHÔNG close tk.C
time.AfterFunc(d, f)                     // gọi f trong goroutine riêng
ctx, cancel := context.WithTimeout(context.Background(), d)
defer cancel()                           // luôn gọi cancel
```

Go 1.23+: channel của Timer/Ticker không còn giá trị "cũ" sau Stop/Reset (không cần drain), và
timer không còn tham chiếu được GC kể cả khi chưa Stop.

### Đồng bộ an toàn

- Data race = ≥2 goroutine truy cập cùng biến, đồng thời, ≥1 ghi, không đồng bộ → hành vi không xác định.
- Sửa bằng `sync.Mutex` (trạng thái chung), `sync/atomic` (bộ đếm/cờ), hoặc channel (chuyển quyền sở hữu).
- Luôn chạy `go test -race ./...`.

## Gotchas

1. **main return → mọi goroutine bị giết**, không chạy defer. Phải chờ bằng WaitGroup/channel.
2. **`time.Sleep` không phải cơ chế đồng bộ**: flaky và không tạo happens-before.
3. **`wg.Add` phải gọi trước `go`**, không gọi bên trong goroutine. Không copy `WaitGroup`.
4. **Deadlock**: gửi/nhận trên unbuffered channel khi không có đối tác. Runtime chỉ phát hiện khi
   *tất cả* goroutine đều kẹt; còn goroutine khác chạy thì chương trình treo âm thầm.
5. **Gửi vào channel đã close → panic**; close hai lần → panic; close nil channel → panic.
6. **Quên close** → `for range ch` treo mãi.
7. **Thao tác trên nil channel block mãi** — luôn `make`.
8. **`break` trong `select`** không thoát `for`.
9. **Kết quả qua channel unbuffered + timeout → goroutine leak**: dùng buffer 1.
10. **`time.After` trong vòng lặp** tạo timer mới mỗi vòng và đặt lại thời hạn (idle timeout, không phải tổng).
11. **`ticker.Stop()` không close `ticker.C`** — vòng `range ticker.C` không bao giờ thoát.
12. **select với `default` rỗng trong `for`** = busy-loop đốt CPU.
13. **Panic trong goroutine** làm sập cả chương trình; `recover` chỉ có tác dụng trong chính goroutine đó.
14. **Mọi goroutine phải có đường thoát** (done channel / context), nếu không sẽ leak.

## Câu hỏi tự kiểm tra

1. Đoạn sau in ra gì và vì sao? `func main() { go fmt.Println("hi") }`
   <details><summary>Đáp án</summary>Thường không in gì: main return ngay sau câu lệnh <code>go</code>, chương trình kết thúc và goroutine bị giết trước khi kịp chạy.</details>

2. Khác biệt giữa concurrency và parallelism? GOMAXPROCS ảnh hưởng cái nào?
   <details><summary>Đáp án</summary>Concurrency là cấu trúc chương trình thành nhiều tác vụ độc lập đan xen; parallelism là thực thi cùng lúc trên nhiều CPU. GOMAXPROCS giới hạn số goroutine chạy song song thật sự (parallelism); với GOMAXPROCS=1 chương trình vẫn concurrent.</details>

3. Khi nào gặp "fatal error: all goroutines are asleep - deadlock!"?
   <details><summary>Đáp án</summary>Khi mọi goroutine đều đang block (chờ channel, lock, select{}...) và không goroutine nào có thể đánh thức goroutine khác. Ví dụ: <code>ch := make(chan int); ch &lt;- 1</code> trong main mà không có ai nhận.</details>

4. Đọc từ channel đã close trả về gì? Gửi vào thì sao?
   <details><summary>Đáp án</summary>Đọc: trước hết trả các giá trị còn trong buffer, sau đó trả ngay zero value với <code>ok == false</code>, không block. Gửi: panic "send on closed channel".</details>

5. Vì sao chỉ sender nên close channel? Nếu có nhiều sender thì làm thế nào?
   <details><summary>Đáp án</summary>Receiver không biết sender còn gửi nữa không; close xong mà sender gửi tiếp thì panic. Với nhiều sender: dùng WaitGroup chờ mọi sender xong rồi một goroutine điều phối mới close (hoặc dùng done channel/context để báo dừng thay vì close channel dữ liệu).</details>

6. Nhiều case trong `select` cùng sẵn sàng thì case nào chạy?
   <details><summary>Đáp án</summary>Một case được chọn ngẫu nhiên (đồng đều), không theo thứ tự viết. Muốn ưu tiên thì dùng select lồng nhau.</details>

7. Tại sao hàm `slowCall` trả về channel kết quả nên có buffer 1 khi dùng với timeout?
   <details><summary>Đáp án</summary>Nếu người gọi đã timeout và bỏ đi, goroutine vẫn gửi được vào buffer rồi thoát. Với unbuffered, goroutine kẹt mãi ở thao tác gửi → goroutine leak.</details>

8. Vai trò của nil channel trong `select`?
   <details><summary>Đáp án</summary>Thao tác trên nil channel không bao giờ sẵn sàng, nên case đó bị "tắt". Thường dùng khi merge nhiều channel: channel nào đã close thì gán nil để select không chọn nó nữa (nếu không nó luôn sẵn sàng với zero value).</details>

9. `timer.Stop()` trả về false nghĩa là gì? Từ Go 1.23 có cần drain `timer.C` sau Stop không?
   <details><summary>Đáp án</summary>False: timer đã fire hoặc đã bị stop trước đó. Từ Go 1.23 (go.mod khai báo go ≥ 1.23) không cần drain: sau Stop/Reset channel không còn giá trị cũ.</details>

10. Data race là gì? Race detector có bắt được mọi race không?
    <details><summary>Đáp án</summary>Hai goroutine truy cập cùng một biến đồng thời, ít nhất một là ghi, không có đồng bộ. Race detector chỉ phát hiện race trên những đoạn code thực sự chạy trong lần chạy đó (không phân tích tĩnh), nhưng không báo nhầm.</details>

11. Làm sao biết code của bạn có goroutine leak?
    <details><summary>Đáp án</summary>So sánh <code>runtime.NumGoroutine()</code> trước/sau trong test, dùng thư viện goleak, xem goroutine profile của pprof. Về thiết kế: mỗi goroutine phải có điều kiện dừng rõ ràng (ctx/done) và người chờ nó xong.</details>

## Bài tập

Đề bài ở [`exercises/07_concurrency_basics`](../../exercises/07_concurrency_basics) (package `concurrency`), 7 bài từ dễ đến khó:

1. `SumParallel` — tổng song song chia đoạn
2. `PingPong` — hai goroutine chuyền bóng qua channel
3. `Merge` — gộp hai channel, close đúng lúc
4. `WithTimeout` — chạy hàm với thời hạn, không leak
5. `Generate` — generator vô hạn, huỷ bằng done channel
6. `ParallelMap` — map song song giới hạn số worker, giữ thứ tự
7. `SquareSum` — pipeline fan-out/fan-in có context (tổng hợp)

```bash
go test -race ./exercises/07_concurrency_basics/                 # chấm bài của bạn
go test -race -tags solution ./exercises/07_concurrency_basics/  # chạy lời giải mẫu
```

## Checklist hoàn thành

- [ ] Chạy và đọc hiểu 13 bài trong chặng, làm các "BÀI TẬP NHỎ" cuối mỗi bài.
- [ ] Tự gây ra và đọc hiểu một deadlock "all goroutines are asleep".
- [ ] Tự gây ra một data race và thấy `-race` báo lỗi.
- [ ] Giải thích được bảng hành vi channel (nil / mở / đã đóng) không cần nhìn.
- [ ] Viết được for-select có timeout và tín hiệu dừng.
- [ ] Hoàn thành 7 bài tập, pass `go test -race`.
