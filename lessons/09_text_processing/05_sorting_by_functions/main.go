// Bài 09.05 — Sắp xếp theo hàm so sánh (slices.SortFunc, cmp.Compare, cmp.Or)
// Nguồn: https://gobyexample.com/sorting-by-functions (mở rộng thêm)
// Chạy:  go run ./lessons/09_text_processing/05_sorting_by_functions
//
// Mục tiêu:
//   - Viết hàm so sánh (comparator) trả về số âm / 0 / dương với cmp.Compare.
//   - Sắp xếp struct theo một khoá, giảm dần, và NHIỀU khoá với cmp.Or (Go 1.22).
//   - Hiểu "stable sort" (giữ thứ tự gốc của phần tử bằng nhau) và khi nào cần SortStableFunc.
//   - Dùng các hàm *Func khác: BinarySearchFunc, MinFunc/MaxFunc, IndexFunc.
package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

type Employee struct {
	Name   string
	Dept   string
	Salary int
	Age    int
}

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. SortFunc cơ bản ====")
	fruits := []string{"peach", "banana", "kiwi"}

	// Hàm so sánh: trả về <0 nếu a đứng trước b, 0 nếu "bằng nhau", >0 nếu a đứng sau b.
	// cmp.Compare làm đúng việc đó cho mọi kiểu cmp.Ordered.
	lenCmp := func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	}
	slices.SortFunc(fruits, lenCmp)
	fmt.Println(fruits) // Output: [kiwi peach banana]

	type Person struct {
		name string
		age  int
	}
	people := []Person{
		{name: "Jax", age: 37},
		{name: "TJ", age: 25},
		{name: "Alex", age: 72},
	}
	slices.SortFunc(people, func(a, b Person) int {
		return cmp.Compare(a.age, b.age)
	})
	fmt.Println(people) // Output: [{TJ 25} {Jax 37} {Alex 72}]
	// TIP: nếu struct lớn, cân nhắc slice []*Person để Swap chỉ hoán đổi con trỏ — nhưng hãy benchmark!

	/* ======================= 2. Giảm dần ======================= */
	fmt.Println("\n==== 2. Descending ====")
	// Cách 1: đảo thứ tự đối số. Cách 2: đổi dấu kết quả.
	slices.SortFunc(people, func(a, b Person) int { return cmp.Compare(b.age, a.age) })
	fmt.Println(people) // Output: [{Alex 72} {Jax 37} {TJ 25}]
	// GOTCHA: đừng viết `return a.age - b.age` — có thể TRÀN SỐ (overflow) với số lớn/âm,
	// và với float thì không dùng được. cmp.Compare luôn an toàn.

	/* ======================= 3. Nhiều khoá với cmp.Or ======================= */
	fmt.Println("\n==== 3. Multi-key with cmp.Or ====")
	staff := []Employee{
		{"Lan", "Eng", 3000, 30},
		{"Minh", "Sales", 2000, 28},
		{"An", "Eng", 3000, 25},
		{"Bình", "Eng", 4000, 35},
		{"Chi", "Sales", 2500, 41},
	}
	// cmp.Or trả về đối số KHÁC 0 đầu tiên → hoàn hảo cho so sánh nhiều tầng:
	// theo Dept tăng dần, rồi Salary GIẢM dần, rồi Name tăng dần.
	slices.SortFunc(staff, func(a, b Employee) int {
		return cmp.Or(
			cmp.Compare(a.Dept, b.Dept),
			cmp.Compare(b.Salary, a.Salary), // b trước a → giảm dần
			cmp.Compare(a.Name, b.Name),
		)
	})
	for _, e := range staff {
		fmt.Printf("%-6s %-5s %d\n", e.Dept, e.Name, e.Salary)
	}
	// Output:
	// Eng    Bình  4000
	// Eng    An    3000
	// Eng    Lan   3000
	// Sales  Chi   2500
	// Sales  Minh  2000
	// GOTCHA: cmp.Or tính TẤT CẢ đối số (không "lười"), nên nếu một khoá rất tốn kém,
	// hãy viết if/return thủ công để thoát sớm.

	/* ======================= 4. Stable sort ======================= */
	fmt.Println("\n==== 4. Stable sort ====")
	// SortFunc KHÔNG đảm bảo giữ thứ tự gốc của các phần tử "bằng nhau".
	// SortStableFunc thì có — quan trọng khi sort nhiều lượt (ví dụ người dùng click cột trên UI).
	tasks := []struct {
		Name     string
		Priority int
	}{{"write", 2}, {"test", 1}, {"deploy", 2}, {"review", 1}, {"plan", 2}}
	slices.SortStableFunc(tasks, func(a, b struct {
		Name     string
		Priority int
	}) int {
		return cmp.Compare(a.Priority, b.Priority)
	})
	fmt.Println(tasks) // Output: [{test 1} {review 1} {write 2} {deploy 2} {plan 2}]
	// test vẫn trước review, write → deploy → plan đúng thứ tự ban đầu.

	/* ======================= 5. Comparator cho string ======================= */
	fmt.Println("\n==== 5. String comparators ====")
	names := []string{"bob", "Alice", "carol", "Dave"}
	// Không phân biệt hoa thường; tie-break bằng so sánh thường để kết quả xác định.
	slices.SortFunc(names, func(a, b string) int {
		return cmp.Or(
			strings.Compare(strings.ToLower(a), strings.ToLower(b)),
			strings.Compare(a, b),
		)
	})
	fmt.Println(names) // Output: [Alice bob carol Dave]

	// Sắp xếp theo độ dài rồi theo chữ cái.
	ws := []string{"ccc", "a", "bb", "aa", "b"}
	slices.SortFunc(ws, func(a, b string) int {
		return cmp.Or(cmp.Compare(len(a), len(b)), cmp.Compare(a, b))
	})
	fmt.Println(ws) // Output: [a b aa bb ccc]

	/* ======================= 6. Các hàm *Func khác ======================= */
	fmt.Println("\n==== 6. Other *Func helpers ====")
	byName := func(a, b Employee) int { return cmp.Compare(a.Name, b.Name) }
	slices.SortFunc(staff, byName)

	// BinarySearchFunc: target có thể khác kiểu phần tử (ở đây tìm theo string).
	idx, ok := slices.BinarySearchFunc(staff, "Chi", func(e Employee, name string) int {
		return cmp.Compare(e.Name, name)
	})
	fmt.Println(idx, ok, staff[idx].Dept) // Output: 2 true Sales

	oldest := slices.MaxFunc(staff, func(a, b Employee) int { return cmp.Compare(a.Age, b.Age) })
	fmt.Println("oldest:", oldest.Name) // Output: oldest: Chi

	fmt.Println(slices.IsSortedFunc(staff, byName)) // Output: true
	i := slices.IndexFunc(staff, func(e Employee) bool { return e.Salary > 3500 })
	fmt.Println(i, staff[i].Name) // Output: 1 Bình

	// TIP: comparator phải "nhất quán" (strict weak ordering): nếu a<b và b<c thì a<c.
	// Comparator ngẫu nhiên hoặc mâu thuẫn → kết quả sort sai mà không báo lỗi.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Sắp xếp staff theo Age giảm dần, nếu bằng thì theo Name tăng dần.
//   2. Đổi SortStableFunc ở mục 4 thành SortFunc và chạy vài lần với nhiều phần tử hơn — thứ tự có giữ không?
//   3. Viết comparator sắp xếp các phiên bản "1.10", "1.2", "1.9" đúng thứ tự số (không theo chữ).
