//go:build solution

// Package generics — LỜI GIẢI chặng 05. Chỉ xem sau khi đã tự làm!
package generics

import "iter"

/* ===================== Bài 1 ===================== */

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs)) // cấp phát đúng dung lượng một lần
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

/* ===================== Bài 2 ===================== */

func Filter[T any](xs []T, keep func(T) bool) []T {
	out := []T{} // không dùng xs[:0] vì đề cấm sửa xs
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

/* ===================== Bài 3 ===================== */

func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	acc := init
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}

/* ===================== Bài 4 ===================== */

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func SumBy[T any, N Number](xs []T, key func(T) N) N {
	var total N // zero value của N là 0 — dùng được cho mọi kiểu số
	for _, x := range xs {
		total += key(x)
	}
	return total
}

func MaxBy[T any, K Ordered](xs []T, key func(T) K) (T, bool) {
	var zero T
	if len(xs) == 0 {
		return zero, false
	}
	best, bestKey := xs[0], key(xs[0])
	for _, x := range xs[1:] {
		if k := key(x); k > bestKey { // > (không phải >=) để giữ phần tử đầu khi hoà
			best, bestKey = x, k
		}
	}
	return best, true
}

type Ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 | ~string
}

/* ===================== Bài 5 ===================== */

func GroupBy[T any, K comparable](xs []T, key func(T) K) map[K][]T {
	groups := make(map[K][]T)
	for _, x := range xs {
		k := key(x)
		groups[k] = append(groups[k], x) // append vào nil slice hoạt động bình thường
	}
	return groups
}

/* ===================== Bài 6 ===================== */

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[T]) Pop() (T, bool) {
	v, ok := s.Peek()
	if !ok {
		return v, false
	}
	var zero T
	s.items[len(s.items)-1] = zero // xoá tham chiếu để GC thu hồi (quan trọng nếu T là pointer)
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func (s *Stack[T]) Peek() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

func (s *Stack[T]) Len() int { return len(s.items) }

/* ===================== Bài 7 ===================== */

func Range(start, end, step int) iter.Seq[int] {
	return func(yield func(int) bool) {
		switch {
		case step > 0:
			for v := start; v < end; v += step {
				if !yield(v) {
					return
				}
			}
		case step < 0:
			for v := start; v > end; v += step {
				if !yield(v) {
					return
				}
			}
		}
	}
}

func TakeWhile[T any](seq iter.Seq[T], pred func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq { // range trên seq: break/return ở đây khiến yield của seq nhận false
			if !pred(v) || !yield(v) {
				return
			}
		}
	}
}

/* ===================== Bài 8 ===================== */

func Zip[A, B any](a iter.Seq[A], b iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		nextB, stopB := iter.Pull(b)
		defer stopB() // giải phóng b kể cả khi dừng sớm
		for va := range a {
			vb, ok := nextB()
			if !ok || !yield(va, vb) {
				return
			}
		}
	}
}
