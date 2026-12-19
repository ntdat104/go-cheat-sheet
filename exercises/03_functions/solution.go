//go:build solution

// Package functions — lời giải mẫu chặng 03. Chỉ xem sau khi đã tự làm!
//
//	go test -tags solution ./exercises/03_functions/
package functions

import (
	"errors"
	"fmt"
)

// ErrDivideByZero được DivMod trả về khi chia cho 0.
var ErrDivideByZero = errors.New("chia cho 0")

// Handler xử lý một request dạng chuỗi và trả về response.
type Handler func(req string) string

// Middleware bọc một Handler để thêm hành vi trước/sau.
type Middleware func(next Handler) Handler

// Sum: bên trong hàm, nums là []int (nil nếu gọi không đối số — range nil vẫn an toàn).
func Sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// DivMod: named results làm rõ ý nghĩa; lỗi là giá trị trả về cuối cùng.
func DivMod(a, b int) (q, r int, err error) {
	if b == 0 {
		return 0, 0, ErrDivideByZero
	}
	return a / b, a % b, nil
}

// NewCounter: biến current "sống" trong closure, mỗi lần gọi NewCounter tạo biến mới.
func NewCounter(start, step int) func() int {
	current := start
	return func() int {
		current += step
		return current
	}
}

// Memoize: cache là map nằm trong closure (không an toàn concurrent — cần mutex nếu dùng chung).
func Memoize(f func(int) int) func(int) int {
	cache := make(map[int]int)
	return func(n int) int {
		if v, ok := cache[n]; ok {
			return v
		}
		v := f(n)
		cache[n] = v
		return v
	}
}

// Pipe: duyệt fs theo thứ tự; với fs rỗng vòng lặp không chạy => hàm đồng nhất.
func Pipe(fs ...func(int) int) func(int) int {
	return func(x int) int {
		for _, f := range fs {
			x = f(x)
		}
		return x
	}
}

// Map: cấp phát trước đúng dung lượng.
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// Filter: tạo slice mới, KHÔNG lọc tại chỗ (xs[:0]) vì như vậy sẽ ghi đè dữ liệu của caller.
func Filter[T any](xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

// Reduce: accumulator bắt đầu từ init, gộp lần lượt từ trái sang phải.
func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	acc := init
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}

// Hanoi: closure đệ quy (khai báo var trước) ghi vào slice moves dùng chung.
func Hanoi(n int, from, to, via string) []string {
	moves := make([]string, 0, max(0, 1<<max(n, 0)-1))
	var move func(k int, from, to, via string)
	move = func(k int, from, to, via string) {
		if k <= 0 {
			return // base case
		}
		move(k-1, from, via, to)
		moves = append(moves, fmt.Sprintf("%s->%s", from, to))
		move(k-1, via, to, from)
	}
	move(n, from, to, via)
	return moves
}

// Chain: bọc từ trong ra ngoài (duyệt ngược) để mws[0] thành lớp ngoài cùng.
func Chain(h Handler, mws ...Middleware) Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}
