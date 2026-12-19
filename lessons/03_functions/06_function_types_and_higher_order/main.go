// Bài 03.06 — Function types & higher-order functions
// Nguồn: bổ sung
// Chạy:  go run ./lessons/03_functions/06_function_types_and_higher_order
//
// Mục tiêu:
//   - Định nghĩa kiểu hàm có tên (named function type) và type alias cho func.
//   - Truyền hàm làm tham số, trả về hàm (higher-order function).
//   - Tự viết Map / Filter / Reduce (generic) để hiểu bản chất.
//   - Gắn method lên kiểu hàm (pattern http.HandlerFunc).
package main

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
)

/* Kiểu hàm có tên: tạo kiểu MỚI, có thể gắn method. */

// Predicate kiểm tra một giá trị int.
type Predicate func(int) bool

// Not là method trên kiểu hàm: trả về predicate phủ định.
func (p Predicate) Not() Predicate { return func(n int) bool { return !p(n) } }

// And kết hợp hai predicate.
func (p Predicate) And(q Predicate) Predicate { return func(n int) bool { return p(n) && q(n) } }

/* Type alias (dấu =): chỉ là tên khác của cùng một kiểu, KHÔNG gắn method được. */

// Transformer là alias của func(string) string.
type Transformer = func(string) string

/* Pattern "HandlerFunc": interface 1 method + kiểu hàm implement interface đó. */

// Handler xử lý một request (giản lược).
type Handler interface {
	Serve(req string) string
}

// HandlerFunc cho phép dùng hàm thường như một Handler.
type HandlerFunc func(string) string

// Serve gọi chính hàm f — y hệt cách net/http.HandlerFunc hoạt động.
func (f HandlerFunc) Serve(req string) string { return f(req) }

