// Bài 03.05 — Recursion (đệ quy)
// Nguồn: https://gobyexample.com/recursion (mở rộng thêm)
// Chạy:  go run ./lessons/03_functions/05_recursion
//
// Mục tiêu:
//   - Viết hàm đệ quy với base case (điều kiện dừng) rõ ràng.
//   - Viết closure đệ quy (phải khai báo `var` trước).
//   - Tối ưu đệ quy bằng memoization; so sánh với lời giải lặp.
//   - Hiểu stack của goroutine tự tăng, Go KHÔNG có tail-call optimization.
package main

import (
	"fmt"
	"strings"
)

// fact gọi chính nó cho tới khi gặp base case fact(0).
func fact(n int) int {
	if n == 0 {
		return 1
	}
	return n * fact(n-1)
}

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	fmt.Println(fact(7)) // Output: 5040

	// Hàm ẩn danh cũng đệ quy được, nhưng phải khai báo biến bằng `var` TRƯỚC
	// để thân hàm tham chiếu được tới chính nó.
	var fib func(n int) int
	fib = func(n int) int {
		if n < 2 {
			return n
		}
		return fib(n-1) + fib(n-2)
	}
	fmt.Println(fib(7)) // Output: 13
	// GOTCHA: viết `fib := func(n int) int { ... fib(n-1) ... }` là lỗi: undefined: fib
	// (vì fib chưa tồn tại khi vế phải được biên dịch).

	/* ======================= 2. Đệ quy trên cấu trúc dữ liệu ======================= */
	fmt.Println("==== 2. Đệ quy trên cấu trúc dữ liệu ====")
	// Đệ quy rất tự nhiên với dữ liệu dạng cây.
	tree := &Node{Name: "root", Children: []*Node{
		{Name: "src", Children: []*Node{{Name: "main.go"}, {Name: "util.go"}}},
		{Name: "README.md"},
	}}
	tree.Print(0)
	// Output:
	// root
	//   src
	//     main.go
	//     util.go
	//   README.md
	fmt.Println("số node:", tree.Count()) // Output: số node: 5

	// Đệ quy trên slice: tổng, đảo ngược.
	fmt.Println(sumRec([]int{1, 2, 3, 4}))                       // Output: 10
	fmt.Println(isPalindrome("racecar"), isPalindrome("golang")) // Output: true false

	/* ======================= 3. Memoization ======================= */
	fmt.Println("==== 3. Memoization ====")
	// fib ngây thơ có độ phức tạp O(2^n): fib(40) gọi hàm hơn 300 triệu lần.
	calls := 0
	var slowFib func(int) int
	slowFib = func(n int) int {
		calls++
		if n < 2 {
			return n
		}
		return slowFib(n-1) + slowFib(n-2)
	}
	fmt.Println(slowFib(25), "số lần gọi:", calls) // Output: 75025 số lần gọi: 242785

	// Memoization: lưu kết quả đã tính vào map => O(n).
	memo := map[int]int{}
	calls = 0
	var fastFib func(int) int
	fastFib = func(n int) int {
		calls++
		if n < 2 {
			return n
		}
		if v, ok := memo[n]; ok {
			return v
		}
		v := fastFib(n-1) + fastFib(n-2)
		memo[n] = v
		return v
	}
	fmt.Println(fastFib(90), "số lần gọi:", calls) // Output: 2880067194370816120 số lần gọi: 179

	// TIP: Cách lặp (iterative) thường nhanh và tiết kiệm bộ nhớ nhất.
	fmt.Println(fibIter(90)) // Output: 2880067194370816120

	/* ======================= 4. Đệ quy sinh tổ hợp (backtracking) ======================= */
	fmt.Println("==== 4. Đệ quy sinh tổ hợp (backtracking) ====")
	fmt.Println(permutations([]int{1, 2, 3}))
	// Output: [[1 2 3] [1 3 2] [2 1 3] [2 3 1] [3 1 2] [3 2 1]]
	fmt.Println(hanoi(3, "A", "C", "B")) // Output: 7

	/* ======================= 5. Stack và giới hạn ======================= */
	fmt.Println("==== 5. Stack và giới hạn ====")
	// Stack của goroutine bắt đầu nhỏ (vài KB) và tự tăng, giới hạn mặc định 1GB (64-bit).
	// Vượt quá => "fatal error: stack overflow" (KHÔNG recover được).
	fmt.Println(depth(100000)) // Output: 100000
	// GOTCHA: Go KHÔNG có tail-call optimization. Đệ quy sâu hàng triệu cấp nên viết lại bằng vòng lặp.
	// GOTCHA: luôn đảm bảo base case đạt được; quên base case => đệ quy vô hạn => crash.
}

type Node struct {
	Name     string
	Children []*Node
}

func (n *Node) Print(level int) {
	fmt.Println(strings.Repeat("  ", level) + n.Name)
	for _, c := range n.Children {
		c.Print(level + 1)
	}
}

func (n *Node) Count() int {
	total := 1
	for _, c := range n.Children {
		total += c.Count()
	}
	return total
}

func sumRec(xs []int) int {
	if len(xs) == 0 {
		return 0
	}
	return xs[0] + sumRec(xs[1:])
}

func isPalindrome(s string) bool {
	if len(s) < 2 {
		return true
	}
	return s[0] == s[len(s)-1] && isPalindrome(s[1:len(s)-1])
}

func fibIter(n int) int {
	a, b := 0, 1
	for range n {
		a, b = b, a+b
	}
	return a
}

// permutations sinh mọi hoán vị bằng backtracking.
func permutations(xs []int) [][]int {
	var res [][]int
	used := make([]bool, len(xs))
	cur := make([]int, 0, len(xs))
	var bt func()
	bt = func() {
		if len(cur) == len(xs) {
			res = append(res, append([]int(nil), cur...)) // GOTCHA: phải copy cur!
			return
		}
		for i, v := range xs {
			if used[i] {
				continue
			}
			used[i] = true
			cur = append(cur, v)
			bt()
			cur = cur[:len(cur)-1]
			used[i] = false
		}
	}
	bt()
	return res
}

// hanoi trả về số bước chuyển n đĩa từ from sang to qua via.
func hanoi(n int, from, to, via string) int {
	if n == 0 {
		return 0
	}
	return hanoi(n-1, from, via, to) + 1 + hanoi(n-1, via, to, from)
}

func depth(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + depth(n-1)
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết power(x, n int) int bằng đệ quy "chia để trị" (x^n = (x^(n/2))^2) — O(log n).
//   2. Viết hàm flatten(v any) []int cho dữ liệu lồng nhau []any{1, []any{2, 3}}.
//   3. In ra các bước di chuyển của bài toán tháp Hà Nội với n = 3.
