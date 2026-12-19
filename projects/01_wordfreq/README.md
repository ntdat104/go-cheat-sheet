# Project 01 — wordfreq: đếm tần suất từ song song

CLI đọc nhiều file văn bản **song song**, đếm số lần xuất hiện của từng từ, gộp kết quả và in ra top N từ phổ biến nhất. Không có file đầu vào thì chạy trên dữ liệu mẫu được **nhúng vào binary** bằng `embed`.

```bash
go run ./projects/01_wordfreq                       # dữ liệu mẫu nhúng
go run ./projects/01_wordfreq -top 10 a.txt b.txt   # file của bạn
go run ./projects/01_wordfreq -top 5 -workers 4 $(find lessons -name '*.go')
go test -race ./projects/01_wordfreq
go test -bench=. -benchmem ./projects/01_wordfreq
```

Output mẫu:

```
(không có file đầu vào — dùng 3 file mẫu nhúng)
#  Từ      Số lần
1  go      8
2  is      8
3  the     6
...
3 file, 192 từ, 142 từ khác nhau, 351µs
```

## Đề bài

Hãy thử tự viết trước khi đọc lời giải (`main.go`, `wordfreq.go`, `wordfreq_test.go`).

### Cấp 1 — Cơ bản

- [ ] Đọc **một** file bằng `bufio.Scanner` với `bufio.ScanWords`, đếm từ vào `map[string]int`.
- [ ] Chuẩn hoá từ: chữ thường, bỏ dấu câu hai đầu (`"Go,"` → `"go"`), giữ chữ có dấu tiếng Việt.
- [ ] Sắp xếp theo số lần giảm dần, **cùng số lần thì theo chữ cái** (kết quả phải xác định), in top N.
- [ ] Flag `-top N` (mặc định 10).

### Cấp 2 — Song song

- [ ] Nhận nhiều file từ `flag.Args()`.
- [ ] Worker pool: flag `-workers` (mặc định `runtime.GOMAXPROCS(0)`), channel `jobs` và `results`.
- [ ] Merge kết quả ở **một** goroutine duy nhất (không cần mutex) hoặc dùng mutex — giải thích lựa chọn.
- [ ] Một file lỗi không làm hỏng cả chương trình: gom lỗi bằng `errors.Join`, exit code 1.
- [ ] Chạy sạch `go test -race`.

### Cấp 3 — Production-ready

- [ ] Code đọc file nhận `fs.FS` → test bằng `testing/fstest.MapFS` không cần đụng đĩa.
- [ ] Test end-to-end hàm `run(ctx, args, stdout, stderr) int` với file thật trong `t.TempDir()`.
- [ ] Nhúng dữ liệu mẫu bằng `//go:embed sample/*.txt`.
- [ ] Hủy bằng `context`: `-timeout` và Ctrl+C (`signal.NotifyContext`).
- [ ] Benchmark `CountReader` bằng `b.Loop()` (Go 1.24+), thử tối ưu và so sánh bằng `-benchmem`.

### Mở rộng (tuỳ chọn)

- Flag `-min-len`, `-stopwords file.txt`, output JSON (`-json`).
- Đọc từ stdin khi tham số là `-`.
- Dùng `filepath.WalkDir` để đếm cả thư mục.
- So sánh hiệu năng: mỗi worker một map riêng rồi merge vs. một map chung có `sync.Mutex`.

## Kiến thức dùng tới

| Kiến thức | Ở đâu trong lời giải | Chặng liên quan |
|---|---|---|
| `flag.NewFlagSet`, `ContinueOnError` | `run` | [12_cli_os](../../lessons/12_cli_os/) |
| `bufio.Scanner`, `ScanWords`, `Buffer` | `CountReader` | [11_files_io](../../lessons/11_files_io/) |
| `strings`, `unicode` | `normalize` | [09_text_processing](../../lessons/09_text_processing/) |
| map, `slices.SortFunc`, `cmp.Or` | `TopN` | [02_collections](../../lessons/02_collections/), [05_generics_iterators](../../lessons/05_generics_iterators/) |
| worker pool, `sync.WaitGroup.Go`, đóng channel đúng chỗ | `CountFiles` | [07_concurrency_basics](../../lessons/07_concurrency_basics/), [08_concurrency_patterns](../../lessons/08_concurrency_patterns/) |
| `errors.Join`, `errors.Is(err, fs.ErrNotExist)` | `CountFiles`, test | [06_errors](../../lessons/06_errors/) |
| `embed.FS`, `fs.FS`, `fs.Glob` | `sampleFS` | [11_files_io](../../lessons/11_files_io/) |
| `fstest.MapFS`, `t.TempDir`, table-driven, benchmark | `wordfreq_test.go` | [14_testing](../../lessons/14_testing/) |
| `text/tabwriter` | in bảng | [10_stdlib_utilities](../../lessons/10_stdlib_utilities/) |
| `context`, `signal.NotifyContext` | `main`, `run` | [08_concurrency_patterns](../../lessons/08_concurrency_patterns/) |

## Ghi chú thiết kế

- **Vì sao merge ở một goroutine?** Mỗi worker trả về map riêng của file; chỉ goroutine gọi `CountFiles` ghi vào `total` → không có chia sẻ bộ nhớ, không cần khoá ("share memory by communicating").
- **Ai đóng channel?** `jobs` do producer đóng; `results` được đóng bởi một goroutine riêng chờ `wg.Wait()` — quy tắc: *chỉ bên gửi đóng channel, và chỉ khi chắc chắn không còn ai gửi*.
- **Tránh goroutine leak khi hủy**: mọi lệnh gửi channel đều nằm trong `select` với `<-ctx.Done()`.
- **`osFS`**: `os.DirFS(".")` từ chối đường dẫn tuyệt đối/`../` (do `fs.ValidPath`), nên CLI dùng một `fs.FS` tối giản gọi thẳng `os.Open`.
