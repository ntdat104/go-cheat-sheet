# Chặng 12 — CLI & OS

Go là ngôn ngữ số một để viết công cụ dòng lệnh và dịch vụ chạy trong container: một binary tĩnh,
khởi động tức thì, thư viện chuẩn có sẵn `flag`, `os`, `os/exec`, `os/signal`, `log/slog`.
Chặng này dạy bạn giao tiếp với hệ điều hành như một "công dân tốt": nhận tham số và cờ,
đọc cấu hình từ biến môi trường, ghi log có cấu trúc, chạy tiến trình khác, phản ứng với
tín hiệu để tắt êm (graceful shutdown) và trả exit code đúng quy ước.

## Mục tiêu

- Đọc tham số thô (`os.Args`), parse cờ với `flag`/`flag.NewFlagSet`, xây CLI có subcommand.
- Nạp cấu hình từ env (`LookupEnv`, parse kiểu, mặc định, fail fast).
- Ghi log với `log` và structured logging với `log/slog` (JSON, level, `With`, context attrs).
- Chạy lệnh ngoài với `os/exec` (pipe, phân loại lỗi, timeout) và hiểu `syscall.Exec`.
- Bắt `SIGINT`/`SIGTERM`, dùng `signal.NotifyContext`, viết graceful shutdown cho HTTP server.
- Dùng `os.Exit` đúng chỗ, hiểu vì sao defer không chạy và pattern `os.Exit(run())`.
- Thiết kế CLI test được: tách logic khỏi `os.Args`, `os.Stdout`, `os.Getenv`, `os.Exit`.

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [Command-Line Arguments](01_command_line_arguments/main.go) | `os.Args`, kiểm tra len, strconv, shell quoting | [command-line-arguments](https://gobyexample.com/command-line-arguments) |
| 02 | [Command-Line Flags](02_command_line_flags/main.go) | String/Int/Bool/Var, Duration, `flag.Func`, `flag.Value`, `NewFlagSet`, `ErrHelp`, `--`, env fallback | [command-line-flags](https://gobyexample.com/command-line-flags) |
| 03 | [Command-Line Subcommands](03_command_line_subcommands/main.go) | FlagSet mỗi lệnh, bảng lệnh, `run(args, stdout, stderr) int` | [command-line-subcommands](https://gobyexample.com/command-line-subcommands) |
| 04 | [Environment Variables](04_environment_variables/main.go) | Setenv/Getenv/LookupEnv/Unsetenv/Environ, ExpandEnv, config typed, env cho process con | [environment-variables](https://gobyexample.com/environment-variables) |
| 05 | [Logging](05_logging/main.go) | `log` flags/prefix/New, `slog` JSON/Text, LevelVar, With, Group, LogAttrs, handler đọc context, SetDefault | [logging](https://gobyexample.com/logging) |
| 06 | [Spawning Processes](06_spawning_processes/main.go) | `exec.Command`, Output/CombinedOutput/Run/Start/Wait, pipes, `*exec.ExitError`, `CommandContext` timeout | [spawning-processes](https://gobyexample.com/spawning-processes) |
| 07 | [Exec'ing Processes](07_execing_processes/main.go) | `exec.LookPath`, `syscall.Exec`, argv[0], thay thế tiến trình | [execing-processes](https://gobyexample.com/execing-processes) |
| 08 | [Signals](08_signals/main.go) | `signal.Notify`, tự gửi tín hiệu, `signal.NotifyContext`, `http.Server.Shutdown` | [signals](https://gobyexample.com/signals) |
| 09 | [Exit](09_exit/main.go) | `os.Exit`, defer không chạy, quy ước exit code, `os.Exit(run())` | [exit](https://gobyexample.com/exit) |

> Các bài 01–03 chạy được không cần tham số (tự dùng bộ tham số mẫu); truyền tham số thật
> hoặc `go build` để thử. Bài 07 thay thế chính nó bằng `ls`. Bài 09 **cố ý** thoát với mã 3.

## Tóm tắt lý thuyết

### Tham số & cờ

```go
args := os.Args[1:]                      // os.Args[0] là tên chương trình

fs := flag.NewFlagSet("app", flag.ContinueOnError)
port := fs.Int("port", 8080, "cổng")
fs.DurationVar(&timeout, "timeout", 5*time.Second, "timeout")
fs.Func("level", "debug|info", func(s string) error { ... })
if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) { return 0 } else if err != nil { return 2 }
rest := fs.Args()                        // positional; parse dừng ở positional đầu tiên hoặc "--"
```

Subcommand: `switch args[0]` hoặc `map[string]command`, mỗi lệnh một `FlagSet` parse `args[1:]`.

### Env

```go
v, ok := os.LookupEnv("APP_PORT")        // phân biệt "chưa đặt" và ""
os.ExpandEnv("$HOME/.config")
cmd.Env = append(os.Environ(), "K=V")    // env cho process con
t.Setenv("K", "V")                       // trong test
```

### Logging

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: &levelVar}))
logger = logger.With("service", "billing")
logger.InfoContext(ctx, "order created", "order_id", id, slog.Group("http", "status", 201))
slog.SetDefault(logger)                  // log.Println cũ cũng đi qua slog
```

### Tiến trình

```go
out, err := exec.Command("git", "rev-parse", "HEAD").Output()
var ee *exec.ExitError
if errors.As(err, &ee) { code := ee.ExitCode(); stderr := ee.Stderr }
errors.Is(err, exec.ErrNotFound)

ctx, cancel := context.WithTimeout(ctx, 2*time.Second); defer cancel()
exec.CommandContext(ctx, "sleep", "5").Run()   // bị kill khi hết hạn

bin, _ := exec.LookPath("ls"); syscall.Exec(bin, []string{"ls", "-l"}, os.Environ()) // thay thế
```

### Tín hiệu & thoát

```go
func main() { os.Exit(run()) }           // defer trong run vẫn chạy

func run() int {
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()
    go srv.Serve(ln)
    <-ctx.Done()
    stop()                               // Ctrl+C lần 2 = thoát cứng
    shCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    if err := srv.Shutdown(shCtx); err != nil { return 1 }
    return 0
}
```

Exit code: `0` OK · `1` lỗi chung · `2` sai cú pháp (flag) / panic · `126/127` shell không chạy/không thấy lệnh · `128+N` chết bởi tín hiệu N (130 = SIGINT, 137 = SIGKILL, 143 = SIGTERM).

## Gotchas

1. **`os.Args[3]` khi thiếu tham số** → panic index out of range. Luôn kiểm tra `len`.
2. **`flag` dừng parse ở positional đầu tiên**: `app file.txt -v` thì `-v` là positional.
3. **Cờ bool**: `-fork false` KHÔNG tắt cờ; phải viết `-fork=false`.
4. **`flag.ExitOnError`, `log.Fatal`, `os.Exit`** đều thoát ngay → `defer` không chạy, buffer không flush, file tạm không dọn.
5. **`os.Getenv` không phân biệt "chưa đặt" và rỗng** → dùng `LookupEnv`.
6. **`cmd.Env` khác nil thay thế TOÀN BỘ env** của process con — nhớ `append(os.Environ(), ...)`.
7. **Shell injection**: không ghép input người dùng vào `bash -c`; truyền args dạng slice.
8. **`exec.Command` không qua shell** → không có glob `*`, pipe `|`, `$VAR`.
9. **Đọc hết `StdoutPipe` trước khi `Wait`**; mỗi `*exec.Cmd` chỉ chạy được một lần.
10. **Channel của `signal.Notify` phải có buffer** — tín hiệu gửi không chặn, có thể bị bỏ.
11. **SIGKILL/SIGSTOP không bắt được** — graceful shutdown phải xong trong grace period.
12. **`srv.Serve` trả `http.ErrServerClosed` khi Shutdown** — không phải lỗi thật.
13. **slog key-value lẻ** → `!BADKEY`; `go vet` phát hiện được.
14. **Log secret/toàn bộ `os.Environ()`** → lộ thông tin; dùng `slog.LogValuer` để che.

## Câu hỏi tự kiểm tra

<details><summary>1. Vì sao nên dùng <code>flag.NewFlagSet(..., ContinueOnError)</code> thay vì cờ toàn cục trong code cần test?</summary>

FlagSet riêng parse được slice tuỳ ý (không phụ thuộc `os.Args`), gọi được nhiều lần, và trả lỗi thay vì `os.Exit(2)`, nên test được mọi trường hợp.
</details>

<details><summary>2. <code>app -v a.txt -n 5</code> với package flag: <code>-n</code> có được parse không?</summary>

Không. Parse dừng ở positional đầu tiên `a.txt`; `fs.Args()` = `["a.txt", "-n", "5"]`.
</details>

<details><summary>3. Làm sao phân biệt "lệnh không tồn tại" với "lệnh chạy nhưng thất bại"?</summary>

`errors.Is(err, exec.ErrNotFound)` (bọc trong `*exec.Error`) cho trường hợp đầu; `errors.As(err, &exitErr)` với `*exec.ExitError` và `exitErr.ExitCode()` cho trường hợp sau.
</details>

<details><summary>4. <code>exec.CommandContext</code> làm gì khi context hết hạn?</summary>

Gửi SIGKILL (mặc định, đổi được qua `cmd.Cancel`) cho tiến trình con; `Run`/`Wait` trả lỗi "signal: killed" và `ctx.Err()` là `DeadlineExceeded`. Tiến trình "cháu" có thể vẫn sống nếu không kill process group.
</details>

<details><summary>5. Khác nhau giữa <code>exec.Command(...).Run()</code> và <code>syscall.Exec</code>?</summary>

`Run` sinh tiến trình con, cha chờ rồi tiếp tục. `syscall.Exec` thay thế chính tiến trình hiện tại (giữ PID), không bao giờ trả về khi thành công, defer không chạy.
</details>

<details><summary>6. Vì sao Kubernetes/Docker cần chương trình xử lý SIGTERM?</summary>

Khi dừng pod/container, orchestrator gửi SIGTERM rồi chờ grace period trước khi SIGKILL. Bắt SIGTERM để ngừng nhận request mới, hoàn thành request đang chạy, flush log, đóng kết nối DB.
</details>

<details><summary>7. Đoạn <code>defer fmt.Println("!"); os.Exit(3)</code> in gì?</summary>

Không in gì; `os.Exit` thoát ngay, không chạy defer. Exit status là 3.
</details>

<details><summary>8. Pattern <code>func main() { os.Exit(run()) }</code> giải quyết vấn đề gì?</summary>

Mọi defer (đóng file, flush buffer, dọn file tạm) nằm trong `run` và chạy khi `run` return; chỉ sau đó `main` mới gọi `os.Exit` với mã mong muốn. `run` cũng dễ test.
</details>

<details><summary>9. Làm sao đưa <code>request_id</code> từ context vào mọi dòng log slog?</summary>

Viết `slog.Handler` bọc handler gốc, trong `Handle(ctx, r)` đọc giá trị từ ctx và `r.AddAttrs(...)`; gọi log bằng biến thể `InfoContext(ctx, ...)`. Nhớ bọc cả `WithAttrs`/`WithGroup`.
</details>

## Bài tập

Thư mục: [`exercises/12_cli_os`](../../exercises/12_cli_os) — package `cliapp`, 8 bài từ dễ đến khó
(ParseKV, LoadConfig, ParseOptions, Run subcommand, ExitCode, RunCommand với timeout, NewLogger slog, GracefulRun).

```bash
go test ./exercises/12_cli_os/                        # chấm bài của bạn
go test -race -tags solution ./exercises/12_cli_os/   # xem lời giải mẫu chạy
```

Các bài tập dùng lệnh `sh`, `tr`, `sleep` có sẵn trên macOS/Linux.

## Checklist hoàn thành

- [ ] Viết CLI nhận tham số, cờ (kể cả cờ tuỳ biến) và subcommand, có `-h` dễ hiểu.
- [ ] Nạp cấu hình từ env với giá trị mặc định và thông báo lỗi rõ ràng.
- [ ] Ghi log JSON bằng `slog`, đổi level lúc runtime, gắn attr chung và attr từ context.
- [ ] Chạy lệnh ngoài, đọc stdout/stderr, lấy exit code, đặt timeout.
- [ ] Giải thích được khác biệt `os/exec` vs `syscall.Exec`.
- [ ] Viết graceful shutdown cho HTTP server với `signal.NotifyContext` + `Shutdown`.
- [ ] Dùng `os.Exit(run())` và hiểu quy ước exit code.
- [ ] Hoàn thành 8 bài tập trong `exercises/12_cli_os`.