func main() {
	/* ======================= 1. Kiểu hàm ======================= */
	fmt.Println("==== 1. Kiểu hàm ====")
	isEven := Predicate(func(n int) bool { return n%2 == 0 })
	isPositive := Predicate(func(n int) bool { return n > 0 })
	fmt.Println(isEven(4), isEven.Not()(4))                            // Output: true false
	fmt.Println(isEven.And(isPositive)(-2), isEven.And(isPositive)(2)) // Output: false true

	// Alias: dùng thay thế hoàn toàn cho func(string) string.
	var t Transformer = strings.ToUpper
	var raw func(string) string = t // không cần chuyển kiểu
	fmt.Println(raw("alias"))       // Output: ALIAS

	// Kiểu có tên vs kiểu gốc: gán hàm literal được, nhưng gán BIẾN kiểu khác thì cần chuyển kiểu.
	var plain func(int) bool = func(n int) bool { return n == 0 }
	var p Predicate = plain // OK: vì kiểu của plain là unnamed type func(int) bool
	fmt.Println(p(0))       // Output: true

	/* ======================= 2. Truyền hàm làm tham số ======================= */
	fmt.Println("==== 2. Truyền hàm làm tham số ====")
	nums := []int{5, -3, 8, 0, -1, 12}
	fmt.Println(Filter(nums, isEven))           // Output: [8 0 12]
	fmt.Println(Filter(nums, isPositive.Not())) // Output: [-3 0 -1]

	// Stdlib dùng higher-order function ở khắp nơi.
	people := []string{"Chi", "an", "Bình"}
	sort.Slice(people, func(i, j int) bool { return strings.ToLower(people[i]) < strings.ToLower(people[j]) })
	fmt.Println(people) // Output: [an Bình Chi]
	idx := slices.IndexFunc(nums, func(n int) bool { return n > 10 })
	fmt.Println(idx)                                                                            // Output: 5
	fmt.Println(strings.FieldsFunc("a,b;c", func(r rune) bool { return r == ',' || r == ';' })) // Output: [a b c]

	/* ======================= 3. Trả về hàm ======================= */
	fmt.Println("==== 3. Trả về hàm ====")
	double := multiplier(2)
	triple := multiplier(3)
	fmt.Println(double(5), triple(5)) // Output: 10 15

	// Compose: ghép 2 hàm thành 1 (generic).
	toStr := func(n int) string { return "#" + strconv.Itoa(n) }
	doubleThenStr := Compose(double, toStr)
	fmt.Println(doubleThenStr(21)) // Output: #42

	// Currying: hàm nhiều tham số -> chuỗi hàm 1 tham số.
	add := func(a int) func(int) int { return func(b int) int { return a + b } }
	fmt.Println(add(1)(2)) // Output: 3

	/* ======================= 4. Map / Filter / Reduce thủ công ======================= */
	fmt.Println("==== 4. Map / Filter / Reduce thủ công ====")
	words := []string{"go", "is", "awesome"}
	lengths := Map(words, func(s string) int { return len(s) })
	fmt.Println(lengths) // Output: [2 2 7]
	total := Reduce(lengths, 0, func(acc, n int) int { return acc + n })
	fmt.Println(total) // Output: 11
	longest := Reduce(words, "", func(acc, s string) string {
		if len(s) > len(acc) {
			return s
		}
		return acc
	})
	fmt.Println(longest) // Output: awesome

	// Pipeline: lọc số dương, bình phương, cộng tổng.
	sumSq := Reduce(Map(Filter(nums, isPositive), func(n int) int { return n * n }), 0,
		func(a, b int) int { return a + b })
	fmt.Println(sumSq) // Output: 233
	// TIP: Go không khuyến khích lạm dụng phong cách functional; vòng for đơn giản thường
	// dễ đọc và nhanh hơn. Dùng Map/Filter khi nó thật sự làm code rõ hơn.
	// TIP: Go 1.23+ có iterator (iter.Seq) + slices.Collect để làm pipeline "lười" (lazy).

	/* ======================= 5. Interface hàm: HandlerFunc ======================= */
	fmt.Println("==== 5. Interface hàm: HandlerFunc ====")
	var h Handler = HandlerFunc(func(req string) string { return "echo: " + req })
	fmt.Println(h.Serve("ping")) // Output: echo: ping
	// Middleware trên Handler.
	h = logging(h)
	fmt.Println(h.Serve("pong"))
	// Output:
	// -> pong
	// echo: pong

	/* ======================= 6. Hàm như chiến lược (strategy) ======================= */
	fmt.Println("==== 6. Hàm như chiến lược (strategy) ====")
	validators := []func(string) error{notEmpty, maxLen(5)}
	for _, in := range []string{"", "gopher", "go"} {
		fmt.Printf("%q: %v\n", in, validate(in, validators...))
	}
	// Output:
	// "": rỗng
	// "gopher": dài quá 5 ký tự
	// "go": <nil>
}

func multiplier(k int) func(int) int { return func(n int) int { return n * k } }

// Compose trả về hàm x -> g(f(x)).
func Compose[A, B, C any](f func(A) B, g func(B) C) func(A) C {
	return func(a A) C { return g(f(a)) }
}

// Map áp dụng f lên từng phần tử, trả về slice mới.
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// Filter giữ lại phần tử thỏa keep. Tham số kiểu func(T) bool nên truyền được Predicate.
func Filter[T any](xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

// Reduce gộp các phần tử thành một giá trị, bắt đầu từ init.
func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	acc := init
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}

func logging(next Handler) Handler {
	return HandlerFunc(func(req string) string {
		fmt.Println("->", req)
		return next.Serve(req)
	})
}

func notEmpty(s string) error {
	if s == "" {
		return errors.New("rỗng")
	}
	return nil
}

func maxLen(n int) func(string) error {
	return func(s string) error {
		if len(s) > n {
			return fmt.Errorf("dài quá %d ký tự", n)
		}
		return nil
	}
}

func validate(s string, rules ...func(string) error) error {
	for _, r := range rules {
		if err := r(s); err != nil {
			return err
		}
	}
	return nil
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết GroupBy[T any, K comparable](xs []T, key func(T) K) map[K][]T.
//   2. Thêm method Or cho Predicate.
//   3. Viết lại pipeline ở mục 4 bằng một vòng for duy nhất và so sánh độ dễ đọc.
