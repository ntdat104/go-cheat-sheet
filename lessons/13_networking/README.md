# Chặng 13 — Networking (net/http)

Go được sinh ra cho server mạng: `net/http` trong stdlib đủ mạnh để chạy production
mà không cần framework. Từ Go 1.22, `ServeMux` hỗ trợ method và wildcard trong
pattern (`"GET /items/{id}"`), nên phần lớn dự án REST chỉ cần stdlib. Nhưng các giá trị
mặc định (client không timeout, server không timeout, `DefaultServeMux` toàn cục)
lại là bẫy kinh điển. Chặng này dạy bạn viết client/server **đúng cách** và
**an toàn**, kể cả khi nó chỉ là một service nhỏ.

## Mục tiêu

- Viết HTTP client có timeout, gắn context, kiểm tra status, đóng body.
- Viết HTTP server với `ServeMux` (Go 1.22 patterns), handler, `ResponseWriter` đúng thứ tự.
- Dùng `req.Context()` để dừng việc khi client bỏ đi; truyền ctx xuống tầng dưới.
- Dựng REST API JSON với store an toàn đồng thời, middleware, graceful shutdown.
- Cấu hình `http.Server` cho production và viết/xâu chuỗi middleware.
- Test handler bằng `httptest` (không cần mạng thật).

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [http_client](01_http_client) | `http.Get`, `http.Client{Timeout}`, `NewRequestWithContext`, `StatusCode`, POST JSON, `url.Values` | [http-client](https://gobyexample.com/http-client) |
| 02 | [http_server](02_http_server) | `Handler`/`HandlerFunc`, `ServeMux`, `net.Listen` + `Serve` + `Shutdown`, thứ tự ghi response | [http-server](https://gobyexample.com/http-server) |
| 03 | [http_context](03_http_context) | `req.Context()`, client hủy request, `WithTimeoutCause`, `WithValue`, `WithoutCancel` | [context](https://gobyexample.com/context) |
| 04 | [rest_api](04_rest_api) | `"GET /items/{id}"`, `r.PathValue`, JSON in/out, `RWMutex` store, logging/recover, `signal.NotifyContext` | bổ sung |
| 05 | [middleware_and_server_config](05_middleware_and_server_config) | chain middleware, `StripPrefix`/`TimeoutHandler`/`MaxBytesHandler`, `ReadHeaderTimeout`..., vì sao tránh `ListenAndServe` mặc định | bổ sung |

## Tóm tắt lý thuyết

### Client

```go
client := &http.Client{Timeout: 10 * time.Second} // tạo 1 lần, tái sử dụng

req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
req.Header.Set("Accept", "application/json")
resp, err := client.Do(req)
if err != nil { return err }               // lỗi mạng / timeout / ctx hủy
defer resp.Body.Close()                     // LUÔN đóng body
if resp.StatusCode != http.StatusOK {       // 4xx/5xx KHÔNG phải err!
    return fmt.Errorf("unexpected status %s", resp.Status)
}
err = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out)
```

### Server

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /items/{id}", getItem)   // Go 1.22: method + wildcard
mux.HandleFunc("GET /files/{path...}", file) // wildcard ăn phần còn lại
mux.HandleFunc("GET /{$}", home)             // chỉ khớp đúng "/"

func getItem(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")
    w.Header().Set("Content-Type", "application/json") // 1. header
    w.WriteHeader(http.StatusOK)                        // 2. status
    json.NewEncoder(w).Encode(item)                     // 3. body
}

srv := &http.Server{
    Addr: ":8080", Handler: mux,
    ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
    WriteTimeout: 10 * time.Second, IdleTimeout: 60 * time.Second,
}
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()
go func() {
    if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
        log.Fatal(err)
    }
}()
<-ctx.Done()
shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
srv.Shutdown(shutdownCtx) // ngừng nhận mới, chờ request đang chạy
```

### Middleware

```go
type Middleware func(http.Handler) http.Handler

func logging(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // trước
        next.ServeHTTP(w, r)
        // sau
    })
}
// Chain(h, A, B, C) == A(B(C(h)))   → request đi A → B → C → h
```

### Context trong handler

```go
func h(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()                    // hủy khi client ngắt / handler return
    rows, err := db.QueryContext(ctx, q)  // truyền xuống mọi tầng
    select { case <-ctx.Done(): return; case res := <-work: ... }
}
```

### Test không cần mạng

```go
rec := httptest.NewRecorder()
handler.ServeHTTP(rec, httptest.NewRequest("GET", "/items/1", nil))
// rec.Code, rec.Body.String(), rec.Header()

