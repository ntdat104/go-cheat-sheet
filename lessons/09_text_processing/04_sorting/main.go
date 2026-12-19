// Bài 09.04 — Sắp xếp (slices.Sort và package sort)
// Nguồn: https://gobyexample.com/sorting (mở rộng thêm)
// Chạy:  go run ./lessons/09_text_processing/04_sorting
//
// Mục tiêu:
//   - Dùng slices.Sort / slices.IsSorted (generic, Go 1.21+) cho mọi kiểu cmp.Ordered.
//   - Biết các tiện ích đi kèm: BinarySearch, Reverse, Compact, Sorted(maps.Keys(m)).
//   - Đọc hiểu code cũ dùng package sort (sort.Ints, sort.Strings, sort.Interface).
//   - Tránh bẫy: sort tại chỗ (in-place), thứ tự byte của string, NaN.
package main

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
)

// ByLen cài sort.Interface (Len, Less, Swap) — cách "cổ điển" trước khi có generics.
type ByLen []string

func (a ByLen) Len() int           { return len(a) }
func (a ByLen) Less(i, j int) bool { return len(a[i]) < len(a[j]) }
func (a ByLen) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

// maxOf là hàm generic với ràng buộc cmp.Ordered — chính là ràng buộc mà slices.Sort dùng.
// cmp.Ordered gồm: các kiểu số nguyên, số thực, và string (kể cả kiểu tự định nghĩa có underlying như vậy).
func maxOf[T cmp.Ordered](xs ...T) T {
	m := xs[0]
	for _, x := range xs[1:] {
		if x > m {
			m = x
		}
	}
	return m
}

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. slices.Sort ====")
	// Các hàm sort của slices là generic, chạy với mọi kiểu "ordered" (cmp.Ordered).
	strs := []string{"c", "a", "b"}
	slices.Sort(strs)
	fmt.Println("Strings:", strs) // Output: Strings: [a b c]

	ints := []int{7, 2, 4}
	slices.Sort(ints)
	fmt.Println("Ints:   ", ints) // Output: Ints:    [2 4 7]

	// Kiểm tra slice đã được sắp xếp chưa.
	s := slices.IsSorted(ints)
	fmt.Println("Sorted: ", s) // Output: Sorted:  true

	fmt.Println(maxOf(3.5, 9.1, 2.0), maxOf("kiwi", "apple")) // Output: 9.1 kiwi

	/* ======================= 2. Sort là in-place ======================= */
	fmt.Println("\n==== 2. In-place ====")
	// GOTCHA: slices.Sort sửa trực tiếp slice gốc (và mảng nền phía sau nó).
	orig := []int{3, 1, 2}
	alias := orig // alias dùng chung mảng nền với orig
	slices.Sort(alias)
	fmt.Println(orig) // Output: [1 2 3]  ← orig cũng bị đổi!

	// TIP: muốn giữ nguyên bản gốc → Clone trước, hoặc dùng slices.Sorted(slices.Values(x)).
	data := []int{5, 3, 4}
	sorted := slices.Sorted(slices.Values(data)) // tạo slice mới
	fmt.Println(data, sorted)                    // Output: [5 3 4] [3 4 5]

	/* ======================= 3. Giảm dần & các tiện ích ======================= */
	fmt.Println("\n==== 3. Desc & helpers ====")
	nums := []int{4, 1, 3, 1, 5, 4}
	slices.Sort(nums)
	fmt.Println(nums) // Output: [1 1 3 4 4 5]

	// Tìm nhị phân (binary search) — O(log n), CHỈ đúng trên slice đã sắp xếp.
	i, found := slices.BinarySearch(nums, 4)
	fmt.Println(i, found) // Output: 3 true
	i, found = slices.BinarySearch(nums, 2)
	fmt.Println(i, found) // Output: 2 false  (2 là vị trí nên chèn vào để giữ thứ tự)
	nums = slices.Insert(nums, i, 2)
	fmt.Println(nums) // Output: [1 1 2 3 4 4 5]

	// Compact xoá các phần tử TRÙNG LIÊN TIẾP → sort + compact = loại trùng (dedupe).
	nums = slices.Compact(nums)
	fmt.Println(nums) // Output: [1 2 3 4 5]

	// Đảo ngược → giảm dần.
	slices.Reverse(nums)
	fmt.Println(nums) // Output: [5 4 3 2 1]

	fmt.Println(slices.Min(nums), slices.Max(nums)) // Output: 1 5

	/* ======================= 4. Sắp xếp key của map ======================= */
	fmt.Println("\n==== 4. Map keys ====")
	// Thứ tự duyệt map là NGẪU NHIÊN. Muốn ổn định → lấy key, sort, rồi duyệt.
	stock := map[string]int{"pear": 3, "apple": 5, "kiwi": 1}
	for _, k := range slices.Sorted(maps.Keys(stock)) { // Go 1.23 iterators
		fmt.Printf("%s=%d ", k, stock[k])
	}
	fmt.Println() // Output: apple=5 kiwi=1 pear=3

	/* ======================= 5. Thứ tự của string ======================= */
	fmt.Println("\n==== 5. String order ====")
	// GOTCHA: string so sánh theo BYTE (UTF-8) → chữ HOA đứng trước chữ thường,
	// và chữ có dấu (nhiều byte, giá trị lớn) đứng SAU 'z'.
	words := []string{"banana", "Apple", "cherry", "Ăn", "an", "Zebra"}
	slices.Sort(words)
	fmt.Println(words) // Output: [Apple Zebra an banana cherry Ăn]

	// Sắp xếp không phân biệt hoa thường: dùng SortFunc (xem bài 05).
	slices.SortFunc(words, func(a, b string) int {
		return strings.Compare(strings.ToLower(a), strings.ToLower(b))
	})
	fmt.Println(words) // Output: [an Apple banana cherry Zebra Ăn]
	// TIP: sắp xếp đúng thứ tự từ điển tiếng Việt (a < ă < â < b...) cần collation:
	//      golang.org/x/text/collate (ngoài stdlib).

	/* ======================= 6. Số thực và NaN ======================= */
	fmt.Println("\n==== 6. Floats & NaN ====")
	fl := []float64{2.5, math.NaN(), -1, math.Inf(1), 0}
	slices.Sort(fl)
	fmt.Println(fl) // Output: [NaN -1 0 2.5 +Inf]
	// slices.Sort đặt NaN lên đầu (theo cmp.Compare: NaN nhỏ hơn mọi số).
	// GOTCHA: NaN != NaN, nên tự viết so sánh bằng < có thể làm sort "lộn xộn". Dùng cmp.Compare.

	/* ======================= 7. Package sort (code cũ) ======================= */
	fmt.Println("\n==== 7. Legacy sort package ====")
	// Trước Go 1.21 người ta dùng package sort. Bạn sẽ gặp nhiều trong codebase cũ.
	a := []int{3, 1, 2}
	sort.Ints(a)
	fmt.Println(a, sort.IntsAreSorted(a)) // Output: [1 2 3] true

	b := []string{"go", "c", "rust"}
	sort.Strings(b)
	fmt.Println(b) // Output: [c go rust]

	// sort.Sort với một kiểu cài sort.Interface.
	c := ByLen{"banana", "kiwi", "fig"}
	sort.Sort(c)
	fmt.Println(c) // Output: [fig kiwi banana]

	// sort.Reverse bọc Interface để đảo chiều Less.
	sort.Sort(sort.Reverse(sort.IntSlice(a)))
	fmt.Println(a) // Output: [3 2 1]

	// sort.Search: tìm chỉ số nhỏ nhất i sao cho f(i) == true (f phải "đơn điệu").
	asc := []int{10, 20, 30, 40}
	idx := sort.Search(len(asc), func(i int) bool { return asc[i] >= 25 })
	fmt.Println(idx) // Output: 2
	// TIP: code mới nên dùng slices.Sort / slices.SortFunc — nhanh hơn (không qua interface)
	//      và an toàn kiểu (type-safe) hơn.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Lấy các từ duy nhất (unique) trong câu "go is fun and go is fast", in theo thứ tự tăng dần.
//   2. Dùng slices.BinarySearch để chèn số 0 và 100 vào nums mà vẫn giữ thứ tự.
//   3. Thử bỏ slices.Clone/Sorted ở mục 2 và quan sát data bị thay đổi.
