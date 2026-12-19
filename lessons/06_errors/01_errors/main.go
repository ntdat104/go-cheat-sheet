// Bài 06.01 — Errors
// Nguồn: https://gobyexample.com/errors (mở rộng thêm)
// Chạy:  go run ./lessons/06_errors/01_errors
//
// Mục tiêu:
//   - Hiểu triết lý Go: lỗi là GIÁ TRỊ, trả về tường minh (không có exception).
//   - Tạo lỗi bằng errors.New / fmt.Errorf; quy ước error là giá trị trả về cuối.
//   - Dùng sentinel error (lỗi định danh sẵn) và errors.Is.
//   - Wrap lỗi bằng %w để thêm ngữ cảnh; errors.Unwrap; khác biệt %w vs %v.
package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strconv"
)

// Theo quy ước, error là giá trị trả về CUỐI CÙNG và có kiểu error — interface built-in:
//
//	type error interface { Error() string }
func f(arg int) (int, error) {
	if arg == 42 {
		// errors.New tạo một error đơn giản với thông điệp cho trước.
		return -1, errors.New("can't work with 42")
	}
	// nil ở vị trí error nghĩa là không có lỗi.
	return arg + 3, nil
}

// Sentinel error: biến lỗi khai báo sẵn ở cấp package để báo một tình huống cụ thể.
// Quy ước đặt tên: ErrXxx. Thông điệp viết thường, không dấu chấm cuối câu.
var ErrOutOfTea = fmt.Errorf("no more tea available")
var ErrPower = fmt.Errorf("can't boil water")

func makeTea(arg int) error {
	if arg == 2 {
		return ErrOutOfTea
	} else if arg == 4 {
		// Wrap lỗi để thêm ngữ cảnh: %w trong fmt.Errorf tạo chuỗi lỗi (A bọc B bọc C...)
		// mà errors.Is / errors.As có thể dò theo.
		return fmt.Errorf("making tea: %w", ErrPower)
	}
	return nil
}

// parsePort minh hoạ thêm ngữ cảnh nhiều tầng.
func parsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse port %q: %w", s, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port %d out of range", n)
	}
	return n, nil
}

func loadConfig(port string) error {
	if _, err := parsePort(port); err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	return nil
}

func main() {
	/* ======================= 1. Trả về error ======================= */
	fmt.Println("==== 1. Trả về error ====")
	for _, i := range []int{7, 42} {
		// Idiom: kiểm tra lỗi ngay trong câu lệnh if.
		if r, e := f(i); e != nil {
			fmt.Println("f failed:", e)
		} else {
			fmt.Println("f worked:", r)
		}
	}
	// Output:
	// f worked: 10
	// f failed: can't work with 42

	// TIP: idiom chuẩn là "xử lý lỗi trước, đường chính không thụt lề" (happy path bên trái):
	//   v, err := do()
	//   if err != nil { return err }
	//   use(v)
	// GOTCHA: khi err != nil, các giá trị trả về khác thường là zero value/vô nghĩa — đừng dùng.

	/* ======================= 2. Sentinel errors & errors.Is ======================= */
	fmt.Println("==== 2. Sentinel errors & errors.Is ====")
	for i := range 5 {
		if err := makeTea(i); err != nil {
			// errors.Is kiểm tra err (hoặc BẤT KỲ lỗi nào trong chuỗi wrap) có bằng target không.
			if errors.Is(err, ErrOutOfTea) {
				fmt.Println("We should buy new tea!")
			} else if errors.Is(err, ErrPower) {
				fmt.Println("Now it is dark.")
			} else {
				fmt.Printf("unknown error: %s\n", err)
			}
			continue
		}
		fmt.Println("Tea is ready!")
	}
	// Output:
	// Tea is ready!
	// Tea is ready!
	// We should buy new tea!
	// Tea is ready!
	// Now it is dark.

	// GOTCHA: so sánh bằng == chỉ đúng khi lỗi KHÔNG bị wrap.
	err := makeTea(4)
	fmt.Println(err == ErrPower, errors.Is(err, ErrPower)) // Output: false true

	// Sentinel errors nổi tiếng trong stdlib:
	_, err = os.Open("/khong/ton/tai")
	fmt.Println(errors.Is(err, fs.ErrNotExist)) // Output: true
	fmt.Println(errors.Is(io.EOF, io.EOF))      // Output: true

	/* ======================= 3. Wrap nhiều tầng ======================= */
	fmt.Println("==== 3. Wrap nhiều tầng ====")
	err = loadConfig("80a")
	fmt.Println(err)                               // Output: load config: parse port "80a": strconv.Atoi: parsing "80a": invalid syntax
	fmt.Println(errors.Is(err, strconv.ErrSyntax)) // Output: true

	// errors.Unwrap bóc 1 lớp.
	inner := errors.Unwrap(err)
	fmt.Println(inner) // Output: parse port "80a": strconv.Atoi: parsing "80a": invalid syntax

	err = loadConfig("70000")
	fmt.Println(err) // Output: load config: port 70000 out of range

	/* ======================= 4. %w vs %v ======================= */
	fmt.Printf("==== 4. %%w vs %%v ====\n")
	wrapped := fmt.Errorf("ctx: %w", ErrPower)
	flattened := fmt.Errorf("ctx: %v", ErrPower)
	fmt.Println(wrapped.Error() == flattened.Error()) // Output: true  (cùng thông điệp)
	fmt.Println(errors.Is(wrapped, ErrPower))         // Output: true
	fmt.Println(errors.Is(flattened, ErrPower))       // Output: false  (%v cắt đứt chuỗi lỗi)
	// TIP: dùng %w khi muốn caller kiểm tra được lỗi gốc; %v khi muốn ẨN chi tiết cài đặt
	// (lỗi gốc trở thành một phần API của bạn nếu wrap bằng %w).

	// fmt.Errorf hỗ trợ nhiều %w cùng lúc (Go 1.20+).
	multi := fmt.Errorf("both: %w, %w", ErrOutOfTea, ErrPower)
	fmt.Println(errors.Is(multi, ErrOutOfTea), errors.Is(multi, ErrPower)) // Output: true true

	// GOTCHA: thông điệp lỗi nên viết thường, không dấu chấm cuối, vì nó sẽ bị nối:
	// "load config: parse port: ..." — nếu viết hoa/chấm câu sẽ rất khó đọc.
	// GOTCHA: đừng bỏ qua lỗi bằng `_` trừ khi thật chắc chắn; nếu cố ý bỏ qua, comment lý do.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Thêm sentinel ErrNoCup cho makeTea(3) và xử lý nó trong vòng lặp.
//   2. Đổi %w trong makeTea thành %v — output section 2 thay đổi thế nào?
//   3. Viết hàm readAge(s string) (int, error) trả lỗi wrap strconv kèm tên field.
