// Bài 05.02 — Generic constraints (ràng buộc kiểu)
// Nguồn: bổ sung
// Chạy:  go run ./lessons/05_generics_iterators/02_generic_constraints
//
// Mục tiêu:
//   - Hiểu constraint là interface; any, comparable, cmp.Ordered.
//   - Viết constraint tuỳ biến với union (|) và ~T (approximation).
//   - Constraint có method; kiểu generic có method; generic + pointer receiver.
//   - Biết khi nào KHÔNG nên dùng generics.
package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

/* ======================= Constraint bằng union ======================= */

// Number là "type set": tập các kiểu. Chỉ dùng được làm constraint, không làm kiểu biến.
// ~int nghĩa là "mọi kiểu có underlying type là int" (vd `type Score int`).
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x // + được phép vì MỌI kiểu trong type set đều hỗ trợ +
	}
	return total
}

type Score int // named type, underlying int

// Không có ~ thì Score bị loại:
type ExactInt interface{ int }

func Double[T ExactInt](x T) T { return x * 2 }

/* ======================= cmp.Ordered ======================= */

// cmp.Ordered = mọi kiểu hỗ trợ < <= > >= (số nguyên, số thực, string).
func MaxOf[T cmp.Ordered](xs ...T) (T, bool) {
	var zero T
	if len(xs) == 0 {
		return zero, false
	}
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m, true
}

func Clamp[T cmp.Ordered](v, lo, hi T) T { return min(max(v, lo), hi) }

/* ======================= comparable ======================= */

// Uniq dùng map[T]struct{} => T phải comparable (được làm key).
func Uniq[T comparable](xs []T) []T {
	seen := make(map[T]struct{}, len(xs))
	var out []T
	for _, x := range xs {
		if _, ok := seen[x]; !ok {
			seen[x] = struct{}{}
			out = append(out, x)
		}
	}
	return out
}

/* ======================= Constraint có method ======================= */

// Constraint có thể yêu cầu method (giống interface thường).
func JoinAll[T fmt.Stringer](xs []T, sep string) string {
	parts := make([]string, len(xs))
	for i, x := range xs {
		parts[i] = x.String()
	}
	return strings.Join(parts, sep)
}

type ip [4]byte

func (p ip) String() string { return fmt.Sprintf("%d.%d.%d.%d", p[0], p[1], p[2], p[3]) }

// Kết hợp type set + method: kiểu có underlying string VÀ có method String.
type StringLike interface {
	~string
	Len() int
}

type Name string

func (n Name) Len() int { return len(n) }

func Longest[T StringLike](xs []T) T {
	var best T
	for _, x := range xs {
		if x.Len() > best.Len() {
			best = x
		}
	}
	return best
}

/* ======================= Kiểu generic với method ======================= */

// Stack[T] là kiểu generic có zero value dùng được.
type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func (s *Stack[T]) Len() int { return len(s.items) }

// Set[T] dựa trên map, T phải comparable.
type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T)      { s[v] = struct{}{} }
func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }

/* ======================= Mẹo nâng cao: constraint với pointer method ======================= */

// Muốn tạo mới T rồi gọi method pointer receiver trên nó => cần constraint "PT là *T có Set".
type Setter[T any] interface {
	*T
	Set(string)
}

type Config struct{ v string }

func (c *Config) Set(s string) { c.v = s }

func FromStrings[T any, PT Setter[T]](ss []string) []T {
	out := make([]T, len(ss))
	for i, s := range ss {
		PT(&out[i]).Set(s) // chuyển *T sang PT để gọi Set
	}
	return out
}

