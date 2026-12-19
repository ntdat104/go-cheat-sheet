// Bài 05.01 — Generics (kiểu tham số)
// Nguồn: https://gobyexample.com/generics (mở rộng thêm)
// Chạy:  go run ./lessons/05_generics_iterators/01_generics
//
// Mục tiêu:
//   - Viết hàm generic với type parameter (tham số kiểu) và constraint (ràng buộc).
//   - Hiểu type inference (suy luận kiểu) và khi nào phải chỉ định kiểu tường minh.
//   - Viết kiểu generic (List[T]) và method trên kiểu generic.
//   - Biết các hàm generic sẵn có trong stdlib: slices, maps, min/max.
package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
)

// SlicesIndex nhận slice bất kỳ có phần tử comparable và trả về vị trí đầu tiên của v (hoặc -1).
//   - [S ~[]E, E comparable] là danh sách type parameter.
//   - comparable: kiểu dùng được == và !=.
//   - S ~[]E: S là bất kỳ kiểu nào có underlying type là []E (kể cả named type như `type IDs []int`).
//
// Hàm này có sẵn trong stdlib: slices.Index.
func SlicesIndex[S ~[]E, E comparable](s S, v E) int {
	for i := range s {
		if v == s[i] {
			return i
		}
	}
	return -1
}

// Map áp dụng f lên từng phần tử — 2 type parameter: T (vào) và U (ra).
func Map[T, U any](s []T, f func(T) U) []U {
	out := make([]U, 0, len(s))
	for _, v := range s {
		out = append(out, f(v))
	}
	return out
}

// Filter giữ lại phần tử thoả keep.
func Filter[T any](s []T, keep func(T) bool) []T {
	var out []T
	for _, v := range s {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// Reduce gộp slice thành 1 giá trị.
func Reduce[T, A any](s []T, init A, f func(A, T) A) A {
	acc := init
	for _, v := range s {
		acc = f(acc, v)
	}
	return acc
}

// List là danh sách liên kết đơn chứa giá trị kiểu bất kỳ.
type List[T any] struct {
	head, tail *element[T]
}

type element[T any] struct {
	next *element[T]
	val  T
}

// Method trên kiểu generic phải giữ nguyên type parameter trong receiver: List[T], không phải List.
func (lst *List[T]) Push(v T) {
	if lst.tail == nil {
		lst.head = &element[T]{val: v}
		lst.tail = lst.head
	} else {
		lst.tail.next = &element[T]{val: v}
		lst.tail = lst.tail.next
	}
}

// AllElements trả về mọi phần tử dưới dạng slice. Bài 05.03 sẽ thấy cách idiomatic hơn (iterator).
func (lst *List[T]) AllElements() []T {
	var elems []T
	for e := lst.head; e != nil; e = e.next {
		elems = append(elems, e.val)
	}
	return elems
}

// Pair là struct generic với 2 tham số kiểu.
type Pair[K comparable, V any] struct {
	Key K
	Val V
}

func (p Pair[K, V]) String() string { return fmt.Sprintf("%v=%v", p.Key, p.Val) }

// Zero trả về zero value của T — idiom `var zero T`.
func Zero[T any]() T {
	var zero T
	return zero
}

// GOTCHA: method KHÔNG được có type parameter riêng:
//   func (l *List[T]) Map[U any](f func(T) U) *List[U]   // compile error
// Phải viết thành hàm: func MapList[T, U any](l *List[T], f func(T) U) *List[U].

func main() {
	/* ======================= 1. Hàm generic & type inference ======================= */
	fmt.Println("==== 1. Hàm generic & type inference ====")
	var s = []string{"foo", "bar", "zoo"}

	// Compiler tự suy ra S = []string, E = string.
	fmt.Println("index of zoo:", SlicesIndex(s, "zoo")) // Output: index of zoo: 2

	// ... hoặc chỉ định tường minh.
	_ = SlicesIndex[[]string, string](s, "zoo")

	// Nhờ ~[]E, named slice type cũng dùng được.
	type IDs []int
	fmt.Println(SlicesIndex(IDs{5, 6, 7}, 7)) // Output: 2

	// Khi type parameter chỉ xuất hiện ở kết quả, compiler KHÔNG suy luận được => phải ghi rõ.
	fmt.Printf("%q %v\n", Zero[string](), Zero[int]()) // Output: "" 0

	/* ======================= 2. Map / Filter / Reduce ======================= */
	fmt.Println("==== 2. Map / Filter / Reduce ====")
	nums := []int{1, 2, 3, 4, 5}
	strs := Map(nums, strconv.Itoa)
	fmt.Printf("%q\n", strs) // Output: ["1" "2" "3" "4" "5"]
	evens := Filter(nums, func(n int) bool { return n%2 == 0 })
	fmt.Println(evens) // Output: [2 4]
	sum := Reduce(nums, 0, func(a, n int) int { return a + n })
	fmt.Println(sum) // Output: 15
	// TIP: stdlib không có Map/Filter cho slice (cố ý). Vòng for thường rõ ràng hơn;
	// chỉ viết helper khi thật sự lặp lại nhiều.

	/* ======================= 3. Kiểu generic ======================= */
	fmt.Println("==== 3. Kiểu generic ====")
	lst := List[int]{} // phải chỉ định T khi tạo kiểu generic
	lst.Push(10)
	lst.Push(13)
	lst.Push(23)
	fmt.Println("list:", lst.AllElements()) // Output: list: [10 13 23]

	var sl List[string] // zero value dùng được
	sl.Push("go")
	fmt.Println(sl.AllElements()) // Output: [go]

	p := Pair[string, int]{"age", 30}
	fmt.Println(p) // Output: age=30

	/* ======================= 4. Generics trong stdlib ======================= */
	fmt.Println("==== 4. Generics trong stdlib ====")
	xs := []int{3, 1, 2}
	slices.Sort(xs)
	fmt.Println(xs, slices.Contains(xs, 2), slices.Index(xs, 3)) // Output: [1 2 3] true 2
	fmt.Println(slices.Max(xs), min(4, 2, 8), max(1.5, 2.5))     // Output: 3 2 2.5

	m := map[string]int{"b": 2, "a": 1}
	keys := slices.Sorted(maps.Keys(m)) // maps.Keys trả về iterator (Go 1.23)
	fmt.Println(keys)                   // Output: [a b]

	// GOTCHA: List[int] và List[string] là 2 kiểu KHÁC nhau hoàn toàn; không gán qua lại được.
	// GOTCHA: không dùng type assertion trực tiếp trên biến kiểu T; muốn vậy phải chuyển qua any:
	//   func f[T any](v T) { if s, ok := any(v).(string); ok { ... } }
	fmt.Println(isString("x"), isString(1)) // Output: true false
}

func isString[T any](v T) bool {
	_, ok := any(v).(string)
	return ok
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết Keys[K comparable, V any](m map[K]V) []K.
//   2. Thêm method Len() int cho List[T].
//   3. Viết hàm MapList[T, U any](l *List[T], f func(T) U) *List[U].
