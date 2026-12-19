# Project 02 — todo_api: REST API bằng thư viện chuẩn

REST API quản lý danh sách todo, **chỉ dùng stdlib**: router `http.ServeMux` của Go 1.22+ (method + wildcard), JSON, store interface + bản in-memory an toàn đồng thời, middleware logging (`slog`) và recover, validation, graceful shutdown, test đầy đủ bằng `httptest`.

```bash
go run ./projects/02_todo_api              # server thật ở :8080 — chạy mãi tới khi Ctrl+C
go run ./projects/02_todo_api -addr :9000  # đổi cổng
go run ./projects/02_todo_api -demo        # tự khởi động, gửi ~10 request mẫu, in kết quả rồi tắt
go test -race -cover ./projects/02_todo_api
```

> Đây là chương trình **duy nhất** trong repo chạy mãi (khi không có `-demo`). Nhấn **Ctrl+C** để tắt — server sẽ chờ request đang xử lý xong rồi mới thoát (graceful shutdown).

## API

| Method | Path | Body | Thành công | Lỗi |
|---|---|---|---|---|
| GET | `/healthz` | — | 200 `{"status":"ok"}` | |
| GET | `/todos?done=true\|false` | — | 200 `[...]` (luôn là mảng, kể cả rỗng) | 400 query sai |
| POST | `/todos` | `{"title":"...","done":false}` | 201 + header `Location` | 400 JSON sai, 413 body > 1MB, 422 validation |
| GET | `/todos/{id}` | — | 200 | 400 id sai, 404 |
| PUT | `/todos/{id}` | `{"title":"...","done":true}` (thay toàn bộ) | 200 | 400, 404, 422 |
| PATCH | `/todos/{id}` | `{"done":true}` (chỉ field gửi lên) | 200 | 400, 404, 422 |
| DELETE | `/todos/{id}` | — | 204 | 400, 404 |

Lỗi luôn có dạng `{"error":"thông báo"}`. Sai method → 405 kèm header `Allow` (ServeMux tự làm).

## Thử bằng curl

Mở terminal 1: `go run ./projects/02_todo_api`. Terminal 2:

```bash
curl -s localhost:8080/healthz
curl -si -X POST localhost:8080/todos -H 'Content-Type: application/json' -d '{"title":"Học Go"}'
curl -s -X POST localhost:8080/todos -d '{"title":"Viết test","done":true}'
curl -s localhost:8080/todos
curl -s 'localhost:8080/todos?done=true'
curl -s localhost:8080/todos/1
curl -s -X PATCH localhost:8080/todos/1 -d '{"done":true}'
curl -s -X PUT   localhost:8080/todos/1 -d '{"title":"Học Go thật kỹ","done":false}'
curl -si -X DELETE localhost:8080/todos/2
curl -s -X POST localhost:8080/todos -d '{"title":""}'          # 422
curl -s -X POST localhost:8080/todos -d '{"title":"x","id":9}'  # 400 unknown field
curl -si -X POST localhost:8080/todos/1                         # 405
```

Log mỗi request (ra stderr):

```
time=... level=INFO msg=request method=POST path=/todos status=201 bytes=127 duration=147µs
```

## Đề bài

### Cấp 1 — CRUD cơ bản

- [ ] Model `Todo{ID, Title, Done, CreatedAt, UpdatedAt}` với JSON tags `snake_case`.
- [ ] Router bằng `http.NewServeMux()` với pattern `"GET /todos/{id}"`, đọc id bằng `r.PathValue("id")`.
- [ ] Lưu trong `map[int64]Todo` bảo vệ bằng `sync.RWMutex`.
- [ ] Trả JSON đúng `Content-Type`, đúng status code (201 + `Location` khi tạo, 204 khi xoá).

### Cấp 2 — Chất lượng API

