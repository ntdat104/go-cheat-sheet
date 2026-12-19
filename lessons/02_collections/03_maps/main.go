// Bài 02.03 — Maps (bảng băm)
// Nguồn: https://gobyexample.com/maps (mở rộng thêm)
// Chạy:  go run ./lessons/02_collections/03_maps
//
// Mục tiêu:
//   - Tạo, đọc, ghi, xóa phần tử map; dùng `len`, `delete`, `clear`.
//   - Dùng idiom comma-ok để phân biệt "không có key" và "value bằng zero value".
//   - Hiểu thứ tự duyệt map là NGẪU NHIÊN, và map KHÔNG an toàn khi dùng đồng thời.
//   - Sử dụng package `maps` (Go 1.21+) và kết hợp `slices.Sorted(maps.Keys(m))` (Go 1.23).
package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	// Tạo map rỗng bằng make(map[key-type]val-type).
	m := make(map[string]int)

	m["k1"] = 7
	m["k2"] = 13

	// fmt in map với key đã được SẮP XẾP (fmt làm việc này để output ổn định).
	fmt.Println("map:", m) // Output: map: map[k1:7 k2:13]

	v1 := m["k1"]
	fmt.Println("v1:", v1) // Output: v1: 7

	// Key không tồn tại -> trả về zero value của kiểu value.
	v3 := m["k3"]
	fmt.Println("v3:", v3) // Output: v3: 0

	fmt.Println("len:", len(m)) // Output: len: 2

	delete(m, "k2")
	fmt.Println("map:", m) // Output: map: map[k1:7]

	// clear (Go 1.21) xóa toàn bộ phần tử.
	clear(m)
	fmt.Println("map:", m) // Output: map: map[]

	// Giá trị trả về thứ hai cho biết key có tồn tại không.
	_, prs := m["k2"]
	fmt.Println("prs:", prs) // Output: prs: false

	// Khai báo và khởi tạo trên một dòng.
	n := map[string]int{"foo": 1, "bar": 2}
	fmt.Println("map:", n) // Output: map: map[bar:2 foo:1]

	n2 := map[string]int{"foo": 1, "bar": 2}
	if maps.Equal(n, n2) {
		fmt.Println("n == n2") // Output: n == n2
	}

	/* ======================= 2. Comma-ok idiom ======================= */
	fmt.Println("==== 2. Comma-ok idiom ====")
	stock := map[string]int{"táo": 0, "cam": 5}
	// GOTCHA: stock["táo"] và stock["xoài"] đều trả 0 — không phân biệt được!
	fmt.Println(stock["táo"], stock["xoài"]) // Output: 0 0
	if qty, ok := stock["táo"]; ok {
		fmt.Println("táo có trong kho, số lượng:", qty) // Output: táo có trong kho, số lượng: 0
	}
	if _, ok := stock["xoài"]; !ok {
		fmt.Println("không bán xoài") // Output: không bán xoài
	}

	// TIP: zero value hữu ích: đếm tần suất không cần kiểm tra tồn tại.
	counts := map[string]int{}
	for _, w := range strings.Fields("go is fun and go is fast") {
		counts[w]++
	}
	fmt.Println(counts) // Output: map[and:1 fast:1 fun:1 go:2 is:2]

	// TIP: map[string]bool hoặc map[string]struct{} làm "set".
	set := map[string]struct{}{}
	set["a"] = struct{}{}
	_, has := set["a"]
	fmt.Println(has, len(set)) // Output: true 1

	// Map với value là slice: append vào nil slice vẫn chạy được.
	groups := map[int][]string{}
	for _, w := range []string{"go", "rust", "c", "java", "zig"} {
		groups[len(w)] = append(groups[len(w)], w)
	}
	fmt.Println(groups) // Output: map[1:[c] 2:[go] 3:[zig] 4:[rust java]]

	/* ======================= 3. nil map ======================= */
	fmt.Println("==== 3. nil map ====")
	var nilMap map[string]int
	fmt.Println(nilMap == nil, len(nilMap), nilMap["x"]) // Output: true 0 0
	// Đọc, len, range, delete trên nil map đều OK. Nhưng GHI thì panic:
	// nilMap["x"] = 1 // panic: assignment to entry in nil map
	// GOTCHA: field map trong struct chưa khởi tạo là nil — nhớ make trước khi ghi.
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		nilMap["x"] = 1
	}()
	// Output: recovered: assignment to entry in nil map

	/* ======================= 4. Thứ tự duyệt ngẫu nhiên ======================= */
	fmt.Println("==== 4. Thứ tự duyệt ngẫu nhiên ====")
	ages := map[string]int{"An": 30, "Bình": 25, "Chi": 35, "Dũng": 28}
	for k, v := range ages {
		fmt.Print(k, "=", v, " ")
	}
	fmt.Println() // Output (ví dụ): Chi=35 Dũng=28 An=30 Bình=25
	// GOTCHA: Go CỐ Ý ngẫu nhiên hóa thứ tự duyệt. Đừng viết test/logic phụ thuộc thứ tự.
	// TIP: Cần thứ tự ổn định -> lấy key, sort, rồi duyệt.
	for _, k := range slices.Sorted(maps.Keys(ages)) { // Go 1.23: maps.Keys trả iterator
		fmt.Print(k, "=", ages[k], " ")
	}
	fmt.Println() // Output: An=30 Bình=25 Chi=35 Dũng=28

	/* ======================= 5. Map là reference-like ======================= */
	fmt.Println("==== 5. Map là reference-like ====")
	// Gán/truyền map chỉ copy "con trỏ" bên trong -> hai biến cùng trỏ một bảng.
	orig := map[string]int{"a": 1}
	alias := orig
	alias["b"] = 2
	fmt.Println(orig) // Output: map[a:1 b:2]
	// Muốn copy độc lập: maps.Clone (copy nông — shallow copy).
	cl := maps.Clone(orig)
	cl["c"] = 3
	fmt.Println(len(orig), len(cl)) // Output: 2 3

	// maps.Copy(dst, src): ghi đè/thêm tất cả cặp từ src vào dst.
	dst := map[string]int{"a": 100, "z": 26}
	maps.Copy(dst, orig)
	fmt.Println(dst) // Output: map[a:1 b:2 z:26]

	// maps.DeleteFunc: xóa theo điều kiện.
	maps.DeleteFunc(dst, func(k string, v int) bool { return v > 10 })
	fmt.Println(dst) // Output: map[a:1 b:2]

	// GOTCHA: value của map không addressable. Với map[string]Point, không thể m["a"].X = 1.
	type Point struct{ X, Y int }
	pts := map[string]Point{"a": {1, 2}}
	// pts["a"].X = 10 // LỖI: cannot assign to struct field pts["a"].X in map
	p := pts["a"]
	p.X = 10
	pts["a"] = p     // lấy ra, sửa, gán lại (hoặc dùng map[string]*Point)
	fmt.Println(pts) // Output: map[a:{10 2}]

	// Xóa phần tử trong khi đang range là AN TOÀN trong Go.
	for k := range dst {
		if k == "a" {
			delete(dst, k)
		}
	}
	fmt.Println(dst) // Output: map[b:2]

	/* ======================= 6. Key phải comparable ======================= */
	fmt.Println("==== 6. Key phải comparable ====")
	// Key có thể là: số, string, bool, pointer, channel, array, struct (nếu mọi field comparable).
	// KHÔNG thể là slice, map, func.
	type key struct{ x, y int }
	grid := map[key]string{{0, 0}: "gốc"}
	fmt.Println(grid[key{0, 0}]) // Output: gốc
	// GOTCHA: key float NaN != NaN, nên m[NaN] = 1 nhiều lần tạo nhiều entry không truy cập được.

	/* ======================= 7. Map không an toàn concurrent ======================= */
	fmt.Println("==== 7. Map không an toàn concurrent ====")
	// GOTCHA: nhiều goroutine cùng ghi (hoặc ghi + đọc) một map => runtime "fatal error:
	// concurrent map writes" (không recover được!). Phải dùng sync.Mutex hoặc sync.Map.
	var mu sync.Mutex
	safe := map[int]int{}
	var wg sync.WaitGroup
	for i := range 10 {
		wg.Go(func() { // Go 1.25: WaitGroup.Go
			mu.Lock()
			defer mu.Unlock()
			safe[i%3]++
		})
	}
	wg.Wait()
	fmt.Println(safe) // Output: map[0:4 1:3 2:3]
	// TIP: Chạy `go run -race` / `go test -race` để phát hiện data race sớm.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Đếm số lần xuất hiện của mỗi ký tự (rune) trong "hello thế giới".
//   2. Đảo map[string]int thành map[int][]string (nhóm theo giá trị).
//   3. Bỏ mu.Lock/Unlock ở mục 7 rồi chạy với `go run -race` để thấy cảnh báo.
