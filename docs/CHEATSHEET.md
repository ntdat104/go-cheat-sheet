# Go Cheat Sheet (tiếng Việt)

Tóm tắt cô đọng cú pháp và idiom Go hiện đại (Go 1.22 → 1.25+). Mỗi mục trỏ tới chặng học tương ứng trong [`lessons/`](../lessons/) để đọc giải thích chi tiết và chạy ví dụ.

**Mục lục:** [Cơ bản](#1-cơ-bản) · [Collections](#2-collections-array-slice-map) · [Hàm](#3-hàm-closure-defer) · [Struct & interface](#4-struct-method-interface) · [Generics & iterators](#5-generics--iterators) · [Errors](#6-errors-panic-recover) · [Concurrency](#7-concurrency) · [Text](#8-xử-lý-văn-bản) · [Stdlib](#9-stdlib-hay-dùng) · [File & IO](#10-file--io) · [CLI & OS](#11-cli--os) · [Networking](#12-networking) · [Testing](#13-testing) · [Package & module](#14-package--module) · [Toolchain](#15-toolchain) · [Hiệu năng & runtime](#16-hiệu-năng--runtime) · [Gotchas](#17-gotchas-hàng-đầu)

---

## 1. Cơ bản

→ [lessons/01_basics/](../lessons/01_basics/)

```go
package main

import "fmt"

func main() { fmt.Println("hello, world") }
```

```go
var a int            // zero value: 0, "", false, nil
var b, c = 1, "hai"  // suy luận kiểu
d := 3.14            // khai báo ngắn — chỉ trong hàm
const Pi = 3.14159   // hằng; untyped constant có độ chính xác tuỳ ý
const (
    KB = 1 << (10 * (iota + 1)) // iota: 0,1,2... trong khối const
    MB
)
```

| Kiểu | Ghi chú |
|---|---|
| `bool` | `true`, `false` |
| `int int8 int16 int32 int64`, `uint...`, `uintptr` | `int` = 64-bit trên máy 64-bit |
| `float32 float64`, `complex64 complex128` | `0.1+0.2 != 0.3` |
| `string` | bất biến, UTF-8, `len` = số **byte** |
| `byte` = `uint8`, `rune` = `int32` | rune = Unicode code point |

```go
x := 10
y := float64(x) / 3          // chuyển kiểu luôn tường minh
if v := compute(); v > 0 {   // if có câu lệnh khởi tạo
} else if v < 0 {
} else {}

for i := 0; i < 3; i++ {}    // for cổ điển
for i := range 3 {}          // Go 1.22: range over int → 0,1,2
for cond {}                  // "while"
for {}                       // vòng lặp vô hạn; break / continue / label

switch day {                 // không cần break; dùng fallthrough nếu muốn rơi xuống
case "sat", "sun": fmt.Println("cuối tuần")
default:           fmt.Println("ngày thường")
}
switch { case x > 0: ...; case x < 0: ... }   // switch không biểu thức = if-else chuỗi

p := &x; *p = 20             // con trỏ; không có số học con trỏ
min(1, 2, 3); max(a, b)      // Go 1.21 built-in
```

## 2. Collections: array, slice, map

→ [lessons/02_collections/](../lessons/02_collections/)

```go
arr := [3]int{1, 2, 3}            // array: kích thước là một phần của kiểu, copy khi gán
s := []int{1, 2, 3}               // slice: (ptr, len, cap) trỏ vào mảng nền
s = make([]int, 0, 10)            // len 0, cap 10
s = append(s, 4, 5)               // luôn gán lại kết quả append
s2 := s[1:3]                      // chia sẻ mảng nền!  s[low:high:max] giới hạn cap
n := copy(dst, src)
clear(s)                          // Go 1.21: đặt mọi phần tử về zero value

m := map[string]int{"a": 1}
m = make(map[string]int, 100)     // size hint
m["b"] = 2
v, ok := m["x"]                   // comma-ok: ok=false nếu không có
delete(m, "a")
for k, v := range m {}            // thứ tự NGẪU NHIÊN
clear(m)                          // xoá hết key

set := map[string]struct{}{}      // set: struct{} chiếm 0 byte
```

```go
import ("slices"; "maps")
slices.Sort(s); slices.SortFunc(s, func(a, b T) int { return cmp.Compare(a.X, b.X) })
slices.Contains(s, 3); slices.Index(s, 3); slices.Max(s); slices.Reverse(s)
idx, found := slices.BinarySearch(s, 3)
s = slices.Insert(s, 1, 99); s = slices.Delete(s, 0, 1); s = slices.Compact(s)
c := slices.Clone(s); slices.Equal(a, b)
keys := slices.Sorted(maps.Keys(m))   // Go 1.23: lấy key đã sắp xếp
maps.Clone(m); maps.Equal(a, b); maps.DeleteFunc(m, pred)
```

## 3. Hàm, closure, defer

→ [lessons/03_functions/](../lessons/03_functions/)

```go
func add(a, b int) int { return a + b }
func divmod(a, b int) (q, r int) { q = a / b; r = a % b; return } // named results
func sum(nums ...int) int { ... }        // variadic; gọi sum(s...) để truyền slice
f := func(x int) int { return x * 2 }    // hàm ẩn danh, là giá trị hạng nhất

func counter() func() int {              // closure giữ tham chiếu tới biến i
    i := 0
    return func() int { i++; return i }
}

func fact(n int) int { if n <= 1 { return 1 }; return n * fact(n-1) } // đệ quy

defer f.Close()       // chạy khi hàm return, thứ tự LIFO; đối số được đánh giá NGAY
defer func() { if r := recover(); r != nil { ... } }()
```

## 4. Struct, method, interface

→ [lessons/04_types/](../lessons/04_types/)

```go
type Person struct {
    Name string `json:"name"`   // struct tag
    Age  int
}
p := Person{Name: "An", Age: 30}  // luôn dùng keyed literal
pp := &Person{Name: "Bình"}       // pp.Name tự deref
anon := struct{ X, Y int }{1, 2}

func (p Person) Greet() string { return "Hi " + p.Name }   // value receiver: bản sao
func (p *Person) Birthday()     { p.Age++ }                 // pointer receiver: sửa được

type Admin struct {
    Person                 // embedding: "kế thừa" field & method (promotion)
    Level int
}

type Shape interface { Area() float64 }   // implement NGẦM: chỉ cần có method
var s Shape = Circle{R: 1}
c, ok := s.(Circle)                       // type assertion
switch v := s.(type) {                    // type switch
case Circle: ...
case nil:    ...
}
var _ Shape = (*Square)(nil)              // kiểm tra implement lúc compile

type Celsius float64                      // kiểu mới (có method riêng)
type MyInt = int                          // alias (cùng một kiểu)

type Color int
const ( Red Color = iota; Green; Blue )   // enum
func (c Color) String() string { return [...]string{"Red","Green","Blue"}[c] }  // fmt.Stringer
```

Interface hay gặp: `error`, `fmt.Stringer`, `io.Reader`, `io.Writer`, `io.Closer`, `sort.Interface`, `http.Handler`, `json.Marshaler`.

## 5. Generics & iterators

→ [lessons/05_generics_iterators/](../lessons/05_generics_iterators/)

```go
func Map[T, U any](s []T, f func(T) U) []U {
    out := make([]U, 0, len(s))
    for _, v := range s { out = append(out, f(v)) }
    return out
}

type Number interface { ~int | ~int64 | ~float64 }   // ~ = mọi kiểu có kiểu nền đó
func Sum[T Number](s []T) (t T) { for _, v := range s { t += v }; return }

type Stack[T any] struct{ items []T }
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

// constraint có sẵn: any, comparable, cmp.Ordered
func Max[T cmp.Ordered](a, b T) T { if a > b { return a }; return b }
```

```go
// Go 1.23 iterators: iter.Seq[V] = func(yield func(V) bool)
func Count(n int) iter.Seq[int] {
    return func(yield func(int) bool) {
        for i := range n { if !yield(i) { return } }  // dừng khi caller break
    }
}
for v := range Count(3) {}                // range over func
for i, v := range slices.All(s) {}        // iter.Seq2
for k := range maps.Keys(m) {}
for line := range strings.Lines(text) {}  // Go 1.24
for part := range strings.SplitSeq(s, ",") {} // Go 1.24
next, stop := iter.Pull(seq); defer stop()    // pull iterator
```

## 6. Errors, panic, recover

→ [lessons/06_errors/](../lessons/06_errors/)

```go
var ErrNotFound = errors.New("not found")           // sentinel error

type ValidationError struct{ Field string }          // custom error type
func (e *ValidationError) Error() string { return e.Field + " invalid" }

if err != nil {
    return fmt.Errorf("load user %d: %w", id, err)   // bọc, giữ chuỗi lỗi
}
errors.Is(err, ErrNotFound)                          // so khớp trong chuỗi bọc
var ve *ValidationError
if errors.As(err, &ve) { ve.Field }                  // lấy lỗi theo kiểu
errors.Join(err1, err2)                              // gộp nhiều lỗi (Go 1.20)
errors.Unwrap(err)

panic("không thể xảy ra")                            // chỉ cho lỗi lập trình
defer func() { if r := recover(); r != nil { log.Println(r) } }()
```

Idiom: xử lý lỗi ngay, return sớm; mỗi lỗi chỉ xử lý **một lần** (log *hoặc* return); message chữ thường, không dấu chấm cuối.

## 7. Concurrency

→ [lessons/07_concurrency_basics/](../lessons/07_concurrency_basics/) · [lessons/08_concurrency_patterns/](../lessons/08_concurrency_patterns/)

```go
go f(x)                                   // goroutine

ch := make(chan int)                      // unbuffered: gửi chặn tới khi có người nhận
bch := make(chan int, 10)                 // buffered
ch <- 1; v := <-ch; v, ok := <-ch         // ok=false khi channel đã đóng và rỗng
close(ch)                                 // chỉ bên GỬI đóng
for v := range ch {}                      // nhận tới khi đóng
func producer(out chan<- int) {}          // channel chỉ gửi; <-chan chỉ nhận

select {
case v := <-ch1:
case ch2 <- x:
case <-time.After(time.Second):           // timeout
case <-ctx.Done(): return ctx.Err()
default:                                  // non-blocking
}

var wg sync.WaitGroup
for _, item := range items {
    wg.Go(func() { process(item) })      // Go 1.25; trước đó: wg.Add(1); go func(){ defer wg.Done() }()
}
wg.Wait()

var mu sync.Mutex; mu.Lock(); defer mu.Unlock()
var rw sync.RWMutex; rw.RLock(); rw.RUnlock()
var once sync.Once; once.Do(initFn)       // sync.OnceFunc / OnceValue (Go 1.21)
var n atomic.Int64; n.Add(1); n.Load()
sem := make(chan struct{}, 5)             // semaphore giới hạn 5

ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()
ticker := time.NewTicker(time.Second); defer ticker.Stop()
timer := time.NewTimer(time.Second); timer.Stop()
```

Pattern: worker pool, pipeline, fan-out/fan-in, rate limiting (`time.Tick`), stateful goroutine, `errgroup` (x/sync). Luôn chạy `go test -race`.

## 8. Xử lý văn bản

→ [lessons/09_text_processing/](../lessons/09_text_processing/)

```go
fmt.Printf("%v %+v %#v %T %d %5.2f %q %x %p %t\n", ...)
s := fmt.Sprintf("%-10s|%6d", name, n)

strings.Contains / HasPrefix / HasSuffix / Index / Split / Fields / Join
strings.Replace(s, old, new, -1) / ReplaceAll / ToUpper / TrimSpace / Trim / Repeat
before, after, found := strings.Cut("k=v", "=")
var b strings.Builder; b.WriteString("x"); b.String()

for i, r := range "Việt" {}      // duyệt theo rune; s[i] là byte
utf8.RuneCountInString(s)        // số ký tự

strconv.Atoi("42"); strconv.Itoa(42)
strconv.ParseFloat("1.5", 64); strconv.ParseBool("true"); strconv.ParseInt("ff", 16, 64)
strconv.Quote(s)

re := regexp.MustCompile(`p([a-z]+)ch`)
re.MatchString(s); re.FindAllString(s, -1); re.ReplaceAllString(s, "x")

tmpl := template.Must(template.New("t").Parse("Hi {{.Name}}{{range .Items}} {{.}}{{end}}"))
tmpl.Execute(os.Stdout, data)
```

## 9. Stdlib hay dùng

→ [lessons/10_stdlib_utilities/](../lessons/10_stdlib_utilities/)

```go
// encoding/json
b, err := json.Marshal(v); json.MarshalIndent(v, "", "  ")
err = json.Unmarshal(b, &v)
json.NewEncoder(w).Encode(v); json.NewDecoder(r).Decode(&v)
// tag: `json:"name,omitempty"`  `json:"-"`  `json:",string"`  `json:"x,omitzero"` (Go 1.24)

// time
now := time.Now(); t.Format(time.RFC3339); time.Parse("2006-01-02", s)  // layout = 2006-01-02 15:04:05
d := 1500 * time.Millisecond; t.Add(d); t2.Sub(t1); time.Since(start); t.Unix()

// random
rand.IntN(10)       // math/rand/v2 — tự seed
crypto/rand.Read(b) // cho bảo mật

// hash, encoding
sha256.Sum256(data); hex.EncodeToString(sum[:])
base64.StdEncoding.EncodeToString(b); base64.URLEncoding

// sort (cũ) → ưu tiên slices.Sort / slices.SortFunc
// log/slog
slog.Info("msg", "user", id, "err", err)
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
```

## 10. File & IO

→ [lessons/11_files_io/](../lessons/11_files_io/)

```go
data, err := os.ReadFile("a.txt")
err = os.WriteFile("a.txt", data, 0o644)

f, err := os.Open("a.txt"); if err != nil { ... }; defer f.Close()
sc := bufio.NewScanner(f)               // đọc từng dòng; Split(bufio.ScanWords)
for sc.Scan() { line := sc.Text() }
if err := sc.Err(); err != nil {}

w := bufio.NewWriter(f); defer w.Flush()
io.Copy(dst, src); io.ReadAll(r); io.LimitReader(r, n); io.MultiWriter(a, b)

filepath.Join("a", "b"); filepath.Ext(p); filepath.Base(p); filepath.Dir(p)
filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error { ... })
os.MkdirAll(dir, 0o755); os.RemoveAll(dir); os.ReadDir(dir)
dir, _ := os.MkdirTemp("", "app-*"); defer os.RemoveAll(dir)
os.CreateTemp("", "x-*.txt")

//go:embed static/*
var static embed.FS                      // nhúng file vào binary
root, _ := os.OpenRoot(dir)              // Go 1.24: truy cập file giới hạn trong thư mục
```

## 11. CLI & OS

→ [lessons/12_cli_os/](../lessons/12_cli_os/)

```go
os.Args[1:]
port := flag.Int("port", 8080, "cổng"); flag.Parse(); flag.Args()
fs := flag.NewFlagSet("sub", flag.ExitOnError)  // subcommand

os.Getenv("HOME"); v, ok := os.LookupEnv("X"); os.Setenv("X", "1"); os.Environ()
os.Exit(3)                                       // KHÔNG chạy defer

out, err := exec.Command("ls", "-la").Output()
cmd := exec.CommandContext(ctx, "git", "status")
syscall.Exec(path, args, env)                    // thay tiến trình hiện tại

ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()
```

## 12. Networking

→ [lessons/13_networking/](../lessons/13_networking/)

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")                 // Go 1.22 pattern: method + wildcard
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusOK)            // Header().Set TRƯỚC WriteHeader
    json.NewEncoder(w).Encode(map[string]string{"id": id})
})
mux.HandleFunc("GET /static/{path...}", h)  // wildcard đến hết; "/{$}" chỉ khớp "/"
srv := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
go srv.ListenAndServe(); srv.Shutdown(ctx)  // graceful shutdown

