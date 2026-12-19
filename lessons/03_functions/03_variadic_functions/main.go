// Bài 03.03 — Variadic functions (hàm nhiều tham số)
// Nguồn: https://gobyexample.com/variadic-functions (mở rộng thêm)
// Chạy:  go run ./lessons/03_functions/03_variadic_functions
//
// Mục tiêu:
//   - Khai báo hàm nhận số lượng đối số tùy ý với `...T`.
//   - Truyền slice có sẵn bằng `slice...`.
//   - Hiểu bẫy aliasing khi truyền `slice...` và bẫy `...any`.
//   - Biết pattern functional options dựa trên variadic.
package main

import (
	"fmt"
	"strings"
)

// sum nhận số lượng int tùy ý.
func sum(nums ...int) {
	fmt.Print(nums, " ")
	total := 0
	// Bên trong hàm, nums có kiểu []int: dùng len, range... bình thường.
	for _, num := range nums {
		total += num
	}
	fmt.Println(total)
}

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	sum(1, 2)    // Output: [1 2] 3
	sum(1, 2, 3) // Output: [1 2 3] 6

	// Đã có slice thì "trải" (spread) vào hàm variadic bằng `slice...`.
	nums := []int{1, 2, 3, 4}
	sum(nums...) // Output: [1 2 3 4] 10

	/* ======================= 2. Không đối số và tham số cố định ======================= */
	fmt.Println("==== 2. Không đối số và tham số cố định ====")
	sum() // Output: [] 0
	// Gọi không đối số thì nums là nil slice.
	fmt.Println(isNil()) // Output: true

	// Tham số variadic phải là tham số CUỐI cùng; trước nó có thể có tham số thường.
	fmt.Println(join("-", "a", "b", "c")) // Output: a-b-c
	fmt.Println(join(", "))               // Output:
	// (dòng trống vì không có phần tử)

	// Bắt buộc ít nhất 1 đối số: tách tham số đầu ra.
	fmt.Println(maxOf(3, 9, 2)) // Output: 9

	/* ======================= 3. Bẫy aliasing với slice... ======================= */
	fmt.Println("==== 3. Bẫy aliasing với slice... ====")
	// GOTCHA: `nums...` KHÔNG copy — hàm nhận chính slice đó (cùng backing array).
	data := []int{1, 2, 3}
	doubleAll(data...)
	fmt.Println(data) // Output: [2 4 6]
	// Gọi bằng danh sách rời thì Go tạo slice mới, không ảnh hưởng gì bên ngoài.
	doubleAll(1, 2, 3)

	// GOTCHA: không trộn được đối số rời và slice...:
	// sum(0, nums...) // LỖI: have (number, ...int) want (...int)
	// Cách làm: sum(append([]int{0}, nums...)...)
	sum(append([]int{0}, nums...)...) // Output: [0 1 2 3 4] 10

	/* ======================= 4. ...any và fmt ======================= */
	fmt.Println("==== 4. ...any và fmt ====")
	// fmt.Println có chữ ký func Println(a ...any). any = interface{}.
	logf("user=%s age=%d", "an", 20) // Output: [LOG] user=an age=20

	// GOTCHA: []string KHÔNG chuyển được thành ...any trực tiếp.
	words := []string{"x", "y"}
	// fmt.Println(words...) // LỖI: cannot use words (variable of type []string) as []any value
	args := make([]any, len(words))
	for i, w := range words {
		args[i] = w
	}
	fmt.Println(args...) // Output: x y

	// GOTCHA: quên `...` khi chuyển tiếp => truyền cả slice như MỘT đối số.
	fmt.Println(forwardBad(1, 2), forwardGood(1, 2)) // Output: 1 2
	// Với hàm kiểu Printf, `go vet` bắt được lỗi này: "missing ... in args forwarded to
	// printf-like function" (nếu không, kết quả in ra sẽ là "[1 2]-%!v(MISSING)").
	wrapperGood("%v-%v", 1, 2) // Output: 1-2

	/* ======================= 5. Functional options ======================= */
	fmt.Println("==== 5. Functional options ====")
	// Pattern phổ biến trong thư viện Go: tham số tùy chọn qua variadic func.
	s1 := NewServer("localhost")
	s2 := NewServer("0.0.0.0", WithPort(9000), WithTLS())
	fmt.Println(s1) // Output: {localhost 8080 false}
	fmt.Println(s2) // Output: {0.0.0.0 9000 true}
	// TIP: Ưu điểm: thêm option mới không phá vỡ API cũ, zero options vẫn có mặc định hợp lý.
}

func isNil(xs ...int) bool { return xs == nil }

func join(sep string, parts ...string) string { return strings.Join(parts, sep) }

func maxOf(first int, rest ...int) int {
	m := first
	for _, v := range rest {
		m = max(m, v)
	}
	return m
}

func doubleAll(xs ...int) {
	for i := range xs {
		xs[i] *= 2
	}
}

func logf(format string, args ...any) {
	fmt.Printf("[LOG] "+format+"\n", args...)
}

func countArgs(args ...any) int { return len(args) }

// forwardBad thiếu `...` => args ([]any) được gói thành MỘT phần tử của slice mới.
func forwardBad(args ...any) int { return countArgs(args) }

func forwardGood(args ...any) int { return countArgs(args...) }

func wrapperGood(format string, args ...any) {
	fmt.Println(fmt.Sprintf(format, args...))
}

type Server struct {
	Host string
	Port int
	TLS  bool
}

// Option là một hàm sửa cấu hình Server.
type Option func(*Server)

func WithPort(p int) Option { return func(s *Server) { s.Port = p } }
func WithTLS() Option       { return func(s *Server) { s.TLS = true } }

func NewServer(host string, opts ...Option) Server {
	s := Server{Host: host, Port: 8080} // giá trị mặc định
	for _, opt := range opts {
		opt(&s)
	}
	return s
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết avg(nums ...float64) (float64, bool) trả về false khi không có đối số.
//   2. Thêm option WithTimeout(d time.Duration) cho Server.
//   3. Bỏ `...` trong wrapperGood rồi chạy `go vet` để xem cảnh báo.
