// Bài 02.01 — Arrays (mảng)
// Nguồn: https://gobyexample.com/arrays (mở rộng thêm)
// Chạy:  go run ./lessons/02_collections/01_arrays
//
// Mục tiêu:
//   - Hiểu array có độ dài CỐ ĐỊNH và độ dài là một phần của kiểu ([3]int khác [4]int).
//   - Khởi tạo array: literal, `...`, chỉ định index.
//   - Hiểu array là VALUE TYPE: gán/truyền vào hàm là copy toàn bộ.
//   - Biết khi nào nên dùng array (key của map, kích thước cố định) thay vì slice.
package main

import "fmt"

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	// Mảng a chứa đúng 5 int. Mặc định mọi phần tử là zero value (0).
	var a [5]int
	fmt.Println("emp:", a) // Output: emp: [0 0 0 0 0]

	// Gán và đọc theo index.
	a[4] = 100
	fmt.Println("set:", a)    // Output: set: [0 0 0 0 100]
	fmt.Println("get:", a[4]) // Output: get: 100

	// len trả về độ dài mảng.
	fmt.Println("len:", len(a)) // Output: len: 5

	// Khai báo và khởi tạo trên một dòng.
	b := [5]int{1, 2, 3, 4, 5}
	fmt.Println("dcl:", b) // Output: dcl: [1 2 3 4 5]

	// Để compiler tự đếm số phần tử với `...`.
	b = [...]int{1, 2, 3, 4, 5}
	fmt.Println("dcl:", b) // Output: dcl: [1 2 3 4 5]

	// Chỉ định index bằng `:`, các phần tử ở giữa là zero value.
	b = [...]int{100, 3: 400, 500}
	fmt.Println("idx:", b) // Output: idx: [100 0 0 400 500]

	// Mảng nhiều chiều = mảng của mảng.
	var twoD [2][3]int
	for i := range 2 {
		for j := range 3 {
			twoD[i][j] = i + j
		}
	}
	fmt.Println("2d: ", twoD) // Output: 2d:  [[0 1 2] [1 2 3]]

	twoD = [2][3]int{
		{1, 2, 3},
		{1, 2, 3},
	}
	fmt.Println("2d: ", twoD) // Output: 2d:  [[1 2 3] [1 2 3]]

	/* ======================= 2. Độ dài là một phần của kiểu ======================= */
	fmt.Println("==== 2. Độ dài là một phần của kiểu ====")
	var x [3]int
	var y [4]int
	fmt.Printf("%T %T\n", x, y) // Output: [3]int [4]int
	// x = y // LỖI: cannot use y (variable of type [4]int) as [3]int value
	// Độ dài phải là hằng số lúc compile:
	// n := 3; var z [n]int // LỖI: invalid array length n
	const n = 3
	var z [n]int
	fmt.Println(len(z)) // Output: 3

	/* ======================= 3. Array là value type ======================= */
	fmt.Println("==== 3. Array là value type ====")
	orig := [3]int{1, 2, 3}
	cp := orig // COPY toàn bộ 3 phần tử
	cp[0] = 99
	fmt.Println(orig, cp) // Output: [1 2 3] [99 2 3]

	// Truyền vào hàm cũng copy -> hàm sửa bản sao, bản gốc không đổi.
	modify(orig)
	fmt.Println(orig) // Output: [1 2 3]
	// Muốn sửa bản gốc: truyền con trỏ.
	modifyPtr(&orig)
	fmt.Println(orig) // Output: [-1 2 3]
	// GOTCHA: mảng lớn (vd [1 << 20]byte) truyền theo giá trị rất tốn bộ nhớ/thời gian.
	// TIP: Trong thực tế hầu như luôn dùng slice; array dùng cho dữ liệu kích thước cố định.

	/* ======================= 4. So sánh và dùng làm key ======================= */
	fmt.Println("==== 4. So sánh và dùng làm key ====")
	// Array so sánh được bằng == nếu kiểu phần tử so sánh được (slice thì KHÔNG).
	p1 := [2]int{1, 2}
	p2 := [2]int{1, 2}
	fmt.Println(p1 == p2) // Output: true

	// Vì comparable nên array làm được key của map — rất tiện cho tọa độ, cặp giá trị.
	visited := map[[2]int]bool{}
	visited[[2]int{0, 0}] = true
	visited[[2]int{1, 2}] = true
	fmt.Println(visited[[2]int{1, 2}], visited[[2]int{5, 5}]) // Output: true false

	/* ======================= 5. Duyệt mảng và chuyển sang slice ======================= */
	fmt.Println("==== 5. Duyệt mảng và chuyển sang slice ====")
	days := [...]string{"T2", "T3", "T4"}
	for i, d := range days {
		fmt.Print(i, ":", d, " ")
	}
	fmt.Println() // Output: 0:T2 1:T3 2:T4

	// GOTCHA: `range` trên array duyệt trên một BẢN SAO của array (được tính một lần lúc bắt đầu).
	arr := [3]int{1, 2, 3}
	for i, v := range arr {
		if i == 0 {
			arr[2] = 100 // sửa bản gốc
		}
		if i == 2 {
			fmt.Println("v =", v) // Output: v = 3  (vẫn là giá trị cũ!)
		}
	}

	// arr[:] tạo slice tham chiếu tới array (không copy).
	s := arr[:]
	s[0] = 7
	fmt.Println(arr, len(s), cap(s)) // Output: [7 2 100] 3 3

	// Go 1.20+: chuyển slice -> array (copy) nếu đủ độ dài, nếu không sẽ panic.
	back := [3]int(s)
	back[1] = 0
	fmt.Println(back, arr) // Output: [7 0 100] [7 2 100]
}

func modify(a [3]int) { a[0] = -1 }

func modifyPtr(a *[3]int) { a[0] = -1 } // Go tự dereference: a[0] tương đương (*a)[0]

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Tạo bàn cờ caro [3][3]rune, đặt vài ô 'X'/'O' rồi in từng hàng.
//   2. Thử `var big [1 << 20]int` rồi truyền vào hàm, đo thời gian bằng time.Since.
//   3. Thử `[4]int(s)` với s có 3 phần tử và đọc thông báo panic.