- [ ] Tách `Store` interface; handler chỉ phụ thuộc interface. `ErrNotFound` sentinel → 404 bằng `errors.Is`.
- [ ] Validation: title bắt buộc, trim khoảng trắng, tối đa 200 ký tự (đếm rune, không đếm byte).
- [ ] Decode JSON chặt chẽ: `http.MaxBytesReader`, `DisallowUnknownFields`, chỉ một object.
- [ ] PATCH dùng field con trỏ (`*string`, `*bool`) để phân biệt "không gửi" và "gửi giá trị zero".
- [ ] Lọc `?done=true|false`; danh sách rỗng trả `[]` chứ không phải `null`.
- [ ] Lỗi 500 không lộ chi tiết nội bộ cho client nhưng phải được log.

### Cấp 3 — Production

- [ ] Middleware `Logging` (slog, status, bytes, duration) và `Recover` (bắt panic → 500); hàm `Chain`.
- [ ] `http.Server` có `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`.
- [ ] Graceful shutdown: `signal.NotifyContext(SIGINT, SIGTERM)` → `srv.Shutdown(ctx)` có timeout.
- [ ] Test bằng `httptest.NewRecorder` (unit) và `httptest.NewServer` (qua mạng loopback); test đồng thời với `-race`; đồng hồ tiêm vào (`api.now`) để test thời gian xác định.
- [ ] Flag `-demo` để chạy thử tự động.

### Mở rộng (tuỳ chọn)

- Phân trang `?limit=&offset=`, sắp xếp `?sort=created_at`.
- Thay store bằng SQLite/PostgreSQL qua `database/sql` (không đổi handler!).
- Middleware request ID (`context.WithValue` với key kiểu riêng), CORS, rate limit (`time.Ticker` hoặc token bucket).
- Optimistic locking bằng `ETag`/`If-Match` để tránh lost update giữa hai PATCH đồng thời.
- Endpoint `/debug/pprof` (chỉ bật ở môi trường dev).

## Kiến thức dùng tới

| Kiến thức | Ở đâu | Chặng liên quan |
|---|---|---|
| `net/http`, ServeMux Go 1.22, `httptest` | `handler.go`, `api_test.go` | [13_networking](../../lessons/13_networking/), [14_testing](../../lessons/14_testing/) |
| `encoding/json`, struct tags, con trỏ cho optional | `handler.go` | [10_stdlib_utilities](../../lessons/10_stdlib_utilities/) |
| interface, embedding (`failingStore{Store}`) | `store.go`, test | [04_types](../../lessons/04_types/) |
| `sync.RWMutex`, `WaitGroup.Go` | `store.go`, test | [07_concurrency_basics](../../lessons/07_concurrency_basics/) |
| `context`, signal, graceful shutdown | `main.go` | [08_concurrency_patterns](../../lessons/08_concurrency_patterns/), [12_cli_os](../../lessons/12_cli_os/) |
| sentinel error, `errors.Is/As`, `http.MaxBytesError` | `handler.go` | [06_errors](../../lessons/06_errors/) |
| `log/slog` | `middleware.go` | [10_stdlib_utilities](../../lessons/10_stdlib_utilities/) |
| closure, middleware pattern, `slices.Backward` | `middleware.go` | [03_functions](../../lessons/03_functions/), [05_generics_iterators](../../lessons/05_generics_iterators/) |
| dependency injection, accept interfaces | `NewAPI` | [15_mastery](../../lessons/15_mastery/) |

## Ghi chú thiết kế

- **Không biến global**: `API` giữ store, logger, đồng hồ → mỗi test có instance riêng.
- **DTO tách khỏi model**: `createRequest`/`patchRequest` không có `ID`, `CreatedAt` → client không tự đặt được; kết hợp `DisallowUnknownFields` để báo lỗi khi gửi lên.
- **Get + Update không nguyên tử** trong `modify` — chấp nhận được với demo, nhưng store thật nên cung cấp update trong transaction.
- **Thứ tự middleware**: `Chain(mux, Logging, Recover)` = `Logging(Recover(mux))` → panic được Recover chuyển thành 500 *trước*, nên Logging vẫn ghi được status 500.
