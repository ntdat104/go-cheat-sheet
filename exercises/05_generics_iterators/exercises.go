//go:build !solution

// Package generics chứa bài tập chặng 05 — Generics & Iterators.
//
// Cách làm: sửa các hàm có "TODO" trong file này rồi chạy
//
//	go test ./exercises/05_generics_iterators/
//
// Lời giải mẫu: solution.go (go test -tags solution ./exercises/05_generics_iterators/).
package generics

import "iter"

/* ===================== Bài 1 (dễ) — Map ===================== */

// Map trả về slice mới gồm f(x) cho từng x trong xs, giữ nguyên thứ tự.
// xs rỗng/nil => trả về slice rỗng (len 0, KHÔNG phải nil).
//
//	Map([]int{1, 2}, strconv.Itoa) == []string{"1", "2"}
func Map[T, U any](xs []T, f func(T) U) []U {
	// TODO: viết code ở đây
	return nil
}

/* ===================== Bài 2 (dễ) — Filter ===================== */

// Filter trả về các phần tử thoả keep, giữ nguyên thứ tự. Không được sửa xs.
// Không có phần tử nào thoả => slice rỗng (len 0, KHÔNG phải nil).
func Filter[T any](xs []T, keep func(T) bool) []T {
	// TODO: viết code ở đây
	return nil
}

/* ===================== Bài 3 (dễ) — Reduce ===================== */

// Reduce gộp xs thành một giá trị: acc = f(acc, x) lần lượt từ trái sang phải, bắt đầu từ init.
//
//	Reduce([]int{1, 2, 3}, 0, func(a, x int) int { return a + x }) == 6
func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	// TODO: viết code ở đây
	var zero A
	return zero
}

/* ===================== Bài 4 (trung bình) — Constraint ===================== */

// Number là constraint cho các kiểu số. Có ~ để chấp nhận named type như `type Money int64`.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

// SumBy cộng key(x) cho mọi x trong xs.
//
//	SumBy([]string{"a", "bcd"}, func(s string) int { return len(s) }) == 4
func SumBy[T any, N Number](xs []T, key func(T) N) N {
	// TODO: viết code ở đây
	var zero N
	return zero
}

// MaxBy trả về phần tử có key lớn nhất (phần tử ĐẦU TIÊN nếu hoà) và true.
// xs rỗng => (zero value, false). Gợi ý: K cmp.Ordered.
func MaxBy[T any, K Ordered](xs []T, key func(T) K) (T, bool) {
	// TODO: viết code ở đây
	var zero T
	return zero, false
}

// Ordered giống cmp.Ordered (định nghĩa lại ở đây để bạn thấy cấu trúc của nó).
type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 | ~string
}

/* ===================== Bài 5 (trung bình) — comparable ===================== */

// GroupBy nhóm các phần tử theo key(x). Thứ tự phần tử trong mỗi nhóm giữ như trong xs.
//
//	GroupBy([]string{"an", "bo", "ai"}, func(s string) byte { return s[0] })
//	  == map[byte][]string{'a': {"an", "ai"}, 'b': {"bo"}}
func GroupBy[T any, K comparable](xs []T, key func(T) K) map[K][]T {
	// TODO: viết code ở đây
	return nil
}

/* ===================== Bài 6 (trung bình) — Kiểu generic ===================== */

// Stack là ngăn xếp LIFO. Zero value dùng được ngay. Bạn được tự do đổi field.
type Stack[T any] struct {
	items []T
}

// Push đẩy v lên đỉnh.
func (s *Stack[T]) Push(v T) {
	// TODO: viết code ở đây
}

// Pop lấy phần tử ở đỉnh ra. Stack rỗng => (zero value, false).
func (s *Stack[T]) Pop() (T, bool) {
	// TODO: viết code ở đây
	var zero T
	return zero, false
}

// Peek xem phần tử ở đỉnh mà không lấy ra. Stack rỗng => (zero value, false).
func (s *Stack[T]) Peek() (T, bool) {
	// TODO: viết code ở đây
	var zero T
	return zero, false
}

// Len trả về số phần tử.
func (s *Stack[T]) Len() int {
	// TODO: viết code ở đây
	return 0
}

/* ===================== Bài 7 (khó) — Viết iterator ===================== */

// Range trả về iterator sinh start, start+step, ... dừng TRƯỚC khi chạm/vượt end.
// step > 0: sinh khi v < end. step < 0: sinh khi v > end. step == 0: không sinh gì.
// Iterator PHẢI dừng ngay khi yield trả về false.
//
//	slices.Collect(Range(0, 10, 3))  == []int{0, 3, 6, 9}
//	slices.Collect(Range(5, 0, -2))  == []int{5, 3, 1}
func Range(start, end, step int) iter.Seq[int] {
	return func(yield func(int) bool) {
		// TODO: viết code ở đây
	}
}

// TakeWhile trả về iterator lấy các phần tử của seq chừng nào pred còn đúng; gặp phần tử
// đầu tiên không thoả thì dừng hẳn. Phải dùng được với seq VÔ HẠN.
func TakeWhile[T any](seq iter.Seq[T], pred func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		// TODO: viết code ở đây
	}
}

/* ===================== Bài 8 (tổng hợp) — iter.Pull ===================== */

// Zip ghép từng cặp phần tử của a và b thành iter.Seq2; dừng khi MỘT trong hai hết.
// Gợi ý: dùng iter.Pull cho cả hai (nhớ defer stop()), hoặc range một bên và Pull bên kia.
//
//	for x, y := range Zip(slices.Values([]int{1,2,3}), slices.Values([]string{"a","b"})) {...}
//	// (1,"a"), (2,"b")
func Zip[A, B any](a iter.Seq[A], b iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		// TODO: viết code ở đây
	}
}
