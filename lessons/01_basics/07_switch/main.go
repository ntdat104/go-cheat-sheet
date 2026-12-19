// Bài 01.07 — Switch
// Nguồn: https://gobyexample.com/switch (mở rộng thêm)
// Chạy:  go run ./lessons/01_basics/07_switch
//
// Mục tiêu:
//   - Dùng switch với giá trị, nhiều giá trị trong một case, default.
//   - Dùng switch không điều kiện thay cho chuỗi if/else if dài.
//   - Hiểu Go KHÔNG tự "rơi" xuống case sau; muốn vậy phải dùng `fallthrough`.
//   - Làm quen type switch để xác định kiểu động của interface.
package main

import (
	"fmt"
	"time"
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. Ví dụ gốc gobyexample ====")
	i := 2
	fmt.Print("Write ", i, " as ")
	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	}
	// Output: Write 2 as two

	// Nhiều giá trị trong cùng case (ngăn bởi dấu phẩy), kèm default.
	switch time.Now().Weekday() {
	case time.Saturday, time.Sunday:
		fmt.Println("It's the weekend")
	default:
		fmt.Println("It's a weekday")
	}
	// Output (ví dụ): It's a weekday

	// switch không có biểu thức = if/else gọn hơn; case có thể là biểu thức không hằng.
	t := time.Now()
	switch {
	case t.Hour() < 12:
		fmt.Println("It's before noon")
	default:
		fmt.Println("It's after noon")
	}
	// Output (ví dụ): It's after noon

	// Type switch so sánh KIỂU thay vì giá trị. Trong mỗi case, t mang kiểu của case đó.
	whatAmI := func(i interface{}) {
		switch t := i.(type) {
		case bool:
			fmt.Println("I'm a bool")
		case int:
			fmt.Println("I'm an int")
		default:
			fmt.Printf("Don't know type %T\n", t)
		}
	}
	whatAmI(true)  // Output: I'm a bool
	whatAmI(1)     // Output: I'm an int
	whatAmI("hey") // Output: Don't know type string

	/* ======================= 2. Không fallthrough mặc định ======================= */
	fmt.Println("==== 2. Không fallthrough mặc định ====")
	// Khác C/Java: mỗi case tự `break` ở cuối. Không cần (và hiếm khi viết) `break`.
	switch 1 {
	case 1:
		fmt.Println("case 1") // Output: case 1
	case 2:
		fmt.Println("case 2 (không chạy)")
	}

	// `fallthrough` buộc chạy thân case kế tiếp, KHÔNG kiểm tra điều kiện của case đó.
	switch n := 5; {
	case n > 3:
		fmt.Println("n > 3") // Output: n > 3
		fallthrough
	case n > 100:
		fmt.Println("n > 100 ?? (chạy vì fallthrough)") // Output: n > 100 ?? (chạy vì fallthrough)
	default:
		fmt.Println("default (không chạy)")
	}
	// GOTCHA: fallthrough không dùng được trong type switch và không được là case cuối.
	// TIP: Hầu như luôn có cách viết rõ ràng hơn fallthrough (gộp case bằng dấu phẩy).

	/* ======================= 3. Switch không điều kiện ======================= */
	fmt.Println("==== 3. Switch không điều kiện ====")
	for _, score := range []int{95, 72, 40} {
		fmt.Print(score, "=", grade(score), " ")
	}
	fmt.Println() // Output: 95=A 72=C 40=F

	// switch với câu lệnh khởi tạo, giống if.
	switch c := 'é'; {
	case c < 128:
		fmt.Println("ASCII")
	default:
		fmt.Println("non-ASCII") // Output: non-ASCII
	}

	// Case được đánh giá từ trên xuống, dừng ở case khớp đầu tiên.
	// Do đó case "hẹp" phải đặt trước case "rộng".
	fmt.Println(fizzbuzz(15), fizzbuzz(9), fizzbuzz(10), fizzbuzz(7)) // Output: FizzBuzz Fizz Buzz 7

	/* ======================= 4. Type switch (giới thiệu) ======================= */
	fmt.Println("==== 4. Type switch (giới thiệu) ====")
	// Sẽ học kỹ ở chặng interfaces. Ở đây chỉ cần nhớ cú pháp `switch v := x.(type)`.
	for _, v := range []any{42, 3.14, "go", []int{1, 2}, nil, true} {
		fmt.Println(describe(v))
	}
	// Output:
	// int 42 (gấp đôi: 84)
	// float64 3.14
	// string "go" dài 2
	// slice int có 2 phần tử
	// nil
	// kiểu khác: bool

	/* ======================= 5. Gotchas ======================= */
	fmt.Println("==== 5. Gotchas ====")
	// GOTCHA: `break` trong switch chỉ thoát switch (xem bài 01.05 về label).
	// GOTCHA: case trùng giá trị hằng là lỗi biên dịch: duplicate case 1 in expression switch.
	// GOTCHA: switch so sánh bằng ==, nên giá trị phải "comparable" (slice/map/func thì không).
	fmt.Println("xem comment trong code")
}

// grade dùng switch không điều kiện: dễ đọc hơn if/else if.
func grade(score int) string {
	switch {
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 50:
		return "D"
	default:
		return "F"
	}
}

func fizzbuzz(n int) string {
	switch {
	case n%15 == 0:
		return "FizzBuzz"
	case n%3 == 0:
		return "Fizz"
	case n%5 == 0:
		return "Buzz"
	default:
		return fmt.Sprint(n)
	}
}

// describe: trong mỗi case, v có kiểu cụ thể nên gọi được phép toán của kiểu đó.
func describe(x any) string {
	switch v := x.(type) {
	case int:
		return fmt.Sprintf("int %d (gấp đôi: %d)", v, v*2)
	case float64:
		return fmt.Sprintf("float64 %v", v)
	case string:
		return fmt.Sprintf("string %q dài %d", v, len(v))
	case []int:
		return fmt.Sprintf("slice int có %d phần tử", len(v))
	case nil:
		return "nil"
	default:
		return fmt.Sprintf("kiểu khác: %T", v)
	}
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm daysInMonth(m int) int dùng case gộp `case 1, 3, 5, 7, 8, 10, 12:`.
//   2. Đảo thứ tự case trong fizzbuzz (đặt n%3 lên đầu) và quan sát kết quả sai.
//   3. Thêm case `case int, int64:` vào describe và xem v có kiểu gì trong case đó (gợi ý: any).