srv := httptest.NewServer(handler) // server thật trên 127.0.0.1:<port>
defer srv.Close()
resp, _ := srv.Client().Get(srv.URL + "/items/1")
```

## Gotchas

1. **`http.DefaultClient` và `http.Get` không có timeout** — server treo là client treo theo.
2. **`err == nil` không có nghĩa là 2xx** — phải tự kiểm tra `resp.StatusCode`.
3. **Quên `resp.Body.Close()`** → rò rỉ connection/goroutine. Nên drain body (`io.Copy(io.Discard, ...)`) để connection được tái sử dụng.
4. **Tạo `http.Client` mới cho mỗi request** → mất pool keep-alive. Tạo một lần, dùng chung (an toàn cho goroutine).
5. **Ghi header sau `Write`** bị bỏ qua: `Write` đầu tiên ngầm gửi `200` + header. Thứ tự: `Header().Set` → `WriteHeader` → `Write`.
6. **Quên `return` sau `http.Error`** → handler ghi tiếp body.
7. **Handler chạy đồng thời** — state chung (map, counter) phải có mutex/atomic. Chạy test với `-race`.
8. **`http.ListenAndServe(addr, nil)`** = không timeout + `DefaultServeMux` toàn cục + không graceful shutdown.
9. **`r.Context()` bị hủy khi handler return** — goroutine nền dùng ctx đó sẽ bị hủy theo; dùng `context.WithoutCancel`.
10. **Shutdown ctx tạo từ ctx đã hủy** (ctx của signal) → `Shutdown` trả lỗi ngay. Dùng `context.Background()`.
11. **Pattern trùng/xung đột trên ServeMux** (vd `"/items/{id}"` và `"/{x}/1"`) → panic lúc đăng ký. Pattern cụ thể hơn thắng.
12. **`WriteTimeout` quá ngắn** cắt ngang streaming/download lớn — dùng `http.NewResponseController(w).SetWriteDeadline` theo từng handler.

## Câu hỏi tự kiểm tra

<details>
<summary>1. <code>client.Get</code> trả về 500 thì <code>err</code> là gì?</summary>

`nil`. `err` chỉ khác nil với lỗi mạng, timeout, URL sai, ctx hủy, quá số redirect.
Status 4xx/5xx phải tự kiểm tra qua `resp.StatusCode`.
</details>

<details>
<summary>2. <code>Client.Timeout</code> khác gì context có deadline?</summary>

`Client.Timeout` áp cho mọi request của client đó (kể cả đọc body, redirect). Context gắn
theo từng request và có thể hủy chủ động (`cancel()`), lan truyền từ ctx của request đang
xử lý ở server. Có thể dùng cả hai; cái nào hết trước sẽ thắng.
</details>

<details>
<summary>3. Vì sao <code>http.HandlerFunc(f)</code> lại là một <code>http.Handler</code>?</summary>

`HandlerFunc` là kiểu hàm có method `ServeHTTP(w, r)` gọi lại chính `f(w, r)`, nên nó thỏa
interface `Handler`. Đây là pattern adapter.
</details>

<details>
<summary>4. Middleware <code>Chain(h, A, B)</code>: request đi qua A hay B trước?</summary>

A trước (A là lớp ngoài cùng): A → B → h, rồi response đi ngược B → A.
</details>

<details>
<summary>5. Khi client đóng kết nối giữa chừng, handler biết bằng cách nào?</summary>

`r.Context().Done()` được đóng, `r.Context().Err()` là `context.Canceled`. Handler nên
`select` trên nó hoặc truyền ctx xuống các lời gọi DB/API để chúng tự hủy.
</details>

<details>
<summary>6. <code>ReadHeaderTimeout</code> chống được kiểu tấn công nào?</summary>

Slowloris: client mở rất nhiều kết nối và gửi header nhỏ giọt để giữ kết nối, làm cạn
file descriptor/goroutine của server.
</details>

<details>
<summary>7. <code>srv.Shutdown</code> làm gì và <code>Serve</code> trả về gì sau đó?</summary>

Đóng listener (ngừng nhận kết nối mới), đóng các kết nối idle, chờ request đang chạy xong
(tới deadline ctx). `Serve`/`ListenAndServe` trả ngay `http.ErrServerClosed`, đây là lỗi bình thường.
</details>

<details>
<summary>8. Gửi <code>POST</code> tới route đăng ký <code>"GET /items"</code> thì sao?</summary>

ServeMux (Go 1.22+) trả `405 Method Not Allowed` kèm header `Allow: GET, HEAD`. Pattern `GET` cũng tự khớp `HEAD`.
</details>

## Bài tập

Thư mục: [`exercises/13_networking`](../../exercises/13_networking) — 8 bài, dùng `httptest`:
`HelloHandler`, `WriteJSON`, `UserRoutes` (Go 1.22 patterns), `FetchText`, `GetWithTimeout`,
`Chain`, `Recover`, và bài tổng hợp `CounterAPI` (an toàn đồng thời).

```bash
go test ./exercises/13_networking/                        # chấm bài của bạn
go test -race -tags solution ./exercises/13_networking/   # chạy lời giải mẫu
```

## Checklist hoàn thành

- [ ] Viết được client có timeout, context, kiểm tra status, đóng body.
- [ ] Giải thích được vì sao không dùng `http.DefaultClient` / `http.ListenAndServe(addr, nil)` ở production.
- [ ] Dùng thành thạo pattern Go 1.22: method, `{id}`, `{path...}`, `{$}`, `r.PathValue`.
- [ ] Ghi response đúng thứ tự Header → WriteHeader → Write.
- [ ] Handler tôn trọng `r.Context()`; truyền ctx xuống tầng dưới.
- [ ] Viết và xâu chuỗi middleware (logging, recover, auth).
- [ ] Graceful shutdown với `signal.NotifyContext` + `srv.Shutdown`.
- [ ] Test handler bằng `httptest.NewRecorder` và `httptest.NewServer`; chạy `-race` sạch.
- [ ] Làm xong 8 bài tập trong `exercises/13_networking`.
