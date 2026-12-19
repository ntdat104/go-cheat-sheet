// Bài 02.02 — Slices (lát cắt)
// Nguồn: https://gobyexample.com/slices (mở rộng thêm)
// Chạy:  go run ./lessons/02_collections/02_slices
//
// Mục tiêu:
//   - Hiểu slice là "cửa sổ" (pointer + len + cap) nhìn vào một backing array.
//   - Nắm cách append tăng cap, và bẫy aliasing khi nhiều slice chia sẻ backing array.
//   - Dùng copy, full slice expression s[a:b:c], phân biệt nil slice và empty slice.
//   - Sử dụng package `slices` (Go 1.21+): Equal, Contains, Index, Sort, Insert, Delete...
package main

import (
	"encoding/json"
	"fmt"
	"slices"
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	// Khác array, kiểu slice chỉ gồm kiểu phần tử. Slice chưa khởi tạo là nil, len 0.
	var s []string
	fmt.Println("uninit:", s, s == nil, len(s) == 0) // Output: uninit: [] true true

	// make([]T, len) tạo slice có len phần tử zero value; cap mặc định = len.
	s = make([]string, 3)
	fmt.Println("emp:", s, "len:", len(s), "cap:", cap(s)) // Output: emp: [  ] len: 3 cap: 3

	s[0] = "a"
	s[1] = "b"
	s[2] = "c"
	fmt.Println("set:", s)      // Output: set: [a b c]
	fmt.Println("get:", s[2])   // Output: get: c
	fmt.Println("len:", len(s)) // Output: len: 3

	// append trả về slice MỚI (có thể có backing array mới) -> luôn gán lại.
	s = append(s, "d")
	s = append(s, "e", "f")
	fmt.Println("apd:", s) // Output: apd: [a b c d e f]

	// copy(dst, src) sao chép min(len(dst), len(src)) phần tử.
	c := make([]string, len(s))
	copy(c, s)
	fmt.Println("cpy:", c) // Output: cpy: [a b c d e f]

	// Toán tử slice [low:high] — lấy từ low đến TRƯỚC high.
	l := s[2:5]
	fmt.Println("sl1:", l) // Output: sl1: [c d e]
	l = s[:5]
	fmt.Println("sl2:", l) // Output: sl2: [a b c d e]
	l = s[2:]
	fmt.Println("sl3:", l) // Output: sl3: [c d e f]

	t := []string{"g", "h", "i"}
	fmt.Println("dcl:", t) // Output: dcl: [g h i]

	// Package slices có nhiều hàm tiện ích.
	t2 := []string{"g", "h", "i"}
	if slices.Equal(t, t2) {
		fmt.Println("t == t2") // Output: t == t2
	}

	// Slice nhiều chiều: các slice con có thể có độ dài khác nhau (jagged).
	twoD := make([][]int, 3)
	for i := range 3 {
		innerLen := i + 1
		twoD[i] = make([]int, innerLen)
		for j := range innerLen {
			twoD[i][j] = i + j
		}
	}
	fmt.Println("2d: ", twoD) // Output: 2d:  [[0] [1 2] [2 3 4]]

	/* ======================= 2. len, cap và cấu trúc bên trong ======================= */
	fmt.Println("==== 2. len, cap và cấu trúc bên trong ====")
	// Slice header = {ptr tới phần tử đầu, len, cap}. cap = số phần tử từ ptr tới cuối backing array.
	arr := [6]int{0, 1, 2, 3, 4, 5}
	sub := arr[1:3]
	fmt.Println(sub, len(sub), cap(sub)) // Output: [1 2] 2 5
	// Có thể "mở rộng" slice tới cap (re-slice), nhìn thấy phần tử vốn bị ẩn.
	sub = sub[:4]
	fmt.Println(sub) // Output: [1 2 3 4]
	// sub[:6] // panic: slice bounds out of range [:6] with capacity 5

	/* ======================= 3. append tăng cap như thế nào ======================= */
	fmt.Println("==== 3. append tăng cap như thế nào ====")
	var grow []int
	prevCap := -1
	for i := range 2000 {
		grow = append(grow, i)
		if cap(grow) != prevCap {
			fmt.Print(cap(grow), " ")
			prevCap = cap(grow)
		}
	}
	fmt.Println()
	// Output (ví dụ, go1.26): 4 8 16 32 64 128 256 512 848 1280 1792 2560
	// (Chi tiết thuật toán tăng cap thay đổi theo phiên bản Go — đừng phụ thuộc vào con số cụ thể.)
	// Khi hết cap, append cấp phát mảng mới (~gấp đôi khi nhỏ, ~1.25x khi lớn) rồi copy sang.
	// TIP: biết trước số phần tử thì cấp phát trước: make([]T, 0, n) -> không re-allocate.
	pre := make([]int, 0, 100)
	for i := range 100 {
		pre = append(pre, i)
	}
	fmt.Println(len(pre), cap(pre)) // Output: 100 100

	// GOTCHA: make([]int, n) rồi append => n số 0 ở đầu!
	wrong := make([]int, 3)
	wrong = append(wrong, 1)
	fmt.Println(wrong) // Output: [0 0 0 1]

	/* ======================= 4. Aliasing: chia sẻ backing array ======================= */
	fmt.Println("==== 4. Aliasing: chia sẻ backing array ====")
	base := []int{1, 2, 3, 4, 5}
	view := base[1:3] // [2 3], cap 4
	view[0] = 20      // sửa qua view => base cũng đổi
	fmt.Println(base) // Output: [1 20 3 4 5]

	// GOTCHA nguy hiểm: append vào view khi còn cap sẽ GHI ĐÈ phần tử của base!
	view = append(view, 99)
	fmt.Println(base, view) // Output: [1 20 3 99 5] [20 3 99]

	// Khi vượt cap, append tạo backing array mới => từ đó hai slice "tách" nhau.
	view = append(view, 100, 101)
	view[0] = -1
	fmt.Println(base, view) // Output: [1 20 3 99 5] [-1 3 99 100 101]

	// GOTCHA: hàm nhận slice có thể sửa phần tử của caller, nhưng append trong hàm
	// thì caller KHÔNG thấy phần tử mới (len của caller không đổi).
	data := make([]int, 2, 10)
	addItem(data)
	fmt.Println(data, len(data)) // Output: [100 0] 2
	fmt.Println(data[:3])        // Output: [100 0 42]  (phần tử nằm trong backing array!)

	/* ======================= 5. Full slice expression s[a:b:c] ======================= */
	fmt.Println("==== 5. Full slice expression s[a:b:c] ====")
	// s[a:b:c] giới hạn cap = c - a. Append sau đó buộc phải cấp phát mới => không ghi đè gốc.
	base = []int{1, 2, 3, 4, 5}
	safe := base[1:3:3] // len 2, cap 2
	safe = append(safe, 99)
	fmt.Println(base, safe, cap(base[1:3:3])) // Output: [1 2 3 4 5] [2 3 99] 2
	// TIP: Khi trả về sub-slice cho code khác, dùng s[a:b:b] hoặc slices.Clip để tránh aliasing.

	/* ======================= 6. copy và clone ======================= */
	fmt.Println("==== 6. copy và clone ====")
	src := []int{1, 2, 3}
	dst := make([]int, 2)
	n := copy(dst, src) // chỉ copy được 2 phần tử
	fmt.Println(n, dst) // Output: 2 [1 2]
	// GOTCHA: copy vào slice có len 0 thì không copy gì (cần len, không phải cap).
	empty := make([]int, 0, 10)
	fmt.Println(copy(empty, src)) // Output: 0

	// Clone (copy độc lập): slices.Clone hoặc append([]T(nil), s...).
	cl := slices.Clone(src)
	cl[0] = 100
	fmt.Println(src, cl) // Output: [1 2 3] [100 2 3]

	/* ======================= 7. nil slice vs empty slice ======================= */
	fmt.Println("==== 7. nil slice vs empty slice ====")
	var nilS []int
	emptyS := []int{}
	fmt.Println(nilS == nil, emptyS == nil, len(nilS), len(emptyS)) // Output: true false 0 0
	// Cả hai đều append, range, len được bình thường. Khác biệt lộ ra khi encode JSON:
	j1, _ := json.Marshal(nilS)
	j2, _ := json.Marshal(emptyS)
	fmt.Println(string(j1), string(j2)) // Output: null []
	// TIP: Kiểm tra rỗng bằng len(s) == 0, KHÔNG dùng s == nil.
	// TIP: Ưu tiên `var s []T` (nil) khi khai báo; chỉ dùng []T{} khi cần JSON là [].

	/* ======================= 8. Package slices (Go 1.21+) ======================= */
	fmt.Println("==== 8. Package slices (Go 1.21+) ====")
	nums := []int{5, 2, 8, 1, 9}
	fmt.Println(slices.Contains(nums, 8), slices.Index(nums, 8)) // Output: true 2
	fmt.Println(slices.Max(nums), slices.Min(nums))              // Output: 9 1
	slices.Sort(nums)
	fmt.Println(nums) // Output: [1 2 5 8 9]
	idx, found := slices.BinarySearch(nums, 5)
	fmt.Println(idx, found) // Output: 2 true
	nums = slices.Insert(nums, 1, 100, 200)
	fmt.Println(nums)                // Output: [1 100 200 2 5 8 9]
	nums = slices.Delete(nums, 1, 3) // xóa [1:3)
	fmt.Println(nums)                // Output: [1 2 5 8 9]
	slices.Reverse(nums)
	fmt.Println(nums)                                       // Output: [9 8 5 2 1]
	fmt.Println(slices.Compact([]int{1, 1, 2, 2, 2, 3, 1})) // Output: [1 2 3 1]
	// Sắp xếp với hàm so sánh tùy chỉnh (cmp trả về âm/0/dương).
	words := []string{"banana", "kiwi", "apple"}
	slices.SortFunc(words, func(a, b string) int { return len(a) - len(b) })
	fmt.Println(words) // Output: [kiwi apple banana]

	/* ======================= 9. Xóa phần tử và lọc tại chỗ ======================= */
	fmt.Println("==== 9. Xóa phần tử và lọc tại chỗ ====")
	// Lọc tại chỗ (in-place filter) không cấp phát thêm: dùng lại backing array.
	vals := []int{1, 2, 3, 4, 5, 6}
	evens := vals[:0]
	for _, v := range vals {
		if v%2 == 0 {
			evens = append(evens, v)
		}
	}
	fmt.Println(evens) // Output: [2 4 6]
	// Hoặc dùng slices.DeleteFunc.
	odds := slices.DeleteFunc([]int{1, 2, 3, 4, 5}, func(v int) bool { return v%2 == 0 })
	fmt.Println(odds) // Output: [1 3 5]
	// GOTCHA: giữ một sub-slice nhỏ của slice rất lớn => cả backing array lớn không được GC.
	// Hãy slices.Clone phần cần giữ.
}

func addItem(s []int) {
	s[0] = 100        // sửa phần tử: caller thấy
	s = append(s, 42) // append: chỉ s cục bộ có len mới
	_ = s
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm removeAt(s []int, i int) []int giữ thứ tự, rồi so với slices.Delete.
//   2. Đổi base[1:3:3] thành base[1:3] ở mục 5 và quan sát base bị ghi đè.
//   3. In cap sau mỗi lần append khi bắt đầu từ make([]int, 0, 5).
