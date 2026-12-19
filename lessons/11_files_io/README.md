# Chặng 11 — Files & I/O

Gần như mọi chương trình thật đều đọc/ghi dữ liệu: file cấu hình, log, upload, CSV, HTTP body,
stdin/stdout. Trong Go, tất cả đều xoay quanh hai interface nhỏ xíu `io.Reader` và `io.Writer`.
Hiểu chúng (cùng `bufio`, `os`, `path/filepath`, `io/fs`, `embed`) là bạn có thể ghép nối mọi
nguồn dữ liệu như lắp Lego, viết code dễ test và không "nổ RAM" khi gặp file lớn.

## Mục tiêu

Sau chặng này bạn có thể:

- Giải thích hợp đồng của `Read`/`Write`, viết Reader/Writer tuỳ biến, dùng `io.Copy`, `MultiWriter`, `TeeReader`, `LimitReader`, `io.Pipe`.
- Đọc/ghi file đúng cách: `os.ReadFile`/`WriteFile`, `Open`/`Create`/`OpenFile`, `Seek`, `bufio`, `Sync`, kiểm tra lỗi `Close`, ghi nguyên tử.
- Viết line filter kiểu Unix (stdin → stdout) và phát hiện stdin là pipe hay terminal.
- Thao tác đường dẫn portable và an toàn (`filepath`, `path`, `IsLocal`, `os.Root`).
- Làm việc với thư mục, duyệt đệ quy (`WalkDir`), `Glob`, file/thư mục tạm.
- Nhúng file vào binary bằng `//go:embed` và phục vụ static assets.
- Viết code nhận `fs.FS` và test bằng `fstest.MapFS` không cần đụng đĩa.

## Bảng bài học

