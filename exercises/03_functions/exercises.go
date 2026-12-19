//go:build !solution

// Package functions chứa bài tập chặng 03 — Functions (hàm, closure, đệ quy, higher-order).
//
// Cách làm: sửa các hàm trong file này rồi chạy
//
//	go test ./exercises/03_functions/
//
// Lời giải mẫu ở solution.go (go test -tags solution ./exercises/03_functions/).
package functions

import "errors"

// ErrDivideByZero được DivMod trả về khi chia cho 0. (Đã khai báo sẵn, không cần sửa.)
var ErrDivideByZero = errors.New("chia cho 0")

// Handler xử lý một request dạng chuỗi và trả về response. (Đã khai báo sẵn.)
type Handler func(req string) string

// Middleware bọc một Handler để thêm hành vi trước/sau. (Đã khai báo sẵn.)
type Middleware func(next Handler) Handler

// Bài 1 (dễ) — Sum nhận số lượng int tùy ý và trả về tổng. Không có đối số → 0.
//
// Ví dụ: Sum(1, 2, 3) == 6; Sum(xs...) với xs là slice.
func Sum(nums ...int) int {
	// TODO: viết code ở đây
	return 0
}

// Bài 2 (dễ) — DivMod trả về thương và số dư của a / b (theo phép / và % của Go).
// b == 0 → (0, 0, ErrDivideByZero).
//
// Ví dụ: DivMod(17, 5) == (3, 2, nil); DivMod(-7, 2) == (-3, -1, nil).
// Gợi ý: dùng named results (q, r int, err error).
func DivMod(a, b int) (q, r int, err error) {
	// TODO: viết code ở đây
	return 0, 0, nil
}

// Bài 3 (dễ) — NewCounter trả về một closure: mỗi lần gọi, nó tăng bộ đếm thêm step
// và trả về giá trị mới. Bộ đếm bắt đầu từ start. Mỗi counter có trạng thái RIÊNG.
//
// Ví dụ: c := NewCounter(10, 5); c() == 15; c() == 20.
func NewCounter(start, step int) func() int {
	// TODO: viết code ở đây
	return nil
}

// Bài 4 (trung bình) — Memoize nhận hàm f (thuần, chậm) và trả về hàm g cho cùng kết quả,
// nhưng chỉ gọi f MỘT lần cho mỗi giá trị đầu vào; các lần sau lấy từ cache.
//
// Ví dụ: g := Memoize(slowSquare); g(4); g(4) → slowSquare chỉ chạy 1 lần.
// Gợi ý: map[int]int nằm trong closure.
func Memoize(f func(int) int) func(int) int {
	// TODO: viết code ở đây
	return nil
}

// Bài 5 (trung bình) — Pipe ghép các hàm thành MỘT hàm, áp dụng theo thứ tự từ TRÁI sang PHẢI:
// Pipe(f, g, h)(x) == h(g(f(x))). Không có hàm nào → hàm đồng nhất (trả về x).
//
// Ví dụ: Pipe(addOne, double)(3) == 8.
func Pipe(fs ...func(int) int) func(int) int {
	// TODO: viết code ở đây
	return nil
}

// Bài 6 (trung bình) — Ba hàm higher-order kinh điển, viết bằng generics.
//
// Map áp dụng f lên từng phần tử: Map([]int{1, 2}, strconv.Itoa) == []string{"1", "2"}.
// Kết quả có cùng độ dài với xs (xs rỗng → slice rỗng, có thể nil).
func Map[T, U any](xs []T, f func(T) U) []U {
	// TODO: viết code ở đây
	return nil
}

// Filter giữ lại các phần tử thỏa keep, giữ nguyên thứ tự. Không được sửa xs.
func Filter[T any](xs []T, keep func(T) bool) []T {
	// TODO: viết code ở đây
	return nil
}

// Reduce gộp xs từ trái sang phải: Reduce([]int{1, 2, 3}, 0, add) == ((0+1)+2)+3.
func Reduce[T, A any](xs []T, init A, f func(A, T) A) A {
	// TODO: viết code ở đây
	var zero A
	return zero
}

// Bài 7 (khó) — Hanoi trả về danh sách các bước chuyển n đĩa từ cọc from sang cọc to,
// dùng cọc via làm trung gian. Mỗi bước có dạng "A->C". n <= 0 → slice rỗng (len 0).
//
// Ví dụ: Hanoi(2, "A", "C", "B") == []string{"A->B", "A->C", "B->C"}
// Gợi ý: chuyển n-1 đĩa sang via, chuyển đĩa lớn nhất sang to, rồi chuyển n-1 đĩa từ via sang to.
// Số bước phải đúng bằng 2^n - 1.
func Hanoi(n int, from, to, via string) []string {
	// TODO: viết code ở đây
	return nil
}

// Bài 8 (tổng hợp) — Chain bọc handler h bằng các middleware sao cho middleware ĐẦU TIÊN
// trong danh sách là lớp NGOÀI CÙNG (chạy trước tiên khi request vào, sau cùng khi response ra).
// Không có middleware → trả về chính h.
//
// Ví dụ: với mw1 thêm "1" vào trước request và mw2 thêm "2":
//
//	Chain(echo, mw1, mw2)("x") → echo nhận "21x"   (mw1 chạy trước, rồi mw2, rồi echo)
//
// Gợi ý: duyệt middleware từ CUỐI lên ĐẦU: h = mws[i](h).
func Chain(h Handler, mws ...Middleware) Handler {
	// TODO: viết code ở đây
	return nil
}
