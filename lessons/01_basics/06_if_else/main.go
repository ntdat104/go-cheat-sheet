// Bài 01.06 — If/Else
// Nguồn: https://gobyexample.com/if-else (mở rộng thêm)
// Chạy:  go run ./lessons/01_basics/06_if_else
//
// Mục tiêu:
//   - Viết if/else, else if; hiểu rằng không cần ngoặc tròn nhưng BẮT BUỘC ngoặc nhọn.
//   - Dùng câu lệnh khởi tạo trong if (`if v, err := f(); err != nil`).
//   - Áp dụng idiom early return / guard clause để code "phẳng", dễ đọc.
package main

import (
	"errors"
	"fmt"
	"strconv"
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	if 7%2 == 0 {
		fmt.Println("7 is even")
	} else {
		fmt.Println("7 is odd") // Output: 7 is odd
	}

	// if không cần else.
	if 8%4 == 0 {
		fmt.Println("8 is divisible by 4") // Output: 8 is divisible by 4
	}

	// Toán tử logic && và ||.
	if 8%2 == 0 || 7%2 == 0 {
		fmt.Println("either 8 or 7 are even") // Output: either 8 or 7 are even
	}

	// Câu lệnh đứng trước điều kiện; biến khai báo ở đây dùng được trong MỌI nhánh.
	if num := 9; num < 0 {
		fmt.Println(num, "is negative")
	} else if num < 10 {
		fmt.Println(num, "has 1 digit") // Output: 9 has 1 digit
	} else {
		fmt.Println(num, "has multiple digits")
	}
	// fmt.Println(num) // LỖI: num chỉ tồn tại trong khối if/else.

	// Lưu ý: Go không cần ngoặc tròn quanh điều kiện, nhưng ngoặc nhọn là bắt buộc
	// (kể cả khi thân chỉ có 1 dòng). Go KHÔNG có toán tử 3 ngôi `a ? b : c`.

	/* ======================= 2. If với statement khởi tạo ======================= */
	fmt.Println("==== 2. If với statement khởi tạo ====")
	// Mẫu cực kỳ phổ biến: gọi hàm, kiểm tra lỗi, giới hạn scope của biến.
	if n, err := strconv.Atoi("123"); err != nil {
		fmt.Println("lỗi:", err)
	} else {
		fmt.Println("số:", n) // Output: số: 123
	}

	if _, err := strconv.Atoi("12a"); err != nil {
		fmt.Println("lỗi:", err) // Output: lỗi: strconv.Atoi: parsing "12a": invalid syntax
	}

	// Comma-ok với map cũng hay dùng trong if.
	prices := map[string]int{"phở": 50000}
	if p, ok := prices["phở"]; ok {
		fmt.Println("giá phở:", p) // Output: giá phở: 50000
	}

	/* ======================= 3. Early return (guard clause) ======================= */
	fmt.Println("==== 3. Early return (guard clause) ====")
	// TIP: Xử lý trường hợp lỗi/ngoại lệ trước và return sớm, để "happy path"
	// nằm thẳng hàng bên trái, không lồng sâu. Đây là phong cách chuẩn trong Go.
	fmt.Println(classifyNested(-5), classifyNested(0), classifyNested(42)) // Output: âm không dương
	fmt.Println(classify(-5), classify(0), classify(42))                   // Output: âm không dương

	for _, in := range []string{"25", "-1", "abc", "200"} {
		age, err := parseAge(in)
		if err != nil {
			fmt.Println("  ✗", in, "=>", err)
			continue
		}
		fmt.Println("  ✓", in, "=>", age)
	}
	// Output:
	//   ✓ 25 => 25
	//   ✗ -1 => tuổi không được âm
	//   ✗ abc => không phải số: strconv.Atoi: parsing "abc": invalid syntax
	//   ✗ 200 => tuổi quá lớn

	/* ======================= 4. Gotchas ======================= */
	fmt.Println("==== 4. Gotchas ====")
	// GOTCHA: điều kiện PHẢI là bool. `if x {}` với x int là lỗi biên dịch.
	// GOTCHA: `else` phải nằm cùng dòng với `}` đóng của if:
	//     }
	//     else {   // LỖI cú pháp do Go tự chèn `;` sau `}`
	// GOTCHA: else sau return là thừa; golint/revive sẽ gợi ý bỏ (indent-error-flow).
	x := 15
	// Thay vì toán tử 3 ngôi, dùng if gán giá trị:
	label := "nhỏ"
	if x > 10 {
		label = "lớn"
	}
	fmt.Println(label) // Output: lớn
	// TIP: Với Go 1.21+, các trường hợp đơn giản như chặn biên có thể dùng min/max builtin.
	fmt.Println(min(x, 10), max(x, 10)) // Output: 10 15
}

// classifyNested: lồng if-else, khó đọc khi logic dài.
func classifyNested(n int) string {
	var res string
	if n >= 0 {
		if n == 0 {
			res = "không"
		} else {
			res = "dương"
		}
	} else {
		res = "âm"
	}
	return res
}

// classify: phiên bản early return — phẳng, rõ ràng.
func classify(n int) string {
	if n < 0 {
		return "âm"
	}
	if n == 0 {
		return "không"
	}
	return "dương"
}

var errNegative = errors.New("tuổi không được âm")

// parseAge minh họa chuỗi guard clause: mỗi lỗi return ngay.
func parseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("không phải số: %w", err)
	}
	if n < 0 {
		return 0, errNegative
	}
	if n > 150 {
		return 0, errors.New("tuổi quá lớn")
	}
	return n, nil
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm grade(score int) string trả về A/B/C/D/F bằng early return.
//   2. Viết lại parseAge thành phiên bản lồng if-else và so sánh độ dễ đọc.
//   3. Thử bỏ ngoặc nhọn của một if 1 dòng và xem compiler nói gì.