func main() {
	/* ======================= 1. Union & ~T ======================= */
	fmt.Println("==== 1. Union & ~T ====")
	fmt.Println(Sum([]int{1, 2, 3}))      // Output: 6
	fmt.Println(Sum([]float64{1.5, 2.5})) // Output: 4
	fmt.Println(Sum([]Score{10, 20}))     // Output: 30  (nhờ ~int)
	fmt.Println(Double(21))               // Output: 42
	// Double(Score(1)) // compile error: Score does not satisfy ExactInt (possibly missing ~)

	// GOTCHA: interface có union (Number) KHÔNG dùng làm kiểu biến được:
	//   var n Number   // compile error: cannot use type Number outside a type constraint

	/* ======================= 2. cmp.Ordered ======================= */
	fmt.Println("==== 2. cmp.Ordered ====")
	fmt.Println(MaxOf(3, 9, 2))        // Output: 9 true
	fmt.Println(MaxOf("an", "bình"))   // Output: bình true
	fmt.Println(MaxOf[int]())          // Output: 0 false
	fmt.Println(Clamp(15, 0, 10))      // Output: 10
	fmt.Println(cmp.Compare("a", "b")) // Output: -1

	/* ======================= 3. comparable ======================= */
	fmt.Println("==== 3. comparable ====")
	fmt.Println(Uniq([]string{"a", "b", "a", "c", "b"})) // Output: [a b c]
	type pt struct{ x, y int }
	fmt.Println(Uniq([]pt{{1, 2}, {1, 2}, {3, 4}})) // Output: [{1 2} {3 4}]
	// GOTCHA: Uniq([][]int{...}) không compile vì []int không comparable.
	// GOTCHA: interface (vd any) thoả comparable từ Go 1.20 nhưng == có thể PANIC lúc runtime
	// nếu giá trị động bên trong không so sánh được (vd []int bọc trong any).

	/* ======================= 4. Constraint có method ======================= */
	fmt.Println("==== 4. Constraint có method ====")
	fmt.Println(JoinAll([]ip{{127, 0, 0, 1}, {10, 0, 0, 1}}, ", ")) // Output: 127.0.0.1, 10.0.0.1
	fmt.Println(Longest([]Name{"An", "Phương", "Bảo"}))             // Output: Phương

	/* ======================= 5. Kiểu generic với method ======================= */
	fmt.Println("==== 5. Kiểu generic với method ====")
	var st Stack[string]
	st.Push("a")
	st.Push("b")
	v, ok := st.Pop()
	fmt.Println(v, ok, st.Len()) // Output: b true 1

	set := Set[int]{}
	set.Add(1)
	fmt.Println(set.Has(1), set.Has(2)) // Output: true false

	cfgs := FromStrings[Config]([]string{"x", "y"})
	fmt.Println(cfgs[0].v, cfgs[1].v) // Output: x y

	// slices.SortFunc + cmp.Compare: idiom sắp xếp theo field trong Go hiện đại.
	type user struct {
		name string
		age  int
	}
	users := []user{{"Bình", 30}, {"An", 25}, {"Chi", 30}}
	slices.SortFunc(users, func(a, b user) int {
		return cmp.Or(cmp.Compare(b.age, a.age), strings.Compare(a.name, b.name))
	})
	fmt.Println(users) // Output: [{Bình 30} {Chi 30} {An 25}]

	/* ======================= 6. Khi nào KHÔNG dùng generics ======================= */
	fmt.Println("==== 6. Khi nào KHÔNG dùng generics ====")
	// - Khi chỉ cần gọi method: dùng interface thường. func Print(s fmt.Stringer) đơn giản hơn
	//   func Print[T fmt.Stringer](s T).
	// - Khi chỉ có 1 kiểu cụ thể dùng thực tế: đừng "generic hoá sớm".
	// - Khi cài đặt khác nhau cho từng kiểu (cần type switch bên trong) — đó là dấu hiệu sai công cụ.
	// - Khi làm code khó đọc hơn mà không giảm trùng lặp đáng kể.
	// NÊN dùng: cấu trúc dữ liệu (Stack, Set, Cache, Tree), thuật toán trên slice/map/channel
	// mà logic GIỐNG HỆT cho mọi kiểu phần tử.
	// TIP: "Write code, don't design types" — viết bản cụ thể trước, generic hoá khi thấy lặp.
	fmt.Println("generics: dùng khi logic giống hệt cho mọi kiểu") // Output: generics: dùng khi logic giống hệt cho mọi kiểu
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Bỏ ~ trong Number rồi gọi Sum([]Score{...}) — đọc lỗi.
//   2. Viết hàm Avg[T Number](xs []T) float64.
//   3. Thêm method Peek() (T, bool) cho Stack[T].
