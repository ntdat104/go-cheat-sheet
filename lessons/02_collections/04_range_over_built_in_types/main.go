// Bài 02.04 — Range over built-in types
// Nguồn: https://gobyexample.com/range-over-built-in-types (mở rộng thêm)
// Chạy:  go run ./lessons/02_collections/04_range_over_built_in_types
//
// Mục tiêu:
//   - Dùng `range` với slice, array, map, string, channel, số nguyên.
//   - Hiểu giá trị range trả về là BẢN SAO phần tử (copy), không phải tham chiếu.
//   - Biết các bẫy: sửa phần tử qua biến v, append trong khi range, range string theo byte.
package main

import "fmt"

type item struct {
	name  string
	price int
}

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	// range trên slice để tính tổng. Array cũng tương tự.
	nums := []int{2, 3, 4}
	sum := 0
	for _, num := range nums {
		sum += num
	}
	fmt.Println("sum:", sum) // Output: sum: 9

	// range trả về cả index và value.
	for i, num := range nums {
		if num == 3 {
			fmt.Println("index:", i) // Output: index: 1
		}
	}

	// range trên map trả về key/value (thứ tự ngẫu nhiên).
	kvs := map[string]string{"a": "apple", "b": "banana"}
	for k, v := range kvs {
		fmt.Printf("%s -> %s\n", k, v)
	}
	// Output (ví dụ):
	// a -> apple
	// b -> banana

	// Chỉ lấy key.
	for k := range kvs {
		fmt.Println("key:", k)
	}
	// Output (ví dụ): key: a / key: b

	// range trên string duyệt theo rune (Unicode code point):
	// giá trị đầu là byte index bắt đầu, giá trị sau là rune.
	for i, c := range "go" {
		fmt.Println(i, c)
	}
	// Output:
	// 0 103
	// 1 111

	/* ======================= 2. Các dạng range ======================= */
	fmt.Println("==== 2. Các dạng range ====")
	// Chỉ cần index.
	for i := range nums {
		fmt.Print(i, " ")
	}
	fmt.Println() // Output: 0 1 2

	// Không cần biến nào.
	n := 0
	for range nums {
		n++
	}
	fmt.Println(n) // Output: 3

	// range trên số nguyên (Go 1.22).
	for i := range 3 {
		fmt.Print(i, " ")
	}
	fmt.Println() // Output: 0 1 2

	// range trên con trỏ tới array cũng được.
	arr := [3]string{"x", "y", "z"}
	for i, v := range &arr {
		fmt.Print(i, v, " ")
	}
	fmt.Println() // Output: 0x 1y 2z

	// range trên channel: nhận cho tới khi channel bị close (chi tiết ở chặng concurrency).
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)
	for v := range ch {
		fmt.Print(v, " ")
	}
	fmt.Println() // Output: 1 2 3

	// range trên nil slice / nil map: không lặp lần nào, không panic.
	var nilS []int
	var nilM map[string]int
	for range nilS {
		fmt.Println("không chạy")
	}
	for range nilM {
		fmt.Println("không chạy")
	}
	fmt.Println("nil OK") // Output: nil OK

	/* ======================= 3. Value là bản sao ======================= */
	fmt.Println("==== 3. Value là bản sao ====")
	items := []item{{"phở", 50}, {"bún", 40}}
	// GOTCHA: v là bản copy của phần tử; sửa v không sửa slice.
	for _, v := range items {
		v.price *= 2
	}
	fmt.Println(items) // Output: [{phở 50} {bún 40}]
	// Cách đúng: sửa qua index.
	for i := range items {
		items[i].price *= 2
	}
	fmt.Println(items) // Output: [{phở 100} {bún 80}]
	// TIP: struct lớn thì range theo index còn tránh được chi phí copy.

	/* ======================= 4. Biểu thức range tính 1 lần ======================= */
	fmt.Println("==== 4. Biểu thức range tính 1 lần ====")
	// Độ dài slice được "chốt" khi bắt đầu range => append trong vòng lặp không làm lặp vô hạn.
	s := []int{1, 2, 3}
	for _, v := range s {
		s = append(s, v*10)
	}
	fmt.Println(s) // Output: [1 2 3 10 20 30]

	// Map: thêm key trong khi range có thể được duyệt tới hoặc không (không xác định).
	// Xóa key chưa duyệt tới thì chắc chắn nó sẽ không được duyệt.

	/* ======================= 5. range string: rune vs byte ======================= */
	fmt.Println("==== 5. range string: rune vs byte ====")
	word := "Hà Nội"
	for i, r := range word {
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println() // Output: 0:H 1:à 3:  4:N 5:ộ 8:i
	// GOTCHA: index nhảy cóc (1 -> 3) vì 'à' chiếm 2 byte, 'ộ' chiếm 3 byte trong UTF-8.
	// Duyệt theo byte thì dùng vòng for cổ điển:
	fmt.Println(len(word), word[1]) // Output: 9 195

	/* ======================= 6. Gom nhóm bằng range ======================= */
	fmt.Println("==== 6. Gom nhóm bằng range ====")
	scores := map[string]int{"An": 8, "Bình": 5, "Chi": 9, "Dũng": 4}
	passed := 0
	for _, sc := range scores {
		if sc >= 5 {
			passed++
		}
	}
	fmt.Println("đậu:", passed) // Output: đậu: 3
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Dùng range để tìm giá lớn nhất trong items và tên món tương ứng.
//   2. Duyệt "Việt Nam" và đếm số ký tự không phải ASCII (r > 127).
//   3. Thử bỏ close(ch) ở mục 2 và xem chương trình bị gì (deadlock!).
