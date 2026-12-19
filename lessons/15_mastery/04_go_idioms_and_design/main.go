// Bài 15.04 — Go Idioms & Design
// Nguồn: bổ sung
// Chạy:  go run ./lessons/15_mastery/04_go_idioms_and_design
//
// Mục tiêu:
//   - Viết constructor NewX và functional options đúng chuẩn.
//   - Thiết kế kiểu có zero value hữu dụng.
//   - "Accept interfaces, return structs"; interface nhỏ định nghĩa ở phía consumer.
//   - Nắm phong cách xử lý lỗi, quy ước đặt tên và các Go proverbs.
package main

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"
)

/* ---------- 1. Constructor + functional options ---------- */

// Server có nhiều tham số tuỳ chọn. Thay vì NewServer(addr, timeout, maxConn, logger...)
// (dài, dễ truyền nhầm thứ tự, mỗi lần thêm tham số là breaking change), ta dùng
// functional options: mỗi option là một hàm sửa cấu hình.
type Server struct {
	addr    string
	timeout time.Duration
	maxConn int
	logger  *slog.Logger
}

// Option là kiểu hàm cấu hình Server.
type Option func(*Server)

// WithTimeout đặt timeout.
func WithTimeout(d time.Duration) Option { return func(s *Server) { s.timeout = d } }

// WithMaxConn đặt số kết nối tối đa.
func WithMaxConn(n int) Option { return func(s *Server) { s.maxConn = n } }

// WithLogger đặt logger.
func WithLogger(l *slog.Logger) Option { return func(s *Server) { s.logger = l } }

// NewServer: tham số BẮT BUỘC là tham số thường, tham số TUỲ CHỌN là variadic options.
// Trả về *Server (struct cụ thể), không trả về interface.
func NewServer(addr string, opts ...Option) (*Server, error) {
	if addr == "" {
		return nil, errors.New("server: addr rỗng")
	}
	s := &Server{ // giá trị mặc định hợp lý
		addr:    addr,
		timeout: 30 * time.Second,
		maxConn: 100,
		logger:  slog.New(slog.DiscardHandler), // Go 1.24+
	}
	for _, opt := range opts {
		opt(s)
	}
	return s, nil
}

func (s *Server) String() string {
	return fmt.Sprintf("Server{addr=%s timeout=%v maxConn=%d}", s.addr, s.timeout, s.maxConn)
}

// Biến thể khác: config struct — `NewServer(Config{Addr: ":8080", Timeout: ...})`.
// Đơn giản hơn, phù hợp khi nhiều tham số; zero value của field = "dùng mặc định".

/* ---------- 2. Zero value hữu dụng ---------- */

// Counter dùng được ngay không cần khởi tạo: `var c Counter`.
// Giống sync.Mutex, bytes.Buffer, strings.Builder trong stdlib.
type Counter struct {
	mu sync.Mutex
	m  map[string]int // nil map: đọc OK, ghi panic → khởi tạo lười (lazy) khi ghi
}

func (c *Counter) Inc(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = make(map[string]int)
	}
	c.m[key]++
}

func (c *Counter) Get(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.m[key] // đọc nil map trả 0, không panic
}

/* ---------- 3. Accept interfaces, return structs ---------- */

// countLines NHẬN io.Reader (interface nhỏ) → dùng được với file, network, strings.Reader,
// bytes.Buffer, gzip.Reader... và dễ test.
func countLines(r io.Reader) (int, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return 0, fmt.Errorf("countLines: %w", err)
	}
	return strings.Count(string(data), "\n"), nil
}

/* ---------- 4. Interface ở phía consumer ---------- */

// Package "user" (producer) chỉ export struct cụ thể:
type UserStore struct{ users map[int]string }

func NewUserStore() *UserStore { return &UserStore{users: map[int]string{1: "An", 2: "Bình"}} }
func (s *UserStore) Find(id int) (string, error) {
	if n, ok := s.users[id]; ok {
		return n, nil
	}
	return "", ErrNotFound
}
func (s *UserStore) Save(id int, name string) { s.users[id] = name }
func (s *UserStore) Delete(id int)            { delete(s.users, id) }

// Package "greeter" (consumer) chỉ cần Find → tự khai báo interface 1 method.
// UserStore thỏa mãn NGẦM (implicit), không cần "implements". Test greeter chỉ cần
// fake 1 method thay vì mock cả store.
type userFinder interface {
	Find(id int) (string, error)
}