| # | Bài | Khái niệm chính | Nguồn |
|---|-----|-----------------|-------|
| 01 | [io.Reader & io.Writer](01_io_reader_writer/main.go) | contract Read/Write, io.Copy, MultiWriter, TeeReader, LimitReader, MultiReader, SectionReader, Pipe, bufio, bytes.Buffer, Reader tuỳ biến | bổ sung |
| 02 | [Reading Files](02_reading_files/main.go) | ReadFile, Open, Read, Seek, ReadAtLeast/ReadFull, ReadAt, Peek, Scanner, Stat, fs.ErrNotExist | [reading-files](https://gobyexample.com/reading-files) |
| 03 | [Writing Files](03_writing_files/main.go) | WriteFile, Create, OpenFile + cờ, quyền & umask, Sync, bufio.Writer.Flush, lỗi Close, atomic write | [writing-files](https://gobyexample.com/writing-files) |
| 04 | [Line Filters](04_line_filters/main.go) | bufio.Scanner trên stdin, phát hiện pipe bằng `Stat().Mode()`, grep/uniq | [line-filters](https://gobyexample.com/line-filters) |
| 05 | [File Paths](05_file_paths/main.go) | Join, Dir, Base, Split, Ext, Rel, Abs, Clean, Match, `path` vs `filepath`, IsLocal, os.Root | [file-paths](https://gobyexample.com/file-paths) |
| 06 | [Directories](06_directories/main.go) | Mkdir(All), ReadDir, Chdir, WalkDir, SkipDir, os.DirFS + fs.WalkDir, Glob, Rename, CopyFS | [directories](https://gobyexample.com/directories) |
| 07 | [Temporary Files & Dirs](07_temporary_files_and_directories/main.go) | CreateTemp, MkdirTemp, pattern `*`, dọn dẹp, t.TempDir | [temporary-files-and-directories](https://gobyexample.com/temporary-files-and-directories) |
| 08 | [Embed Directive](08_embed_directive/main.go) | `//go:embed` vào string/[]byte/embed.FS, `all:`, fs.Sub, http.FileServerFS | [embed-directive](https://gobyexample.com/embed-directive) |
| 09 | [io/fs Abstraction](09_fs_abstraction/main.go) | fs.FS, ReadFile/ReadDir/Stat/Glob/Sub/WalkDir, fstest.MapFS, fstest.TestFS, FS tự viết | bổ sung |

## Tóm tắt lý thuyết

### io.Reader / io.Writer

```go
type Reader interface { Read(p []byte) (n int, err error) }
type Writer interface { Write(p []byte) (n int, err error) }

for {
    n, err := r.Read(buf)
    process(buf[:n])           // xử lý n byte TRƯỚC khi xét err
    if err == io.EOF { break } // EOF = hết dữ liệu, không phải lỗi
    if err != nil { return err }
}
```

| Cần gì | Dùng |
|---|---|
| Đọc hết vào RAM | `io.ReadAll(r)` (bọc `io.LimitReader` nếu input không tin cậy) |
| Bơm Reader → Writer | `io.Copy(dst, src)` (buffer 32KB, không tốn RAM) |
| Ghi ra nhiều nơi | `io.MultiWriter(file, hash, os.Stdout)` |
| Đọc và đồng thời sao chép | `io.TeeReader(r, w)` |
| Nối nhiều Reader | `io.MultiReader(r1, r2)` |
| Đọc đúng đủ N byte | `io.ReadFull(r, buf)` |
| Nối goroutine ghi với goroutine đọc | `pr, pw := io.Pipe()` |
| Buffer trong bộ nhớ | `bytes.Buffer` (R+W), `strings.NewReader`, `bytes.NewReader` |
| Đọc theo dòng/từ | `bufio.Scanner` (+ `Split(bufio.ScanWords)`, `Buffer(...)`) |
| Ghi buffer | `bufio.NewWriter(w)` … `Flush()` |

### File

```go
data, err := os.ReadFile(path)                      // file nhỏ
err = os.WriteFile(path, data, 0o644)                // tạo/ghi đè

f, err := os.Open(path)                              // đọc
defer f.Close()

f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644) // append log

func save(path string) (err error) {                 // ghi: PHẢI kiểm tra lỗi Close
    f, err := os.Create(path)
    if err != nil { return err }
    defer func() { err = errors.Join(err, f.Close()) }()
    w := bufio.NewWriter(f)
    // ... ghi ...
    return w.Flush()
}
```

Ghi nguyên tử: `os.CreateTemp(filepath.Dir(dst), ".tmp-*")` → Write → Sync → Close → `os.Rename(tmp, dst)`.

### Đường dẫn & thư mục

```go
filepath.Join("a", "b", "c.txt")   // portable, tự Clean
filepath.Dir / Base / Ext / Rel / Abs / Match / Glob
path.Join("static", "x.css")       // luôn "/", dùng cho URL, fs.FS, embed
filepath.IsLocal(userInput)        // chống "../"
root, _ := os.OpenRoot(dir)        // Go 1.24: mọi thao tác bị nhốt trong dir

os.MkdirAll("a/b/c", 0o755); os.ReadDir(dir); os.RemoveAll(dir)
filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error { ... return fs.SkipDir })
dir, _ := os.MkdirTemp("", "app-*"); defer os.RemoveAll(dir)
```

### embed & io/fs

```go
//go:embed static
var static embed.FS
sub, _ := fs.Sub(static, "static")
mux.Handle("GET /", http.FileServerFS(sub))

func Load(fsys fs.FS) error { data, err := fs.ReadFile(fsys, "config.json"); ... }
Load(os.DirFS("/etc/app"))                                         // đĩa thật
Load(fstest.MapFS{"config.json": {Data: []byte(`{}`)}})            // test
```

## Gotchas

1. **Bỏ qua `n` khi `err != nil`** — `Read` có thể trả `n > 0` cùng `io.EOF`. Luôn xử lý `buf[:n]` trước.
2. **`f.Read(buf)` không đảm bảo đọc đủ** `len(buf)` byte — dùng `io.ReadFull`.
3. **Quên `Flush()`** `bufio.Writer` → mất phần cuối dữ liệu mà không có lỗi nào.
4. **`defer f.Close()` trên file GHI nuốt lỗi** (đĩa đầy, NFS) → dùng named return + kiểm tra lỗi Close.
5. **`os.ReadFile`/`io.ReadAll` với input lớn hoặc không tin cậy** → hết RAM; stream hoặc `io.LimitReader`.
6. **`bufio.Scanner` giới hạn 64KB/dòng** → `bufio.ErrTooLong`; nới bằng `sc.Buffer`. Và nhớ kiểm tra `sc.Err()`.
7. **Quyền file bị umask cắt** (0o666 → 0o644) và **chỉ áp dụng khi tạo mới**.
8. **Quên `O_TRUNC`** khi ghi đè bằng `OpenFile` → đuôi nội dung cũ còn sót.
9. **`filepath.Join` không chống path traversal** — kiểm tra `filepath.IsLocal` hoặc dùng `os.Root`.
10. **Dùng `filepath` cho `fs.FS`/embed** → sai trên Windows; dùng `path`.
11. **`os.Chdir` ảnh hưởng cả tiến trình** — tránh trong thư viện và test song song.
12. **`//go:embed` bỏ qua file bắt đầu bằng `.`/`_`** khi nhúng thư mục — cần tiền tố `all:`.
13. **Hard-code `/tmp/x`** → không portable, đụng độ tên; dùng `os.CreateTemp`/`MkdirTemp`/`t.TempDir()`.
14. **`defer` không chạy khi `os.Exit`/`log.Fatal`** → file tạm không được dọn, buffer không được flush.

## Câu hỏi tự kiểm tra

<details><summary>1. <code>Read</code> trả <code>n=5, err=io.EOF</code>. Bạn nên làm gì?</summary>

Xử lý 5 byte `p[:5]` rồi mới kết thúc vòng lặp. Đây là trường hợp hợp lệ theo hợp đồng của `io.Reader`.
</details>

<details><summary>2. Vì sao hàm nên nhận <code>io.Reader</code> thay vì tên file?</summary>

Để dùng được với mọi nguồn (file, mạng, gzip, stdin) và test dễ bằng `strings.NewReader`/`bytes.Buffer` mà không cần tạo file.
</details>

<details><summary>3. <code>io.ReadFull</code> trả lỗi gì khi dữ liệu không đủ?</summary>

`io.ErrUnexpectedEOF` nếu đọc được một phần, `io.EOF` nếu không đọc được byte nào.
</details>

<details><summary>4. Tại sao phải kiểm tra lỗi <code>Close</code> khi ghi file nhưng thường bỏ qua khi đọc?</summary>

Khi ghi, OS có thể trì hoãn việc ghi và chỉ báo lỗi (đĩa đầy, lỗi mạng NFS) lúc Close — bỏ qua là mất dữ liệu âm thầm. Khi đọc, lỗi Close không làm mất gì.
</details>

<details><summary>5. Làm sao để người đọc không bao giờ thấy file cấu hình đang ghi dở?</summary>

Ghi vào file tạm cùng thư mục, `Sync`, `Close`, rồi `os.Rename` đè lên file đích — rename trong cùng filesystem là nguyên tử trên POSIX.
</details>

<details><summary>6. Làm sao biết stdin là pipe hay terminal?</summary>

`fi, _ := os.Stdin.Stat(); fi.Mode()&os.ModeCharDevice == 0` nghĩa là pipe hoặc file chuyển hướng.
</details>

<details><summary>7. Khác nhau giữa <code>path</code> và <code>path/filepath</code>?</summary>

`path` luôn dùng `/` (URL, `fs.FS`, embed, zip); `filepath` dùng separator của OS cho file trên đĩa thật.
</details>

<details><summary>8. <code>filepath.WalkDir</code> khác <code>filepath.Walk</code> thế nào? Làm sao bỏ qua thư mục <code>.git</code>?</summary>

`WalkDir` truyền `fs.DirEntry` (không cần `Lstat` từng file) nên nhanh hơn. Trả `fs.SkipDir` từ callback khi gặp thư mục `.git`.
</details>

<details><summary>9. Pattern <code>//go:embed</code> không khớp file nào thì sao?</summary>

Lỗi biên dịch — Go không cho build lặng lẽ thiếu file.
</details>

<details><summary>10. Làm sao test hàm đọc cấu hình từ đĩa mà không tạo file thật?</summary>

Cho hàm nhận `fs.FS`; trong test truyền `fstest.MapFS{"config.json": {Data: ...}}`; production truyền `os.DirFS(dir)` hoặc `embed.FS`.
</details>

## Bài tập

Thư mục: [`exercises/11_files_io`](../../exercises/11_files_io) — package `fileio`, 8 bài từ dễ đến khó
(CountLines, WordFrequency, GrepLines, NewCountingWriter, WriteFileAtomic, FindFiles, Tail, BuildIndex).

```bash
go test ./exercises/11_files_io/                  # chấm bài của bạn
go test -race -tags solution ./exercises/11_files_io/  # xem lời giải mẫu chạy
```

## Checklist hoàn thành

- [ ] Viết được Reader/Writer tuỳ biến và giải thích hợp đồng `Read`.
- [ ] Dùng thành thạo `io.Copy`, `MultiWriter`, `TeeReader`, `LimitReader`.
- [ ] Đọc file lớn theo dòng bằng `bufio.Scanner` và kiểm tra `Err()`.
- [ ] Ghi file có kiểm tra lỗi `Close`, biết khi nào cần `Sync`, viết được atomic write.
- [ ] Viết line filter chạy được với `cat file | go run ...`.
- [ ] Ghép đường dẫn portable, chặn path traversal.
- [ ] Duyệt cây thư mục với `WalkDir`, bỏ qua thư mục bằng `SkipDir`.
- [ ] Nhúng static assets bằng `embed.FS` và phục vụ qua HTTP.
- [ ] Test code đọc file bằng `fstest.MapFS` và `t.TempDir()`.
- [ ] Hoàn thành 8 bài tập trong `exercises/11_files_io`.