client := &http.Client{Timeout: 10 * time.Second}    // KHÔNG dùng client mặc định không timeout
req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
resp, err := client.Do(req); defer resp.Body.Close()

u, _ := url.Parse("https://a.com/p?q=1"); u.Query().Get("q")
host, port, _ := net.SplitHostPort("localhost:80")
ln, _ := net.Listen("tcp", ":0")                     // cổng ngẫu nhiên
```

Middleware = `func(http.Handler) http.Handler`.

## 13. Testing

→ [lessons/14_testing/](../lessons/14_testing/)

```go
// file xxx_test.go
func TestAdd(t *testing.T) {
    tests := []struct{ name string; a, b, want int }{
        {"dương", 1, 2, 3},
        {"âm", -1, -2, -3},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()
            if got := Add(tt.a, tt.b); got != tt.want {
                t.Errorf("Add(%d,%d) = %d, want %d", tt.a, tt.b, got, tt.want)
            }
        })
    }
}
t.Helper(); t.Fatal(); t.Skip(); t.Cleanup(fn); dir := t.TempDir(); t.Setenv("K", "v"); t.Context() // Go 1.24

func BenchmarkAdd(b *testing.B) { for b.Loop() { Add(1, 2) } }   // Go 1.24 b.Loop
func FuzzParse(f *testing.F) { f.Add("seed"); f.Fuzz(func(t *testing.T, s string) { Parse(s) }) }
func ExampleAdd() { fmt.Println(Add(1, 2)); // Output: 3 }

rec := httptest.NewRecorder(); h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
srv := httptest.NewServer(h); defer srv.Close()
fsys := fstest.MapFS{"a.txt": {Data: []byte("x")}}
synctest.Test(t, func(t *testing.T) { ... })   // Go 1.25: test code có time/goroutine
```

```bash
go test ./...                    go test -run 'TestAdd/âm' -v
go test -race ./...              go test -cover -coverprofile=c.out && go tool cover -html=c.out
go test -bench=. -benchmem       go test -fuzz=FuzzParse -fuzztime=10s
go test -count=1 (bỏ cache)      go test -short / -timeout 30s
```

## 14. Package & module

→ [lessons/15_mastery/](../lessons/15_mastery/)

- `Viết Hoa` = exported; `viết thường` = chỉ trong package. `internal/` chỉ import được từ cây thư mục cha.
- Khởi tạo: package import → biến package → `init()` → `main()`.
- `go.mod`: `module`, `go`, `toolchain`, `require`, `replace`, `exclude`, `retract`, `tool`. `go.sum`: hash — luôn commit.
- v2+: module path có hậu tố `/v2`. Minimal Version Selection.

## 15. Toolchain

| Lệnh | Tác dụng |
|---|---|
| `go run ./cmd/app` | biên dịch + chạy |
| `go build -o bin/app ./cmd/app` | build binary; `-ldflags="-s -w -X main.version=1.0"`, `-trimpath` |
| `GOOS=linux GOARCH=arm64 go build` | cross-compile; `CGO_ENABLED=0` cho binary tĩnh |
| `go install pkg@latest` | cài tool vào `$GOBIN` |
| `go test ./...` | chạy test (xem mục 13) |
| `go vet ./...` | phân tích tĩnh lỗi phổ biến (printf, copylocks, loopclosure...) |
| `gofmt -l -w .` / `go fmt ./...` | format code; `goimports` sửa cả import |
| `go mod init / tidy / download / why / graph / vendor` | quản lý module |
| `go get pkg@v1.2.3` / `@latest` / `@none` | thêm/nâng/gỡ dependency |
| `go get -tool pkg` + `go tool name` | khai báo & chạy tool theo module (Go 1.24) |
| `go work init ./a ./b` / `go work use` | workspace nhiều module |
| `go doc fmt.Printf` / `go doc -all strings` | xem tài liệu |
| `go list -m all` / `go list -deps ./...` | liệt kê module/package |
| `go env` / `go env -w GOPRIVATE=...` | biến môi trường Go |
| `go generate ./...` | chạy lệnh `//go:generate` |
| `go build -gcflags=-m` | escape analysis / inlining |
| `go tool pprof -http=:8080 cpu.out` | phân tích profile CPU/heap |
| `go tool trace trace.out` | xem execution trace |
| `go version -m ./bin/app` | xem thông tin build trong binary |
| `go clean -cache -testcache` | dọn cache |

## 16. Hiệu năng & runtime

→ [lessons/15_mastery/](../lessons/15_mastery/)

```go
s := make([]T, 0, n); m := make(map[K]V, n)      // preallocate
var b strings.Builder; b.Grow(n)
pool := sync.Pool{New: func() any { return new(bytes.Buffer) }}
testing.AllocsPerRun(100, f)
pprof.StartCPUProfile(f); defer pprof.StopCPUProfile()   // runtime/pprof
import _ "net/http/pprof"                                 // /debug/pprof/
runtime.NumGoroutine(); runtime.GOMAXPROCS(0); runtime.NumCPU()
debug.SetGCPercent(200); debug.SetMemoryLimit(512 << 20)
unsafe.Sizeof(x); unsafe.Alignof(x); unsafe.Offsetof(s.f)
```

Biến môi trường: `GOGC=100`, `GOMEMLIMIT=512MiB`, `GOMAXPROCS=4`, `GODEBUG=gctrace=1,schedtrace=1000`. Scheduler: G (goroutine) – M (OS thread) – P (processor, = GOMAXPROCS).

## 17. Gotchas hàng đầu

1. `append` có thể (hoặc không) cấp phát mảng mới → luôn `s = append(s, ...)`; hai slice có thể chia sẻ mảng nền.
2. Ghi vào **nil map** → panic; đọc thì OK.
3. Interface chứa con trỏ nil **khác** nil: `var p *T; var i any = p; i != nil`.
4. `defer` trong vòng lặp chỉ chạy khi **hàm** kết thúc → bọc vào hàm con.
5. Đối số của `defer` được đánh giá ngay khi gặp `defer`.
6. `for i, v := range s` — `v` là bản sao; sửa phần tử dùng `s[i]`. (Go 1.22+: mỗi vòng có biến mới, hết bẫy closure trong goroutine.)
7. `len("Việt") == 6` (byte), không phải 4.
8. Map không an toàn đồng thời → `fatal error: concurrent map writes`. Dùng Mutex/`sync.Map`.
9. Gửi vào channel đã đóng → panic; đóng hai lần → panic; channel nil chặn mãi.
10. Goroutine leak: goroutine chờ channel không bao giờ có dữ liệu. Luôn có đường thoát (`ctx.Done()`).
11. `time.Format` dùng layout `2006-01-02 15:04:05`, không phải `YYYY-MM-DD`.
12. Copy struct chứa `sync.Mutex` → lỗi (go vet `copylocks`).
13. `os.Exit` không chạy `defer`; `log.Fatal` cũng vậy.
14. `http.Get` không timeout mặc định; luôn đóng `resp.Body`.
15. So sánh float bằng `==`; dùng sai số `math.Abs(a-b) < eps`.