func greet(f userFinder, id int) string {
	name, err := f.Find(id)
	if errors.Is(err, ErrNotFound) {
		return "Xin chào, khách"
	}
	return "Xin chào, " + name
}

type fakeFinder map[int]string

func (f fakeFinder) Find(id int) (string, error) {
	if n, ok := f[id]; ok {
		return n, nil
	}
	return "", ErrNotFound
}

/* ---------- 5. Error handling style ---------- */

// Sentinel error: biến Err... để so sánh bằng errors.Is.
var ErrNotFound = errors.New("not found")

// Custom error type: tên ...Error, mang thêm dữ liệu, kiểm tra bằng errors.As.
type ValidationError struct{ Field, Msg string }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Msg }

func parseAge(s string) (int, error) {
	var n int
	if _, err := fmt.Sscan(s, &n); err != nil {
		// Bọc lỗi với ngữ cảnh bằng %w; message chữ thường, không dấu chấm cuối.
		return 0, fmt.Errorf("parse age %q: %w", s, err)
	}
	if n < 0 {
		return 0, &ValidationError{Field: "age", Msg: "phải >= 0"}
	}
	return n, nil
}

func main() {
	/* ======================= 1. Functional options ======================= */
	fmt.Println("==== 1. Constructor & functional options ====")
	s1, _ := NewServer(":8080")
	s2, _ := NewServer(":9090", WithTimeout(5*time.Second), WithMaxConn(10))
	fmt.Println(s1) // Output: Server{addr=:8080 timeout=30s maxConn=100}
	fmt.Println(s2) // Output: Server{addr=:9090 timeout=5s maxConn=10}
	_, err := NewServer("")
	fmt.Println(err) // Output: server: addr rỗng
	_ = WithLogger

	/* ======================= 2. Zero value hữu dụng ======================= */
	fmt.Println("==== 2. Zero value hữu dụng ====")
	var c Counter // không cần NewCounter()
	c.Inc("go")
	c.Inc("go")
	fmt.Println(c.Get("go"), c.Get("rust")) // Output: 2 0
	// GOTCHA: struct chứa sync.Mutex không được copy sau khi dùng (go vet báo "copylocks").
	//         Vì vậy method dùng pointer receiver và truyền *Counter.

	/* ======================= 3. Accept interfaces, return structs ======================= */
	fmt.Println("==== 3. Accept interfaces, return structs ====")
	n, _ := countLines(strings.NewReader("a\nb\nc\n"))
	fmt.Println(n) // Output: 3
	// Trả struct cụ thể: caller dùng được mọi method, thêm method mới không phá ai.
	// Ngoại lệ hợp lý khi trả interface: error, hoặc khi cần ẩn nhiều implementation
	// (vd: hash.Hash từ sha256.New()).

	/* ======================= 4. Interface nhỏ, ở phía consumer ======================= */
	fmt.Println("==== 4. Interface ở phía consumer ====")
	store := NewUserStore()
	fmt.Println(greet(store, 1))                 // Output: Xin chào, An
	fmt.Println(greet(store, 99))                // Output: Xin chào, khách
	fmt.Println(greet(fakeFinder{7: "Test"}, 7)) // Output: Xin chào, Test
	// "The bigger the interface, the weaker the abstraction." io.Reader, io.Writer,
	// fmt.Stringer, error đều chỉ 1 method. Đừng tạo interface trước khi có ≥2
	// implementation hoặc nhu cầu test thật sự.
	// Kiểm tra compile-time một kiểu implement interface:
	var _ userFinder = (*UserStore)(nil)

	/* ======================= 5. Error handling style ======================= */
	fmt.Println("==== 5. Error handling ====")
	if _, err := parseAge("abc"); err != nil {
		fmt.Println(err) // Output: parse age "abc": expected integer
	}
	_, err = parseAge("-1")
	var ve *ValidationError
	if errors.As(err, &ve) {
		fmt.Println("lỗi field:", ve.Field) // Output: lỗi field: age
	}
	// Quy tắc:
	//   - Xử lý lỗi NGAY, "happy path" thẳng hàng bên trái, return sớm (guard clause).
	//   - Mỗi lỗi chỉ xử lý MỘT lần: hoặc log, hoặc return — không làm cả hai.
	//   - Thêm ngữ cảnh khi bọc: fmt.Errorf("load config %s: %w", path, err).
	//   - Dùng %w khi muốn caller kiểm tra được lỗi gốc; %v khi muốn ẩn chi tiết nội bộ.
	//   - panic chỉ cho lỗi lập trình/không thể phục hồi; thư viện không nên panic ra ngoài.
	//   - Đừng bỏ qua lỗi bằng `_` trừ khi có comment giải thích.

	/* ======================= 6. Naming conventions ======================= */
	fmt.Println("==== 6. Naming ====")
	naming := []string{
		"MixedCaps/mixedCaps, KHÔNG snake_case: maxRetries, HTTPServer",
		"Viết tắt giữ nguyên hoa/thường: userID, ServeHTTP, parseURL (không UserId, Url)",
		"Package: ngắn, thường, số ít, không util/common: http, user, strconv",
		"Tránh lặp tên package: http.Server (không http.HTTPServer), bytes.Buffer",
		"Getter không có Get: u.Name(); setter: u.SetName()",
		"Interface 1 method: tên method + er: Reader, Stringer, Closer",
		"Biến phạm vi hẹp đặt ngắn (i, r, w, ctx); phạm vi rộng đặt rõ nghĩa",
		"Receiver: 1–2 chữ cái từ tên kiểu (s *Server), nhất quán, không self/this",
		"Lỗi: biến ErrXxx, kiểu XxxError; constant cũng MixedCaps (không MAX_SIZE)",
	}
	for i, r := range naming {
		fmt.Printf("%d. %s\n", i+1, r)
	}

	/* ======================= 7. Go proverbs ======================= */
	fmt.Println("==== 7. Go proverbs (Rob Pike) ====")
	proverbs := [][2]string{
		{"Don't communicate by sharing memory, share memory by communicating.",
			"Truyền dữ liệu qua channel thay vì nhiều goroutine cùng sửa biến chung."},
		{"Concurrency is not parallelism.",
			"Concurrency = cấu trúc chương trình thành nhiều việc độc lập; parallelism = chạy cùng lúc trên nhiều CPU."},
		{"Channels orchestrate; mutexes serialize.",
			"Channel để điều phối luồng công việc; mutex để bảo vệ trạng thái."},
		{"The bigger the interface, the weaker the abstraction.",
			"Interface nhỏ thì nhiều kiểu thỏa mãn và dễ tái sử dụng."},
		{"Make the zero value useful.",
			"var x T dùng được ngay giúp API đơn giản (sync.Mutex, bytes.Buffer)."},
		{"interface{} says nothing.",
			"any không cho biết gì về hành vi; dùng kiểu cụ thể hoặc generics."},
		{"Gofmt's style is no one's favorite, yet gofmt is everyone's favorite.",
			"Không tranh luận format; để gofmt quyết."},
		{"A little copying is better than a little dependency.",
			"Copy vài dòng còn hơn kéo cả một thư viện."},
		{"Clear is better than clever.",
			"Code dễ đọc quan trọng hơn code ngắn gọn khéo léo."},
		{"Reflection is never clear.",
			"Hạn chế reflect; dùng khi thật cần (xem bài 15.02)."},
		{"Errors are values.",
			"Lỗi là giá trị bình thường: lập trình với chúng (bọc, gom, so sánh)."},
		{"Don't just check errors, handle them gracefully.",
			"Thêm ngữ cảnh, phục hồi hoặc báo lỗi có ý nghĩa — không chỉ `return err`."},
		{"Don't panic.",
			"Dùng error cho lỗi thông thường; panic chỉ cho tình huống không thể xảy ra."},
		{"Documentation is for users.",
			"Doc comment mô tả cách DÙNG, không mô tả cách cài đặt."},
	}
	for _, p := range proverbs {
		fmt.Printf("- %s\n    → %s\n", p[0], p[1])
	}

	// Một vài idiom nhỏ khác:
	//   - `if v, ok := m[k]; ok {}` — comma ok; `defer f.Close()` ngay sau khi mở thành công.
	//   - Truyền context.Context là tham số ĐẦU TIÊN, tên ctx; không lưu ctx trong struct.
	//   - Goroutine phải có cách dừng (ctx, done channel) — "never start a goroutine
	//     without knowing how it will stop".
	//   - Đồng bộ hoá là trách nhiệm của caller trừ khi doc ghi rõ "safe for concurrent use".
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm option WithTLS(certFile, keyFile string) và validate trong NewServer
//      (gợi ý: Option trả error → type Option func(*Server) error).
//   2. Viết fake cho userFinder luôn trả lỗi khác ErrNotFound, sửa greet để xử lý.
//   3. Đọc https://go.dev/doc/effective_go mục "Names" và "Errors".
