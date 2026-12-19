// Bài 01.08 — Type conversion (chuyển kiểu)
// Nguồn: bổ sung
// Chạy:  go run ./lessons/01_basics/08_type_conversion
//
// Mục tiêu:
//   - Go KHÔNG tự chuyển kiểu ngầm định; phải viết T(v) tường minh.
//   - Hiểu hậu quả: overflow/wrap-around, float -> int bị cắt (truncation).
//   - Tránh bẫy string(int) và biết dùng strconv để chuyển số <-> chuỗi.
package main

import (
	"fmt"
	"math"
	"strconv"
)

func main() {
	/* ======================= 1. Chuyển kiểu tường minh ======================= */
	fmt.Println("==== 1. Chuyển kiểu tường minh ====")
	var i int = 42
	var f float64 = float64(i)
	var u uint = uint(f)
	fmt.Println(i, f, u) // Output: 42 42 42

	// GOTCHA: Không thể cộng int với float64, hay int32 với int64, dù "trông giống nhau".
	var a int32 = 10
	var b int64 = 20
	// fmt.Println(a + b) // LỖI: mismatched types int32 and int64
	fmt.Println(int64(a) + b) // Output: 30

	// Kiểu do người dùng định nghĩa cũng cần chuyển tường minh.
	type Celsius float64
	type Fahrenheit float64
	c := Celsius(100)
	fh := Fahrenheit(c*9/5 + 32)
	fmt.Println(fh) // Output: 212

	/* ======================= 2. Integer overflow ======================= */
	fmt.Println("==== 2. Integer overflow ====")
	// Chuyển sang kiểu nhỏ hơn: giữ lại các bit thấp, KHÔNG báo lỗi.
	big := 300
	fmt.Println(uint8(big)) // Output: 44   (300 - 256)
	neg := -1
	fmt.Println(uint8(neg), uint32(neg)) // Output: 255 4294967295

	// Phép toán vượt giới hạn: wrap around (quay vòng), im lặng.
	var m int8 = math.MaxInt8
	m++
	fmt.Println(m) // Output: -128
	maxInt := math.MaxInt64
	fmt.Println(maxInt+1 < 0) // Output: true

	// TIP: Khi cần kiểm tra an toàn, so sánh với giới hạn trước khi chuyển.
	fmt.Println(toInt8(100)) // Output: 100 <nil>
	fmt.Println(toInt8(200)) // Output: 0 giá trị 200 vượt phạm vi int8
	// TIP: Cần số lớn tùy ý thì dùng math/big.

	/* ======================= 3. Float -> int: truncation ======================= */
	fmt.Println("==== 3. Float -> int: truncation ====")
	// int(float) cắt bỏ phần thập phân, làm tròn VỀ PHÍA 0 (không phải làm tròn gần nhất).
	// GOTCHA: int(3.99) với HẰNG là lỗi compile (constant truncated); phải là biến mới cắt được.
	pos, negF := 3.99, -3.99
	fmt.Println(int(pos), int(negF)) // Output: 3 -3
	// Muốn làm tròn thì dùng package math.
	x := 2.5
	fmt.Println(math.Round(x), math.Floor(-x), math.Ceil(-x), math.Trunc(-x)) // Output: 3 -3 -2 -2
	fmt.Println(int(math.Round(2.675 * 100)))                                 // Output: 268
	// GOTCHA: float -> int khi giá trị vượt phạm vi int (hoặc NaN) cho kết quả phụ thuộc
	// nền tảng (implementation-specific). Đừng dựa vào nó.

	// GOTCHA: int lớn -> float64 có thể mất chính xác (float64 chỉ có 53 bit mantissa).
	n := int64(1<<53 + 1)
	fmt.Println(int64(float64(n)) == n) // Output: false

	/* ======================= 4. Bẫy string(int) ======================= */
	fmt.Println("==== 4. Bẫy string(int) ====")
	// GOTCHA: string(65) KHÔNG phải "65" mà là ký tự có code point 65 => "A".
	// go vet cảnh báo: conversion from int to string yields a string of one rune.
	r := rune(65)
	fmt.Println(string(r)) // Output: A
	// Cách đúng để chuyển số -> chuỗi thập phân:
	fmt.Println(strconv.Itoa(65), fmt.Sprint(65)) // Output: 65 65

	// string <-> []byte và string <-> []rune là chuyển đổi hợp lệ (có copy dữ liệu).
	s := "Việt"
	fmt.Println([]byte(s))            // Output: [86 105 225 187 135 116]
	fmt.Println([]rune(s))            // Output: [86 105 7879 116]
	fmt.Println(string([]rune(s)[2])) // Output: ệ

	/* ======================= 5. strconv: số <-> chuỗi ======================= */
	fmt.Println("==== 5. strconv: số <-> chuỗi ====")
	// Atoi / Itoa cho int thập phân.
	num, err := strconv.Atoi("2025")
	fmt.Println(num+1, err) // Output: 2026 <nil>
	_, err = strconv.Atoi("12.5")
	fmt.Println(err) // Output: strconv.Atoi: parsing "12.5": invalid syntax

	// ParseInt(s, base, bitSize): kiểm tra luôn phạm vi.
	v, err := strconv.ParseInt("ff", 16, 64)
	fmt.Println(v, err) // Output: 255 <nil>
	_, err = strconv.ParseInt("300", 10, 8)
	fmt.Println(err) // Output: strconv.ParseInt: parsing "300": value out of range

	fl, _ := strconv.ParseFloat("3.14", 64)
	bl, _ := strconv.ParseBool("true")
	fmt.Println(fl, bl) // Output: 3.14 true

	// Format ngược lại.
	fmt.Println(strconv.FormatInt(255, 2), strconv.FormatFloat(1.5, 'f', 2, 64)) // Output: 11111111 1.50
	fmt.Println(strconv.Quote("xin chào\n"))                                     // Output: "xin chào\n"
	// TIP: strconv nhanh hơn fmt.Sprintf rất nhiều trong code nóng (hot path).
	// Chi tiết hơn ở chặng 09_text_processing.
}

// toInt8 chuyển int sang int8 có kiểm tra phạm vi.
func toInt8(n int) (int8, error) {
	if n < math.MinInt8 || n > math.MaxInt8 {
		return 0, fmt.Errorf("giá trị %d vượt phạm vi int8", n)
	}
	return int8(n), nil
}

// BÀI TẬP NHỎ (tự sửa code ở trên rồi chạy lại):
//   1. Viết toUint8(n int) (uint8, error) tương tự toInt8.
//   2. In int(math.Round(-2.5)) và giải thích (gợi ý: làm tròn ra xa số 0).
//   3. Thử `fmt.Println(string(i))` với i int rồi chạy `go vet` để xem cảnh báo.
