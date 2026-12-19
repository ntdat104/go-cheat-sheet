// Bài 01.05 — For (vòng lặp)
// Nguồn: https://gobyexample.com/for (mở rộng thêm)
// Chạy:  go run ./lessons/01_basics/05_for
//
// Mục tiêu:
//   - `for` là vòng lặp DUY NHẤT của Go: 3 thành phần, kiểu while, vô hạn, range.
//   - Dùng `range` trên số nguyên (Go 1.22+).
//   - break/continue có nhãn (label) để thoát vòng lặp lồng nhau.
//   - Hiểu thay đổi quan trọng của Go 1.22: biến vòng lặp được tạo mới mỗi lần lặp.
package main

import "fmt"

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	// Dạng cơ bản nhất: chỉ có điều kiện (giống `while` ở ngôn ngữ khác).
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i = i + 1
	}
	// Output: 1 / 2 / 3 (mỗi số một dòng)

	// Dạng cổ điển: khởi tạo; điều kiện; bước tăng.
	for j := 0; j < 3; j++ {
		fmt.Println(j)
	}
	// Output: 0 / 1 / 2

	// "Làm N lần" bằng range trên số nguyên (Go 1.22+).
	for i := range 3 {
		fmt.Println("range", i)
	}
	// Output: range 0 / range 1 / range 2

	// `for` không điều kiện lặp mãi cho tới khi `break` hoặc `return`.
	for {
		fmt.Println("loop") // Output: loop
		break
	}

	// `continue` nhảy sang lần lặp tiếp theo.
	for n := range 6 {
		if n%2 == 0 {
			continue
		}
		fmt.Println(n)
	}
	// Output: 1 / 3 / 5

	/* ======================= 2. Các biến thể khác ======================= */
	fmt.Println("==== 2. Các biến thể khác ====")
	// Nhiều biến trong vòng lặp (dùng multiple assignment ở phần post).
	for lo, hi := 0, 4; lo < hi; lo, hi = lo+1, hi-1 {
		fmt.Print(lo, "-", hi, " ")
	}
	fmt.Println() // Output: 0-4 1-3

	// Đếm ngược.
	for k := 3; k > 0; k-- {
		fmt.Print(k, " ")
	}
	fmt.Println("go!") // Output: 3 2 1 go!

	// range không cần biến khi chỉ muốn lặp N lần.
	count := 0
	for range 5 {
		count++
	}
	fmt.Println("count:", count) // Output: count: 5

	// range trên int nhận kiểu của toán hạng; nếu n <= 0 thì không lặp lần nào.
	var n8 int8 = 3
	for v := range n8 {
		fmt.Printf("%T ", v)
	}
	fmt.Println() // Output: int8 int8 int8
	for range -1 {
		fmt.Println("không bao giờ in")
	}

	/* ======================= 3. Labeled break / continue ======================= */
	fmt.Println("==== 3. Labeled break / continue ====")
	// `break` thường chỉ thoát vòng lặp trong cùng. Dùng nhãn để thoát vòng ngoài.
	grid := [][]int{{1, 2, 3}, {4, 42, 6}, {7, 8, 9}}
	found := false
search:
	for r, row := range grid {
		for c, v := range row {
			if v == 42 {
				fmt.Println("tìm thấy 42 tại", r, c) // Output: tìm thấy 42 tại 1 1
				found = true
				break search
			}
		}
	}
	fmt.Println("found:", found) // Output: found: true

	// continue có nhãn: bỏ qua phần còn lại của hàng hiện tại.
outer:
	for r := range 3 {
		for c := range 3 {
			if c > r {
				continue outer
			}
			fmt.Printf("%d%d ", r, c)
		}
	}
	fmt.Println() // Output: 00 10 11 20 21 22

	// GOTCHA: `break` bên trong `switch` hoặc `select` chỉ thoát switch/select, KHÔNG thoát for.
	// Cần label nếu muốn thoát vòng lặp.
	steps := 0
loop:
	for {
		steps++
		switch {
		case steps == 3:
			break loop // không có label thì đây là vòng lặp vô hạn!
		}
	}
	fmt.Println("steps:", steps) // Output: steps: 3

	/* ======================= 4. Biến vòng lặp per-iteration (Go 1.22) ======================= */
	fmt.Println("==== 4. Biến vòng lặp per-iteration (Go 1.22) ====")
	// Từ Go 1.22 (khi go.mod khai báo go >= 1.22), MỖI lần lặp có một biến i mới.
	// Trước 1.22, mọi closure dùng chung MỘT biến i => in ra 3 3 3. Bug kinh điển!
	var funcs []func() int
	for i := 0; i < 3; i++ {
		funcs = append(funcs, func() int { return i })
	}
	for _, f := range funcs {
		fmt.Print(f(), " ")
	}
	fmt.Println() // Output: 0 1 2

	// Tương tự với con trỏ tới biến vòng lặp.
	var ptrs []*int
	for i := range 3 {
		ptrs = append(ptrs, &i)
	}
	fmt.Println(*ptrs[0], *ptrs[1], *ptrs[2]) // Output: 0 1 2
	// TIP: Code cũ hay có dòng `i := i` để "copy" biến vòng lặp — với Go 1.22+ không còn cần nữa.

	// GOTCHA: Thay đổi biến vòng lặp bên trong thân vòng vẫn ảnh hưởng tới điều kiện
	// (vì Go copy giá trị cuối lần lặp sang biến của lần lặp sau).
	for i := 0; i < 5; i++ {
		fmt.Print(i, " ")
		i++ // nhảy cóc
	}
	fmt.Println() // Output: 0 2 4

	/* ======================= 5. Không có while/do-while ======================= */
	fmt.Println("==== 5. Không có while/do-while ====")
	// do-while: chạy thân ít nhất một lần, kiểm tra điều kiện ở cuối.
	x := 10
	for {
		fmt.Println("chạy với x =", x) // Output: chạy với x = 10
		x++
		if x > 5 {
			break
		}
	}
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. In bảng cửu chương 2..9 bằng 2 vòng `for range`.
//   2. Bỏ label ở ví dụ `loop:` (CHỈ thử với điều kiện thoát khác, cẩn thận vòng vô hạn!).
//   3. In các số nguyên tố < 50 bằng vòng lặp lồng nhau và `continue outer`.
