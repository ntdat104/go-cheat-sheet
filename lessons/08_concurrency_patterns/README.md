# Chặng 08 — Concurrency Patterns

Chặng 07 dạy các "viên gạch": goroutine, channel, select, timer. Chặng này dạy cách **xây nhà** bằng chúng:
worker pool, rate limiter, pipeline, errgroup… cùng các công cụ đồng bộ của `sync`, `sync/atomic` và
`context`. Đây là phần mà phỏng vấn Go hỏi nhiều nhất và production gặp lỗi nhiều nhất (data race,
deadlock, goroutine leak). Nắm vững chặng này là điều kiện để viết service Go đáng tin cậy.

## Mục tiêu

Sau chặng này bạn có thể:

- Dựng worker pool, pipeline, fan-out/fan-in, giới hạn concurrency, giữ thứ tự kết quả.
- Chọn đúng công cụ: channel, `Mutex`/`RWMutex`, atomic, goroutine sở hữu state.
- Dùng `WaitGroup` (kể cả `wg.Go` của Go 1.25) và tự cài errgroup + semaphore bằng stdlib.
- Lan truyền hủy/timeout bằng `context` và viết code **không rò rỉ goroutine**.
- Dùng `sync.Once`/`OnceValue`, `sync.Pool`, `sync.Map`, `sync.Cond` đúng chỗ.
- Luôn kiểm tra code bằng `go test -race` và `go vet`.

## Bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [Worker Pools](01_worker_pools) | jobs/results channel, closer goroutine, giữ thứ tự bằng index | [worker-pools](https://gobyexample.com/worker-pools) |
| 02 | [WaitGroups](02_waitgroups) | `wg.Go` (1.25), Add trước khi spawn, truyền `*WaitGroup`, gom lỗi | [waitgroups](https://gobyexample.com/waitgroups) |
| 03 | [Rate Limiting](03_rate_limiting) | `time.Tick`, bursty limiter, token bucket, `Allow` vs `Wait` | [rate-limiting](https://gobyexample.com/rate-limiting) |
| 04 | [Atomic Counters](04_atomic_counters) | `atomic.Int64/Uint64/Bool/Pointer`, CAS loop | [atomic-counters](https://gobyexample.com/atomic-counters) |
| 05 | [Mutexes](05_mutexes) | `Mutex`, `RWMutex`, copylocks, giữ lock ngắn | [mutexes](https://gobyexample.com/mutexes) |
| 06 | [Stateful Goroutines](06_stateful_goroutines) | goroutine sở hữu state, so sánh với mutex | [stateful-goroutines](https://gobyexample.com/stateful-goroutines) |
| 07 | [Context](07_context) | `WithCancel/Timeout/Deadline/Value/CancelCause`, `AfterFunc`, `WithoutCancel` | bổ sung |
| 08 | [Pipelines, Fan-out, Fan-in](08_pipelines_fan_out_fan_in) | stage, merge, hủy pipeline, bounded parallelism | bổ sung |
| 09 | [Sync Primitives](09_sync_primitives) | `Once`/`OnceValue`/`OnceFunc`, `Cond`, `Pool`, `sync.Map` | bổ sung |
| 10 | [Errgroup & Semaphore](10_errgroup_and_semaphore) | errgroup tối giản, `SetLimit`, semaphore bằng buffered channel | bổ sung |

Chạy một bài: `go run ./lessons/08_concurrency_patterns/01_worker_pools` (thêm `-race` để bật race detector).

## Tóm tắt lý thuyết

### Worker pool

```go
jobs, results := make(chan Job), make(chan Result)
var wg sync.WaitGroup
for range n {
    wg.Go(func() {
        for j := range jobs { results <- do(j) }
    })
}
go func() { for _, j := range all { jobs <- j }; close(jobs) }() // producer đóng jobs
go func() { wg.Wait(); close(results) }()                       // closer goroutine
for r := range results { ... }                                   // kết quả theo thứ tự HOÀN THÀNH
```

Cần giữ thứ tự → gắn `idx` vào job và ghi `out[idx]`.

### WaitGroup

```go
var wg sync.WaitGroup
for _, x := range items {
    wg.Go(func() { process(x) })   // Go 1.25+: Add(1) + go + defer Done()
}
wg.Wait()

// Cách cũ: Add TRƯỚC khi `go`, Done bằng defer, truyền *sync.WaitGroup
wg.Add(1)
go func() { defer wg.Done(); process(x) }()
```

### Mutex / RWMutex / atomic

```go
type Cache struct {
    mu sync.RWMutex      // đặt ngay trên field nó bảo vệ
    m  map[string]string
}
func (c *Cache) Get(k string) string { c.mu.RLock(); defer c.mu.RUnlock(); return c.m[k] }

var hits atomic.Int64      // typed atomic: không thể truy cập "thường" nhầm
hits.Add(1); hits.Load(); hits.CompareAndSwap(old, new)
```

| Tình huống | Chọn |
|---|---|
| Bộ đếm, cờ, con trỏ cấu hình hot-reload | `atomic` |
| State nhỏ (map, vài field), thao tác ngắn | `Mutex` (đọc nhiều: `RWMutex`) |
| State gắn với vòng đời/sự kiện, cần `select` nhiều nguồn | goroutine sở hữu state + channel |
| Chuyển quyền sở hữu dữ liệu giữa các bước | channel (pipeline) |

### Context

```go
ctx, cancel := context.WithTimeout(parent, 2*time.Second)
defer cancel()                                   // LUÔN gọi cancel
select {
case v := <-work:   ...
case <-ctx.Done():  return ctx.Err()             // Canceled / DeadlineExceeded
}
ctx, cancel := context.WithCancelCause(parent); cancel(err); context.Cause(ctx) // lý do hủy
stop := context.AfterFunc(ctx, cleanup)          // chạy cleanup khi ctx bị hủy
bg := context.WithoutCancel(ctx)                 // giữ Value, bỏ hủy (việc nền sau request)
```

Quy tắc: `ctx` là **tham số đầu tiên**, không lưu trong struct, không truyền `nil` (dùng `context.TODO()`),
`WithValue` chỉ cho dữ liệu theo request (request ID, trace), key là kiểu không export.

### Pipeline có hủy

```go
func stage(ctx context.Context, in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)                 // stage tự đóng kênh ra
        for v := range in {
            select {
            case out <- f(v):
            case <-ctx.Done(): return    // không kẹt khi consumer bỏ đi
            }
        }
    }()
    return out
}
```

### Semaphore & errgroup

```go
sem := make(chan struct{}, limit)
sem <- struct{}{}            // acquire (ở goroutine cha => giới hạn cả số goroutine)
go func() { defer func() { <-sem }(); work() }()

g, ctx := WithContext(ctx)   // bản tự cài; production: golang.org/x/sync/errgroup
g.SetLimit(8)
g.Go(func() error { return fetch(ctx) })
err := g.Wait()              // lỗi đầu tiên; ctx bị hủy ngay khi có lỗi
```

### Package `sync` khác

- `sync.OnceValue(f)` / `OnceValues` / `OnceFunc` (Go 1.21) — lazy init gọn hơn `Once` + biến toàn cục.
- `sync.Pool` — tái sử dụng object tạm (buffer); không phải cache, nhớ `Reset`.
- `sync.Map` — chỉ cho key ghi-một-lần-đọc-nhiều hoặc các goroutine dùng tập key rời nhau; còn lại dùng `map + Mutex`.
- `sync.Cond` — hiếm dùng; `Wait` trong vòng `for`; thường channel làm gọn hơn.

## Gotchas

1. **Goroutine leak**: consumer return sớm → producer kẹt mãi ở `ch <- v`. Mọi lệnh gửi trong goroutine nền nên `select` với `ctx.Done()`.
2. **`wg.Add` bên trong goroutine** là race với `wg.Wait()`. Add trước khi `go`, hoặc dùng `wg.Go`.
3. **Copy mutex/WaitGroup** (truyền bằng giá trị, receiver giá trị) → hai bản khóa độc lập. `go vet` (copylocks) bắt được.
4. **Map không an toàn đa luồng**: ghi đồng thời → `fatal error: concurrent map writes` (không recover được).
5. **Chỉ người gửi duy nhất mới `close`**. Nhiều worker cùng gửi → close bằng closer goroutine sau `wg.Wait()`.
6. **Fan-out mất thứ tự** — cần thứ tự thì mang index.
7. **Hủy context chỉ là tín hiệu** — code không kiểm tra `ctx.Done()` thì vẫn chạy tiếp.
8. **Quên `cancel()`** → rò rỉ timer/context con (`go vet` lostcancel).
9. **`sync.Mutex` không reentrant**; `RLock` → `Lock` (nâng cấp) là deadlock.
10. **Giữ lock khi làm I/O / gọi callback** → nghẽn hoặc deadlock. Lock ngắn, sao chép dữ liệu ra rồi xử lý.
11. **Atomic chỉ bảo vệ một biến**; đọc hai biến atomic liên tiếp không phải snapshot nhất quán.
12. Không có `-race` thì đừng tin "chạy ra kết quả đúng".

## Câu hỏi tự kiểm tra

<details>
<summary>1. Vì sao kết quả của worker pool thường không theo thứ tự input? Làm sao giữ thứ tự?</summary>

Các worker chạy song song và gửi kết quả khi **xong**, job nhanh về trước. Giữ thứ tự bằng cách gắn index vào job rồi ghi `out[idx]` (mỗi goroutine ghi ô riêng nên không race), hoặc sort sau.
</details>

<details>
<summary>2. <code>wg.Go(f)</code> khác gì <code>wg.Add(1); go func(){ defer wg.Done(); f() }()</code>?</summary>

Về ngữ nghĩa là như nhau (Go 1.25+), nhưng `wg.Go` không thể quên `Done`, không thể đặt `Add` sai chỗ. Lưu ý doc: `f` không được panic.
</details>

<details>
<summary>3. Điều gì xảy ra nếu truyền <code>sync.WaitGroup</code> theo giá trị vào hàm worker?</summary>

Worker gọi `Done` trên bản sao; bộ đếm gốc không giảm → `Wait()` chờ mãi (deadlock, runtime có thể báo "all goroutines are asleep"). `go vet` cảnh báo "passes lock by value".
</details>

<details>
<summary>4. Khi nào dùng atomic, khi nào dùng mutex?</summary>

Atomic cho **một** giá trị đơn giản (counter, cờ, con trỏ). Khi cần cập nhật/đọc **nhiều** giá trị nhất quán với nhau hoặc cấu trúc như map → mutex.
</details>

<details>
<summary>5. RWMutex có luôn nhanh hơn Mutex khi đọc nhiều không?</summary>

Không. RWMutex tốn chi phí hơn; với critical section rất ngắn Mutex thường nhanh ngang hoặc hơn. Chỉ chọn RWMutex khi đọc chiếm đa số và đoạn đọc đủ dài — hãy đo bằng benchmark.
</details>

<details>
<summary>6. "Share memory by communicating" có nghĩa là không bao giờ dùng mutex?</summary>

Không. Đó là định hướng thiết kế: ưu tiên để một goroutine sở hữu dữ liệu và trao đổi qua channel khi phù hợp (pipeline, state gắn sự kiện). Với cache/counter đơn giản, mutex rõ ràng và nhanh hơn. Chọn cách khiến tính đúng đắn dễ lập luận nhất.
</details>

<details>
<summary>7. Context con có timeout 1 giờ, context cha timeout 1 giây. Con bị hủy khi nào?</summary>

Sau 1 giây — hủy cha luôn lan xuống con. Con không thể sống lâu hơn cha.
</details>

<details>
<summary>8. Có nên truyền DB connection hay logger qua <code>context.WithValue</code>?</summary>

Không. Đó là dependency — truyền tường minh qua tham số/field. `WithValue` chỉ cho dữ liệu theo request đi xuyên API (request ID, trace span, thông tin auth), dùng key kiểu không export.
</details>

<details>
<summary>9. Làm sao để pipeline không rò rỉ goroutine khi consumer dừng đọc sớm?</summary>

Truyền `ctx` cho mọi stage; mọi lệnh gửi dùng `select { case out <- v: case <-ctx.Done(): return }`; mỗi stage `defer close(out)`; consumer gọi `cancel()` khi bỏ đi.
</details>

<details>
<summary>10. errgroup khác WaitGroup ở đâu?</summary>

errgroup trả về **lỗi đầu tiên**, tự hủy context chung khi có lỗi (với `WithContext`), và có `SetLimit` để giới hạn concurrency. WaitGroup chỉ chờ.
</details>

<details>
<summary>11. Vì sao nên acquire semaphore ở goroutine cha thay vì bên trong goroutine con?</summary>

Acquire ở cha giới hạn luôn **số goroutine tồn tại**. Acquire trong con vẫn giới hạn số đang chạy, nhưng có thể đã spawn hàng triệu goroutine đang chờ, tốn bộ nhớ.
</details>

<details>
<summary>12. sync.Pool có dùng làm cache được không?</summary>

Không. GC có thể xóa object trong Pool bất cứ lúc nào. Pool chỉ để tái sử dụng object tạm nhằm giảm allocation.
</details>

## Bài tập

Thư mục: [`exercises/08_concurrency_patterns`](../../exercises/08_concurrency_patterns) (package `patterns`).

| # | Bài | Độ khó |
|---|-----|--------|
| 1 | `SafeCounter` — bộ đếm theo key an toàn đa luồng + Snapshot | dễ |
| 2 | `ParallelSum` — chia mảng, tính tổng song song | dễ |
| 3 | `OrderedPool` — worker pool trả kết quả đúng thứ tự | trung bình |
| 4 | `TokenBucket` — rate limiter với đồng hồ truyền vào | trung bình |
| 5 | `Pipeline` — chuỗi stage có hủy bằng context | trung bình |
| 6 | `ParallelMap` — generic, giới hạn concurrency, lỗi đầu tiên hủy phần còn lại | khó |
| 7 | `FirstSuccess` — chạy nhiều replica, lấy kết quả thành công đầu tiên | khó |
| 8 | `Group` — errgroup tối giản có `SetLimit` | tổng hợp |

```bash
go test -race ./exercises/08_concurrency_patterns/                  # chấm bài của bạn
go test -race -run TestPipeline ./exercises/08_concurrency_patterns/ # chấm một bài
go test -race -tags solution ./exercises/08_concurrency_patterns/   # chạy lời giải mẫu
```

## Checklist hoàn thành

- [ ] Chạy cả 10 bài với `go run -race` và đọc kỹ các `GOTCHA`/`TIP`.
- [ ] Giải thích được closer goroutine và vì sao worker không được `close(results)`.
- [ ] Viết được WaitGroup theo cả hai cách (`wg.Go` và `Add/Done`) đúng quy tắc.
- [ ] Viết được token bucket và biết `golang.org/x/time/rate`.
- [ ] Chọn đúng giữa atomic / mutex / goroutine sở hữu state cho một tình huống cho trước.
- [ ] Mọi hàm chạy lâu/chờ I/O của bạn nhận `ctx context.Context` làm tham số đầu và tôn trọng `ctx.Done()`.
- [ ] Viết pipeline có hủy mà không rò rỉ goroutine.
- [ ] Tự cài được errgroup + semaphore chỉ bằng stdlib.
- [ ] Hoàn thành 8 bài tập, `go test -race` pass.
