// Bài 10.05 — Phân tích số từ chuỗi (strconv)
// Nguồn: https://gobyexample.com/number-parsing (mở rộng thêm)
// Chạy:  go run ./lessons/10_stdlib_utilities/05_number_parsing
//
// Mục tiêu:
//   - Dùng ParseFloat, ParseInt, ParseUint, Atoi, ParseBool; hiểu tham số base và bitSize.
//   - Xử lý lỗi bằng *strconv.NumError (ErrSyntax vs ErrRange).
//   - Chiều ngược lại: Itoa, FormatInt, FormatFloat, Quote, Append*.
//   - Biết các bẫy: base 0 và tiền tố 0x/0o/0b, dấu "_", khoảng trắng, số thập phân kiểu Việt Nam.
package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func main() {
	/* ======================= 1. Ví dụ gốc gobyexample ======================= */
	fmt.Println("==== 1. gobyexample ====")
	// ParseFloat: 64 = số bit chính xác (float64). Dùng 32 nếu muốn giá trị vừa float32.
	f, _ := strconv.ParseFloat("1.234", 64)
	fmt.Println(f) // Output: 1.234

	// ParseInt(s, base, bitSize): base 0 = tự suy ra từ tiền tố; 64 = phải vừa int64.
	i, _ := strconv.ParseInt("123", 0, 64)
	fmt.Println(i) // Output: 123

	// base 0 nhận diện số hex "0x...".
	d, _ := strconv.ParseInt("0x1c8", 0, 64)
	fmt.Println(d) // Output: 456

	u, _ := strconv.ParseUint("789", 0, 64)
	fmt.Println(u) // Output: 789

	// Atoi = ParseInt(s, 10, 0) rồi chuyển sang int — tiện cho trường hợp phổ biến nhất.
	k, _ := strconv.Atoi("135")
	fmt.Println(k) // Output: 135

	_, e := strconv.Atoi("wat")
	fmt.Println(e) // Output: strconv.Atoi: parsing "wat": invalid syntax

	/* ======================= 2. base và bitSize ======================= */
	fmt.Println("\n==== 2. base & bitSize ====")
	for _, s := range []string{"0x1F", "0o17", "017", "0b101", "1_000_000"} {
		v, err := strconv.ParseInt(s, 0, 64)
		fmt.Printf("%-10s → %d %v\n", s, v, err)
	}
	// Output:
	// 0x1F       → 31 <nil>
	// 0o17       → 15 <nil>
	// 017        → 15 <nil>       ← base 0: số 0 đứng đầu = bát phân (octal)!
	// 0b101      → 5 <nil>
	// 1_000_000  → 1000000 <nil>  ← "_" chỉ được phép khi base = 0
	// GOTCHA: người dùng nhập "010" (mã vùng, mã nhân viên) với base 0 sẽ ra 8. Dùng base 10.
	v10, _ := strconv.ParseInt("010", 10, 64)
	fmt.Println(v10) // Output: 10

	// Base tuỳ ý 2..36.
	bin, _ := strconv.ParseInt("1111", 2, 64)
	hx, _ := strconv.ParseUint("ff", 16, 8)
	b36, _ := strconv.ParseInt("zz", 36, 64)
	fmt.Println(bin, hx, b36) // Output: 15 255 1295

	// bitSize giới hạn khoảng giá trị; kết quả VẪN có kiểu int64/uint64 — phải tự ép kiểu.
	v8, err := strconv.ParseInt("200", 10, 8)
	fmt.Println(v8, err) // Output: 127 strconv.ParseInt: parsing "200": value out of range
	small, _ := strconv.ParseInt("100", 10, 8)
	var i8 int8 = int8(small) // an toàn vì đã kiểm tra bằng bitSize 8
	fmt.Println(i8)           // Output: 100

	/* ======================= 3. Xử lý lỗi chi tiết ======================= */
	fmt.Println("\n==== 3. Errors ====")
	for _, s := range []string{"42", " 42", "4.2", "", "99999999999999999999", "-5"} {
		_, err := strconv.ParseUint(s, 10, 64)
		var numErr *strconv.NumError
		switch {
		case err == nil:
			fmt.Printf("%q ok\n", s)
		case errors.Is(err, strconv.ErrRange):
			fmt.Printf("%q tràn số\n", s)
		case errors.As(err, &numErr):
			fmt.Printf("%q lỗi cú pháp (Func=%s)\n", s, numErr.Func)
		}
	}
	// Output:
	// "42" ok
	// " 42" lỗi cú pháp (Func=ParseUint)
	// "4.2" lỗi cú pháp (Func=ParseUint)
	// "" lỗi cú pháp (Func=ParseUint)
	// "99999999999999999999" tràn số
	// "-5" lỗi cú pháp (Func=ParseUint)
	// GOTCHA: strconv KHÔNG tự bỏ khoảng trắng → strings.TrimSpace input từ người dùng/file trước.
	n, _ := strconv.Atoi(strings.TrimSpace("  42\n"))
	fmt.Println(n) // Output: 42

	/* ======================= 4. Float và bool ======================= */
	fmt.Println("\n==== 4. Floats & bools ====")
	for _, s := range []string{"3.14", "1e3", "-0.5", "inf", "NaN", "0x1p-2", "1,5"} {
		v, err := strconv.ParseFloat(s, 64)
		fmt.Printf("%-7s → %v %v\n", s, v, err)
	}
	// Output:
	// 3.14    → 3.14 <nil>
	// 1e3     → 1000 <nil>
	// -0.5    → -0.5 <nil>
	// inf     → +Inf <nil>
	// NaN     → NaN <nil>
	// 0x1p-2  → 0.25 <nil>
	// 1,5     → 0 strconv.ParseFloat: parsing "1,5": invalid syntax
	// GOTCHA: kiểu Việt Nam "1.234.567,89" phải tự chuẩn hoá: bỏ "." rồi đổi "," → ".".
	vn := strings.NewReplacer(".", "", ",", ".").Replace("1.234.567,89")
	money, _ := strconv.ParseFloat(vn, 64)
	fmt.Println(money) // Output: 1.23456789e+06

	for _, s := range []string{"true", "1", "T", "FALSE", "yes"} {
		b, err := strconv.ParseBool(s)
		fmt.Print(s, "=", b, " ", err != nil, "; ")
	}
	fmt.Println() // Output: true=true false; 1=true false; T=true false; FALSE=false false; yes=false true;

	/* ======================= 5. Chiều ngược lại: số → chuỗi ======================= */
	fmt.Println("\n==== 5. Formatting numbers ====")
	fmt.Println(strconv.Itoa(-42) + "!")                               // Output: -42!
	fmt.Println(strconv.FormatInt(255, 2), strconv.FormatInt(255, 16)) // Output: 11111111 ff
	// FormatFloat(f, fmt, prec, bitSize): 'f' thập phân, 'e' khoa học, 'g' tự chọn; prec -1 = ngắn nhất mà vẫn chính xác.
	fmt.Println(strconv.FormatFloat(1.0/3, 'f', 2, 64))                    // Output: 0.33
	fmt.Println(strconv.FormatFloat(1.0/3, 'f', -1, 64))                   // Output: 0.3333333333333333
	fmt.Println(strconv.FormatFloat(1234.5, 'e', 3, 64))                   // Output: 1.234e+03
	fmt.Println(strconv.Quote("xin chào\n"), strconv.QuoteToASCII("chào")) // Output: "xin chào\n" "chào"
	uq, _ := strconv.Unquote(`"a\tb"`)
	fmt.Printf("%q\n", uq) // Output: "a\tb"

	// Append*: ghi thẳng vào []byte có sẵn → không cấp phát string tạm (hữu ích cho code nóng).
	buf := []byte("id=")
	buf = strconv.AppendInt(buf, 1001, 10)
	buf = append(buf, ',')
	buf = strconv.AppendBool(buf, true)
	fmt.Println(string(buf)) // Output: id=1001,true

	// GOTCHA: string(65) KHÔNG phải "65" mà là "A" (go vet cảnh báo). Dùng strconv.Itoa.
	r := rune(65)
	fmt.Println(string(r), strconv.Itoa(65)) // Output: A 65
	// TIP: strconv nhanh hơn fmt.Sprintf("%d") / fmt.Sscan nhiều lần — ưu tiên trong code hiệu năng.
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết hàm parse "1,5k", "2.3M", "700" thành số nguyên (k = 1000, M = 1.000.000).
//   2. Parse chuỗi "#FF8800" thành 3 giá trị R, G, B (gợi ý: ParseUint với base 16, bitSize 8).
//   3. Thử ParseInt("-9223372036854775809", 10, 64) — lỗi gì? Giá trị trả về là gì?
